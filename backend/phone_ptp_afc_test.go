// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestPhoneStorageMountAsRootWithDirectories(t *testing.T) {
	base := useGVFSFixture(t)
	camera := filepath.Join(base, "gphoto2:host=Camera")
	iphone := filepath.Join(base, "afc:host=iPhone")
	cameraFile := filepath.Join(camera, "photo.jpg")
	cameraNested := filepath.Join(camera, "DCIM", "album", "nested.jpg")
	iphoneNested := filepath.Join(iphone, "DCIM", "IMG_0001.HEIC")
	for _, path := range []string{cameraFile, cameraNested, iphoneNested} {
		writePhoneTestFile(t, path, "x")
	}
	cases := []struct {
		name      string
		path      string
		root, rel string
		wantPhone bool
	}{
		{"camera root file", cameraFile, camera, "photo.jpg", true},
		{"camera nested", cameraNested, camera, "DCIM/album/nested.jpg", true},
		{"camera mount root", camera, camera, ".", true},
		{"iphone nested", iphoneNested, iphone, "DCIM/IMG_0001.HEIC", true},
		{"local file", filepath.Join(t.TempDir(), "local.txt"), "", "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root, rel, _, err := gvfsPhoneStoragePath(tc.path)
			if err != nil {
				t.Fatal(err)
			}
			if !tc.wantPhone {
				if root != "" || rel != "" {
					t.Fatalf("location = %q, %q; want not phone storage", root, rel)
				}
				return
			}
			if root != tc.root || rel != tc.rel {
				t.Fatalf("location = %q, %q; want %q, %q", root, rel, tc.root, tc.rel)
			}
		})
	}

	apps := filepath.Join(base, "afc:host=iPad,port=3")
	documents := filepath.Join(apps, "Documents")
	photo := filepath.Join(documents, "note.txt")
	writePhoneTestFile(t, photo, "x")
	root, rel, _, err := gvfsPhoneStoragePath(photo)
	if err != nil {
		t.Fatal(err)
	}
	if root != documents || rel != "note.txt" {
		t.Fatalf("house-arrest location = %q, %q; want %q, note.txt", root, rel, documents)
	}
}

func TestPhonePTPAFCCopyAndMoveFromDevice(t *testing.T) {
	cases := []struct {
		name    string
		mount   string
		storage string
	}{
		{"gphoto2", "gphoto2:host=Camera", ""},
		{"afc", "afc:host=iPhone", ""},
		{"afc house arrest", "afc:host=iPad,port=3", "Documents"},
	}
	for _, tc := range cases {
		for _, cmd := range []string{"copy", "move"} {
			t.Run(tc.name+"/"+cmd, func(t *testing.T) {
				base := useGVFSFixture(t)
				mount := filepath.Join(base, tc.mount)
				storage := mount
				if tc.storage != "" {
					storage = filepath.Join(mount, tc.storage)
				}
				rootFile := filepath.Join(storage, "root.txt")
				album := filepath.Join(storage, "DCIM", "album")
				writePhoneTestFile(t, rootFile, "root contents")
				writePhoneTestFile(t, filepath.Join(album, "photo.jpg"), "photo contents")
				writePhoneTestFile(t, filepath.Join(album, "empty.txt"), "")
				makeTestDirs(t, filepath.Join(album, "empty"))
				// AFC exposes synthetic executable bits for ordinary files.
				for _, path := range []string{rootFile, filepath.Join(album, "photo.jpg")} {
					if err := os.Chmod(path, 0o700); err != nil {
						t.Fatal(err)
					}
				}
				target := t.TempDir()
				for _, source := range []string{rootFile, album} {
					if _, err := HandleContext(testCtx, Request{Cmd: cmd, Path: source, Target: target}); err != nil {
						t.Fatal(err)
					}
				}
				localRoot := filepath.Join(target, "root.txt")
				checkBody(t, localRoot, "root contents")
				checkBody(t, filepath.Join(target, "album", "photo.jpg"), "photo contents")
				checkBody(t, filepath.Join(target, "album", "empty.txt"), "")
				if info, err := os.Stat(filepath.Join(target, "album", "empty")); err != nil || !info.IsDir() {
					t.Fatalf("empty directory was lost: %v", err)
				}
				for _, path := range []string{localRoot, filepath.Join(target, "album", "photo.jpg")} {
					info, err := os.Stat(path)
					if err != nil {
						t.Fatal(err)
					}
					if info.Mode().Perm()&0o111 != 0 {
						t.Fatalf("synthetic phone mode leaked to local %s: %v", filepath.Base(path), info.Mode())
					}
				}
				if cmd == "copy" {
					checkBody(t, rootFile, "root contents")
					checkBody(t, filepath.Join(album, "photo.jpg"), "photo contents")
				} else {
					for _, gone := range []string{rootFile, album} {
						if _, err := os.Lstat(gone); !os.IsNotExist(err) {
							t.Fatalf("device source still present: %v", err)
						}
					}
				}
				assertNoStage(t, storage)
				assertNoStage(t, target)
			})
		}
	}
}

func TestPhonePTPRefusesStoreRootTransfer(t *testing.T) {
	base := useGVFSFixture(t)
	mount := filepath.Join(base, "gphoto2:host=Camera")
	store := filepath.Join(mount, "store_00010001")
	photo := filepath.Join(store, "DCIM", "photo.jpg")
	writePhoneTestFile(t, photo, "x")
	for _, cmd := range []string{"copy", "move"} {
		_, err := HandleContext(testCtx, Request{Cmd: cmd, Path: store, Target: t.TempDir()})
		if err == nil || err.Code != errBadTarget || err.Message != msgPhoneTransferRoot {
			t.Fatalf("store root %s error = %+v", cmd, err)
		}
	}
	checkBody(t, photo, "x")
}

func TestPhonePTPAFCMoveKeepsChangedSource(t *testing.T) {
	for _, mountName := range []string{"gphoto2:host=Camera", "afc:host=iPhone"} {
		t.Run(mountName, func(t *testing.T) {
			base := useGVFSFixture(t)
			mount := filepath.Join(base, mountName)
			source := filepath.Join(mount, "DCIM", "photo.jpg")
			writePhoneTestFile(t, source, "contents")
			target := t.TempDir()
			dest := filepath.Join(target, "photo.jpg")
			original := syncTransferFD
			syncTransferFD = func(fd int) error {
				if _, err := os.Stat(dest); err == nil {
					if err := os.WriteFile(source, []byte("changed!"), 0o700); err != nil {
						t.Error(err)
					}
				}
				return original(fd)
			}
			t.Cleanup(func() { syncTransferFD = original })
			result, err := HandleContext(testCtx, Request{Cmd: "move", Path: source, Target: target})
			details, ok := result.(transferDetails)
			if err == nil || err.Message != msgSourceChanged || !ok || !details.DestinationChanged || details.PublishedPath != "" {
				t.Fatalf("changed source move = %#v, %v", result, err)
			}
			checkBody(t, dest, "contents")
			checkBody(t, source, "changed!")
		})
	}
}

func TestPhonePTPAFCMoveRefusesMountRoot(t *testing.T) {
	base := useGVFSFixture(t)
	for _, mountName := range []string{"gphoto2:host=Camera", "afc:host=iPhone"} {
		mount := filepath.Join(base, mountName)
		writePhoneTestFile(t, filepath.Join(mount, "photo.jpg"), "x")
		for _, cmd := range []string{"copy", "move"} {
			_, err := HandleContext(testCtx, Request{Cmd: cmd, Path: mount, Target: t.TempDir()})
			if err == nil || err.Code != errBadTarget || err.Message != msgPhoneTransferRoot {
				t.Fatalf("%s root %s error = %+v", mountName, cmd, err)
			}
		}
		if _, err := os.Lstat(filepath.Join(mount, "photo.jpg")); err != nil {
			t.Fatalf("%s mount root was changed: %v", mountName, err)
		}
	}
}

func TestPhonePTPAFCRefusesWrites(t *testing.T) {
	base := useGVFSFixture(t)
	camera := filepath.Join(base, "gphoto2:host=Camera")
	iphone := filepath.Join(base, "afc:host=iPhone")
	apps := filepath.Join(base, "afc:host=iPad,port=3", "Documents")
	for _, path := range []string{camera, iphone, apps} {
		makeTestDirs(t, path)
	}
	local := t.TempDir()
	source := filepath.Join(local, "source.txt")
	writeTestFile(t, source, "local contents")
	for _, target := range []string{camera, iphone, filepath.Join(camera, "DCIM"), apps} {
		makeTestDirs(t, target)
		for _, cmd := range []string{"copy", "move"} {
			_, err := HandleContext(testCtx, Request{Cmd: cmd, Path: source, Target: target})
			if err == nil || err.Code != errUnsupported || err.Message != msgPhoneWriteUnsupported {
				t.Fatalf("%s to %s error = %+v", cmd, target, err)
			}
		}
		_, err := Handle(Request{Cmd: "createFile", Path: target, Name: "new.txt"})
		if err == nil || err.Code != errUnsupported || err.Message != msgPhoneWriteUnsupported {
			t.Fatalf("createFile in %s error = %+v", target, err)
		}
		_, err = Handle(Request{Cmd: "compress", Paths: []string{source}, Target: target, Name: "pack.zip"})
		if err == nil || err.Code != errUnsupported || err.Message != msgPhoneWriteUnsupported {
			t.Fatalf("compress into %s error = %+v", target, err)
		}
		_, err = Handle(Request{Cmd: "gitAdd", Path: target, Paths: []string{"source.txt"}})
		if err == nil || err.Code != errUnsupported || err.Message != msgPhoneWriteUnsupported {
			t.Fatalf("gitAdd on %s error = %+v", target, err)
		}
		if why := jobPlaceWhy(target); why != "is on phone or camera storage" {
			t.Fatalf("jobPlaceWhy(%s) = %q", target, why)
		}
	}
	existing := filepath.Join(camera, "existing.txt")
	writePhoneTestFile(t, existing, "old")
	checks := []struct {
		name string
		req  Request
	}{
		{"rename", Request{Cmd: "rename", Path: existing, Name: "renamed.txt"}},
		{"renameAll", Request{Cmd: "renameAll", Paths: []string{existing}, Names: []string{"renamed.txt"}}},
		{"link", Request{Cmd: "link", Path: source, Target: camera}},
		{"setPermissions", Request{Cmd: "setPermissions", Path: existing, Perm: intPtr(0o644)}},
		{"saveText", Request{Cmd: "saveText", Path: existing, Text: "new", Stamp: "stamp", Mode: modeForce}},
	}
	for _, tc := range checks {
		_, err := Handle(tc.req)
		if err == nil || err.Code != errUnsupported || err.Message != msgPhoneWriteUnsupported {
			t.Fatalf("%s error = %+v", tc.name, err)
		}
	}
	checkBody(t, source, "local contents")
	checkBody(t, existing, "old")
	if entries, err := os.ReadDir(camera); err != nil || len(entries) != 2 ||
		entries[0].Name() != "DCIM" || entries[1].Name() != "existing.txt" {
		t.Fatalf("camera storage changed: %v, %v", entries, err)
	}
}

func TestDeletePhoneItemSupportsMountAsRootWithDirectories(t *testing.T) {
	for _, mountName := range []string{"gphoto2:host=Camera", "afc:host=iPhone"} {
		t.Run(mountName, func(t *testing.T) {
			base := useGVFSFixture(t)
			mount := filepath.Join(base, mountName)
			file := filepath.Join(mount, "DCIM", "album", "photo.jpg")
			writePhoneTestFile(t, file, "x")
			rootPath, relative, _, err := gvfsPhoneStoragePath(file)
			if err != nil {
				t.Fatal(err)
			}
			if rootPath != mount || relative != "DCIM/album/photo.jpg" {
				t.Fatalf("location = %q, %q; want %q, DCIM/album/photo.jpg", rootPath, relative, mount)
			}
			if err := deletePhoneItem(context.Background(), file); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Lstat(file); !os.IsNotExist(err) {
				t.Fatalf("camera file still present: %v", err)
			}
			if err := deletePhoneItem(context.Background(), mount); err == nil ||
				err.Code != errBadTarget || err.Message != msgPhoneRoot {
				t.Fatalf("mount root delete error = %+v", err)
			}
			if _, err := os.Lstat(mount); err != nil {
				t.Fatalf("mount root was removed: %v", err)
			}
			if mountName == "gphoto2:host=Camera" {
				store := filepath.Join(mount, "store_00010001")
				storePhoto := filepath.Join(store, "DCIM", "store-photo.jpg")
				writePhoneTestFile(t, storePhoto, "y")
				if err := deletePhoneItem(context.Background(), store); err == nil ||
					err.Code != errBadTarget || err.Message != msgPhoneRoot {
					t.Fatalf("store root delete error = %+v", err)
				}
				checkBody(t, storePhoto, "y")
			}
		})
	}
}
