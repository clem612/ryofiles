// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func phoneTestStorage(t *testing.T) (base, phone, storage string) {
	t.Helper()
	base = useGVFSFixture(t)
	phone = filepath.Join(base, "mtp:host=Phone")
	storage = filepath.Join(phone, "Internal shared storage")
	makeTestDirs(t, storage, filepath.Join(phone, "SD card"))
	return base, phone, storage
}

func writePhoneTestFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestDeletePhoneItemRemovesFileAndNestedFolder(t *testing.T) {
	_, _, storage := phoneTestStorage(t)
	file := filepath.Join(storage, "note.txt")
	folder := filepath.Join(storage, "DCIM", "album")
	writePhoneTestFile(t, file, "x")
	writePhoneTestFile(t, filepath.Join(folder, "photo.jpg"), "x")

	if err := deletePhoneItem(context.Background(), file); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(file); !os.IsNotExist(err) {
		t.Fatalf("phone file still present: %v", err)
	}
	if err := deletePhoneItem(context.Background(), folder); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(folder); !os.IsNotExist(err) {
		t.Fatalf("phone folder still present: %v", err)
	}
}

func TestDeletePhoneItemInsideSDCard(t *testing.T) {
	_, phone, internal := phoneTestStorage(t)
	card := filepath.Join(phone, "SD card")
	file := filepath.Join(card, "note.txt")
	folder := filepath.Join(card, "DCIM", "album")
	writePhoneTestFile(t, file, "x")
	writePhoneTestFile(t, filepath.Join(folder, "photo.jpg"), "x")
	keep := filepath.Join(internal, "keep.txt")
	writePhoneTestFile(t, keep, "keep")

	rootPath, relative, _, err := gvfsPhoneStoragePath(file)
	if err != nil {
		t.Fatal(err)
	}
	if rootPath != card || relative != "note.txt" {
		t.Fatalf("location = %q, %q; want %q, note.txt", rootPath, relative, card)
	}
	if err := deletePhoneItem(context.Background(), file); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(file); !os.IsNotExist(err) {
		t.Fatalf("SD card file still present: %v", err)
	}
	if err := deletePhoneItem(context.Background(), folder); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(folder); !os.IsNotExist(err) {
		t.Fatalf("SD card folder still present: %v", err)
	}
	if err := deletePhoneItem(context.Background(), card); err == nil ||
		err.Code != errBadTarget || err.Message != msgPhoneRoot {
		t.Fatalf("SD card root delete error = %+v", err)
	}
	if _, err := os.Lstat(card); err != nil {
		t.Fatalf("SD card root was removed: %v", err)
	}
	checkBody(t, keep, "keep")
}

func TestDeletePhoneItemSupportsMountAsStorageRoot(t *testing.T) {
	base := useGVFSFixture(t)
	phone := filepath.Join(base, "gphoto2:host=Camera")
	file := filepath.Join(phone, "photo.jpg")
	writePhoneTestFile(t, file, "x")

	rootPath, relative, _, err := gvfsPhoneStoragePath(file)
	if err != nil {
		t.Fatal(err)
	}
	if rootPath != phone || relative != "photo.jpg" {
		t.Fatalf("location = %q, %q; want %q, photo.jpg", rootPath, relative, phone)
	}
	if err := deletePhoneItem(context.Background(), file); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(file); !os.IsNotExist(err) {
		t.Fatalf("camera file still present: %v", err)
	}
	if err := deletePhoneItem(context.Background(), phone); err == nil ||
		err.Code != errBadTarget || err.Message != msgPhoneRoot {
		t.Fatalf("mount root delete error = %+v", err)
	}
	if _, err := os.Lstat(phone); err != nil {
		t.Fatalf("storage root was removed: %v", err)
	}
}

func TestDeletePhoneItemRefusesStorageRoot(t *testing.T) {
	_, phone, storage := phoneTestStorage(t)
	for _, path := range []string{storage, phone} {
		err := deletePhoneItem(context.Background(), path)
		if err == nil || err.Code != errBadTarget || err.Message != msgPhoneRoot {
			t.Fatalf("delete %q error = %+v", path, err)
		}
	}
	if _, err := os.Lstat(storage); err != nil {
		t.Fatalf("storage root was removed: %v", err)
	}
}

func TestDeletePhoneItemRefusesOutsidePaths(t *testing.T) {
	base, _, storage := phoneTestStorage(t)
	outside := filepath.Join(t.TempDir(), "keep.txt")
	writePhoneTestFile(t, outside, "keep")
	for _, path := range []string{
		outside,
		filepath.Join(storage, "..", "note.txt"),
		filepath.Join(base, "smb:server", "share", "file.txt"),
	} {
		err := deletePhoneItem(context.Background(), path)
		if err == nil || err.Code != errBadTarget || err.Message != msgNotPhoneStorage {
			t.Fatalf("delete %q error = %+v", path, err)
		}
	}
	if _, err := os.Lstat(outside); err != nil {
		t.Fatalf("outside file was removed: %v", err)
	}
}

func TestDeletePhoneItemRefusesSymlinkParents(t *testing.T) {
	_, _, storage := phoneTestStorage(t)
	for _, target := range []string{t.TempDir(), filepath.Join(storage, "inside")} {
		victim := filepath.Join(target, "keep.txt")
		writePhoneTestFile(t, victim, "keep")
		linkDir := filepath.Join(storage, "shortcut")
		if err := os.Symlink(target, linkDir); err != nil {
			t.Fatal(err)
		}
		err := deletePhoneItem(context.Background(), filepath.Join(linkDir, "keep.txt"))
		if err == nil || err.Message != msgPhoneDeletePath {
			t.Fatalf("delete with symlink parent returned %+v", err)
		}
		// The shortcut itself may be removed.
		if err := deletePhoneItem(context.Background(), linkDir); err != nil {
			t.Fatal(err)
		}
		if _, statErr := os.Lstat(victim); statErr != nil {
			t.Fatalf("symlink target was removed: %v", statErr)
		}
	}
}

func TestDeletePhoneItemRefusesSymlinkedMount(t *testing.T) {
	base := useGVFSFixture(t)
	outside := t.TempDir()
	victim := filepath.Join(outside, "keep.txt")
	writePhoneTestFile(t, victim, "keep")
	mount := filepath.Join(base, "mtp:host=Link")
	if err := os.Symlink(outside, mount); err != nil {
		t.Fatal(err)
	}
	err := deletePhoneItem(context.Background(), filepath.Join(mount, "keep.txt"))
	if err == nil {
		t.Fatal("symlinked mount was accepted")
	}
	if _, statErr := os.Lstat(victim); statErr != nil {
		t.Fatalf("outside file was removed: %v", statErr)
	}
}

func TestDeletePhoneItemReportsMissingDevice(t *testing.T) {
	base := useGVFSFixture(t)
	missing := filepath.Join(base, "mtp:host=Gone", "Internal shared storage", "note.txt")
	err := deletePhoneItem(context.Background(), missing)
	if err == nil || err.Code != errDeviceNotFound {
		t.Fatalf("missing phone error = %+v", err)
	}
}

func TestDeletePhoneItemChecksCancellation(t *testing.T) {
	_, _, storage := phoneTestStorage(t)
	file := filepath.Join(storage, "note.txt")
	writePhoneTestFile(t, file, "x")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := deletePhoneItem(ctx, file)
	if err == nil || err.Code != errCancelled {
		t.Fatalf("cancel error = %+v", err)
	}
	if _, statErr := os.Lstat(file); statErr != nil {
		t.Fatalf("cancelled delete removed the file: %v", statErr)
	}
}

func TestDeletePhoneItemReportsLateCancel(t *testing.T) {
	_, _, storage := phoneTestStorage(t)
	path := filepath.Join(storage, "file.txt")
	writePhoneTestFile(t, path, "x")
	started := make(chan struct{})
	release := make(chan struct{})
	unblock := sync.OnceFunc(func() { close(release) })
	original := phoneRemoveAll
	phoneRemoveAll = func(root *os.Root, name string) error {
		close(started)
		<-release
		return original(root, name)
	}
	writer, out, done := startServe(t, HandleContext)
	t.Cleanup(func() {
		unblock()
		writer.Close()
		<-done
		phoneRemoveAll = original
	})
	fmt.Fprintf(writer, "{\"id\":1,\"cmd\":\"deletePhoneItem\",\"path\":%q}\n", path)
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("delete did not start")
	}
	fmt.Fprintln(writer, `{"id":2,"cmd":"cancel","cancelId":1}`)
	waitFor(t, func() bool { return replyIDs(out.String())[2] }, "missing late cancel reply")
	if !strings.Contains(out.String(), `"stopped":false`) {
		t.Fatalf("late cancel claimed the delete stopped: %s", out.String())
	}
	unblock()
	waitFor(t, func() bool { return replyIDs(out.String())[1] }, "missing delete reply")
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatalf("phone file still present: %v", err)
	}
}

func TestDeletePhoneItemClassifiesErrors(t *testing.T) {
	cases := []struct {
		err     error
		code    string
		message string
	}{
		{unix.ENOTCONN, errDeviceNotFound, msgDeviceNotFound},
		{unix.EIO, errDeviceNotFound, msgDeviceNotFound},
		{unix.EACCES, errOperation, msgWriteDenied},
		{unix.ENOSPC, errOperation, msgNoSpace},
		{errors.New("unexpected"), errOperation, msgPhoneDeleteFailed},
	}
	for _, tc := range cases {
		got := classifyPhoneDeleteError(tc.err)
		if got.Code != tc.code || got.Message != tc.message {
			t.Errorf("classify %v = %+v, want %s/%s", tc.err, got, tc.code, tc.message)
		}
	}
}

func TestTrashPhoneStorageReturnsUnsupported(t *testing.T) {
	_, _, storage := phoneTestStorage(t)
	file := filepath.Join(storage, "note.txt")
	writePhoneTestFile(t, file, "x")
	useFakeGio(t, func(context.Context, ...string) error {
		t.Fatal("gio ran for phone storage")
		return nil
	})
	_, err := trashEntry(context.Background(), file)
	if err == nil || err.Code != errTrashUnsupported || err.Message != msgTrashUnsupported {
		t.Fatalf("trash phone error = %+v", err)
	}
	if _, statErr := os.Lstat(file); statErr != nil {
		t.Fatalf("phone file was removed: %v", statErr)
	}
}

func TestTrashMapsGioUnsupportedRefusal(t *testing.T) {
	trashTestHome(t)
	file := filepath.Join(t.TempDir(), "note.txt")
	writePhoneTestFile(t, file, "x")
	useFakeGio(t, func(context.Context, ...string) error {
		return &gioCommandError{err: errors.New("exit status 1"),
			stderr: "gio: file:///mount/note.txt: Trashing on system internal mounts is not supported\n"}
	})
	_, err := trashEntry(context.Background(), file)
	if err == nil || err.Code != errTrashUnsupported || err.Message != msgTrashUnsupported {
		t.Fatalf("unsupported trash error = %+v", err)
	}
}

func TestHandleContextDispatchesDeletePhoneItem(t *testing.T) {
	_, _, storage := phoneTestStorage(t)
	file := filepath.Join(storage, "note.txt")
	writePhoneTestFile(t, file, "x")
	result, apiErr := HandleContext(context.Background(), Request{Cmd: "deletePhoneItem", Path: file})
	if apiErr != nil {
		t.Fatal(apiErr)
	}
	if _, ok := result.(struct{}); !ok {
		t.Fatalf("result = %T, want struct{}", result)
	}
	if _, err := os.Lstat(file); !os.IsNotExist(err) {
		t.Fatalf("phone file still present: %v", err)
	}
}

func TestDeletePhoneItemSerializesConcurrentDeletes(t *testing.T) {
	_, _, storage := phoneTestStorage(t)
	paths := []string{
		filepath.Join(storage, "one.txt"),
		filepath.Join(storage, "two.txt"),
		filepath.Join(storage, "three.txt"),
		filepath.Join(storage, "four.txt"),
	}
	for _, path := range paths {
		writePhoneTestFile(t, path, "x")
	}
	original := phoneRemoveAll
	t.Cleanup(func() { phoneRemoveAll = original })
	var active atomic.Int32
	var overlap atomic.Bool
	phoneRemoveAll = func(root *os.Root, relative string) error {
		if active.Add(1) > 1 {
			overlap.Store(true)
		}
		defer active.Add(-1)
		time.Sleep(20 * time.Millisecond)
		return original(root, relative)
	}

	errs := make([]*APIError, len(paths))
	var wg sync.WaitGroup
	for i, path := range paths {
		wg.Add(1)
		go func(index int, target string) {
			defer wg.Done()
			errs[index] = deletePhoneItem(context.Background(), target)
		}(i, path)
	}
	wg.Wait()
	if overlap.Load() {
		t.Fatal("phone deletes ran concurrently against one MTP session")
	}
	for i, err := range errs {
		if err != nil {
			t.Fatalf("delete %q error = %+v", paths[i], err)
		}
		if _, statErr := os.Lstat(paths[i]); !os.IsNotExist(statErr) {
			t.Fatalf("phone file %q still present: %v", paths[i], statErr)
		}
	}
}

func TestDeletePhoneItemRefusesLooseFileBesideStorageRoots(t *testing.T) {
	_, phone, _ := phoneTestStorage(t)
	loose := filepath.Join(phone, "loose.txt")
	writePhoneTestFile(t, loose, "x")
	err := deletePhoneItem(context.Background(), loose)
	if err == nil || err.Code != errBadTarget || err.Message != msgNotPhoneStorage {
		t.Fatalf("loose mount file error = %+v", err)
	}
	if _, statErr := os.Lstat(loose); statErr != nil {
		t.Fatalf("loose mount file was removed: %v", statErr)
	}
}
