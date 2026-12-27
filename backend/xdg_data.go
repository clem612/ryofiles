// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"os"
	"path/filepath"
)

// xdgDataDirs returns the XDG data search path in precedence order. Relative
// entries are ignored as the base directory spec requires. An unset or empty
// XDG_DATA_HOME falls back to ~/.local/share, and XDG_DATA_DIRS to the spec's
// system defaults.
func xdgDataDirs() []string {
	var dirs []string
	seen := map[string]bool{}
	add := func(dir string) {
		if dir == "" || !filepath.IsAbs(dir) {
			return
		}
		clean := filepath.Clean(dir)
		if seen[clean] {
			return
		}
		seen[clean] = true
		dirs = append(dirs, clean)
	}

	home, _ := os.UserHomeDir()
	dataHome := os.Getenv("XDG_DATA_HOME")
	if dataHome == "" || !filepath.IsAbs(dataHome) {
		dataHome = ""
		if home != "" {
			dataHome = filepath.Join(home, ".local", "share")
		}
	}
	add(dataHome)

	raw := os.Getenv("XDG_DATA_DIRS")
	if raw == "" {
		raw = "/usr/local/share:/usr/share"
	}
	for _, part := range filepath.SplitList(raw) {
		add(part)
	}
	return dirs
}
