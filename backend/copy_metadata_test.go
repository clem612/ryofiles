// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

// Linux UAPI posix_acl_xattr.h, posix_acl.h. The owning group has no
// access, even though the group *mask* in stat shows read permission.
// No named user is needed, so this works in a single-uid user namespace.
func installTestACL(t *testing.T, path, key string) []byte {
	t.Helper()
	data := binary.LittleEndian.AppendUint32(nil, 2)
	owner := uint16(6)
	if key == defaultACL {
		owner = 7
	}
	for _, entry := range [][2]uint16{{1, owner}, {4, 0}, {16, 4}, {32, 0}} {
		data = binary.LittleEndian.AppendUint16(data, entry[0])
		data = binary.LittleEndian.AppendUint16(data, entry[1])
		data = binary.LittleEndian.AppendUint32(data, ^uint32(0))
	}
	if err := unix.Setxattr(path, key, data, 0); errors.Is(err, unix.ENOTSUP) {
		t.Skip("test filesystem has no POSIX ACL support")
	} else if err != nil {
		t.Fatal(err)
	}
	assertAttribute(t, path, key, data)
	return data
}

func assertAttribute(t *testing.T, path, key string, want []byte) {
	t.Helper()
	buf := make([]byte, maxXattrBytes)
	n, err := unix.Getxattr(path, key, buf)
	if err != nil || !bytes.Equal(buf[:n], want) {
		t.Fatalf("%s mismatch (%d bytes, %v)", key, n, err)
	}
}

func TestCopyPreservesACLAndUserAttributes(t *testing.T) {
	dir, target := t.TempDir(), t.TempDir()
	source := filepath.Join(dir, "private")
	if err := os.Mkdir(source, 0o750); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(source, "file")
	writeTestFile(t, file, "sensitive")
	acl := installTestACL(t, file, accessACL)
	defaults := installTestACL(t, source, defaultACL)
	when := time.Unix(1671122334, 567890000)
	for _, p := range []string{source, file} {
		if err := unix.Setxattr(p, "user.test", []byte{0, 42, 255}, 0); err != nil {
			t.Fatal(err)
		}
		if err := unix.Setxattr(p, "user.empty", []byte{}, 0); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, when, when); err != nil {
			t.Fatal(err)
		}
	}
	got, apiErr := copyEntry(testCtx, source, target)
	if apiErr != nil {
		t.Fatal(apiErr)
	}
	copied := filepath.Join(got, "file")
	assertAttribute(t, copied, accessACL, acl)
	assertAttribute(t, got, defaultACL, defaults)
	for _, p := range []string{got, copied} {
		assertAttribute(t, p, "user.test", []byte{0, 42, 255})
		assertAttribute(t, p, "user.empty", nil)
		st, err := os.Stat(p)
		if err != nil || !st.ModTime().Equal(when) {
			t.Fatalf("mtime for %s: %v %v", p, st, err)
		}
	}
	info, err := os.Stat(copied)
	if err != nil || info.Mode().Perm() != 0o640 {
		t.Fatalf("ACL mode: %v %v", info, err)
	}
}

func TestAccessAndDefaultACLBlockChmod(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "file")
	writeTestFile(t, file, "keep")
	for key, path := range map[string]string{accessACL: file, defaultACL: dir} {
		acl := installTestACL(t, path, key)
		res, err := statPaths(context.Background(), []string{path})
		if err != nil || !res.Stats[0].HasACL || res.Stats[0].ACLUnknown {
			t.Fatalf("stat for %s: %+v %v", key, res, err)
		}
		if _, err := setPermissionsEntry(path, intPtr(0o777)); err == nil || err.Message != msgACLProtected {
			t.Fatalf("permission edit for %s: %v", key, err)
		}
		assertAttribute(t, path, key, acl)
	}
}

func TestACLProbeUnknownIsDistinctFromAbsent(t *testing.T) {
	for _, errno := range []error{unix.EPERM, unix.EIO, unix.ENODATA, unix.ENOTSUP} {
		has, unknown := aclState("test", false, func(string, string, []byte) (int, error) { return 0, errno })
		if has || unknown != (errno == unix.EPERM || errno == unix.EIO) {
			t.Errorf("aclState %v = %v, %v", errno, has, unknown)
		}
	}
}

func TestIncompatibleInheritedACLPreventsReplacement(t *testing.T) {
	forceExdev(t)
	useFakeGio(t, func(context.Context, ...string) error { t.Fatal("Trash before metadata verification"); return nil })
	dir, target := t.TempDir(), t.TempDir()
	source := filepath.Join(dir, "file")
	writeTestFile(t, source, "new")
	old := filepath.Join(target, "file")
	writeTestFile(t, old, "old")
	installTestACL(t, target, defaultACL)
	if _, _, _, err := moveEntryChecked(testCtx, source, target, false, conflictReplace, ""); err == nil || err.Message != msgCopyMetadata {
		t.Fatalf("unexpected transfer result %v", err)
	}
	for p, want := range map[string]string{source: "new", old: "old"} {
		if b, err := os.ReadFile(p); err != nil || string(b) != want {
			t.Fatalf("contents %q %v", b, err)
		}
	}
}

func TestCopyReadOnlyFileWithAttributes(t *testing.T) {
	src := filepath.Join(t.TempDir(), "read-only")
	writeTestFile(t, src, "keep")
	if err := unix.Setxattr(src, "user.tag", []byte("example"), 0); errors.Is(err, unix.ENOTSUP) {
		t.Skip("test filesystem has no user attribute support")
	} else if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(src, 0o400); err != nil {
		t.Fatal(err)
	}
	target, err := copyEntry(testCtx, src, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	assertAttribute(t, target, "user.tag", []byte("example"))
	if st, err := os.Stat(target); err != nil || st.Mode().Perm() != 0o400 {
		t.Fatalf("mode %v %v", st, err)
	}
}
