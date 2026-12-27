// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"golang.org/x/sys/unix"
)

const (
	maxMimeAppsBytes = 512 * 1024
	mimeAppsSection  = "Default Applications"
)

// userMimeAppsPath returns the user's mimeapps.list, following the XDG base
// directory rules. Relative locations are ignored, as the spec requires.
func userMimeAppsPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return "", errors.New("no home directory")
	}
	configHome := os.Getenv("XDG_CONFIG_HOME")
	if configHome == "" || !filepath.IsAbs(configHome) {
		configHome = filepath.Join(home, ".config")
	}
	return filepath.Join(filepath.Clean(configHome), "mimeapps.list"), nil
}

// readMimeAppsFile reads the small user override file without following
// links. Missing files are an empty valid list; anything else unusual is
// refused so an edit never replaces or follows a planted file.
func readMimeAppsFile(path string) (data []byte, mode os.FileMode, exists bool, err error) {
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, 0o600, false, nil
	}
	if err != nil {
		return nil, 0, false, err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() || info.Size() > maxMimeAppsBytes {
		return nil, 0, false, errors.New("mimeapps.list is not a bounded regular file")
	}
	file, err := os.OpenFile(path, os.O_RDONLY|unix.O_NOFOLLOW|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, 0, false, err
	}
	defer file.Close()
	openInfo, err := file.Stat()
	if err != nil || !openInfo.Mode().IsRegular() {
		return nil, 0, false, errors.New("mimeapps.list changed while reading")
	}
	data, err = io.ReadAll(io.LimitReader(file, maxMimeAppsBytes+1))
	if err != nil {
		return nil, 0, false, err
	}
	if len(data) > maxMimeAppsBytes || !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 {
		return nil, 0, false, errors.New("mimeapps.list is invalid")
	}
	return data, info.Mode().Perm(), true, nil
}

func splitMimeAppsLines(data []byte) []string {
	if len(data) == 0 {
		return nil
	}
	lines := strings.Split(string(data), "\n")
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	for i := range lines {
		lines[i] = strings.TrimSuffix(lines[i], "\r")
	}
	return lines
}

func mimeAppsSectionName(line string) (string, bool) {
	trimmed := strings.TrimSpace(line)
	if strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]") {
		return trimmed[1 : len(trimmed)-1], true
	}
	return "", false
}

func mimeAppsKeyValue(line string) (key, value string, ok bool) {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" || strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, ";") {
		return "", "", false
	}
	key, value, found := strings.Cut(trimmed, "=")
	if !found {
		return "", "", false
	}
	return strings.TrimSpace(key), strings.TrimSpace(value), true
}

func mimeAppsKeyMatches(key, contentType string, aliases map[string]string) bool {
	return canonicalMimeType(key, aliases) == canonicalMimeType(contentType, aliases)
}

// hasUserMimeDefault reports an explicit user override for the MIME type.
// It is only informational; the effective default still comes from GIO.
func hasUserMimeDefault(contentType string) bool {
	path, err := userMimeAppsPath()
	if err != nil {
		return false
	}
	data, _, exists, err := readMimeAppsFile(path)
	if err != nil || !exists {
		return false
	}
	aliases := loadMimeAliases()
	section := ""
	for _, line := range splitMimeAppsLines(data) {
		if name, ok := mimeAppsSectionName(line); ok {
			section = name
			continue
		}
		if section != mimeAppsSection {
			continue
		}
		key, value, ok := mimeAppsKeyValue(line)
		if ok && value != "" && mimeAppsKeyMatches(key, contentType, aliases) {
			return true
		}
	}
	return false
}

// setUserMimeDefault updates only contentType's entry in the user's
// mimeapps.list, preserving unrelated sections, keys, comments and order.
// An empty desktopID removes the user override for that type.
func setUserMimeDefault(contentType, desktopID string) error {
	path, err := userMimeAppsPath()
	if err != nil {
		return err
	}
	data, mode, exists, err := readMimeAppsFile(path)
	if err != nil {
		return err
	}
	oldLines := splitMimeAppsLines(data)
	aliases := loadMimeAliases()
	lines := make([]string, 0, len(oldLines)+2)
	section := ""
	foundSection := false
	inserted := false
	changed := false
	for _, line := range oldLines {
		if name, ok := mimeAppsSectionName(line); ok {
			if section == mimeAppsSection && !inserted {
				if desktopID != "" {
					lines = append(lines, contentType+"="+desktopID)
					inserted = true
					changed = true
				}
			}
			section = name
			if name == mimeAppsSection {
				foundSection = true
			}
			lines = append(lines, line)
			continue
		}
		if section == mimeAppsSection {
			if key, _, ok := mimeAppsKeyValue(line); ok && mimeAppsKeyMatches(key, contentType, aliases) {
				if !inserted && desktopID != "" {
					lines = append(lines, contentType+"="+desktopID)
					inserted = true
				}
				changed = true
				continue
			}
		}
		lines = append(lines, line)
	}
	if section == mimeAppsSection && !inserted && desktopID != "" {
		lines = append(lines, contentType+"="+desktopID)
		inserted = true
		changed = true
	}
	if !foundSection && desktopID != "" {
		if len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) != "" {
			lines = append(lines, "")
		}
		lines = append(lines, "["+mimeAppsSection+"]", contentType+"="+desktopID)
		changed = true
	}
	if !changed {
		return nil
	}
	content := strings.Join(lines, "\n")
	if content != "" {
		content += "\n"
	}
	if exists && content == string(data) {
		return nil
	}
	if mode == 0 {
		mode = 0o600
	}
	return writeMimeAppsAtomic(path, []byte(content), mode)
}

func writeMimeAppsAtomic(path string, data []byte, mode os.FileMode) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	if info, err := os.Lstat(path); err == nil {
		if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
			return errors.New("mimeapps.list is not a regular file")
		}
		mode = info.Mode().Perm()
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".mimeapps.list-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if err := tmp.Chmod(mode); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		return err
	}
	if folder, err := os.Open(dir); err == nil {
		_ = folder.Sync()
		_ = folder.Close()
	}
	return nil
}
