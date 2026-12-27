// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"bufio"
	"bytes"
	"io"
	"mime"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
)

// GIO reports every empty file as application/x-zerosize, ignoring its name.
// When the desktop has no handler for that type, resolve the filename against
// shared-mime-info's globs2 and aliases databases, the same files GIO uses for
// non-empty content, to find the handler for the name's extension.
const (
	zeroSizeContentType  = "application/x-zerosize"
	maxMimeDatabaseBytes = 4 << 20
	maxDesktopIDBytes    = 1024
)

func extensionContentType(name string) string {
	return sharedMimeContentType(filepath.Base(name), xdgDataDirs())
}

func sharedMimeContentType(name string, dataDirs []string) string {
	if name == "" || name == "." || name == ".." {
		return ""
	}
	best := ""
	bestWeight := -1
	loadedAny := false
	for _, dir := range dataDirs {
		data, ok := readMimeDatabase(filepath.Join(dir, "mime", "globs2"))
		if !ok {
			continue
		}
		loadedAny = true
		scanner := bufio.NewScanner(bytes.NewReader(data))
		scanner.Buffer(make([]byte, 0, 64*1024), 256*1024)
		for scanner.Scan() {
			weight, mimeType, pattern, flags, ok := parseGlobLine(scanner.Text())
			if !ok {
				continue
			}
			if !globMatches(pattern, name, flags) {
				continue
			}
			if weight > bestWeight {
				bestWeight = weight
				best = mimeType
			}
		}
	}
	if best == "" {
		if loadedAny {
			return ""
		}
		return fallbackExtensionType(name)
	}
	return resolveMimeAlias(best, dataDirs)
}

func readMimeDatabase(file string) ([]byte, bool) {
	handle, err := os.Open(file)
	if err != nil {
		return nil, false
	}
	defer handle.Close()
	data, err := io.ReadAll(io.LimitReader(handle, maxMimeDatabaseBytes+1))
	if err != nil || len(data) > maxMimeDatabaseBytes {
		return nil, false
	}
	return data, true
}

func parseGlobLine(line string) (int, string, string, string, bool) {
	line = strings.TrimSpace(line)
	if line == "" || strings.HasPrefix(line, "#") {
		return 0, "", "", "", false
	}
	parts := strings.SplitN(line, ":", 4)
	if len(parts) < 3 {
		return 0, "", "", "", false
	}
	weight, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, "", "", "", false
	}
	mimeType := strings.TrimSpace(parts[1])
	pattern := parts[2]
	if mimeType == "" || pattern == "" || pattern == "__NOGLOBS__" || strings.Contains(pattern, "/") {
		return 0, "", "", "", false
	}
	flags := ""
	if len(parts) == 4 {
		flags = parts[3]
	}
	return weight, mimeType, pattern, flags, true
}

func globMatches(pattern, name, flags string) bool {
	caseSensitive := false
	for _, flag := range strings.FieldsFunc(flags, func(r rune) bool {
		return r == ',' || r == ' ' || r == '\t'
	}) {
		if flag == "cs" {
			caseSensitive = true
		}
	}
	if !caseSensitive {
		pattern = strings.ToLower(pattern)
		name = strings.ToLower(name)
	}
	matched, err := path.Match(pattern, name)
	return err == nil && matched
}

func resolveMimeAlias(mimeType string, dataDirs []string) string {
	aliases := map[string]string{}
	for _, dir := range dataDirs {
		data, ok := readMimeDatabase(filepath.Join(dir, "mime", "aliases"))
		if !ok {
			continue
		}
		scanner := bufio.NewScanner(bytes.NewReader(data))
		scanner.Buffer(make([]byte, 0, 64*1024), 256*1024)
		for scanner.Scan() {
			fields := strings.Fields(scanner.Text())
			if len(fields) < 2 || strings.HasPrefix(fields[0], "#") {
				continue
			}
			if _, exists := aliases[fields[0]]; !exists {
				aliases[fields[0]] = fields[1]
			}
		}
	}
	seen := map[string]bool{}
	current := mimeType
	for i := 0; i < 8; i++ {
		if seen[current] {
			return current
		}
		seen[current] = true
		next, ok := aliases[current]
		if !ok || next == "" {
			return current
		}
		current = next
	}
	return current
}

func fallbackExtensionType(name string) string {
	ext := strings.ToLower(filepath.Ext(name))
	if ext == "" {
		return ""
	}
	value := mime.TypeByExtension(ext)
	if value == "" {
		return ""
	}
	base, _, err := mime.ParseMediaType(value)
	if err != nil {
		return ""
	}
	return base
}
