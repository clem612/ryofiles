// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func TestPhoneTransferFileAndTree(t *testing.T) {
	for _, direction := range []string{"to", "from"} {
		for _, cmd := range []string{"copy", "move"} {
			t.Run(direction+"/"+cmd, func(t *testing.T) {
				_, _, phone := phoneTestStorage(t)
				source, target := t.TempDir(), phone
				if direction == "from" {
					source, target = target, source
				}
				tree := filepath.Join(source, "folder")
				writePhoneTestFile(t, filepath.Join(tree, "nested", "café.txt"), "contents")
				writePhoneTestFile(t, filepath.Join(tree, "zero.txt"), "")
				makeTestDirs(t, filepath.Join(tree, "empty"))
				// Use an ordinary desktop mode. A phone's projected group
				// and other permissions need not be the same.
				item := filepath.Join(source, "single.txt")
				writeTestFile(t, item, "separate file")
				for _, path := range []string{tree, item} {
					if _, err := HandleContext(testCtx, Request{Cmd: cmd, Path: path, Target: target, RecordHistory: true}); err != nil {
						t.Fatal(err)
					}
					if cmd == "move" {
						if _, err := os.Lstat(path); !os.IsNotExist(err) {
							t.Fatalf("original still present: %v", err)
						}
					}
				}
				dest := filepath.Join(target, "folder")
				checkBody(t, filepath.Join(dest, "nested", "café.txt"), "contents")
				checkBody(t, filepath.Join(dest, "zero.txt"), "")
				checkBody(t, filepath.Join(target, "single.txt"), "separate file")
				if info, err := os.Stat(filepath.Join(dest, "empty")); err != nil || !info.IsDir() {
					t.Fatalf("empty directory was lost: %v", err)
				}
				if cmd == "copy" {
					checkBody(t, filepath.Join(tree, "nested", "café.txt"), "contents")
					checkBody(t, item, "separate file")
				}
				assertNoStage(t, source)
				assertNoStage(t, target)
			})
		}
	}
}

func TestPhoneTransferUsesSDCardRoot(t *testing.T) {
	_, phone, internal := phoneTestStorage(t)
	card := filepath.Join(phone, "SD card")
	source := filepath.Join(internal, "folder")
	writePhoneTestFile(t, filepath.Join(source, "nested", "photo.txt"), "from internal")
	if _, err := Handle(Request{Cmd: "copy", Path: source, Target: card}); err != nil {
		t.Fatal(err)
	}
	checkBody(t, filepath.Join(card, "folder", "nested", "photo.txt"), "from internal")
	checkBody(t, filepath.Join(source, "nested", "photo.txt"), "from internal")
	assertNoStage(t, internal)
	assertNoStage(t, card)

	back := filepath.Join(card, "back.txt")
	writePhoneTestFile(t, back, "from sd card")
	if _, err := Handle(Request{Cmd: "move", Path: back, Target: internal, RecordHistory: true}); err != nil {
		t.Fatal(err)
	}
	checkBody(t, filepath.Join(internal, "back.txt"), "from sd card")
	if _, err := os.Lstat(back); !os.IsNotExist(err) {
		t.Fatalf("SD card source still present: %v", err)
	}
	assertNoStage(t, internal)
	assertNoStage(t, card)
}

func TestPhoneMetadataNeedsConsentToCopyContents(t *testing.T) {
	_, _, phone := phoneTestStorage(t)
	source := filepath.Join(t.TempDir(), "restricted.txt")
	writeTestFile(t, source, "contents")
	if err := os.Chmod(source, 0o400); err != nil {
		t.Fatal(err)
	}
	req := Request{Cmd: "copy", Path: source, Target: phone}
	if _, err := Handle(req); err == nil || err.Code != errPhoneCopyMetadata {
		t.Fatalf("copy must ask for consent: %v", err)
	}
	req.Cmd = "move"
	if _, err := Handle(req); err == nil || err.Message != msgPhoneMoveMetadata {
		t.Fatalf("move must keep the original: %v", err)
	}
	assertNoStage(t, phone)
	dest := filepath.Join(phone, filepath.Base(source))
	if _, err := os.Lstat(dest); !os.IsNotExist(err) {
		t.Fatalf("unconfirmed copy reached destination: %v", err)
	}
	req.Cmd, req.PhoneContentsOnly = "copy", true
	result, err := Handle(req)
	if err != nil || !result.(transferResult).phoneMetadataChanged {
		t.Fatalf("confirmed result = %#v, %v", result, err)
	}
	checkBody(t, source, "contents")
	checkBody(t, dest, "contents")
}

func TestPhoneTransferRejectsDamagedStage(t *testing.T) {
	_, _, phone := phoneTestStorage(t)
	source := filepath.Join(t.TempDir(), "sample.txt")
	writeTestFile(t, source, "contents")
	hookTransferSync(t, func(fd int) error {
		stamp, err := stampFD(fd)
		if err == nil && stamp.mode&unix.S_IFMT == unix.S_IFREG {
			_, err = unix.Pwrite(fd, []byte("corrupt!"), 0)
		}
		if err != nil {
			return err
		}
		return unix.Fsync(fd)
	})
	_, err := Handle(Request{Cmd: "move", Path: source, Target: phone})
	if err == nil || err.Message != msgPhoneTransferVerify {
		t.Fatalf("unverified transfer = %v", err)
	}
	checkBody(t, source, "contents")
	if entries, err := os.ReadDir(phone); err != nil || len(entries) != 0 {
		t.Fatalf("damaged stage was published or left behind: %v, %v", entries, err)
	}
}

func TestPhoneTransferCleansWritableStageWithoutChmod(t *testing.T) {
	_, _, phone := phoneTestStorage(t)
	source := filepath.Join(t.TempDir(), "folder")
	writePhoneTestFile(t, filepath.Join(source, "nested", "file.txt"), "contents")
	chmod := makeStageWritable
	makeStageWritable = func(int, uint32) error {
		t.Error("writable staging directory must not need chmod")
		return unix.ENOTSUP
	}
	t.Cleanup(func() { makeStageWritable = chmod })
	hookTransferSync(t, func(fd int) error { return unix.ENOSPC })
	if _, err := Handle(Request{Cmd: "copy", Path: source, Target: phone}); err == nil || err.Message != msgNoSpace {
		t.Fatalf("copy error = %v", err)
	}
	assertNoStage(t, phone)
	checkBody(t, filepath.Join(source, "nested", "file.txt"), "contents")
}

func TestPhoneMoveKeepsSourceWhenDestinationDisconnects(t *testing.T) {
	_, _, phone := phoneTestStorage(t)
	source := filepath.Join(t.TempDir(), "sample.txt")
	writeTestFile(t, source, "contents")
	dest := filepath.Join(phone, "sample.txt")
	hookTransferSync(t, func(fd int) error {
		if _, err := os.Stat(dest); err == nil {
			return unix.ENOTCONN
		}
		return unix.Fsync(fd)
	})
	result, err := Handle(Request{Cmd: "move", Path: source, Target: phone, RecordHistory: true})
	report, ok := result.(transferDetails)
	if err == nil || err.Message != msgSyncPublished || !ok || !report.DestinationChanged || report.PublishedPath != "" {
		t.Fatalf("unverified publication = %#v, %v", result, err)
	}
	checkBody(t, source, "contents")
	assertNoStage(t, phone)
}

func TestPhoneMoveChecksTreeAfterSourceRename(t *testing.T) {
	for _, collide := range []bool{false, true} {
		name := "rename changes time"
		if collide {
			name = "changed child and occupied recovery name"
		}
		t.Run(name, func(t *testing.T) {
			_, _, phone := phoneTestStorage(t)
			source := filepath.Join(phone, "album")
			target := t.TempDir()
			writePhoneTestFile(t, filepath.Join(source, "photo.txt"), "contents")
			rename := publishAt
			t.Cleanup(func() { publishAt = rename })
			publishAt = func(parent int, old string, dest int, chosen string) error {
				err := rename(parent, old, dest, chosen)
				if err != nil || !strings.HasPrefix(chosen, ".ryofiles-move-") {
					return err
				}
				stamp, err := transferStampAt(dest, chosen)
				if err != nil {
					return err
				}
				times := []unix.Timespec{{Nsec: unix.UTIME_OMIT}, {Sec: stamp.mtime.Sec + 2}}
				if err := unix.UtimesNanoAt(dest, chosen, times, unix.AT_SYMLINK_NOFOLLOW); err != nil {
					return err
				}
				if collide {
					writePhoneTestFile(t, filepath.Join(phone, chosen, "photo.txt"), "changed!")
					writePhoneTestFile(t, filepath.Join(source, "other.txt"), "new claimant")
				}
				return nil
			}
			result, err := Handle(Request{Cmd: "move", Path: source, Target: target, RecordHistory: true})
			landed := filepath.Join(target, "album")
			checkBody(t, filepath.Join(landed, "photo.txt"), "contents")
			if !collide {
				if err != nil {
					t.Fatal(err)
				}
				if _, err := os.Stat(source); !os.IsNotExist(err) {
					t.Fatalf("source still present: %v", err)
				}
				assertNoStage(t, phone)
				return
			}
			details, ok := result.(transferDetails)
			if err == nil || err.Message != msgPhoneMoveRecovery || !ok || details.PublishedPath != landed ||
				filepath.Dir(details.RecoveryPath) != phone || !strings.HasPrefix(filepath.Base(details.RecoveryPath), ".ryofiles-move-") {
				t.Fatalf("partial result = %#v, %v", result, err)
			}
			checkBody(t, filepath.Join(source, "other.txt"), "new claimant")
			checkBody(t, filepath.Join(details.RecoveryPath, "photo.txt"), "changed!")
		})
	}
}

func TestPhoneTransferRefusesReplaceAndLinks(t *testing.T) {
	_, _, phone := phoneTestStorage(t)
	local := t.TempDir()
	source := filepath.Join(local, "file")
	dest := filepath.Join(phone, "file")
	writeTestFile(t, source, "incoming")
	writeTestFile(t, dest, "existing")
	if _, err := Handle(Request{Cmd: "move", Path: source, Target: phone, Conflict: conflictReplace}); err == nil || err.Code != errTrashUnsupported {
		t.Fatalf("phone replace error = %v", err)
	}
	checkBody(t, source, "incoming")
	checkBody(t, dest, "existing")
	link := filepath.Join(local, "shortcut")
	if err := os.Symlink("file", link); err != nil {
		t.Fatal(err)
	}
	if _, err := Handle(Request{Cmd: "copy", Path: link, Target: phone, PhoneContentsOnly: true}); err == nil || err.Message != msgPhoneCopyLink {
		t.Fatalf("phone link error = %v", err)
	}
	if _, err := os.Lstat(filepath.Join(phone, "shortcut")); !os.IsNotExist(err) {
		t.Fatalf("shortcut was copied: %v", err)
	}
	assertNoStage(t, phone)
}

func TestPhoneTransferWaitsForPhoneGateBeforePathChecks(t *testing.T) {
	_, _, storage := phoneTestStorage(t)
	local := t.TempDir()
	source := filepath.Join(local, "source.txt")
	writeTestFile(t, source, "contents")
	cases := []struct {
		name   string
		path   string
		target string
	}{
		{"destination", source, filepath.Join(storage, "missing-folder")},
		{"source", filepath.Join(storage, "missing.txt"), local},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := beginPhoneOperation(testCtx); err != nil {
				t.Fatal(err)
			}
			done := make(chan struct{})
			var err *APIError
			go func() {
				_, err = HandleContext(testCtx, Request{Cmd: "copy", Path: tc.path, Target: tc.target})
				close(done)
			}()
			select {
			case <-done:
				endPhoneOperation()
				t.Fatalf("transfer returned before waiting for the phone gate: %v", err)
			case <-time.After(100 * time.Millisecond):
			}
			endPhoneOperation()
			select {
			case <-done:
				if err == nil {
					t.Fatal("transfer of a missing phone path succeeded")
				}
			case <-time.After(2 * time.Second):
				t.Fatal("transfer stayed blocked after the phone gate was released")
			}
		})
	}
}

func TestCancelledPhoneOperationDoesNotTakeGate(t *testing.T) {
	// The same gate covers permanent phone deletion and transfer. An
	// abandoned waiter must not consume the gate or run later.
	ctx, cancel := context.WithCancel(testCtx)
	if err := beginPhoneOperation(testCtx); err != nil {
		t.Fatal(err)
	}
	defer endPhoneOperation()
	cancel()
	if err := beginPhoneOperation(ctx); err == nil || err.Code != errCancelled {
		t.Fatalf("cancelled wait returned %v", err)
	}
}
