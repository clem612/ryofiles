// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func waitDirEvent(t *testing.T, events <-chan dirEvent, match func(dirEvent) bool) dirEvent {
	t.Helper()
	deadline := time.After(3 * time.Second)
	for {
		select {
		case ev := <-events:
			if match(ev) {
				return ev
			}
		case <-deadline:
			t.Fatal("timed out waiting for a directory event")
			return dirEvent{}
		}
	}
}

func expectNoDirEvent(t *testing.T, events <-chan dirEvent, wait time.Duration) {
	t.Helper()
	select {
	case ev := <-events:
		t.Fatalf("unexpected directory event: %+v", ev)
	case <-time.After(wait):
	}
}

func hasName(ev dirEvent, name string) bool {
	for _, item := range ev.Names {
		if item == name {
			return true
		}
	}
	return false
}

func TestDirWatcherReportsChanges(t *testing.T) {
	dir := t.TempDir()
	events := make(chan dirEvent, 32)
	watcher := newDirWatcher(func(ev dirEvent) { events <- ev })
	defer watcher.close()

	result, apiErr := watcher.watch(dir)
	if apiErr != nil {
		t.Fatal(apiErr)
	}
	if result.Path != dir || !result.Watching {
		t.Fatalf("watch result = %+v", result)
	}

	path := filepath.Join(dir, "new.txt")
	if err := os.WriteFile(path, []byte("one"), 0o644); err != nil {
		t.Fatal(err)
	}
	created := waitDirEvent(t, events, func(ev dirEvent) bool {
		return ev.Path == dir && ev.Listing && ev.Content && hasName(ev, "new.txt")
	})
	if created.Event != "dirChanged" || created.ID != 0 {
		t.Fatalf("event = %+v", created)
	}

	if err := os.WriteFile(path, []byte("two changed"), 0o644); err != nil {
		t.Fatal(err)
	}
	waitDirEvent(t, events, func(ev dirEvent) bool {
		return ev.Path == dir && ev.Content && hasName(ev, "new.txt")
	})

	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	waitDirEvent(t, events, func(ev dirEvent) bool {
		return ev.Path == dir && ev.Listing && hasName(ev, "new.txt")
	})
}

func TestDirWatcherReplacesWatch(t *testing.T) {
	first := t.TempDir()
	second := t.TempDir()
	events := make(chan dirEvent, 32)
	watcher := newDirWatcher(func(ev dirEvent) { events <- ev })
	defer watcher.close()

	if _, apiErr := watcher.watch(first); apiErr != nil {
		t.Fatal(apiErr)
	}
	if _, apiErr := watcher.watch(second); apiErr != nil {
		t.Fatal(apiErr)
	}
	if err := os.WriteFile(filepath.Join(first, "old.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	expectNoDirEvent(t, events, 250*time.Millisecond)
	if err := os.WriteFile(filepath.Join(second, "new.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	waitDirEvent(t, events, func(ev dirEvent) bool {
		return ev.Path == second && hasName(ev, "new.txt")
	})
}

func TestDirWatcherUnwatchStops(t *testing.T) {
	dir := t.TempDir()
	events := make(chan dirEvent, 32)
	watcher := newDirWatcher(func(ev dirEvent) { events <- ev })
	defer watcher.close()

	if _, apiErr := watcher.watch(dir); apiErr != nil {
		t.Fatal(apiErr)
	}
	watcher.unwatch()
	if err := os.WriteFile(filepath.Join(dir, "after.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	expectNoDirEvent(t, events, 250*time.Millisecond)
}

// Two folders side by side are both watched, and ending one leaves the other.
func TestServeWatchesTwoFolders(t *testing.T) {
	left, right := t.TempDir(), t.TempDir()
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	go func() {
		serve(inR, outW, HandleContext)
		outW.Close()
	}()
	lines := make(chan string, 64)
	go func() {
		scanner := bufio.NewScanner(outR)
		for scanner.Scan() {
			lines <- scanner.Text()
		}
		close(lines)
	}()
	defer inW.Close()
	until := func(part string) {
		t.Helper()
		deadline := time.After(3 * time.Second)
		for {
			select {
			case line := <-lines:
				if strings.Contains(line, part) {
					return
				}
			case <-deadline:
				t.Fatalf("never said %s", part)
			}
		}
	}
	changed := func(dir string) string { return fmt.Sprintf(`"event":"dirChanged","path":%q`, dir) }
	write := func(dir, name string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	fmt.Fprintf(inW, "{\"id\":1,\"cmd\":\"watchDir\",\"path\":%q}\n", left)
	until(`"id":1`)
	fmt.Fprintf(inW, "{\"id\":2,\"cmd\":\"watchBeside\",\"path\":%q}\n", right)
	until(`"id":2`)
	write(left, "a")
	until(changed(left))
	write(right, "b")
	until(changed(right))
	fmt.Fprintln(inW, `{"id":3,"cmd":"watchBeside","path":""}`)
	until(`"id":3`)
	write(right, "c")
	write(left, "d")
	select {
	case line := <-lines:
		if !strings.Contains(line, changed(left)) {
			t.Fatalf("still watched: %s", line)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("the open folder is not watched any more")
	}
}

func TestDirWatcherRejectsBadPaths(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "file.txt")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	watcher := newDirWatcher(nil)
	defer watcher.close()
	for _, tc := range []struct {
		path string
		code string
	}{
		{filepath.Join(dir, "missing"), errWatch},
		{file, errWatch},
		{trashLocation, errBadPath},
	} {
		if _, apiErr := watcher.watch(tc.path); apiErr == nil || apiErr.Code != tc.code {
			t.Fatalf("%q: got %+v", tc.path, apiErr)
		}
	}
}

func waitWatcherDone(t *testing.T, watcher *dirWatcher) {
	t.Helper()
	watcher.mu.Lock()
	done := watcher.done
	watcher.mu.Unlock()
	if done == nil {
		return
	}
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for watcher goroutine to stop")
	}
}

func TestDirWatcherStopsOnSelfDeleteAndRewatches(t *testing.T) {
	parent := t.TempDir()
	dir := filepath.Join(parent, "target")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	events := make(chan dirEvent, 32)
	watcher := newDirWatcher(func(ev dirEvent) { events <- ev })
	defer watcher.close()

	first, apiErr := watcher.watch(dir)
	if apiErr != nil {
		t.Fatal(apiErr)
	}
	if first.WatchID <= 0 {
		t.Fatalf("first watchId = %d, want > 0", first.WatchID)
	}
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	lostEv := waitDirEvent(t, events, func(ev dirEvent) bool {
		return ev.Path == dir && ev.Lost && ev.Listing
	})
	if lostEv.WatchID != first.WatchID {
		t.Fatalf("lost watchId = %d, want %d", lostEv.WatchID, first.WatchID)
	}
	waitWatcherDone(t, watcher)

	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	second, apiErr := watcher.watch(dir)
	if apiErr != nil {
		t.Fatal(apiErr)
	}
	if second.WatchID <= first.WatchID {
		t.Fatalf("second watchId = %d, want > %d", second.WatchID, first.WatchID)
	}
	if err := os.WriteFile(filepath.Join(dir, "after.txt"), []byte("ok"), 0o644); err != nil {
		t.Fatal(err)
	}
	ev := waitDirEvent(t, events, func(ev dirEvent) bool {
		return ev.Path == dir && !ev.Lost && hasName(ev, "after.txt")
	})
	if ev.WatchID != second.WatchID {
		t.Fatalf("rewatched watchId = %d, want %d", ev.WatchID, second.WatchID)
	}
}

func TestDirWatcherStopsOnSelfMove(t *testing.T) {
	parent := t.TempDir()
	dir := filepath.Join(parent, "target")
	moved := filepath.Join(parent, "moved")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	events := make(chan dirEvent, 32)
	watcher := newDirWatcher(func(ev dirEvent) { events <- ev })
	defer watcher.close()

	first, apiErr := watcher.watch(dir)
	if apiErr != nil {
		t.Fatal(apiErr)
	}
	if err := os.Rename(dir, moved); err != nil {
		t.Fatal(err)
	}
	lostEv := waitDirEvent(t, events, func(ev dirEvent) bool {
		return ev.Path == dir && ev.Lost && ev.Listing
	})
	if lostEv.WatchID != first.WatchID {
		t.Fatalf("lost watchId = %d, want %d", lostEv.WatchID, first.WatchID)
	}
	waitWatcherDone(t, watcher)

	if err := os.WriteFile(filepath.Join(moved, "aside.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	expectNoDirEvent(t, events, 250*time.Millisecond)

	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	second, apiErr := watcher.watch(dir)
	if apiErr != nil {
		t.Fatal(apiErr)
	}
	if err := os.WriteFile(filepath.Join(dir, "fresh.txt"), []byte("y"), 0o644); err != nil {
		t.Fatal(err)
	}
	ev := waitDirEvent(t, events, func(ev dirEvent) bool {
		return ev.Path == dir && !ev.Lost && hasName(ev, "fresh.txt")
	})
	if ev.WatchID != second.WatchID {
		t.Fatalf("rewatched watchId = %d, want %d", ev.WatchID, second.WatchID)
	}
}

func TestServeSendsDirChangedEvents(t *testing.T) {
	dir := t.TempDir()
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	defer inW.Close()
	defer outR.Close()
	done := make(chan struct{})
	go func() {
		serve(inR, outW, HandleContext)
		outW.Close()
		close(done)
	}()
	lines := make(chan string, 16)
	go func() {
		scanner := bufio.NewScanner(outR)
		for scanner.Scan() {
			lines <- scanner.Text()
		}
		close(lines)
	}()

	// The last request for the main pane wins. Both panes may watch the
	// same directory and deliver their events over the same stream.
	fmt.Fprintf(inW, "{\"id\":1,\"cmd\":\"unwatchDir\"}\n")
	fmt.Fprintf(inW, "{\"id\":2,\"cmd\":\"watchDir\",\"path\":%q}\n", dir)
	fmt.Fprintf(inW, "{\"id\":3,\"cmd\":\"watchBeside\",\"path\":%q}\n", dir)
	for id := 1; id <= 3; id++ {
	replies:
		for {
			select {
			case line, ok := <-lines:
				if !ok {
					t.Fatal("output closed before watchDir reply")
				}
				var reply Response
				if err := json.Unmarshal([]byte(line), &reply); err != nil {
					t.Fatal(err)
				}
				if reply.ID == 0 {
					// A watch asked without a stamp tells at once when the
					// folder may have changed since it was read.
					continue
				}
				if reply.ID != id || !reply.OK {
					t.Fatalf("watch reply out of order or failed: %+v, want id %d", reply, id)
				}
				if id > 1 {
					var watch WatchResult
					if err := json.Unmarshal(reply.Result, &watch); err != nil || !watch.Watching || watch.Path != dir || watch.WatchID <= 0 {
						t.Fatalf("watch result = %s: %v", reply.Result, err)
					}
				}
				break replies
			case <-time.After(3 * time.Second):
				t.Fatal("timed out waiting for watchDir reply")
			}
		}
	}

	if err := os.WriteFile(filepath.Join(dir, "live.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	deadline := time.After(3 * time.Second)
	seen := make(map[bool]bool)
	for len(seen) < 2 {
		select {
		case line, ok := <-lines:
			if !ok {
				t.Fatal("output closed before dirChanged event")
			}
			if !strings.Contains(line, `"event":"dirChanged"`) {
				continue
			}
			var ev dirEvent
			if err := json.Unmarshal([]byte(line), &ev); err != nil {
				t.Fatal(err)
			}
			if ev.ID == 0 && ev.Path == dir && hasName(ev, "live.txt") {
				seen[ev.Beside] = true
			}
		case <-deadline:
			t.Fatal("timed out waiting for dirChanged event")
		}
	}
	inW.Close()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("serve did not stop after input closed")
	}
}

// What changes in a folder after it was read and before its watch is there is told
// once the watch is.
func TestWatchTellsWhatCameBeforeIt(t *testing.T) {
	dir := t.TempDir()
	events := make(chan dirEvent, 8)
	w := newDirWatcher(func(ev dirEvent) { events <- ev })
	defer w.close()
	at := func(when time.Time) {
		t.Helper()
		w.unwatch() // it would tell of this too
		for len(events) > 0 {
			<-events
		}
		if err := os.Chtimes(dir, when, when); err != nil {
			t.Fatal(err)
		}
	}
	read := func() string {
		t.Helper()
		result, apiErr := listDir(dir, false)
		if apiErr != nil {
			t.Fatal(apiErr)
		}
		return result.Stamp
	}
	watch := func(stamp string) {
		t.Helper()
		if result, apiErr := w.watchSince(dir, stamp); apiErr != nil || !result.Watching {
			t.Fatal(result, apiErr)
		}
	}

	at(time.Now().Add(-time.Hour))
	watch(read())
	expectNoDirEvent(t, events, 200*time.Millisecond)

	stamp := read()
	w.unwatch()
	if err := os.WriteFile(filepath.Join(dir, "between.txt"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	watch(stamp)
	waitDirEvent(t, events, func(ev dirEvent) bool { return ev.Path == dir && ev.Listing })

	// A stick has times in whole steps of two seconds: the next change in this
	// step would carry the same one, so the folder is read once more.
	if left := 2*time.Second - time.Duration(time.Now().UnixNano())%(2*time.Second); left < 300*time.Millisecond {
		time.Sleep(left)
	}
	at(time.Now().Truncate(2 * time.Second))
	watch(read())
	waitDirEvent(t, events, func(ev dirEvent) bool { return ev.Path == dir && ev.Listing })
	// The top folder of a FAT stick has no time: it is 1970 whatever changes in it.
	at(time.Unix(0, 0))
	watch(read())
	waitDirEvent(t, events, func(ev dirEvent) bool { return ev.Path == dir && ev.Listing })
	// and once is enough
	at(time.Now().Truncate(time.Second).Add(-time.Minute))
	watch(read())
	expectNoDirEvent(t, events, 200*time.Millisecond)
}
