// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"path/filepath"
	"reflect"
	"testing"
)

func TestXDGDataDirsIgnoresRelativeEntries(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_DATA_HOME", "relative")
	t.Setenv("XDG_DATA_DIRS", "/opt/share:relative::/usr/share:/opt/share")

	got := xdgDataDirs()
	want := []string{
		filepath.Join(home, ".local", "share"),
		"/opt/share",
		"/usr/share",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("xdgDataDirs() = %q, want %q", got, want)
	}
}

func TestXDGDataDirsDefaults(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", "/tmp/ryofiles-xdg-data")
	t.Setenv("XDG_DATA_DIRS", "")

	got := xdgDataDirs()
	want := []string{
		"/tmp/ryofiles-xdg-data",
		"/usr/local/share",
		"/usr/share",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("xdgDataDirs() = %q, want %q", got, want)
	}
}
