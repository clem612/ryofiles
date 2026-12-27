// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"os"
	"path/filepath"
	"testing"
)

func writeMimePackages(t *testing.T, dataDir, body string) {
	t.Helper()
	path := filepath.Join(dataDir, "mime", "packages", "test.xml")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestMimeTypeLabelReadsDefaultCommentAndFallsBack(t *testing.T) {
	setupOpenFixture(t, "50:video/mp4:*.mp4\n")
	dataHome := os.Getenv("XDG_DATA_HOME")
	writeMimeAliases(t, dataHome, "video/x-matroska video/matroska\n")
	writeMimePackages(t, dataHome, `<?xml version="1.0" encoding="UTF-8"?>
<mime-info xmlns="http://www.freedesktop.org/standards/shared-mime-info">
  <mime-type type="video/mp4">
    <comment xml:lang="de">MP4-Video</comment>
    <comment>MP4 video</comment>
    <comment>Second English comment</comment>
  </mime-type>
  <mime-type type="video/matroska">
    <comment>Matroska video</comment>
  </mime-type>
  <mime-type type="text/plain">
    <comment>  Plain
      text&#9;document  </comment>
  </mime-type>
</mime-info>
`)

	if got := mimeTypeLabel("video/mp4"); got != "MP4 video" {
		t.Fatalf("video/mp4 label = %q, want MP4 video", got)
	}
	if got := mimeTypeLabel("video/x-matroska"); got != "Matroska video" {
		t.Fatalf("aliased label = %q, want Matroska video", got)
	}
	if got := mimeTypeLabel("text/plain"); got != "Plain text document" {
		t.Fatalf("collapsed label = %q, want Plain text document", got)
	}
	if got := mimeTypeLabel("application/x-missing"); got != "application/x-missing" {
		t.Fatalf("missing label = %q, want MIME fallback", got)
	}
	if got := mimeTypeLabel("../bad"); got != "" {
		t.Fatalf("invalid MIME label = %q, want empty", got)
	}
}

func TestMimeTypeLabelRejectsMalformedXML(t *testing.T) {
	setupOpenFixture(t, "50:video/mp4:*.mp4\n")
	writeMimePackages(t, os.Getenv("XDG_DATA_HOME"), `<mime-info><mime-type type="video/mp4"><comment>broken`)
	if got := mimeTypeLabel("video/mp4"); got != "video/mp4" {
		t.Fatalf("malformed label = %q, want MIME fallback", got)
	}
}

func TestCanSetDefaultRefusesGenericTypes(t *testing.T) {
	setupOpenFixture(t, "50:text/plain:*.txt\n")
	for _, contentType := range []string{
		"application/octet-stream",
		"application/x-zerosize",
		"application/unknown",
		"application/x-unknown",
		"",
		"not a mime",
	} {
		if canSetDefaultForMimeType(contentType) {
			t.Errorf("canSetDefaultForMimeType(%q) = true, want false", contentType)
		}
	}
	for _, contentType := range []string{"text/plain", "video/mp4", "image/png", "application/pdf"} {
		if !canSetDefaultForMimeType(contentType) {
			t.Errorf("canSetDefaultForMimeType(%q) = false, want true", contentType)
		}
	}
}
