// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"io"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

type measuringWriter struct {
	to    io.Writer
	calls int
	max   int
}

func (w *measuringWriter) Write(p []byte) (int, error) {
	w.calls++
	if len(p) > w.max {
		w.max = len(p)
	}
	return w.to.Write(p)
}

// countingReader yields bytes in buffer-sized pieces without materialising
// the data, so a stream larger than four GiB can be tested quickly.
type countingReader struct {
	left int64
}

func (r *countingReader) Read(p []byte) (int, error) {
	if r.left <= 0 {
		return 0, io.EOF
	}
	n := int64(len(p))
	if n > r.left {
		n = r.left
	}
	r.left -= n
	return int(n), nil
}

func TestCopyWithContextStreamsInLargeChunks(t *testing.T) {
	data := bytes.Repeat([]byte("0123456789abcdef"), (3<<20)/16)
	var out bytes.Buffer
	writer := &measuringWriter{to: &out}
	if err := copyWithContext(testCtx, writer, bytes.NewReader(data)); err != nil {
		t.Fatal(err)
	}
	if writer.max != copyBufferBytes || writer.calls != 3 {
		t.Fatalf("writes = %d calls, largest %d; want 3 calls of %d", writer.calls, writer.max, copyBufferBytes)
	}
	if !bytes.Equal(out.Bytes(), data) {
		t.Fatal("the copied bytes changed")
	}
}

func TestCopyWithContextTracksPastFourGiB(t *testing.T) {
	const total = int64(4)<<30 + 7<<20 + 13
	far := &progress{}
	far.total.Store(total)
	ctx := context.WithValue(testCtx, progressKey{}, far)
	writer := &measuringWriter{to: io.Discard}
	if err := copyWithContext(ctx, writer, &countingReader{left: total}); err != nil {
		t.Fatal(err)
	}
	if far.done.Load() != total {
		t.Fatalf("done = %d, want %d", far.done.Load(), total)
	}
	if writer.calls != int(total/copyBufferBytes)+1 || writer.max != copyBufferBytes {
		t.Fatalf("writes = %d calls, largest %d; want %d calls of %d",
			writer.calls, writer.max, total/copyBufferBytes+1, copyBufferBytes)
	}
}

func TestPauseHoldsOneLargeFile(t *testing.T) {
	for _, stop := range []bool{false, true} {
		name := "resume"
		if stop {
			name = "stop"
		}
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			source := filepath.Join(dir, "big")
			target := filepath.Join(dir, "to")
			data := make([]byte, 16<<20)
			for i := range data {
				data[i] = byte(i)
			}
			if err := os.WriteFile(source, data, 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.Mkdir(target, 0o755); err != nil {
				t.Fatal(err)
			}
			ctx, cancel, gate, paused := pausingJob(t, 2<<20)
			out := goCopy(ctx, source, target, false)
			<-paused
			was := holdsStill(t, func() int64 { return bytesUnder(target) })
			if was == 0 || was >= 8<<20 {
				t.Fatalf("paused after %d bytes of a %d byte file", was, len(data))
			}
			if stop {
				cancel()
				if got := finishes(t, out); got.err == nil || got.err.Code != errCancelled {
					t.Fatal(got)
				}
				if left, _ := os.ReadDir(target); len(left) != 0 {
					t.Fatal("half a copy was left", left)
				}
				return
			}
			gate.set(false)
			got := finishes(t, out)
			if got.err != nil {
				t.Fatal(got.err)
			}
			copied, err := os.ReadFile(filepath.Join(target, "big"))
			if err != nil || !bytes.Equal(copied, data) {
				t.Fatalf("copy mismatch: %v", err)
			}
		})
	}
}

func TestSingleFileProgressUsesKnownTotal(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "big.bin")
	data := bytes.Repeat([]byte("payload!"), (3<<20)/8)
	if err := os.WriteFile(source, data, 0o644); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(dir, "to")
	if err := os.Mkdir(target, 0o755); err != nil {
		t.Fatal(err)
	}
	old := progressPause
	progressPause = time.Millisecond
	t.Cleanup(func() { progressPause = old })
	var told []progressEvent
	ctx := withProgress(testCtx, func(done, total int64) {
		told = append(told, progressEvent{Done: done, Total: total})
	})
	if _, err := copyEntryWithConflict(ctx, source, target, conflictRefuse, ""); err != nil {
		t.Fatal(err)
	}
	far := progressOf(ctx)
	if far.total.Load() != int64(len(data)) || far.done.Load() != int64(len(data)) {
		t.Fatalf("bytes = %d of %d, want %d", far.done.Load(), far.total.Load(), len(data))
	}
	if len(told) == 0 || told[0].Total != int64(len(data)) {
		t.Fatalf("progress = %+v, want known total %d from the start", told, len(data))
	}
}

func TestVerificationTellsVerifyingPhase(t *testing.T) {
	dir := t.TempDir()
	name := "checked.bin"
	data := bytes.Repeat([]byte("verify-me"), 50000)
	if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
		t.Fatal(err)
	}
	parent, err := unix.Open(dir, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_CLOEXEC, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer unix.Close(parent)
	stamp, err := transferStampAt(parent, name)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(data)
	var far *progress
	var phases []string
	ctx := withProgress(testCtx, func(done, total int64) {
		if done != total || total != int64(len(data)) {
			t.Fatalf("progress = %d of %d, want %d", done, total, len(data))
		}
		phases = append(phases, far.currentPhase())
	})
	far = progressOf(ctx)
	far.total.Store(int64(len(data)))
	far.done.Store(int64(len(data)))
	if err := verifyTransferDigest(ctx, parent, name, stamp, digest); err != nil {
		t.Fatal(err)
	}
	if len(phases) < 2 || phases[0] != progressVerifying || phases[len(phases)-1] != "" {
		t.Fatalf("phases = %v, want verifying then clear", phases)
	}
	if far.currentPhase() != "" {
		t.Fatalf("phase left as %q", far.currentPhase())
	}
	// A failed check also clears the phase before the error is answered.
	phases = nil
	digest[0] ^= 1
	if err := verifyTransferDigest(ctx, parent, name, stamp, digest); err == nil {
		t.Fatal("a changed digest passed")
	}
	if len(phases) < 2 || phases[0] != progressVerifying || phases[len(phases)-1] != "" {
		t.Fatalf("phases after failure = %v", phases)
	}
}

func TestPhoneMoveSourceCleanupHonorsPause(t *testing.T) {
	_, _, phone := phoneTestStorage(t)
	data := bytes.Repeat([]byte("0123456789abcdef"), 64*1024)
	source := filepath.Join(phone, "payload.bin")
	writePhoneTestFile(t, source, string(data))
	target := t.TempDir()
	ctx := withPause(testCtx)
	gate := pauseOf(ctx)
	published := make(chan struct{})
	var once sync.Once
	rename := publishAt
	t.Cleanup(func() { publishAt = rename })
	publishAt = func(parent int, name string, dest int, chosen string) error {
		err := rename(parent, name, dest, chosen)
		if err == nil && chosen == "payload.bin" {
			gate.set(true)
			once.Do(func() { close(published) })
		}
		return err
	}
	out := goCopy(ctx, source, target, true)
	select {
	case <-published:
	case <-time.After(3 * time.Second):
		t.Fatal("move did not publish")
	}
	time.Sleep(250 * time.Millisecond)
	select {
	case got := <-out:
		t.Fatalf("move finished while paused during source cleanup: %+v", got)
	default:
	}
	gate.set(false)
	got := finishes(t, out)
	if got.err != nil {
		t.Fatal(got.err)
	}
	checkBody(t, filepath.Join(target, "payload.bin"), string(data))
	if _, err := os.Lstat(source); !os.IsNotExist(err) {
		t.Fatalf("source still present: %v", err)
	}
	assertNoStage(t, phone)
}

func TestPhonePublishedVerificationHonorsPause(t *testing.T) {
	_, _, phone := phoneTestStorage(t)
	source := filepath.Join(t.TempDir(), "payload.bin")
	writeTestFile(t, source, string(bytes.Repeat([]byte("0123456789abcdef"), 64*1024)))
	ctx := withPause(testCtx)
	gate := pauseOf(ctx)
	published := make(chan struct{})
	var once sync.Once
	rename := publishAt
	t.Cleanup(func() { publishAt = rename })
	publishAt = func(parent int, name string, dest int, chosen string) error {
		err := rename(parent, name, dest, chosen)
		if err == nil && chosen == "payload.bin" {
			gate.set(true)
			once.Do(func() { close(published) })
		}
		return err
	}
	out := make(chan answer, 1)
	go func() {
		got, err := copyEntryWithConflict(ctx, source, phone, conflictRefuse, "")
		out <- answer{got, err}
	}()
	select {
	case <-published:
	case <-time.After(3 * time.Second):
		t.Fatal("published verification did not start")
	}
	time.Sleep(250 * time.Millisecond)
	select {
	case got := <-out:
		t.Fatalf("copy finished while paused during published verification: %+v", got)
	default:
	}
	gate.set(false)
	select {
	case got := <-out:
		if got.err != nil {
			t.Fatal(got.err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("copy stayed paused after resume")
	}
	checkBody(t, filepath.Join(phone, "payload.bin"), string(bytes.Repeat([]byte("0123456789abcdef"), 64*1024)))
	assertNoStage(t, phone)
}
