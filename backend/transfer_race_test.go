// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/unix"
)

func TestMoveRechecksBothTreesAfterPublication(t *testing.T) {
	for _, change := range []string{"new child", "same-size edit", "exchanged source", "exchanged copy", "removed copy", "late cancellation"} {
		t.Run(change, func(t *testing.T) {
			forceExdev(t)
			sourceRoot, target := t.TempDir(), t.TempDir()
			source, final := filepath.Join(sourceRoot, "folder"), filepath.Join(target, "folder")
			if err := os.Mkdir(source, 0o700); err != nil {
				t.Fatal(err)
			}
			original := filepath.Join(source, "a")
			copyPath := filepath.Join(final, "a")
			writeTestFile(t, original, "data")
			writeTestFile(t, filepath.Join(source, "b"), "peer")
			edited := false
			ctx, cancel := context.WithCancel(testCtx)
			defer cancel()
			hookTransferSync(t, func(fd int) error {
				if _, err := os.Stat(final); !edited && err == nil {
					edited = true
					switch change {
					case "new child":
						writeTestFile(t, filepath.Join(source, "extra"), "keep")
					case "same-size edit":
						info, err := os.Stat(original)
						if err != nil {
							t.Fatal(err)
						}
						writeTestFile(t, original, "edit")
						if err := os.Chtimes(original, info.ModTime(), info.ModTime()); err != nil {
							t.Fatal(err)
						}
					case "exchanged source":
						if err := os.Rename(source, source+"-saved"); err != nil {
							t.Fatal(err)
						}
						writeTestFile(t, source, "new object")
					case "exchanged copy":
						if err := os.Rename(copyPath, copyPath+"-saved"); err != nil {
							t.Fatal(err)
						}
						writeTestFile(t, copyPath, "new destination")
					case "removed copy":
						if err := os.Remove(copyPath); err != nil {
							t.Fatal(err)
						}
					case "late cancellation":
						cancel()
					}
				}
				return unix.Fsync(fd)
			})
			got, err := moveEntry(ctx, source, target)
			if !edited {
				t.Fatal("publication did not run")
			}
			if change == "late cancellation" {
				if err != nil || got != final {
					t.Fatalf("move = %s %v", got, err)
				}
				if _, err := os.Stat(source); !os.IsNotExist(err) {
					t.Fatal("cancel after publication left a duplicate")
				}
				checkBody(t, copyPath, "data")
				return
			}
			if err == nil || err.Message != msgMoveCopyLeftOriginal {
				t.Fatalf("result %q, %v", got, err)
			}
			switch change {
			case "exchanged source":
				checkBody(t, source, "new object")
				source += "-saved"
				original = filepath.Join(source, "a")
			case "new child":
				checkBody(t, filepath.Join(source, "extra"), "keep")
			case "exchanged copy":
				checkBody(t, copyPath, "new destination")
			}
			want := "data"
			if change == "same-size edit" {
				want = "edit"
			}
			checkBody(t, original, want)
			checkBody(t, filepath.Join(source, "b"), "peer")
			assertNoStage(t, sourceRoot)
			assertNoStage(t, target)
		})
	}
}

func TestReplaceRollsBackOnlyVerifiedTrashItem(t *testing.T) {
	for _, mode := range []string{"verified", "late claimant", "unrelated metadata", "wrong inode", "helper moved then failed"} {
		t.Run(mode, func(t *testing.T) {
			home, files := trashTestHome(t)
			src, target := filepath.Join(home, "data"), t.TempDir()
			final := filepath.Join(target, "data")
			writeTestFile(t, src, "new")
			writeTestFile(t, final, "old")
			trashed := filepath.Join(files, "data.2")
			useFakeGio(t, func(ctx context.Context, args ...string) error {
				if len(args) != 3 || args[2] != final {
					t.Fatalf("unexpected Trash args %q", args)
				}
				if err := os.Rename(final, trashed); err != nil {
					t.Fatal(err)
				}
				path := final
				switch mode {
				case "unrelated metadata":
					path = src
				case "late claimant":
					writeTestFile(t, final, "late")
				case "wrong inode":
					if err := os.Rename(trashed, trashed+".saved"); err != nil {
						t.Fatal(err)
					}
					writeTestFile(t, trashed, "different")
				}
				writeTrashInfo(t, files, "data.2", "[Trash Info]\nPath="+escapeTrashPath(path)+"\n")
				if mode == "helper moved then failed" {
					return errors.New("interrupted helper")
				}
				// The source of this native rename has changed while GIO ran.
				writeTestFile(t, src, "changed")
				return nil
			})
			_, _, _, err := moveEntryChecked(testCtx, src, target, false, conflictReplace, "")
			if err == nil {
				t.Fatal("replacement unexpectedly succeeded")
			}
			if mode == "verified" || mode == "helper moved then failed" {
				checkBody(t, final, "old")
				for _, path := range []string{trashed, filepath.Join(trashInfoDir(files), "data.2.trashinfo")} {
					if _, e := os.Lstat(path); !os.IsNotExist(e) {
						t.Fatalf("rollback left %s", path)
					}
				}
			} else {
				if err.Message != msgReplaceRecovery {
					t.Fatalf("recovery notice %v", err)
				}
				if mode == "late claimant" {
					checkBody(t, final, "late")
				}
				if mode == "wrong inode" {
					checkBody(t, trashed, "different")
					trashed += ".saved"
				}
				checkBody(t, trashed, "old")
			}
			if mode == "helper moved then failed" {
				checkBody(t, src, "new")
			} else {
				checkBody(t, src, "changed")
			}
		})
	}
}

func TestLateChosenNameClaimPreservesOtherWriter(t *testing.T) {
	for _, move := range []bool{false, true} {
		name := "copy"
		if move {
			name = "move"
		}
		t.Run(name, func(t *testing.T) {
			forbidTrash(t)
			if move {
				forceExdev(t)
			}
			srcDir, target := t.TempDir(), t.TempDir()
			src := filepath.Join(srcDir, "data")
			writeTestFile(t, src, "source")
			final := filepath.Join(target, "chosen.txt")
			claimed := false
			hookTransferSync(t, func(fd int) error {
				if !claimed {
					claimed = true
					writeTestFile(t, final, "other")
				}
				return unix.Fsync(fd)
			})
			var apiErr *APIError
			if move {
				_, _, _, apiErr = moveEntryChecked(testCtx, src, target, false, conflictKeepBoth, "chosen.txt")
			} else {
				_, apiErr = copyEntryWithConflict(testCtx, src, target, conflictKeepBoth, "chosen.txt")
			}
			if !claimed {
				t.Fatal("publication did not run")
			}
			if apiErr == nil || apiErr.Code != errExists || apiErr.Message != msgExists {
				t.Fatalf("occupied chosen name error = %+v", apiErr)
			}
			checkBody(t, final, "other")
			checkBody(t, src, "source")
			for _, absent := range []string{"chosen (1).txt", "data"} {
				if _, err := os.Lstat(filepath.Join(target, absent)); !os.IsNotExist(err) {
					t.Fatalf("unexpected alternate destination %s: %v", absent, err)
				}
			}
			assertNoStage(t, target)
		})
	}
}

func TestLateNameClaimPreservesOtherWriter(t *testing.T) {
	for _, choice := range []string{conflictRefuse, conflictKeepBoth, conflictReplace} {
		t.Run("choice="+choice, func(t *testing.T) {
			forbidTrash(t)
			src, target := filepath.Join(t.TempDir(), "data"), t.TempDir()
			final := filepath.Join(target, "data")
			writeTestFile(t, src, "source")
			claimed := false
			hookTransferSync(t, func(fd int) error {
				if !claimed {
					claimed = true
					writeTestFile(t, final, "other")
				}
				return unix.Fsync(fd)
			})
			got, err := copyEntryWithConflict(testCtx, src, target, choice, "")
			if choice == conflictKeepBoth {
				if err != nil || got != filepath.Join(target, "data (1)") {
					t.Fatalf("copy = %q, %v", got, err)
				}
				checkBody(t, got, "source")
			} else if err == nil || err.Code != errExists {
				t.Fatalf("expected occupied, got %v", err)
			}
			checkBody(t, final, "other")
			assertNoStage(t, target)
		})
	}
}
