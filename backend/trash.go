// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"time"
)

const gioTimeout = 15 * time.Second

// Emptying deletes file by file, so a full Trash takes minutes.
const emptyTimeout = time.Hour

// OB-018: gioBin lives in tools.go with the other pinned binaries, so a
// planted PATH entry cannot supply gio in the unsandboxed parent.
func runGio(ctx context.Context, args ...string) error {
	cmd := exec.CommandContext(ctx, gioBin, args...)
	if lock, ok := ctx.Value(gioLock{}).(*os.File); ok {
		cmd.ExtraFiles = []*os.File{lock}
	}
	if len(args) > 0 && args[0] == "trash" {
		// A relative XDG_DATA_HOME can otherwise make GIO trash into the
		// working directory. Give only this child the directory we browse.
		files, err := trashFilesRoot()
		if err != nil {
			return err
		}
		cmd.Env = append(cmd.Environ(), "XDG_DATA_HOME="+trashBaseDir(files))
	}
	return cmd.Run()
}

// gioLock is the context key of a job's lock. gio holds it too: if this process
// is killed, gio goes on for a moment, and an undo must not start before it ends.
type gioLock struct{}

// gioRunner is a variable so tests can prove success, failure and cancellation
// without touching the real desktop Trash. gioContext is the one place that
// applies the timeout; the fixed argv shape is owned by the two callers.
var gioRunner = runGio

func gioContext(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, gioTimeout)
}

func gioError(ctx context.Context, err error) *APIError {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) ||
		ctx.Err() != nil {
		return apiError(errCancelled, msgCancelled)
	}
	if apiErr, ok := err.(*APIError); ok {
		return apiErr
	}
	return apiError(errOperation, msgOperation)
}
