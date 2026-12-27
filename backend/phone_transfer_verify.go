// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"io"
	"os"

	"golang.org/x/sys/unix"
)

type transferVerification uint8

const (
	verifyStaged transferVerification = iota
	verifyPublished
	verifyRetiredSource
)

func verifyTransferDigest(ctx context.Context, parent int, name string, stamp fileStamp, expected [sha256.Size]byte) error {
	outer := progressOf(ctx)
	outer.setPhase(progressVerifying)
	defer outer.setPhase("")
	fd, err := stamp.openAt(parent, name)
	if err != nil {
		return err
	}
	file := os.NewFile(uintptr(fd), name)
	defer file.Close()
	reader := &io.LimitedReader{R: file, N: stamp.size + 1}
	digest := sha256.New()
	// Verification reads should not be counted as newly transferred bytes.
	if err := copyWithContext(withProgress(ctx, nil), digest, reader); err != nil {
		return err
	}
	var actual [sha256.Size]byte
	digest.Sum(actual[:0])
	if reader.N != 1 || actual != expected {
		return unix.EIO
	}
	if !stamp.matchesAt(parent, name) {
		return unix.ESTALE
	}
	return nil
}

func (r *copyRecord) verifyPhoneFile(ctx context.Context, src int, srcName string, dst int, dstName string, phase transferVerification) error {
	if phase == verifyRetiredSource && r.phone.fromPhone {
		if err := verifyTransferDigest(ctx, src, srcName, r.src, r.digest); err != nil {
			return phoneVerificationError(err)
		}
	}
	if phase == verifyStaged || phase == verifyPublished && r.phone.toPhone {
		if r.phone.toPhone {
			return r.verifyPhoneDestination(ctx, dst, dstName)
		}
		if err := verifyTransferDigest(ctx, dst, dstName, r.dst, r.digest); err != nil {
			return phoneVerificationError(err)
		}
	}
	return nil
}

func (r *copyRecord) verifyPhoneDestination(ctx context.Context, parent int, name string) error {
	// GVfs can expose the final edit time on the first read after closing
	// the writer. Retry only the observation of a time change on the same
	// object. The bytes must match and the stamp must hold through the read.
	for range 3 {
		observed, ok := r.dst.mtpTimesAt(parent, name)
		if !ok {
			return apiError(errBadTarget, msgDestinationChanged)
		}
		err := verifyTransferDigest(ctx, parent, name, observed, r.digest)
		if err == nil {
			r.dst = observed
			return nil
		}
		if !errors.Is(err, unix.ESTALE) || observed.matchesAt(parent, name) {
			return phoneVerificationError(err)
		}
	}
	return apiError(errBadTarget, msgDestinationChanged)
}

func phoneVerificationError(err error) error {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return err
	}
	return apiError(errOperation, msgPhoneTransferVerify)
}

// MTP directory timestamps are coarse. Check the complete set of names,
// including empty directories, before treating a staged tree as verified.
func (r *copyRecord) verifyPhoneChildren(ctx context.Context, dir *os.File, changed *APIError) error {
	wanted := make(map[string]struct{}, len(r.children))
	for _, child := range r.children {
		wanted[child.name] = struct{}{}
	}
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		names, err := dir.Readdirnames(128)
		for _, name := range names {
			if _, exists := wanted[name]; !exists {
				return changed
			}
			delete(wanted, name)
		}
		if err == io.EOF {
			if len(wanted) != 0 {
				return changed
			}
			return nil
		}
		if err != nil {
			return phoneVerificationError(err)
		}
	}
}
