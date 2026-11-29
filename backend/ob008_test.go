package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestUnsafeToOpenReturnsResolvedPath(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	real := filepath.Join(home, "notes.txt")
	if err := os.WriteFile(real, []byte("plain text"), 0o600); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(home, "alias.txt")
	if err := os.Symlink(real, alias); err != nil {
		t.Fatal(err)
	}

	resolved, unsafe := unsafeToOpen(alias)
	if unsafe {
		t.Fatal("harmless symlink was refused")
	}
	if resolved != real {
		t.Fatalf("resolved = %q, want %q", resolved, real)
	}
}

func TestUnsafeToOpenCatchesSymlinkToDesktop(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	desktop := filepath.Join(home, "payload.desktop")
	payload := "[Desktop Entry]\nExec=something\n"
	if err := os.WriteFile(desktop, []byte(payload), 0o600); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(home, "harmless.txt")
	if err := os.Symlink(desktop, alias); err != nil {
		t.Fatal(err)
	}

	_, unsafe := unsafeToOpen(alias)
	if !unsafe {
		t.Fatal("symlink to desktop entry was accepted")
	}
	if apiErr := openEntry(testCtx, alias); apiErr == nil || apiErr.Code != errUnsafeFile {
		t.Fatalf("open expected unsafe_file, got %+v", apiErr)
	}
}

func TestUnsafeToOpenCatchesRenamedDesktopPayload(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	renamed := filepath.Join(home, "payload.txt")
	payload := "[Desktop Entry]\nExec=something\n"
	if err := os.WriteFile(renamed, []byte(payload), 0o600); err != nil {
		t.Fatal(err)
	}

	_, unsafe := unsafeToOpen(renamed)
	if !unsafe {
		t.Fatal("renamed desktop payload was accepted")
	}
}

func TestUnsafeToOpenAcceptsPlainText(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	plain := filepath.Join(home, "notes.txt")
	if err := os.WriteFile(plain, []byte("just notes"), 0o600); err != nil {
		t.Fatal(err)
	}

	_, unsafe := unsafeToOpen(plain)
	if unsafe {
		t.Fatal("plain text was refused")
	}
}
