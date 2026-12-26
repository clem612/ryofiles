// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"errors"
	"strings"
	"time"
)

const gioTimeout = 15 * time.Second

// Emptying deletes file by file, so a full Trash takes minutes.
const emptyTimeout = time.Hour

// OB-018: gioBin lives in tools.go with the other pinned binaries, so a
// planted PATH entry cannot supply gio in the unsandboxed parent.
func runGio(ctx context.Context, args ...string) error {
	var extraEnv []string
	if len(args) > 0 && args[0] == "trash" {
		// A relative XDG_DATA_HOME can otherwise make GIO trash into the
		// working directory. Give only this child the directory we browse.
		files, err := trashFilesRoot()
		if err != nil {
			return err
		}
		extraEnv = append(extraEnv, "XDG_DATA_HOME="+trashBaseDir(files), "LC_ALL=C")
	}
	return runGioCommand(ctx, extraEnv, args...)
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

// trashUnsupportedError recognizes GIO's diagnostic for a system-internal
// mount. GIO reports this in the C locale with the filename before the cause.
func trashUnsupportedError(ctx context.Context, err error) bool {
	if ctx.Err() != nil {
		return false
	}
	var commandErr *gioCommandError
	if !errors.As(err, &commandErr) {
		return false
	}
	return strings.HasSuffix(strings.TrimRight(commandErr.stderr, "\r\n"),
		": Trashing on system internal mounts is not supported")
}
