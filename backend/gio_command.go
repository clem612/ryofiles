// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"bytes"
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"
)

const (
	maxGioStdoutBytes = 64 * 1024
	maxGioStderrBytes = 16 * 1024
	// A failing gio call writes its diagnostic before exiting. Give the pipe
	// reader a short grace period to collect it, but never wait for a child
	// that inherited the descriptor.
	gioStderrGrace = 100 * time.Millisecond
)

// boundedBuffer keeps at most limit bytes so a noisy helper cannot grow memory
// without bound. It always reports a full write so the child is not blocked.
type boundedBuffer struct {
	mu    sync.Mutex
	buf   bytes.Buffer
	limit int
}

func (b *boundedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.limit > 0 && b.buf.Len() < b.limit {
		keep := b.limit - b.buf.Len()
		if keep > len(p) {
			keep = len(p)
		}
		b.buf.Write(p[:keep])
	}
	return len(p), nil
}

func (b *boundedBuffer) Bytes() []byte {
	b.mu.Lock()
	defer b.mu.Unlock()
	return append([]byte(nil), b.buf.Bytes()...)
}

func (b *boundedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// gioCommandError preserves the helper's stderr for classification while
// keeping the original exit error for cancellation checks.
type gioCommandError struct {
	err    error
	stderr string
}

func (e *gioCommandError) Error() string { return e.err.Error() }
func (e *gioCommandError) Unwrap() error { return e.err }

func capturedGioCommand(ctx context.Context, args ...string) (*exec.Cmd, *boundedBuffer, *boundedBuffer) {
	cmd := exec.CommandContext(ctx, gioBin, args...)
	stdout := &boundedBuffer{limit: maxGioStdoutBytes}
	stderr := &boundedBuffer{limit: maxGioStderrBytes}
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	return cmd, stdout, stderr
}

// gioTerminalDir returns the directory that supplies a pinned
// xdg-terminal-exec when it is present and executable. GLib looks for that
// exact name on PATH when a desktop entry has Terminal=true; giving gio only
// this directory lets GLib keep doing the Exec expansion itself.
func gioTerminalDir() string {
	if terminalExecBin == "" || filepath.Base(terminalExecBin) != "xdg-terminal-exec" {
		return ""
	}
	info, err := os.Stat(terminalExecBin)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0o111 == 0 {
		return ""
	}
	return filepath.Dir(terminalExecBin)
}

func gioEnvironment(extraEnv []string, args []string) []string {
	env := append([]string(nil), extraEnv...)
	if len(args) > 0 && (args[0] == "open" || args[0] == "launch") {
		if dir := gioTerminalDir(); dir != "" {
			path := dir
			if existing := os.Getenv("PATH"); existing != "" {
				path += string(os.PathListSeparator) + existing
			}
			env = append(env, "PATH="+path)
		}
	}
	return env
}

// runGioCommand runs pinned gio with bounded stderr capture without waiting
// for children it leaves running. gio open and launch let the launched app
// inherit stderr, so an ordinary pipe writer would keep Wait blocked until the
// app exits, and closing the pipe early would break the app's later writes.
// The reader drains until EOF in the background; a failure briefly waits for
// its diagnostic before classifying it.
func runGioCommand(ctx context.Context, extraEnv []string, args ...string) error {
	cmd := exec.CommandContext(ctx, gioBin, args...)
	// A file job's lock travels through gio so an undo waits while gio is still
	// working after this process was killed.
	if lock, ok := ctx.Value(gioLock{}).(*os.File); ok {
		cmd.ExtraFiles = []*os.File{lock}
	}
	if env := gioEnvironment(extraEnv, args); len(env) > 0 {
		cmd.Env = append(cmd.Environ(), env...)
	}
	reader, writer, err := os.Pipe()
	if err != nil {
		return err
	}
	cmd.Stderr = writer
	if err := cmd.Start(); err != nil {
		writer.Close()
		reader.Close()
		return err
	}
	writer.Close()

	stderr := &boundedBuffer{limit: maxGioStderrBytes}
	drained := make(chan struct{})
	go func() {
		defer close(drained)
		defer reader.Close()
		_, _ = io.Copy(stderr, reader)
	}()

	waitErr := cmd.Wait()
	if waitErr == nil {
		return nil
	}
	cmdErr := &gioCommandError{err: waitErr}
	if ctx.Err() != nil {
		return cmdErr
	}
	timer := time.NewTimer(gioStderrGrace)
	defer timer.Stop()
	select {
	case <-drained:
	case <-timer.C:
	}
	cmdErr.stderr = stderr.String()
	return cmdErr
}
