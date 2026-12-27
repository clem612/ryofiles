// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"bufio"
	"bytes"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/sys/unix"
)

const (
	maxDesktopEntryBytes   = 256 * 1024
	maxDesktopApps         = 2000
	maxDesktopValueBytes   = 256
	maxDesktopCommandBytes = 512
	maxDesktopKeywords     = 32
	maxDesktopListWords    = 512
	maxDesktopMimeTypes    = 256
)

// DesktopApp is one installed application from the XDG application
// directories. The frontend searches name, generic name, keywords and command
// and launches by ID, never by the command text.
type DesktopApp struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	GenericName string   `json:"genericName,omitempty"`
	Keywords    []string `json:"keywords,omitempty"`
	Command     string   `json:"command,omitempty"`
}

// DesktopAppsResult is the reply to openWithApps.
type DesktopAppsResult struct {
	Apps []DesktopApp `json:"apps"`
}

type desktopEntry struct {
	Type        string
	Name        string
	GenericName string
	Keywords    []string
	MimeTypes   []string
	Exec        string
	Hidden      bool
	NoDisplay   bool
}

// parseDesktopEntryFile reads one bounded desktop entry. Symlinks are allowed
// because system application directories use them, but the opened file must
// be a regular file no larger than maxDesktopEntryBytes. The stat before the
// open and O_NONBLOCK keep a FIFO from blocking the scan.
func parseDesktopEntryFile(path string) (desktopEntry, bool) {
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxDesktopEntryBytes {
		return desktopEntry{}, false
	}
	file, err := os.OpenFile(path, os.O_RDONLY|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
	if err != nil {
		return desktopEntry{}, false
	}
	defer file.Close()
	openInfo, err := file.Stat()
	if err != nil || !openInfo.Mode().IsRegular() {
		return desktopEntry{}, false
	}
	data, err := io.ReadAll(io.LimitReader(file, maxDesktopEntryBytes+1))
	if err != nil || len(data) > maxDesktopEntryBytes || !utf8.Valid(data) {
		return desktopEntry{}, false
	}
	return parseDesktopEntry(data)
}

// parseDesktopEntry reads only the [Desktop Entry] group. Localized keys are
// ignored so the plain Name and GenericName are used consistently.
func parseDesktopEntry(data []byte) (desktopEntry, bool) {
	var entry desktopEntry
	inEntry := false
	scanner := bufio.NewScanner(bytes.NewReader(data))
	scanner.Buffer(make([]byte, 0, 4096), maxDesktopEntryBytes)
	for scanner.Scan() {
		line := strings.TrimSuffix(scanner.Text(), "\r")
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if strings.HasPrefix(trimmed, "[") {
			inEntry = trimmed == "[Desktop Entry]"
			continue
		}
		if !inEntry {
			continue
		}
		key, value, ok := strings.Cut(trimmed, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if strings.Contains(key, "[") {
			continue
		}
		switch key {
		case "Type":
			entry.Type = value
		case "Name":
			entry.Name = cleanDesktopText(value, maxDesktopValueBytes)
		case "GenericName":
			entry.GenericName = cleanDesktopText(value, maxDesktopValueBytes)
		case "Keywords":
			entry.Keywords = parseDesktopKeywords(value)
		case "Exec":
			entry.Exec = cleanDesktopText(value, maxDesktopCommandBytes)
		case "Hidden":
			entry.Hidden = strings.EqualFold(value, "true")
		case "NoDisplay":
			entry.NoDisplay = strings.EqualFold(value, "true")
		case "MimeType":
			desktopListWords(value, func(word string) {
				mimeType := strings.ToLower(word)
				if len(entry.MimeTypes) < maxDesktopMimeTypes && strings.Contains(mimeType, "/") {
					entry.MimeTypes = append(entry.MimeTypes, mimeType)
				}
			})
		}
	}
	if scanner.Err() != nil || entry.Type != "Application" || entry.Name == "" || entry.Exec == "" {
		return desktopEntry{}, false
	}
	return entry, true
}

// desktopListWords visits the bounded semicolon-separated words of a desktop
// entry list. Escapes are decoded by cleanDesktopText, matching Keywords.
func desktopListWords(value string, visit func(string)) {
	var current strings.Builder
	count := 0
	flush := func() {
		word := cleanDesktopText(current.String(), maxDesktopValueBytes)
		current.Reset()
		if word == "" || count >= maxDesktopListWords {
			return
		}
		count++
		visit(word)
	}
	for i := 0; i < len(value); i++ {
		ch := value[i]
		if ch == '\\' && i+1 < len(value) {
			current.WriteByte(ch)
			current.WriteByte(value[i+1])
			i++
			continue
		}
		if ch == ';' {
			flush()
			continue
		}
		current.WriteByte(ch)
	}
	flush()
}

// cleanDesktopText applies the desktop entry string escapes, drops control
// characters that would break single-line labels, and bounds the result.
func cleanDesktopText(value string, limit int) string {
	var out strings.Builder
	for i := 0; i < len(value); i++ {
		ch := value[i]
		if ch == '\\' && i+1 < len(value) {
			i++
			switch value[i] {
			case 's':
				out.WriteByte(' ')
			case 'n', 't', 'r':
				out.WriteByte(' ')
			case '\\':
				out.WriteByte('\\')
			case ';':
				out.WriteByte(';')
			default:
				out.WriteByte('\\')
				out.WriteByte(value[i])
			}
			continue
		}
		out.WriteByte(ch)
	}
	raw := out.String()
	if !utf8.ValidString(raw) {
		return ""
	}
	cleaned := strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, raw)
	cleaned = strings.TrimSpace(cleaned)
	if len(cleaned) > limit {
		cleaned = strings.TrimSpace(trimNameBytes(cleaned, limit))
	}
	return cleaned
}

func parseDesktopKeywords(value string) []string {
	var out []string
	var current strings.Builder
	flush := func() {
		word := cleanDesktopText(current.String(), maxDesktopValueBytes)
		current.Reset()
		if word == "" {
			return
		}
		for _, existing := range out {
			if existing == word {
				return
			}
		}
		if len(out) < maxDesktopKeywords {
			out = append(out, word)
		}
	}
	for i := 0; i < len(value); i++ {
		ch := value[i]
		if ch == '\\' && i+1 < len(value) {
			// Keep the escape pair so the separator scan skips a literal
			// semicolon; cleanDesktopText decodes it when the word is flushed.
			current.WriteByte(ch)
			current.WriteByte(value[i+1])
			i++
			continue
		}
		if ch == ';' {
			flush()
			continue
		}
		current.WriteByte(ch)
	}
	flush()
	return out
}

// listDesktopApps scans the XDG application directories in precedence order.
// The first file for a desktop ID wins, matching the desktop entry spec.
func listDesktopApps() DesktopAppsResult {
	apps := make([]DesktopApp, 0)
	seenIDs := map[string]bool{}
	entries := 0
	for _, dataDir := range xdgDataDirs() {
		appsDir := filepath.Join(dataDir, "applications")
		info, err := os.Stat(appsDir)
		if err != nil || !info.IsDir() {
			continue
		}
		_ = filepath.WalkDir(appsDir, func(path string, item fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				if item != nil && item.IsDir() {
					return fs.SkipDir
				}
				return nil
			}
			entries++
			if entries > maxDesktopScanEntries {
				return fs.SkipAll
			}
			if item.IsDir() {
				return nil
			}
			if !strings.HasSuffix(strings.ToLower(item.Name()), ".desktop") {
				return nil
			}
			rel, err := filepath.Rel(appsDir, path)
			if err != nil {
				return nil
			}
			id := strings.ReplaceAll(filepath.ToSlash(rel), "/", "-")
			if !utf8.ValidString(id) || !validDesktopID(id) || seenIDs[id] {
				return nil
			}
			seenIDs[id] = true
			parsed, ok := parseDesktopEntryFile(path)
			if !ok || parsed.Hidden || parsed.NoDisplay {
				return nil
			}
			apps = append(apps, DesktopApp{
				ID:          id,
				Name:        parsed.Name,
				GenericName: parsed.GenericName,
				Keywords:    parsed.Keywords,
				Command:     parsed.Exec,
			})
			if len(apps) >= maxDesktopApps {
				return fs.SkipAll
			}
			return nil
		})
	}
	sort.Slice(apps, func(i, j int) bool {
		left := strings.ToLower(apps[i].Name)
		right := strings.ToLower(apps[j].Name)
		if left != right {
			return left < right
		}
		if apps[i].Name != apps[j].Name {
			return apps[i].Name < apps[j].Name
		}
		return apps[i].ID < apps[j].ID
	})
	// Match Ryoku Settings' AppFinder: one row per name and command.
	unique := apps[:0]
	seenCommands := map[string]bool{}
	for _, app := range apps {
		key := app.Name + "\n" + app.Command
		if seenCommands[key] {
			continue
		}
		seenCommands[key] = true
		unique = append(unique, app)
	}
	return DesktopAppsResult{Apps: unique}
}

// discoverDesktopMimeApps finds visible installed apps whose desktop entry
// declares contentType. GIO trusts mimeinfo.cache files and can miss entries
// in profile directories that ship no cache; reading the entries directly
// finds the same handlers Dolphin and GNOME see. The scan is bounded and
// follows the same XDG precedence as listDesktopApps.
func discoverDesktopMimeApps(contentType string, aliases map[string]string) []DesktopApp {
	want := strings.ToLower(strings.TrimSpace(contentType))
	if want == "" {
		return nil
	}
	apps := make([]DesktopApp, 0)
	seenIDs := map[string]bool{}
	entries := 0
	for _, dataDir := range xdgDataDirs() {
		appsDir := filepath.Join(dataDir, "applications")
		info, err := os.Stat(appsDir)
		if err != nil || !info.IsDir() {
			continue
		}
		_ = filepath.WalkDir(appsDir, func(path string, item fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				if item != nil && item.IsDir() {
					return fs.SkipDir
				}
				return nil
			}
			entries++
			if entries > maxDesktopScanEntries {
				return fs.SkipAll
			}
			if item.IsDir() {
				return nil
			}
			if !strings.HasSuffix(strings.ToLower(item.Name()), ".desktop") {
				return nil
			}
			rel, err := filepath.Rel(appsDir, path)
			if err != nil {
				return nil
			}
			id := strings.ReplaceAll(filepath.ToSlash(rel), "/", "-")
			if !utf8.ValidString(id) || !validDesktopID(id) || seenIDs[id] {
				return nil
			}
			seenIDs[id] = true
			parsed, ok := parseDesktopEntryFile(path)
			if !ok || parsed.Hidden || parsed.NoDisplay || !parsed.handlesMimeType(want, aliases) {
				return nil
			}
			apps = append(apps, DesktopApp{
				ID:          id,
				Name:        parsed.Name,
				GenericName: parsed.GenericName,
				Keywords:    parsed.Keywords,
				Command:     parsed.Exec,
			})
			if len(apps) >= maxDesktopApps {
				return fs.SkipAll
			}
			return nil
		})
	}
	sort.Slice(apps, func(i, j int) bool {
		left := strings.ToLower(apps[i].Name)
		right := strings.ToLower(apps[j].Name)
		if left != right {
			return left < right
		}
		if apps[i].Name != apps[j].Name {
			return apps[i].Name < apps[j].Name
		}
		return apps[i].ID < apps[j].ID
	})
	return apps
}

func (entry desktopEntry) handlesMimeType(contentType string, aliases map[string]string) bool {
	want := canonicalMimeType(contentType, aliases)
	for _, mimeType := range entry.MimeTypes {
		if canonicalMimeType(mimeType, aliases) == want {
			return true
		}
	}
	return false
}

// desktopAppDetails resolves one installed application and keeps the parsed
// flags so the handler menu can distinguish Hidden and NoDisplay entries.
func desktopAppDetails(id string) (DesktopApp, desktopEntry, bool) {
	path, ok := findDesktopFile(id)
	if !ok {
		return DesktopApp{}, desktopEntry{}, false
	}
	parsed, ok := parseDesktopEntryFile(path)
	if !ok || parsed.Hidden {
		return DesktopApp{}, desktopEntry{}, false
	}
	return DesktopApp{
		ID:          id,
		Name:        parsed.Name,
		GenericName: parsed.GenericName,
		Keywords:    parsed.Keywords,
		Command:     parsed.Exec,
	}, parsed, true
}

// desktopAppByID resolves one installed application for a MIME handler list.
// NoDisplay hides an app from menus but it can still be a real MIME handler,
// so only Hidden removes it here.
func desktopAppByID(id string) (DesktopApp, bool) {
	app, _, ok := desktopAppDetails(id)
	return app, ok
}
