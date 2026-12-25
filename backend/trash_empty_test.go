// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"testing"
)

func TestEmptyTrashUsesListedProfile(t *testing.T) {
	home, fallback := trashTestHome(t)
	inactive := makeTrashedItem(t, fallback, "same", "/inactive")
	data := filepath.Join(home, "Personal data")
	t.Setenv("XDG_DATA_HOME", data)
	files := filepath.Join(data, "Trash", "files")
	makeTrashedItem(t, files, "same", "/active")
	if err := os.Symlink(inactive, filepath.Join(files, "shortcut")); err != nil {
		t.Fatal(err)
	}
	writeTrashInfo(t, files, "shortcut", "[Trash Info]\nPath=/shortcut\n")
	folder := filepath.Join(files, "folder")
	if err := os.Mkdir(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(folder, "a"), "nested")
	useFakeGio(t, func(context.Context, ...string) error {
		t.Fatal("the desktop service may use another profile")
		return nil
	})
	if err := emptyTrash(context.Background()); err != nil {
		t.Fatal(err)
	}
	checkBody(t, inactive, "payload")
	for _, dir := range []string{files, trashInfoDir(files)} {
		if items, err := os.ReadDir(dir); err != nil || len(items) != 0 {
			t.Fatalf("remaining in %q: %v, %v", dir, items, err)
		}
	}
}

func TestEmptyTrashRefusesChanges(t *testing.T) {
	for _, change := range []string{"added", "replaced", "moved root"} {
		t.Run(change, func(t *testing.T) {
			home, files := trashTestHome(t)
			first := makeTrashedItem(t, files, "one", "/original")
			batch, err := prepareTrashBatch(files, nil)
			if err != nil || batch == nil {
				t.Fatalf("snapshot: %v", err)
			}
			defer batch.close()
			if change == "moved root" {
				moved := filepath.Join(home, "saved")
				if err := os.Rename(files, moved); err != nil {
					t.Fatal(err)
				}
				if _, err := batch.remove(context.Background()); err == nil || err.Message != msgTrashChanged {
					t.Fatalf("moved root not reported: %v", err)
				}
				checkBody(t, filepath.Join(moved, "one"), "payload")
				return
			}
			newItem := filepath.Join(files, "new")
			if change == "replaced" {
				if err := os.Rename(first, filepath.Join(home, "saved")); err != nil {
					t.Fatal(err)
				}
				newItem = first
			}
			writeTestFile(t, newItem, "untouched")
			if _, err := batch.remove(context.Background()); err == nil || err.Message != msgTrashChanged {
				t.Fatalf("change not reported: %v", err)
			}
			checkBody(t, newItem, "untouched")
		})
	}
}

func TestEmptyTrashPreflightsAllRoots(t *testing.T) {
	home, files := trashTestHome(t)
	first := makeTrashedItem(t, files, "keep", "/original")
	mount := t.TempDir()
	second := makeMountTrash(t, mount)
	writeMountinfo(t, home, mount)
	bad := filepath.Join(second, "bad\xff")
	writeTestFile(t, bad, "unsupported")
	if err := emptyTrash(context.Background()); err == nil || err.Message != msgTrashUnsupportedNames {
		t.Fatalf("unsupported name: %v", err)
	}
	checkBody(t, first, "payload")
	checkBody(t, bad, "unsupported")
	writeMountinfo(t, home, first)
	if err := emptyTrash(context.Background()); err == nil || err.Message != msgTrashFolder {
		t.Fatalf("nested mount: %v", err)
	}
	checkBody(t, first, "payload")
}

func TestEmptyTrashItemsReportsRemovedPaths(t *testing.T) {
	home, files := trashTestHome(t)
	first := makeTrashedItem(t, files, "one", "/docs/one")
	mount := t.TempDir()
	second := makeMountTrash(t, mount)
	writeMountinfo(t, home, mount)
	mountedItem := makeTrashedItem(t, second, "two", "/mnt/two")

	res, err := emptyTrashItems(context.Background())
	if err != nil {
		t.Fatalf("emptyTrashItems: %v", err)
	}
	want := map[string]bool{first: false, mountedItem: false}
	if len(res.Removed) != len(want) {
		t.Fatalf("removed = %v, want %d items", res.Removed, len(want))
	}
	for _, p := range res.Removed {
		if _, ok := want[p]; !ok {
			t.Fatalf("unexpected removed path %q in %v", p, res.Removed)
		}
		want[p] = true
	}
	for p, seen := range want {
		if !seen {
			t.Fatalf("missing removed path %q in %v", p, res.Removed)
		}
	}

	if len(res.Remaining) != 0 || res.ScanFailed {
		t.Fatalf("verified result = %+v, want no remaining items", res)
	}

	emptyRes, err := emptyTrashItems(context.Background())
	if err != nil {
		t.Fatalf("second emptyTrashItems: %v", err)
	}
	if len(emptyRes.Removed) != 0 {
		t.Fatalf("second empty removed = %v, want empty", emptyRes.Removed)
	}
	if len(emptyRes.Remaining) != 0 || emptyRes.ScanFailed {
		t.Fatalf("second empty result = %+v, want verified empty", emptyRes)
	}
}

func TestEmptyTrashOnPermissionSynthesizedMount(t *testing.T) {
	home, files := trashTestHome(t)
	first := makeTrashedItem(t, files, "one", "/docs/one")
	mount := t.TempDir()
	top := filepath.Join(mount, ".Trash-"+strconv.Itoa(os.Getuid()))
	second := filepath.Join(top, "files")
	if err := os.MkdirAll(second, 0o755); err != nil {
		t.Fatal(err)
	}
	// exFAT and FAT mount options make GIO's top trash directory 0755, and
	// chmod cannot change it.
	if err := os.Chmod(top, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(second, 0o755); err != nil {
		t.Fatal(err)
	}
	withTrashFSMagic(t, top, exfatSuperMagic)
	writeMountinfo(t, home, mount)
	mountedItem := makeTrashedItem(t, second, "two", "/mnt/two")

	res, err := emptyTrashItems(context.Background())
	if err != nil {
		t.Fatalf("emptyTrashItems: %v", err)
	}
	want := map[string]bool{first: false, mountedItem: false}
	if len(res.Removed) != len(want) {
		t.Fatalf("removed = %v, want %d items", res.Removed, len(want))
	}
	for _, p := range res.Removed {
		if _, ok := want[p]; !ok {
			t.Fatalf("unexpected removed path %q in %v", p, res.Removed)
		}
		want[p] = true
	}
	for p, seen := range want {
		if !seen {
			t.Fatalf("missing removed path %q in %v", p, res.Removed)
		}
	}
	if len(res.Remaining) != 0 || res.ScanFailed {
		t.Fatalf("verified result = %+v, want no remaining items", res)
	}
	if _, err := os.Lstat(mountedItem); !os.IsNotExist(err) {
		t.Fatalf("mounted item still present: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(trashInfoDir(second), "two.trashinfo")); !os.IsNotExist(err) {
		t.Fatalf("mounted info record still present: %v", err)
	}
}

func TestEmptyTrashReportsRemainingAfterConcurrentChange(t *testing.T) {
	_, files := trashTestHome(t)
	first := makeTrashedItem(t, files, "one", "/docs/one")
	original := verifyEmptyTrashRoots
	t.Cleanup(func() { verifyEmptyTrashRoots = original })
	var late string
	verifyEmptyTrashRoots = func(roots, mounts []string) ([]string, bool) {
		late = filepath.Join(files, "late.txt")
		writeTestFile(t, late, "late")
		return original(roots, mounts)
	}

	reply, err := HandleLine(`{"id":7,"cmd":"emptyTrash"}`)
	if err != nil {
		t.Fatal(err)
	}
	var resp Response
	if err := json.Unmarshal(reply, &resp); err != nil {
		t.Fatal(err)
	}
	if resp.OK || resp.ID != 7 || resp.Code != errOperation || resp.Error != msgTrashRemaining {
		t.Fatalf("reply = %s", reply)
	}
	var result EmptyTrashResult
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		t.Fatalf("partial result %s: %v", resp.Result, err)
	}
	if !reflect.DeepEqual(result.Removed, []string{first}) {
		t.Fatalf("removed = %v, want [%s]", result.Removed, first)
	}
	if !reflect.DeepEqual(result.Remaining, []string{late}) {
		t.Fatalf("remaining = %v, want [%s]", result.Remaining, late)
	}
	if result.ScanFailed {
		t.Fatalf("scan failed unexpectedly: %+v", result)
	}
}

func TestEmptyTrashReportsFailedScan(t *testing.T) {
	_, files := trashTestHome(t)
	first := makeTrashedItem(t, files, "one", "/docs/one")
	original := verifyEmptyTrashRoots
	t.Cleanup(func() { verifyEmptyTrashRoots = original })
	verifyEmptyTrashRoots = func(roots, mounts []string) ([]string, bool) {
		if err := os.RemoveAll(files); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(t.TempDir(), files); err != nil {
			t.Fatal(err)
		}
		return original(roots, mounts)
	}

	result, err := emptyTrashItems(context.Background())
	if err == nil || err.Message != msgTrashScanFailed {
		t.Fatalf("error = %v, want %s", err, msgTrashScanFailed)
	}
	if !reflect.DeepEqual(result.Removed, []string{first}) {
		t.Fatalf("removed = %v, want [%s]", result.Removed, first)
	}
	if len(result.Remaining) != 0 || !result.ScanFailed {
		t.Fatalf("result = %+v, want failed scan", result)
	}
}

func TestEmptyTrashReportsRemovedWhenMetadataCleanupFails(t *testing.T) {
	_, files := trashTestHome(t)
	first := makeTrashedItem(t, files, "one", "/docs/one")
	batch, apiErr := prepareTrashBatch(files, nil)
	if apiErr != nil || batch == nil {
		t.Fatalf("snapshot: %v", apiErr)
	}
	defer batch.close()
	if err := batch.info.Close(); err != nil {
		t.Fatal(err)
	}

	removed, removeErr := batch.remove(context.Background())
	if removeErr == nil || removeErr.Message != msgTrashMetadata {
		t.Fatalf("error = %v, want %s", removeErr, msgTrashMetadata)
	}
	if !reflect.DeepEqual(removed, []string{first}) {
		t.Fatalf("removed = %v, want [%s]", removed, first)
	}
	if _, err := os.Lstat(first); !os.IsNotExist(err) {
		t.Fatalf("item still present: %v", err)
	}
}

func TestEmptyTrashReturnsRemovedWhenLaterRootFails(t *testing.T) {
	home, files := trashTestHome(t)
	first := makeTrashedItem(t, files, "one", "/docs/one")
	mount := t.TempDir()
	second := makeMountTrash(t, mount)
	writeMountinfo(t, home, mount)
	other := makeTrashedItem(t, second, "two", "/mnt/two")
	if err := os.Chmod(second, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(second, 0o700) })

	result, err := emptyTrashItems(context.Background())
	if err == nil || err.Message != msgWriteDenied {
		t.Fatalf("error = %v, want %s", err, msgWriteDenied)
	}
	if !reflect.DeepEqual(result.Removed, []string{first}) {
		t.Fatalf("removed = %v, want [%s]", result.Removed, first)
	}
	if !reflect.DeepEqual(result.Remaining, []string{other}) {
		t.Fatalf("remaining = %v, want [%s]", result.Remaining, other)
	}
	if result.ScanFailed {
		t.Fatalf("scan failed unexpectedly: %+v", result)
	}
	checkBody(t, other, "payload")
}
