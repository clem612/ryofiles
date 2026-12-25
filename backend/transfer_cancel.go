// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import "context"

type transferPhaseKey struct{}

// The cancel request and the transfer agree on one cutoff. No lock spans a
// syscall or a GIO invocation. Once committed the operation must finish and
// a late cancel must say "stopped: false".
func beginPublication(ctx context.Context) *APIError {
	active, _ := ctx.Value(transferPhaseKey{}).(*activeRequest)
	if active != nil {
		active.phaseMu.Lock()
		defer active.phaseMu.Unlock()
	}
	if err := ctx.Err(); err != nil {
		return classifyOpError(err)
	}
	if active != nil {
		active.committing = true
	}
	return nil
}

// A failed no-replace rename changed nothing. The EXDEV fallback and
// automatic name retries are still cancellable.
func resumeTransfer(ctx context.Context) {
	if active, _ := ctx.Value(transferPhaseKey{}).(*activeRequest); active != nil {
		active.phaseMu.Lock()
		active.committing = false
		active.phaseMu.Unlock()
	}
}
