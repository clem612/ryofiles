// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"path/filepath"
	"testing"
)

func writeMimeAliases(t *testing.T, dataDir, body string) {
	t.Helper()
	writeCatalogDesktop(t, filepath.Join(dataDir, "mime", "aliases"), body)
}

func TestLoadMimeAliasesPrecedenceAndSanity(t *testing.T) {
	home := t.TempDir()
	user := t.TempDir()
	system := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_DATA_HOME", user)
	t.Setenv("XDG_DATA_DIRS", system)
	writeMimeAliases(t, user, "# user aliases\nvideo/x-matroska video/matroska\naudio/x-old audio/new\nbad line here\nvideo/x-bad\nrelative/one two/three\nvideo/x-cycle video/x-cycle\n")
	writeMimeAliases(t, system, "video/x-matroska video/old-system\naudio/x-old audio/old\nvideo/x-chain video/x-chain-link\nvideo/x-chain-link video/matroska\n")

	aliases := loadMimeAliases()
	if aliases["video/x-matroska"] != "video/matroska" {
		t.Fatalf("alias = %q, want user mapping", aliases["video/x-matroska"])
	}
	if aliases["audio/x-old"] != "audio/new" {
		t.Fatalf("precedence alias = %q, want user override", aliases["audio/x-old"])
	}
	if _, ok := aliases["bad"]; ok {
		t.Fatal("malformed alias line accepted")
	}
	if _, ok := aliases["video/x-bad"]; ok {
		t.Fatal("malformed MIME row accepted")
	}
	if got := canonicalMimeType(" VIDEO/X-MATROSKA ", aliases); got != "video/matroska" {
		t.Fatalf("canonical = %q, want video/matroska", got)
	}
	if got := canonicalMimeType("video/x-chain", aliases); got != "video/matroska" {
		t.Fatalf("chained canonical = %q, want video/matroska", got)
	}
}

func TestDiscoverDesktopMimeAppsResolvesAliases(t *testing.T) {
	home := t.TempDir()
	user := t.TempDir()
	system := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_DATA_HOME", user)
	t.Setenv("XDG_DATA_DIRS", system)
	writeMimeAliases(t, system, "video/x-matroska video/matroska\n")
	apps := filepath.Join(user, "applications")
	writeCatalogDesktop(t, filepath.Join(apps, "mpv.desktop"),
		"[Desktop Entry]\nType=Application\nName=mpv Media Player\nExec=mpv -- %U\nMimeType=video/matroska;\n")
	writeCatalogDesktop(t, filepath.Join(apps, "vlc.desktop"),
		"[Desktop Entry]\nType=Application\nName=VLC media player\nExec=vlc %U\nMimeType=video/x-matroska;\n")
	writeCatalogDesktop(t, filepath.Join(apps, "hidden.desktop"),
		"[Desktop Entry]\nType=Application\nName=Hidden Player\nExec=hidden %U\nNoDisplay=true\nMimeType=video/x-matroska;\n")

	for _, contentType := range []string{"video/matroska", "video/x-matroska"} {
		var got []string
		for _, app := range discoverDesktopMimeApps(contentType, loadMimeAliases()) {
			got = append(got, app.ID)
		}
		if len(got) != 2 || got[0] != "mpv.desktop" || got[1] != "vlc.desktop" {
			t.Fatalf("discover(%q) = %q, want mpv and vlc", contentType, got)
		}
	}
}
