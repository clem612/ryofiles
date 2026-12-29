// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"golang.org/x/sys/unix"
)

// startPath picks the folder the app opens with when there is no saved
// session. Home is the cold-start folder: it always exists, so a fresh
// install never starts on a failed listing (OB-031), and a machine without
// ~/Documents no longer needs a desktop-specific fallback chain.
func startPath() (string, *APIError) {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return "", apiError(errNoHome, msgNoHome)
	}
	if !utf8.ValidString(home) {
		return "", apiError(errBadPath, msgUnsupportedName)
	}
	return home, nil
}

// startFolders are the folders the window has a place for, under the names this
// person's system gives them and by the home the window knows.
func startFolders(home string) map[string]string {
	data := readUserDirs(home)
	folders := map[string]string{}
	for key, usual := range map[string]string{"DESKTOP": "Desktop", "DOCUMENTS": "Documents", "DOWNLOAD": "Downloads",
		"MUSIC": "Music", "PICTURES": "Pictures", "VIDEOS": "Videos"} {
		folders[usual] = userFolderIn(home, data, key, usual)
	}
	return folders
}

const userDirsLimit = 1 << 20

// Read once per request. A link to a regular configuration file is fine.
// A pipe must not hold up startup, even if the path changes after Stat.
func readUserDirs(home string) string {
	if !filepath.IsAbs(home) {
		return ""
	}
	config := os.Getenv("XDG_CONFIG_HOME")
	if !filepath.IsAbs(config) {
		config = filepath.Join(home, ".config")
	}
	path := filepath.Join(config, "user-dirs.dirs")
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() >= userDirsLimit {
		return ""
	}
	file, err := os.OpenFile(path, os.O_RDONLY|unix.O_NONBLOCK|unix.O_NOCTTY, 0)
	if err != nil {
		return ""
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil || !opened.Mode().IsRegular() || !os.SameFile(info, opened) || opened.Size() >= userDirsLimit {
		return ""
	}
	// The file may grow while it is being read. Never use a partial path.
	data, err := io.ReadAll(io.LimitReader(file, userDirsLimit))
	if err != nil || len(data) >= userDirsLimit {
		return ""
	}
	return string(data)
}

func userFolderIn(home, data, key, usual string) string {
	prefix := "XDG_" + key + "_DIR="
	for line := range strings.SplitSeq(data, "\n") {
		value, ok := strings.CutPrefix(strings.TrimSpace(line), prefix)
		if !ok {
			continue
		}
		// Only the literal prefix expands. An escaped dollar sign is a name.
		value, quoted := strings.CutPrefix(value, "\"")
		if !strings.HasPrefix(value, "$HOME/") && !filepath.IsAbs(value) {
			continue
		}
		if quoted {
			value = quotedFolder(value)
		}
		if !utf8.ValidString(value) || strings.ContainsRune(value, 0) {
			continue
		}
		if rest, found := strings.CutPrefix(value, "$HOME/"); found {
			value = filepath.Join(home, rest)
		}
		if filepath.IsAbs(value) && filepath.Clean(value) != filepath.Clean(home) {
			return filepath.Clean(value)
		}
	}
	return filepath.Join(home, usual)
}

// quotedFolder reads up to the first unescaped closing quote. The desktop
// writes shell-quoted names, but the file is data and is never evaluated.
func quotedFolder(value string) string {
	var name strings.Builder
	for i := 0; i < len(value) && value[i] != '"'; i++ {
		if value[i] == '\\' && i+1 < len(value) {
			switch value[i+1] {
			case '"', '\\', '$', '`':
				i++
			}
		}
		name.WriteByte(value[i])
	}
	return name.String()
}
