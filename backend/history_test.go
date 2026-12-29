// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/unix"
)

type historyReply struct {
	OK                                      bool
	Code, Error, HistoryID, HistorySourceID string
	HistoryIDs                              []string
	Result                                  json.RawMessage
}

func historyRequest(t *testing.T, fields map[string]any, wantCode string) historyReply {
	t.Helper()
	fields["id"] = 1
	line, err := json.Marshal(fields)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := HandleLine(string(line))
	if err != nil {
		t.Fatal(err)
	}
	var reply historyReply
	if err := json.Unmarshal(raw, &reply); err != nil {
		t.Fatal(err)
	}
	if reply.Code != wantCode || reply.OK != (wantCode == "") {
		t.Fatalf("%s returned %s, expected code %q", line, raw, wantCode)
	}
	if wantCode == "history_changed" && reply.Error != msgHistoryChanged {
		t.Fatalf("unexpected history error %s", raw)
	}
	return reply
}

func historyFile(t *testing.T, dir, name string) string {
	t.Helper()
	created := historyRequest(t, map[string]any{"cmd": "createFile", "path": dir, "name": name, "recordHistory": true}, "")
	if created.HistoryID == "" {
		t.Fatal("no identity returned for a new file")
	}
	return created.HistoryID
}

func TestHistoryRefusesReplacements(t *testing.T) {
	dir, _ := trashTestHome(t)
	dest := t.TempDir()
	original := historyFile(t, dir, "old")
	path := filepath.Join(dir, "old")
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(path, path+".saved"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, nil, 0400); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, info.ModTime(), info.ModTime()); err != nil {
		t.Fatal(err)
	}
	useFakeGio(t, func(context.Context, ...string) error { t.Fatal("replacement sent to Trash"); return nil })
	for _, cmd := range []string{"trash", "move", "rename", "copy", "link", "setPermissions"} {
		historyRequest(t, map[string]any{"cmd": "history", "historyCmd": cmd, "historyId": original, "path": path,
			"perm": 0600, "name": "other", "target": dest}, "history_changed")
	}
	if st, err := os.Stat(path); err != nil || st.Mode().Perm() != 0400 || os.SameFile(st, info) {
		t.Fatalf("replacement changed: %v, %v", st, err)
	}
	if entries, err := os.ReadDir(dest); err != nil || len(entries) > 0 {
		t.Fatalf("unexpected destination: %v, %v", entries, err)
	}
}

func TestHistoryChainAndExclusiveCreate(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a")
	id := historyFile(t, dir, "a")
	historyRequest(t, map[string]any{"cmd": "history", "historyCmd": "createFile", "path": dir, "name": "a"}, "exists")
	for _, bad := range []string{"", "bogus", id + "0"} {
		historyRequest(t, map[string]any{"cmd": "history", "historyCmd": "rename", "historyId": bad, "path": path, "name": "b"}, "history_changed")
	}
	historyRequest(t, map[string]any{"cmd": "history", "historyCmd": "move", "historyId": id, "path": path, "target": t.TempDir(), "conflict": "replace"}, "history_changed")
	historyRequest(t, map[string]any{"cmd": "history", "historyCmd": "emptyTrash", "historyId": id}, "unknown_command")
	renamed := historyRequest(t, map[string]any{"cmd": "rename", "recordHistory": true, "path": path, "name": "b"}, "")
	pathB := filepath.Join(dir, "b")
	changed := historyRequest(t, map[string]any{"cmd": "setPermissions", "recordHistory": true, "path": pathB, "perm": 0400}, "")
	historyRequest(t, map[string]any{"cmd": "history", "historyCmd": "setPermissions", "path": pathB, "historyId": changed.HistoryID, "perm": 0600}, "")
	again := historyRequest(t, map[string]any{"cmd": "history", "historyCmd": "rename", "path": pathB, "historyId": renamed.HistoryID, "name": "a"}, "")
	if again.HistoryID != id {
		t.Fatal("valid rename and chmod chain lost the original identity")
	}
}

func TestHistoryNamedReplaysKeepBoth(t *testing.T) {
	for _, cmd := range []string{"copy", "move"} {
		t.Run(cmd, func(t *testing.T) {
			srcDir, destDir := t.TempDir(), t.TempDir()
			src := filepath.Join(srcDir, "a.txt")
			if err := os.WriteFile(src, []byte("incoming"), 0600); err != nil {
				t.Fatal(err)
			}
			existing := filepath.Join(destDir, "a.txt")
			if err := os.WriteFile(existing, []byte("existing"), 0600); err != nil {
				t.Fatal(err)
			}
			chosen := filepath.Join(destDir, "chosen (1).txt")
			first := historyRequest(t, map[string]any{
				"cmd": cmd, "recordHistory": true, "path": src, "target": destDir,
				"conflict": "keep-both", "name": "chosen (1).txt",
			}, "")
			var landed string
			if err := json.Unmarshal(first.Result, &landed); err != nil {
				t.Fatal(err)
			}
			if landed != chosen {
				t.Fatalf("initial %s landed at %q, want %q", cmd, landed, chosen)
			}
			if first.HistoryID == "" || first.HistoryID == first.HistorySourceID {
				t.Fatal("missing separate destination identity")
			}
			if data, err := os.ReadFile(existing); err != nil || string(data) != "existing" {
				t.Fatal("existing conflict file changed")
			}

			if cmd == "copy" {
				sourceID := first.HistorySourceID
				if sourceID == "" {
					t.Fatal("missing source identity")
				}
				if err := os.Remove(chosen); err != nil {
					t.Fatal(err)
				}
				// An occupied chosen name refuses instead of auto-numbering.
				if err := os.WriteFile(chosen, []byte("blocker"), 0600); err != nil {
					t.Fatal(err)
				}
				historyRequest(t, map[string]any{
					"cmd": "history", "historyCmd": "copyNamed", "historyId": sourceID,
					"path": src, "target": destDir, "historyName": "chosen (1).txt",
				}, "exists")
				if data, err := os.ReadFile(chosen); err != nil || string(data) != "blocker" {
					t.Fatal("occupied copy target changed")
				}
				if _, err := os.Lstat(filepath.Join(destDir, "chosen (1) (1).txt")); !os.IsNotExist(err) {
					t.Fatal("copy auto-numbered around the chosen name")
				}
				if err := os.Remove(chosen); err != nil {
					t.Fatal(err)
				}
				redone := historyRequest(t, map[string]any{
					"cmd": "history", "historyCmd": "copyNamed", "historyId": sourceID,
					"path": src, "target": destDir, "historyName": "chosen (1).txt",
				}, "")
				if err := json.Unmarshal(redone.Result, &landed); err != nil || landed != chosen {
					t.Fatalf("redo copy landed at %q: %v", landed, err)
				}
				if redone.HistorySourceID != sourceID || redone.HistoryID == "" {
					t.Fatal("copy redo lost identities")
				}
				// Malformed named requests never fall back to a source-based name.
				historyRequest(t, map[string]any{
					"cmd": "history", "historyCmd": "copyNamed", "historyId": sourceID,
					"path": src, "target": destDir, "historyName": "../escape",
				}, "history_changed")
				historyRequest(t, map[string]any{
					"cmd": "history", "historyCmd": "copyNamed", "historyId": sourceID,
					"path": src, "target": destDir,
				}, "history_changed")
				historyRequest(t, map[string]any{
					"cmd": "history", "historyCmd": "copy", "historyId": sourceID,
					"path": src, "target": destDir, "historyName": "chosen (1).txt",
				}, "history_changed")
				return
			}

			// Move Undo restores the original basename and refuses an occupied target.
			if err := os.WriteFile(src, []byte("blocker"), 0600); err != nil {
				t.Fatal(err)
			}
			historyRequest(t, map[string]any{
				"cmd": "history", "historyCmd": "moveNamed", "historyId": first.HistoryID,
				"path": chosen, "target": srcDir, "historyName": "a.txt",
			}, "exists")
			if data, err := os.ReadFile(src); err != nil || string(data) != "blocker" {
				t.Fatal("undo target changed")
			}
			if data, err := os.ReadFile(chosen); err != nil || string(data) != "incoming" {
				t.Fatal("undo moved the item despite a conflict")
			}
			if err := os.Remove(src); err != nil {
				t.Fatal(err)
			}
			undone := historyRequest(t, map[string]any{
				"cmd": "history", "historyCmd": "moveNamed", "historyId": first.HistoryID,
				"path": chosen, "target": srcDir, "historyName": "a.txt",
			}, "")
			if err := json.Unmarshal(undone.Result, &landed); err != nil || landed != src {
				t.Fatalf("undo move landed at %q: %v", landed, err)
			}
			if _, err := os.Lstat(chosen); !os.IsNotExist(err) {
				t.Fatal("undo move left the chosen name behind")
			}
			if undone.HistoryID == "" {
				t.Fatal("undo move lost identity")
			}
			// Redo restores the chosen name and refuses an occupied target.
			if err := os.WriteFile(chosen, []byte("blocker"), 0600); err != nil {
				t.Fatal(err)
			}
			historyRequest(t, map[string]any{
				"cmd": "history", "historyCmd": "moveNamed", "historyId": undone.HistoryID,
				"path": src, "target": destDir, "historyName": "chosen (1).txt",
			}, "exists")
			if data, err := os.ReadFile(chosen); err != nil || string(data) != "blocker" {
				t.Fatal("redo target changed")
			}
			if data, err := os.ReadFile(src); err != nil || string(data) != "incoming" {
				t.Fatal("redo moved the item despite a conflict")
			}
			if err := os.Remove(chosen); err != nil {
				t.Fatal(err)
			}
			redone := historyRequest(t, map[string]any{
				"cmd": "history", "historyCmd": "moveNamed", "historyId": undone.HistoryID,
				"path": src, "target": destDir, "historyName": "chosen (1).txt",
			}, "")
			if err := json.Unmarshal(redone.Result, &landed); err != nil || landed != chosen {
				t.Fatalf("redo move landed at %q: %v", landed, err)
			}
			if redone.HistoryID == "" {
				t.Fatal("redo move lost identity")
			}
		})
	}
}

func TestHistoryCopyAndLinkTrackBothEnds(t *testing.T) {
	for _, cmd := range []string{"copy", "link"} {
		t.Run(cmd, func(t *testing.T) {
			dir, dest := t.TempDir(), t.TempDir()
			source := historyFile(t, dir, "a")
			path, out := filepath.Join(dir, "a"), filepath.Join(dest, "a")
			done := historyRequest(t, map[string]any{"cmd": cmd, "recordHistory": true, "path": path, "target": dest}, "")
			if done.HistorySourceID != source || done.HistoryID == "" || done.HistoryID == source {
				t.Fatal("source and result must have separate identities")
			}
			if err := os.Remove(out); err != nil {
				t.Fatal(err)
			}
			replay := map[string]any{"cmd": "history", "historyCmd": cmd, "historyId": source, "path": path, "target": dest}
			again := historyRequest(t, replay, "")
			if again.HistoryID == "" || again.HistorySourceID != source {
				t.Fatal("missing replay identity")
			}
			if err := os.Remove(out); err != nil {
				t.Fatal(err)
			}
			if err := os.Rename(path, path+".saved"); err != nil {
				t.Fatal(err)
			}
			historyFile(t, dir, "a")
			historyRequest(t, replay, "history_changed")
			if _, err := os.Lstat(out); !os.IsNotExist(err) {
				t.Fatal("replacement source was used")
			}
		})
	}
}

func TestHistoryRestoreChecksItemAndMetadata(t *testing.T) {
	home, files := trashTestHome(t)
	original := filepath.Join(home, "a")
	item := makeTrashedItem(t, files, "a", original)
	id := historyIDAt(unix.AT_FDCWD, item)
	if id == "" {
		t.Fatal("missing Trash identity")
	}
	req := map[string]any{"cmd": "history", "historyCmd": "restoreTrashItem", "path": item, "historyId": id}
	historyRequest(t, req, "history_changed")
	req["historyDestination"] = original
	writeTrashInfo(t, files, "a", "[Trash Info]\nPath="+escapeTrashPath(original+".other")+"\n")
	historyRequest(t, req, "history_changed")
	writeTrashInfo(t, files, "a", "[Trash Info]\nPath="+escapeTrashPath(original)+"\n")
	if err := os.Rename(item, item+".saved"); err != nil {
		t.Fatal(err)
	}
	makeTrashedItem(t, files, "a", original)
	historyRequest(t, req, "history_changed")
	req["historyId"] = historyIDAt(unix.AT_FDCWD, item)
	restored := historyRequest(t, req, "")
	if restored.HistoryID != req["historyId"] || restored.HistoryID == "" {
		t.Fatal("real restore lost identity")
	}
}

func TestHistoryRestoreThroughLinkUsesVerifiedDestination(t *testing.T) {
	home, files := trashTestHome(t)
	realDir := filepath.Join(home, "Documents")
	otherDir := filepath.Join(home, "Other")
	if err := os.MkdirAll(realDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(otherDir, 0o700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(home, "Link")
	if err := os.Symlink(otherDir, link); err != nil {
		t.Fatal(err)
	}
	original := filepath.Join(realDir, "a.txt")
	item := makeTrashedItem(t, files, "a.txt", original)
	id := historyIDAt(unix.AT_FDCWD, item)
	if id == "" {
		t.Fatal("missing Trash identity")
	}
	req := map[string]any{
		"cmd": "history", "historyCmd": "restoreTrashItem", "path": item,
		"historyId": id, "historyDestination": filepath.Join(link, "a.txt"),
	}
	// The link does not lead to the recorded folder, so the item stays put.
	historyRequest(t, req, "history_changed")
	if _, err := os.Lstat(item); err != nil {
		t.Fatal("refused restore moved the Trash item")
	}
	if err := os.Remove(link); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(realDir, link); err != nil {
		t.Fatal(err)
	}
	restored := historyRequest(t, req, "")
	var landed string
	if err := json.Unmarshal(restored.Result, &landed); err != nil {
		t.Fatal(err)
	}
	if landed != filepath.Join(link, "a.txt") {
		t.Fatalf("history restore landed at %q, want the verified link path", landed)
	}
	if data, err := os.ReadFile(filepath.Join(link, "a.txt")); err != nil || string(data) != "payload" {
		t.Fatalf("restored file = %q, %v", data, err)
	}
	if _, err := os.Lstat(item); !os.IsNotExist(err) {
		t.Fatalf("Trash item still present: %v", err)
	}
}

func TestHistoryRenameAllChecksEachItemIdentity(t *testing.T) {
	dir := t.TempDir()
	idA := historyFile(t, dir, "a")
	idB := historyFile(t, dir, "b")
	paths := []string{filepath.Join(dir, "a"), filepath.Join(dir, "b")}
	names := []string{"b", "a"}
	historyRequest(t, map[string]any{
		"cmd": "history", "historyCmd": "renameAll", "paths": paths, "names": names,
		"historyIds": []string{idB, idA},
	}, "history_changed")
	if _, err := os.Stat(filepath.Join(dir, "a")); err != nil {
		t.Fatal("refused renameAll still moved files")
	}
	done := historyRequest(t, map[string]any{
		"cmd": "renameAll", "recordHistory": true, "paths": paths, "names": names,
	}, "")
	if len(done.HistoryIDs) != 2 || done.HistoryIDs[0] == "" || done.HistoryIDs[1] == "" ||
		done.HistoryIDs[0] == done.HistoryIDs[1] {
		t.Fatalf("missing per-item identities: %#v", done.HistoryIDs)
	}
	if done.HistoryIDs[0] != idA || done.HistoryIDs[1] != idB {
		t.Fatalf("renameAll lost the swapped item identities: got %v want [%s %s]", done.HistoryIDs, idA, idB)
	}
	back := historyRequest(t, map[string]any{
		"cmd": "history", "historyCmd": "renameAll", "paths": []string{filepath.Join(dir, "b"), filepath.Join(dir, "a")},
		"names": []string{"a", "b"}, "historyIds": []string{idA, idB},
	}, "")
	if len(back.HistoryIDs) != 2 || back.HistoryIDs[0] != idA || back.HistoryIDs[1] != idB {
		t.Fatal("renameAll replay did not restore the original identities")
	}
}

func TestHistoryCompressRecordsCreatedArchive(t *testing.T) {
	dir, dest := t.TempDir(), t.TempDir()
	historyFile(t, dir, "a.txt")
	out := historyRequest(t, map[string]any{
		"cmd": "compress", "recordHistory": true, "paths": []string{filepath.Join(dir, "a.txt")},
		"target": dest, "name": "pack.zip",
	}, "")
	path := filepath.Join(dest, "pack.zip")
	if out.HistoryID == "" || out.HistoryID != historyIDAt(unix.AT_FDCWD, path) {
		t.Fatal("compress reply did not carry the archive identity")
	}
	replay := map[string]any{
		"cmd": "history", "historyCmd": "compress",
		"paths": []string{filepath.Join(dir, "a.txt")}, "target": dest, "name": "pack.zip",
	}
	again := historyRequest(t, replay, "")
	if again.HistoryID == "" || again.HistoryID == out.HistoryID {
		t.Fatal("replayed compress did not report its new archive identity")
	}
}
