// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSetUserMimeDefaultPreservesUnrelatedEntries(t *testing.T) {
	home := setupOpenFixture(t, "50:text/plain:*.txt\n")
	path, err := userMimeAppsPath()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	initial := "# keep this comment\n[Default Applications]\ntext/html=firefox.desktop;\nvideo/mp4=mpv.desktop;\n[Added Associations]\ntext/plain=vim.desktop;\n"
	if err := os.WriteFile(path, []byte(initial), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatal(err)
	}
	if hasUserMimeDefault("text/plain") {
		t.Fatal("text/plain should not be overridden yet")
	}
	if err := setUserMimeDefault("text/plain", "writer.desktop"); err != nil {
		t.Fatalf("set default failed: %v", err)
	}
	wantSet := "# keep this comment\n[Default Applications]\ntext/html=firefox.desktop;\nvideo/mp4=mpv.desktop;\ntext/plain=writer.desktop\n[Added Associations]\ntext/plain=vim.desktop;\n"
	assertFileText(t, path, wantSet)
	if !hasUserMimeDefault("text/plain") {
		t.Fatal("text/plain override was not detected")
	}
	if hasUserMimeDefault("image/png") {
		t.Fatal("unrelated image/png must not be marked overridden")
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o644 {
		t.Fatalf("mode = %v, %v; want 0644", info.Mode().Perm(), err)
	}
	if err := setUserMimeDefault("text/plain", "vim.desktop"); err != nil {
		t.Fatalf("replace default failed: %v", err)
	}
	wantReplace := "# keep this comment\n[Default Applications]\ntext/html=firefox.desktop;\nvideo/mp4=mpv.desktop;\ntext/plain=vim.desktop\n[Added Associations]\ntext/plain=vim.desktop;\n"
	assertFileText(t, path, wantReplace)
	if err := setUserMimeDefault("text/plain", ""); err != nil {
		t.Fatalf("clear default failed: %v", err)
	}
	wantClear := "# keep this comment\n[Default Applications]\ntext/html=firefox.desktop;\nvideo/mp4=mpv.desktop;\n[Added Associations]\ntext/plain=vim.desktop;\n"
	assertFileText(t, path, wantClear)
	if hasUserMimeDefault("text/plain") {
		t.Fatal("text/plain override remained after clear")
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := setUserMimeDefault("text/plain", ""); err != nil {
		t.Fatalf("clear missing file failed: %v", err)
	}
	if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("clearing created mimeapps.list: %v", err)
	}
	_ = home
}

func TestSetUserMimeDefaultCreatesSectionAndMatchesAliases(t *testing.T) {
	setupOpenFixture(t, "50:text/plain:*.txt\n")
	dataHome := os.Getenv("XDG_DATA_HOME")
	writeMimeAliases(t, dataHome, "text/x-probe text/plain\nvideo/x-matroska video/matroska\n")
	path, err := userMimeAppsPath()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("[Added Associations]\ntext/plain=editor.desktop;\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := setUserMimeDefault("video/matroska", "vlc.desktop"); err != nil {
		t.Fatalf("set new section failed: %v", err)
	}
	wantNew := "[Added Associations]\ntext/plain=editor.desktop;\n\n[Default Applications]\nvideo/matroska=vlc.desktop\n"
	assertFileText(t, path, wantNew)

	aliasFile := "[Default Applications]\ntext/x-probe=writer.desktop\nvideo/mp4=mpv.desktop\n"
	if err := os.WriteFile(path, []byte(aliasFile), 0o600); err != nil {
		t.Fatal(err)
	}
	if !hasUserMimeDefault("text/plain") {
		t.Fatal("alias entry was not recognized as the same type")
	}
	if err := setUserMimeDefault("text/plain", "vim.desktop"); err != nil {
		t.Fatalf("replace alias default failed: %v", err)
	}
	wantAlias := "[Default Applications]\ntext/plain=vim.desktop\nvideo/mp4=mpv.desktop\n"
	assertFileText(t, path, wantAlias)
	if hasUserMimeDefault("text/x-probe") == false {
		t.Fatal("canonical entry must still override the alias")
	}
	if hasUserMimeDefault("image/png") {
		t.Fatal("unrelated image/png must not be marked overridden")
	}
}

func TestSetUserMimeDefaultRefusesSymlinkAndBadFile(t *testing.T) {
	home := setupOpenFixture(t, "50:text/plain:*.txt\n")
	configDir := filepath.Join(home, ".config")
	if err := os.MkdirAll(configDir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(configDir, "mimeapps.list")
	victim := filepath.Join(home, "victim.txt")
	if err := os.WriteFile(victim, []byte("keep me\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(victim, path); err != nil {
		t.Fatal(err)
	}
	if err := setUserMimeDefault("text/plain", "vim.desktop"); err == nil {
		t.Fatal("symlinked mimeapps.list was accepted")
	}
	assertFileText(t, victim, "keep me\n")
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(path, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := setUserMimeDefault("text/plain", "vim.desktop"); err == nil {
		t.Fatal("directory mimeapps.list was accepted")
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("[Default Applications]\ntext/plain=\xff\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := setUserMimeDefault("text/plain", "vim.desktop"); err == nil {
		t.Fatal("invalid UTF-8 mimeapps.list was accepted")
	}
}

func assertFileText(t *testing.T, path, want string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != want {
		t.Fatalf("file content = %q, want %q", data, want)
	}
	if strings.Contains(string(data), "\r") {
		t.Fatalf("mimeapps.list gained CR characters: %q", data)
	}
}
