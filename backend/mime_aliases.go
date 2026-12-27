// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"bufio"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"golang.org/x/sys/unix"
)

const (
	maxMimeAliasBytes = 256 * 1024
	maxMimeAliases    = 2048
	maxMimeAliasDepth = 8
)

// loadMimeAliases reads the shared-mime-info alias tables from the XDG data
// directories. Earlier directories win, matching XDG precedence. Missing or
// malformed files are ignored so discovery still works on minimal systems.
func loadMimeAliases() map[string]string {
	aliases := make(map[string]string)
	for _, dataDir := range xdgDataDirs() {
		path := filepath.Join(dataDir, "mime", "aliases")
		data, ok := readMimeAliasFile(path)
		if !ok {
			continue
		}
		parseMimeAliases(data, aliases)
		if len(aliases) >= maxMimeAliases {
			break
		}
	}
	return aliases
}

func readMimeAliasFile(path string) ([]byte, bool) {
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxMimeAliasBytes {
		return nil, false
	}
	file, err := os.OpenFile(path, os.O_RDONLY|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, false
	}
	defer file.Close()
	openInfo, err := file.Stat()
	if err != nil || !openInfo.Mode().IsRegular() {
		return nil, false
	}
	data, err := io.ReadAll(io.LimitReader(file, maxMimeAliasBytes+1))
	if err != nil || len(data) > maxMimeAliasBytes || !utf8.Valid(data) {
		return nil, false
	}
	return data, true
}

// parseMimeAliases reads lines of "alias canonical". The first mapping for an
// alias wins; invalid entries are skipped.
func parseMimeAliases(data []byte, out map[string]string) {
	scanner := bufio.NewScanner(bytes.NewReader(data))
	scanner.Buffer(make([]byte, 0, 4096), maxDesktopValueBytes*2)
	for scanner.Scan() {
		line := strings.TrimSpace(strings.TrimSuffix(scanner.Text(), "\r"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) != 2 {
			continue
		}
		alias := strings.ToLower(fields[0])
		canonical := strings.ToLower(fields[1])
		if !validMimeTypeName(alias) || !validMimeTypeName(canonical) || alias == canonical {
			continue
		}
		if _, exists := out[alias]; exists {
			continue
		}
		if len(out) >= maxMimeAliases {
			return
		}
		out[alias] = canonical
	}
}

func validMimeTypeName(value string) bool {
	if value == "" || len(value) > maxDesktopValueBytes {
		return false
	}
	slash := strings.IndexByte(value, '/')
	if slash <= 0 || slash != strings.LastIndexByte(value, '/') || slash == len(value)-1 {
		return false
	}
	for i := 0; i < len(value); i++ {
		c := value[i]
		switch {
		case c >= 'a' && c <= 'z', c >= '0' && c <= '9':
		case c == '.', c == '+', c == '-', c == '_':
		case c == '/' && i == slash:
		default:
			return false
		}
	}
	// The type and subtype must start with a letter or digit, so dot-only
	// fragments such as "../bad" do not slip through as MIME names.
	for _, part := range []string{value[:slash], value[slash+1:]} {
		first := part[0]
		if (first < 'a' || first > 'z') && (first < '0' || first > '9') {
			return false
		}
	}
	return true
}

// canonicalMimeType follows aliases to the shared name. Chains are bounded.
func canonicalMimeType(mimeType string, aliases map[string]string) string {
	current := strings.ToLower(strings.TrimSpace(mimeType))
	for i := 0; i < maxMimeAliasDepth; i++ {
		next, ok := aliases[current]
		if !ok || next == current {
			break
		}
		current = next
	}
	return current
}
