// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"os"
	"path/filepath"
	"testing"
)

func writeMimeFixture(t *testing.T, dir, globs, aliases string) {
	t.Helper()
	mimeDir := filepath.Join(dir, "mime")
	if err := os.MkdirAll(mimeDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(mimeDir, "globs2"), []byte(globs), 0o644); err != nil {
		t.Fatal(err)
	}
	if aliases != "" {
		if err := os.WriteFile(filepath.Join(mimeDir, "aliases"), []byte(aliases), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestSharedMimeContentTypeUsesGlobsAndWeights(t *testing.T) {
	dir := t.TempDir()
	writeMimeFixture(t, dir, `# generated
50:text/plain:*.txt
50:text/markdown:*.md
10:application/x-sega-pico-rom:*.md
50:text/x-python:*.py:cs
80:text/html:*.html
50:application/xhtml+xml:*.html
50:application/x-compressed-tar:*.tar.gz
50:application/x-makefile:Makefile
`, "")

	cases := map[string]string{
		"notes.txt":      "text/plain",
		"NOTES.TXT":      "text/plain",
		"readme.md":      "text/markdown",
		"script.py":      "text/x-python",
		"SCRIPT.PY":      "",
		"index.html":     "text/html",
		"archive.tar.gz": "application/x-compressed-tar",
		"Makefile":       "application/x-makefile",
		"notes.unknown":  "",
		"":               "",
	}
	for name, want := range cases {
		if got := sharedMimeContentType(name, []string{dir}); got != want {
			t.Errorf("sharedMimeContentType(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestSharedMimeContentTypeResolvesAliases(t *testing.T) {
	dir := t.TempDir()
	writeMimeFixture(t, dir, `50:application/x-old:*.old
50:application/x-older:*.older
`, "application/x-old text/plain\napplication/x-older application/x-old\n")

	if got := sharedMimeContentType("note.old", []string{dir}); got != "text/plain" {
		t.Fatalf("alias = %q, want text/plain", got)
	}
	if got := sharedMimeContentType("note.older", []string{dir}); got != "text/plain" {
		t.Fatalf("chained alias = %q, want text/plain", got)
	}
}

func TestSharedMimeContentTypeFirstDataDirectoryWinsTie(t *testing.T) {
	first := t.TempDir()
	second := t.TempDir()
	writeMimeFixture(t, first, "50:text/plain:*.same\n", "")
	writeMimeFixture(t, second, "50:text/x-other:*.same\n", "")

	if got := sharedMimeContentType("a.same", []string{first, second}); got != "text/plain" {
		t.Fatalf("got %q, want the first directory's text/plain", got)
	}
}

func TestSharedMimeContentTypeFallsBackOnlyWithoutDatabase(t *testing.T) {
	if got := sharedMimeContentType("note.txt", []string{t.TempDir()}); got != "text/plain" {
		t.Fatalf("fallback = %q, want text/plain", got)
	}
	dir := t.TempDir()
	writeMimeFixture(t, dir, "50:text/markdown:*.md\n", "")
	if got := sharedMimeContentType("note.txt", []string{dir}); got != "" {
		t.Fatalf("loaded database returned %q for an unmatched type", got)
	}
}
