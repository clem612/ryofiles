// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"bytes"
	"encoding/xml"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/sys/unix"
)

const (
	maxMimeLabelFileBytes = 8 << 20
	maxMimeLabelFiles     = 256
	maxMimeLabelBytes     = 128
)

// mimeTypeLabel returns the shared-mime-info description for a file type,
// falling back to the MIME type itself when no bounded description exists.
// Shared-mime-info stores human descriptions in the XML package files.
func mimeTypeLabel(contentType string) string {
	if !validMimeTypeName(contentType) {
		return ""
	}
	aliases := loadMimeAliases()
	canonical := canonicalMimeType(contentType, aliases)
	if label := lookupMimeTypeLabel(canonical); label != "" {
		return label
	}
	if canonical != strings.ToLower(strings.TrimSpace(contentType)) {
		if label := lookupMimeTypeLabel(strings.ToLower(strings.TrimSpace(contentType))); label != "" {
			return label
		}
	}
	return contentType
}

// canSetDefaultForMimeType reports whether a file type is specific enough to
// carry a persistent per-type default. Generic and unknown types would make
// one choice apply to unrelated files.
func canSetDefaultForMimeType(contentType string) bool {
	if !validMimeTypeName(contentType) {
		return false
	}
	switch canonicalMimeType(contentType, loadMimeAliases()) {
	case "application/octet-stream", "application/x-zerosize",
		"application/unknown", "application/x-unknown":
		return false
	}
	return true
}

func lookupMimeTypeLabel(contentType string) string {
	for _, dataDir := range xdgDataDirs() {
		packages := filepath.Join(dataDir, "mime", "packages")
		entries, err := os.ReadDir(packages)
		if err != nil {
			continue
		}
		scanned := 0
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".xml") {
				continue
			}
			scanned++
			if scanned > maxMimeLabelFiles {
				break
			}
			if label := mimeTypeLabelFromFile(filepath.Join(packages, entry.Name()), contentType); label != "" {
				return label
			}
		}
	}
	return ""
}

func mimeTypeLabelFromFile(path, contentType string) string {
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxMimeLabelFileBytes {
		return ""
	}
	file, err := os.OpenFile(path, os.O_RDONLY|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
	if err != nil {
		return ""
	}
	defer file.Close()
	openInfo, err := file.Stat()
	if err != nil || !openInfo.Mode().IsRegular() {
		return ""
	}
	data, err := io.ReadAll(io.LimitReader(file, maxMimeLabelFileBytes+1))
	if err != nil || len(data) > maxMimeLabelFileBytes || !utf8.Valid(data) {
		return ""
	}
	return parseMimeTypeLabel(data, contentType)
}

func parseMimeTypeLabel(data []byte, contentType string) string {
	decoder := xml.NewDecoder(bytes.NewReader(data))
	inTarget := false
	for {
		token, err := decoder.Token()
		if err != nil {
			return ""
		}
		switch item := token.(type) {
		case xml.StartElement:
			switch item.Name.Local {
			case "mime-type":
				inTarget = xmlAttr(item, "type") == contentType
			case "comment":
				if !inTarget || xmlAttrPresent(item, "lang") {
					continue
				}
				var text string
				if err := decoder.DecodeElement(&text, &item); err != nil {
					return ""
				}
				if label := cleanMimeTypeLabel(text); label != "" {
					return label
				}
			}
		case xml.EndElement:
			if item.Name.Local == "mime-type" {
				inTarget = false
			}
		}
	}
}

func xmlAttr(element xml.StartElement, local string) string {
	for _, attr := range element.Attr {
		if attr.Name.Local == local {
			return attr.Value
		}
	}
	return ""
}

func xmlAttrPresent(element xml.StartElement, local string) bool {
	for _, attr := range element.Attr {
		if attr.Name.Local == local {
			return true
		}
	}
	return false
}

func cleanMimeTypeLabel(value string) string {
	if !utf8.ValidString(value) {
		return ""
	}
	cleaned := strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, value)
	cleaned = strings.Join(strings.Fields(cleaned), " ")
	if len(cleaned) > maxMimeLabelBytes {
		cleaned = strings.TrimSpace(trimNameBytes(cleaned, maxMimeLabelBytes))
	}
	return cleaned
}
