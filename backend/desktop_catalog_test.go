// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

func writeCatalogDesktop(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func desktopEntryText(name, exec string) string {
	return "[Desktop Entry]\nType=Application\nName=" + name + "\nExec=" + exec + "\n"
}

func TestParseDesktopEntry(t *testing.T) {
	entry, ok := parseDesktopEntry([]byte(`# comment
[Desktop Entry]
Type=Application
Name=Notes\sEditor
Name[de]=Notizen
GenericName=Text Editor
Keywords=write;notes\;draft;write;two\swords;slash\\here;
Exec=notes --new %F
Hidden=false
NoDisplay=true

[Desktop Action new]
Name=Ignored
Exec=false
`))
	if !ok {
		t.Fatal("valid desktop entry was rejected")
	}
	if entry.Type != "Application" || entry.Name != "Notes Editor" || entry.GenericName != "Text Editor" {
		t.Fatalf("entry = %+v", entry)
	}
	wantKeywords := []string{"write", "notes;draft", "two words", `slash\here`}
	if len(entry.Keywords) != len(wantKeywords) {
		t.Fatalf("keywords = %q, want %q", entry.Keywords, wantKeywords)
	}
	for i := range wantKeywords {
		if entry.Keywords[i] != wantKeywords[i] {
			t.Fatalf("keywords = %q, want %q", entry.Keywords, wantKeywords)
		}
	}
	if entry.Exec != "notes --new %F" || entry.Hidden || !entry.NoDisplay {
		t.Fatalf("entry fields = %+v", entry)
	}

	for _, bad := range []string{
		"",
		"[Desktop Entry]\nType=Link\nName=Link\nExec=true\n",
		"[Desktop Entry]\nType=Application\nExec=true\n",
		"[Desktop Entry]\nType=Application\nName=No Command\n",
		"\xff[Desktop Entry]\nType=Application\nName=Bad\nExec=true\n",
	} {
		if _, ok := parseDesktopEntry([]byte(bad)); ok {
			t.Errorf("accepted malformed desktop entry %q", bad)
		}
	}
}

func TestParseDesktopEntryKeepsOnlyDeclaredMimeTypes(t *testing.T) {
	entry, ok := parseDesktopEntry([]byte("[Desktop Entry]\nType=Application\nName=Valen\nExec=valen %U\nCategories=AudioVideo;Audio;Player;\nMimeType=x-scheme-handler/valen;\n"))
	if !ok {
		t.Fatal("valid desktop entry was rejected")
	}
	if len(entry.MimeTypes) != 1 || entry.MimeTypes[0] != "x-scheme-handler/valen" {
		t.Fatalf("MimeTypes = %q, want only the declared scheme handler", entry.MimeTypes)
	}
	if entry.handlesMimeType("video/mp4", nil) {
		t.Fatal("a category-only music app declared video/mp4")
	}
}

func TestParseDesktopEntryBoundsText(t *testing.T) {
	long := strings.Repeat("a", maxDesktopValueBytes+40)
	entry, ok := parseDesktopEntry([]byte("[Desktop Entry]\nType=Application\nName=" + long + "\nGenericName=line\x00break\nExec=true\n"))
	if !ok {
		t.Fatal("bounded entry was rejected")
	}
	if len(entry.Name) != maxDesktopValueBytes {
		t.Fatalf("name bytes = %d, want %d", len(entry.Name), maxDesktopValueBytes)
	}
	if strings.ContainsAny(entry.GenericName, "\n\x00") {
		t.Fatalf("control characters survived: %q", entry.GenericName)
	}
}

func TestParseDesktopEntryFileRejectsFIFOWithoutOpeningIt(t *testing.T) {
	fifo := filepath.Join(t.TempDir(), "blocked.desktop")
	if err := unix.Mkfifo(fifo, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, ok := parseDesktopEntryFile(fifo); ok {
		t.Fatal("FIFO was parsed as a desktop entry")
	}
}

func TestListDesktopAppsPrecedenceFilteringAndOrder(t *testing.T) {
	home := t.TempDir()
	user := t.TempDir()
	system := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_DATA_HOME", user)
	t.Setenv("XDG_DATA_DIRS", system)

	apps := filepath.Join(user, "applications")
	writeCatalogDesktop(t, filepath.Join(apps, "zeta.desktop"),
		"[Desktop Entry]\nType=Application\nName=Zeta\nGenericName=Zeta Editor\nKeywords=z;last;\nExec=zeta --flag %F\n")
	writeCatalogDesktop(t, filepath.Join(apps, "alpha.desktop"), desktopEntryText("alpha", "alpha"))
	writeCatalogDesktop(t, filepath.Join(apps, "hidden.desktop"),
		"[Desktop Entry]\nType=Application\nName=Hidden\nExec=hidden\nHidden=true\n")
	writeCatalogDesktop(t, filepath.Join(apps, "nodisplay.desktop"),
		"[Desktop Entry]\nType=Application\nName=No Display\nExec=nodisplay\nNoDisplay=true\n")
	writeCatalogDesktop(t, filepath.Join(apps, "vendor", "tool.desktop"), desktopEntryText("Vendor Tool", "vendor-tool"))
	writeCatalogDesktop(t, filepath.Join(apps, "beta.desktop"), desktopEntryText("Beta", "zeta --flag %F"))
	writeCatalogDesktop(t, filepath.Join(apps, "zzeta-copy.desktop"), desktopEntryText("Zeta", "zeta --flag %F"))
	writeCatalogDesktop(t, filepath.Join(apps, "link.desktop"),
		"[Desktop Entry]\nType=Link\nName=Link\nExec=true\n")
	writeCatalogDesktop(t, filepath.Join(apps, "nameless.desktop"),
		"[Desktop Entry]\nType=Application\nExec=true\n")
	if err := os.WriteFile(filepath.Join(apps, "readme.txt"), []byte("not a desktop file\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	sysApps := filepath.Join(system, "applications")
	writeCatalogDesktop(t, filepath.Join(sysApps, "alpha.desktop"), desktopEntryText("Shadow Alpha", "shadow"))
	writeCatalogDesktop(t, filepath.Join(sysApps, "hidden.desktop"), desktopEntryText("Shadow Hidden", "shadow"))
	writeCatalogDesktop(t, filepath.Join(sysApps, "gamma.desktop"), desktopEntryText("Gamma", "gamma"))

	real := filepath.Join(t.TempDir(), "real.desktop")
	writeCatalogDesktop(t, real, desktopEntryText("Linked", "linked"))
	if err := os.Symlink(real, filepath.Join(apps, "linked.desktop")); err != nil {
		t.Fatal(err)
	}

	result := listDesktopApps()
	var got []string
	for _, app := range result.Apps {
		got = append(got, app.ID)
	}
	want := []string{
		"alpha.desktop",
		"beta.desktop",
		"gamma.desktop",
		"linked.desktop",
		"vendor-tool.desktop",
		"zeta.desktop",
	}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("apps = %q, want %q", got, want)
	}
	var zeta DesktopApp
	for _, app := range result.Apps {
		if app.ID == "zeta.desktop" {
			zeta = app
		}
		if app.ID == "alpha.desktop" && app.Name != "alpha" {
			t.Fatalf("alpha name = %q, want user entry from precedence", app.Name)
		}
		if app.ID == "beta.desktop" && app.Name != "Beta" {
			t.Fatalf("duplicate command app = %+v, want retained", app)
		}
	}
	if zeta.Name != "Zeta" || zeta.GenericName != "Zeta Editor" || zeta.Command != "zeta --flag %F" {
		t.Fatalf("zeta = %+v", zeta)
	}
	if len(zeta.Keywords) != 2 || zeta.Keywords[0] != "z" || zeta.Keywords[1] != "last" {
		t.Fatalf("zeta keywords = %q", zeta.Keywords)
	}
}

func TestDesktopAppByIDHandlesNoDisplayAndHidden(t *testing.T) {
	home := t.TempDir()
	user := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_DATA_HOME", user)
	t.Setenv("XDG_DATA_DIRS", filepath.Join(user, "system"))
	apps := filepath.Join(user, "applications")
	writeCatalogDesktop(t, filepath.Join(apps, "handler.desktop"),
		"[Desktop Entry]\nType=Application\nName=Quiet Handler\nExec=quiet\nNoDisplay=true\n")
	writeCatalogDesktop(t, filepath.Join(apps, "gone.desktop"),
		"[Desktop Entry]\nType=Application\nName=Gone\nExec=gone\nHidden=true\n")
	writeCatalogDesktop(t, filepath.Join(apps, "nested", "tool.desktop"), desktopEntryText("Nested Tool", "nested"))

	if app, ok := desktopAppByID("handler.desktop"); !ok || app.Name != "Quiet Handler" {
		t.Fatalf("NoDisplay handler = %+v, %v; want resolved", app, ok)
	}
	if _, ok := desktopAppByID("gone.desktop"); ok {
		t.Fatal("Hidden entry resolved as an app")
	}
	if app, ok := desktopAppByID("nested-tool.desktop"); !ok || app.Name != "Nested Tool" {
		t.Fatalf("nested app = %+v, %v", app, ok)
	}
	if _, ok := desktopAppByID("missing.desktop"); ok {
		t.Fatal("missing desktop file resolved")
	}
}
