// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func forWorkers(t *testing.T, fn func(*testing.T)) {
	t.Helper()
	for _, w := range []int{1, manyRemovers} {
		t.Run(fmt.Sprintf("workers%d", w), func(t *testing.T) {
			testRemoveWorkers.Store(int32(w))
			t.Cleanup(func() { testRemoveWorkers.Store(0) })
			fn(t)
		})
	}
}

// the answers os.Root.RemoveAll gave before the remover took over
func TestDeleteTrashItemWithClosedFolders(t *testing.T) {
	forWorkers(t, testDeleteTrashItemWithClosedFolders)
}

func testDeleteTrashItemWithClosedFolders(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root ignores directory permissions")
	}
	for _, one := range []struct {
		name  string
		mode  os.FileMode
		files []string // under item/closed
		left  []string // under item, none when the delete works
	}{
		{"empty 0000", 0o000, nil, nil},
		{"empty 0500", 0o500, nil, nil},
		{"full 0000", 0o000, []string{"f"}, []string{"closed", "closed/f"}},
		{"full 0500", 0o500, []string{"f", "open/f"}, []string{"closed", "closed/f", "closed/open"}},
		{"full 0600", 0o600, []string{"f"}, []string{"closed", "closed/f"}},
	} {
		t.Run(one.name, func(t *testing.T) {
			_, trash := trashTestHome(t)
			item := filepath.Join(trash, "item")
			closed := filepath.Join(item, "closed")
			if err := os.MkdirAll(closed, 0o755); err != nil {
				t.Fatal(err)
			}
			writeTestFile(t, filepath.Join(item, "beside"), "x")
			for _, rel := range one.files {
				if err := os.MkdirAll(filepath.Dir(filepath.Join(closed, rel)), 0o755); err != nil {
					t.Fatal(err)
				}
				writeTestFile(t, filepath.Join(closed, rel), "x")
			}
			writeTrashInfo(t, trash, "item", "[Trash Info]\nPath=/home/clem/item\n")
			if err := os.Chmod(closed, one.mode); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { os.Chmod(closed, 0o755) })

			apiErr := deleteTrashItem(testCtx, item)
			_, infoErr := os.Lstat(filepath.Join(trashInfoDir(trash), "item.trashinfo"))
			if one.left == nil {
				if apiErr != nil || !os.IsNotExist(infoErr) {
					t.Fatalf("delete = %+v, record %v", apiErr, infoErr)
				}
				if _, err := os.Lstat(item); !os.IsNotExist(err) {
					t.Fatal("the item stayed")
				}
				return
			}
			if apiErr == nil || infoErr != nil {
				t.Fatalf("delete = %+v, record %v: want an error and the record kept", apiErr, infoErr)
			}
			if info, err := os.Lstat(closed); err != nil || info.Mode().Perm() != one.mode {
				t.Fatalf("closed folder = %v, %v: its rights changed", info, err)
			}
			os.Chmod(closed, 0o755)
			var left []string
			filepath.WalkDir(item, func(path string, _ fs.DirEntry, err error) error {
				if rel, _ := filepath.Rel(item, path); rel != "." {
					left = append(left, rel)
				}
				return err
			})
			if !slices.Equal(left, one.left) {
				t.Fatalf("left %q, want %q", left, one.left)
			}
		})
	}
}

func hookRemover(t *testing.T, hook func(dirFd int, rel string, quiet func() bool)) {
	t.Helper()
	testRemoveHook.Store(&hook)
	t.Cleanup(func() { testRemoveHook.Store(nil) })
}

// a folder closed under a worker frees its number for somebody else's folder
func TestRemoveKeepsAFolderOpenWhileAWorkerIsInIt(t *testing.T) {
	forWorkers(t, testRemoveKeepsAFolderOpenWhileAWorkerIsInIt)
}

func testRemoveKeepsAFolderOpenWhileAWorkerIsInIt(t *testing.T) {
	home, trash := trashTestHome(t)
	item, outside := filepath.Join(trash, "item"), filepath.Join(home, "outside")
	held := filepath.Join(item, "held")
	for _, path := range []string{outside, held} {
		if err := os.MkdirAll(path, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	writeTestFile(t, filepath.Join(outside, "whole.txt"), "whole")
	if err := os.Symlink(outside, filepath.Join(held, "out")); err != nil {
		t.Fatal(err)
	}
	for i := range 6 {
		writeTestFile(t, filepath.Join(held, fmt.Sprintf("f%d", i)), "body")
		for _, sub := range []string{filepath.Join(held, fmt.Sprintf("s%d", i)), filepath.Join(item, fmt.Sprintf("s%d", i))} {
			if err := os.Mkdir(sub, 0o755); err != nil {
				t.Fatal(err)
			}
			writeTestFile(t, filepath.Join(sub, "f"), "body")
		}
	}
	var want unix.Stat_t
	if err := unix.Stat(held, &want); err != nil {
		t.Fatal(err)
	}
	var once sync.Once
	hookRemover(t, func(dirFd int, rel string, quiet func() bool) {
		if rel != "item/held/f3" {
			return
		}
		once.Do(func() {
			for end := time.Now().Add(20 * time.Second); !quiet(); time.Sleep(time.Millisecond) {
				if time.Now().After(end) {
					t.Error("the other workers never ran out of work")
					return
				}
			}
			var now unix.Stat_t
			if err := unix.Fstat(dirFd, &now); err != nil || now.Ino != want.Ino || now.Dev != want.Dev {
				t.Errorf("the folder of a running worker was closed under it: %v", err)
			}
		})
	})

	if apiErr := deleteTrashItem(testCtx, item); apiErr != nil {
		t.Error(apiErr)
	}
	if _, err := os.Lstat(item); !os.IsNotExist(err) {
		t.Error("the item stayed")
	}
	if body, err := os.ReadFile(filepath.Join(outside, "whole.txt")); err != nil || string(body) != "whole" {
		t.Errorf("the folder outside = %q, %v", body, err)
	}
}

// a trailing slash makes a folder, a file holds its own name
func makeTree(t *testing.T, base string, names ...string) {
	t.Helper()
	for _, name := range names {
		full := filepath.Join(base, name)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if strings.HasSuffix(name, "/") {
			if err := os.MkdirAll(full, 0o755); err != nil {
				t.Fatal(err)
			}
			continue
		}
		writeTestFile(t, full, name)
	}
}

func treeOf(t *testing.T, base string) []string {
	t.Helper()
	var all []string
	err := filepath.WalkDir(base, func(path string, d fs.DirEntry, err error) error {
		if rel, _ := filepath.Rel(base, path); rel != "." {
			all = append(all, rel)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return all
}

// Fatal is not allowed in the hook, it runs on a worker
func must(t *testing.T, err error) {
	if err != nil {
		t.Error(err)
	}
}

func TestDeleteTrashItemWhileThingsChange(t *testing.T) {
	forWorkers(t, testDeleteTrashItemWhileThingsChange)
}

func testDeleteTrashItemWhileThingsChange(t *testing.T) {
	home, trash := trashTestHome(t)
	item, outside := filepath.Join(trash, "item"), filepath.Join(home, "outside")
	makeTree(t, home, "outside/whole")
	makeTree(t, item, "gone", "swapped/inside", "sub/deep/f")
	must(t, os.Symlink(outside, filepath.Join(item, "tooutside")))
	hookRemover(t, func(_ int, rel string, _ func() bool) {
		switch rel {
		case "item/gone":
			must(t, os.Remove(filepath.Join(item, "gone")))
		case "item/swapped":
			must(t, os.Rename(filepath.Join(item, "swapped"), filepath.Join(home, "aside")))
			must(t, os.Symlink(outside, filepath.Join(item, "swapped")))
		}
	})
	before := openDescriptors(t)
	if apiErr := deleteTrashItem(testCtx, item); apiErr != nil {
		t.Fatal(apiErr)
	}
	if after := openDescriptors(t); after > before {
		t.Fatalf("%d descriptors left open", after-before)
	}
	if _, err := os.Lstat(item); !os.IsNotExist(err) {
		t.Fatal("the item stayed")
	}
	for _, path := range []string{filepath.Join(outside, "whole"), filepath.Join(home, "aside", "inside")} {
		if _, err := os.Lstat(path); err != nil {
			t.Fatal(err)
		}
	}
}

func TestDeleteTrashItemDeepInside(t *testing.T) {
	_, trash := trashTestHome(t)
	makeTree(t, trash, "item/sub/f", "item/sub/keep")
	if apiErr := deleteTrashItem(testCtx, filepath.Join(trash, "item", "sub", "f")); apiErr != nil {
		t.Fatal(apiErr)
	}
	if apiErr := deleteTrashItem(testCtx, filepath.Join(trash, "item", "none", "f")); apiErr != nil {
		t.Fatal(apiErr)
	}
	if apiErr := deleteTrashItem(testCtx, filepath.Join(trash, "item", "sub", "keep", "f")); apiErr == nil {
		t.Fatal("a path through a file was taken for gone")
	}
	if got := treeOf(t, trash); !slices.Equal(got, []string{"item", "item/sub", "item/sub/keep"}) {
		t.Fatalf("left %q", got)
	}
}

func TestDeleteTrashItemRemovesRawNestedName(t *testing.T) {
	_, trash := trashTestHome(t)
	item := filepath.Join(trash, "item")
	makeTree(t, item, "good", "bad\xff")
	if apiErr := deleteTrashItem(testCtx, item); apiErr != nil {
		t.Fatal(apiErr)
	}
	if _, err := os.Lstat(item); !os.IsNotExist(err) {
		t.Fatalf("the folder stayed: %v", err)
	}
}

// limits and kills must not reach the other tests
func inChild(t *testing.T, env ...string) *exec.Cmd {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^"+t.Name()+"$")
	cmd.Env = append(os.Environ(), env...)
	return cmd
}

// every level stays open until the ones below are gone, so 300 do not fit in 256
func TestRemoveDeepTree(t *testing.T) {
	if os.Getenv("REMOVE_CHILD") == "" {
		if out, err := inChild(t, "REMOVE_CHILD=1").CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		return
	}
	deep := "folder" + strings.Repeat("/d", 300) + "/leaf"
	forWorkers(t, func(t *testing.T) {
		_, trash := trashTestHome(t)
		makeTree(t, trash, deep)
		limitFDs(t, 256)
		before := openDescriptors(t)
		if apiErr := deleteTrashItem(testCtx, filepath.Join(trash, "folder")); apiErr == nil {
			t.Fatal("300 levels went with 256 descriptors")
		}
		if after := openDescriptors(t); after > before {
			t.Fatalf("%d descriptors left open", after-before)
		}
		if _, err := os.Lstat(filepath.Join(trash, deep)); err != nil {
			t.Fatal(err)
		}
		limitFDs(t, 1024)
		if apiErr := deleteTrashItem(testCtx, filepath.Join(trash, "folder")); apiErr != nil {
			t.Fatal(apiErr)
		}
	})
}

func openDescriptors(t *testing.T) int {
	t.Helper()
	entries, err := os.ReadDir("/proc/self/fd")
	if err != nil {
		t.Skip(err)
	}
	return len(entries)
}

// limitFDs lowers the number of open files this test may hold to n, and puts the
// old limit back when it is done, so a deep walk can be proved against a tight cap.
func limitFDs(t *testing.T, n uint64) {
	t.Helper()
	var lim unix.Rlimit
	if err := unix.Getrlimit(unix.RLIMIT_NOFILE, &lim); err != nil {
		t.Skip(err)
	}
	old := lim
	lim.Cur = n
	if err := unix.Setrlimit(unix.RLIMIT_NOFILE, &lim); err != nil {
		t.Skip(err)
	}
	t.Cleanup(func() { unix.Setrlimit(unix.RLIMIT_NOFILE, &old) })
}
