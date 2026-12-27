// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"bufio"
	"context"
	"io"
	"strings"
	"sync"
	"syscall"
)

// gvfsMonitorLineMax bounds one monitor line, so malformed helper output can
// never grow a line buffer without bound. Detailed volume blocks include
// activation roots up to gvfsVolumeMaxURIBytes.
const gvfsMonitorLineMax = 4096

// startGVFSVolumeMonitor is replaceable in tests so serve tests never start a
// real helper on the host session bus.
var startGVFSVolumeMonitor = realStartGVFSVolumeMonitor

type gvfsMonitorEvent struct {
	kind   string
	action string
}

// parseGVFSMonitorEvent parses a header line from `gio mount -o -i`. The
// startup banner and unexpected lines are ignored.
func parseGVFSMonitorEvent(line string) (gvfsMonitorEvent, bool) {
	line = strings.TrimSuffix(line, "\r")
	if len(line) > gvfsMonitorLineMax {
		return gvfsMonitorEvent{}, false
	}
	for _, item := range [...]struct {
		prefix string
		event  gvfsMonitorEvent
	}{
		{"Mount added:", gvfsMonitorEvent{"mount", "added"}},
		{"Mount removed:", gvfsMonitorEvent{"mount", "removed"}},
		{"Mount changed:", gvfsMonitorEvent{"mount", "changed"}},
		{"Volume added:", gvfsMonitorEvent{"volume", "added"}},
		{"Volume removed:", gvfsMonitorEvent{"volume", "removed"}},
		{"Volume changed:", gvfsMonitorEvent{"volume", "changed"}},
		{"Drive added:", gvfsMonitorEvent{"drive", "added"}},
		{"Drive removed:", gvfsMonitorEvent{"drive", "removed"}},
		{"Drive changed:", gvfsMonitorEvent{"drive", "changed"}},
	} {
		if strings.HasPrefix(line, item.prefix) {
			return item.event, true
		}
	}
	return gvfsMonitorEvent{}, false
}

// gvfsMonitorEventLine reports whether a line is a volume, drive or mount
// transition.
func gvfsMonitorEventLine(line string) bool {
	_, ok := parseGVFSMonitorEvent(line)
	return ok
}

// gvfsMonitorActivationRoot reads a validated local phone activation root
// from a detailed Volume block.
func gvfsMonitorActivationRoot(line string) (string, bool) {
	uri, ok := strings.CutPrefix(strings.TrimSpace(line), "activation_root=")
	if !ok || !validGVFSPhoneVolumeURI(uri) {
		return "", false
	}
	return uri, true
}

// realStartGVFSVolumeMonitor keeps one pinned `gio mount -o -i` child for
// instant phone connect and disconnect events. onChange fires on every event
// header; onMount fires with a validated activation root when an added or
// changed Volume block can be mounted. It returns an idempotent stop function
// that cancels and reaps the child.
func realStartGVFSVolumeMonitor(parent context.Context, onChange func(), onMount func(string, bool)) func() {
	ctx, cancel := context.WithCancel(parent)
	cmd, err := gvfsGioCommand(ctx, "mount", "-o", "-i")
	if err != nil {
		cancel()
		return func() {}
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		cancel()
		return func() {}
	}
	cmd.Stderr = nil
	// The helper lives as long as the backend process. Kill it with the
	// parent even if the backend is terminated without closing stdin.
	cmd.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGKILL}
	if err := cmd.Start(); err != nil {
		cancel()
		return func() {}
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		if scanGVFSMonitor(stdout, onChange, onMount) {
			cancel()
		}
		_ = cmd.Wait()
	}()
	var once sync.Once
	return func() {
		once.Do(func() {
			cancel()
			<-done
		})
	}
}

// scanGVFSMonitor parses event blocks with a bounded scanner. It returns true
// when the stream ended with a read or line-size error.
func scanGVFSMonitor(r io.Reader, onChange func(), onMount func(string, bool)) bool {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 256), gvfsMonitorLineMax)
	type block struct {
		event    gvfsMonitorEvent
		uri      string
		canMount bool
	}
	current := block{canMount: true}
	flush := func() {
		if current.event.kind == "volume" && current.event.action != "removed" &&
			current.uri != "" && current.canMount && onMount != nil {
			onMount(current.uri, current.event.action == "added")
		}
		current = block{canMount: true}
	}
	for scanner.Scan() {
		line := strings.TrimSuffix(scanner.Text(), "\r")
		if event, ok := parseGVFSMonitorEvent(line); ok {
			flush()
			current.event = event
			if onChange != nil {
				onChange()
			}
			continue
		}
		if current.event.kind == "" {
			continue
		}
		if strings.TrimSpace(line) == "" {
			flush()
			continue
		}
		if line[0] != ' ' && line[0] != '\t' {
			flush()
			continue
		}
		if current.event.kind != "volume" {
			continue
		}
		trimmed := strings.TrimSpace(line)
		if uri, ok := gvfsMonitorActivationRoot(trimmed); ok {
			current.uri = uri
		}
		if trimmed == "can_mount=0" {
			current.canMount = false
		}
	}
	flush()
	return scanner.Err() != nil
}
