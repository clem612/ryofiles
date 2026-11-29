package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSourceMatchesDecoder(t *testing.T) {
	cases := []struct {
		name      string
		signature []byte
		matches   bool
	}{
		{"a.pdf", []byte("%PDF-1.7\n"), true},
		{"a.pdf", []byte("not a pdf"), false},
		{"a.png", []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}, true},
		{"a.png", []byte("not a png"), false},
		{"a.webp", []byte("RIFF\x00\x00\x00\x00WEBP"), true},
		{"a.webp", []byte("RIFF\x00\x00\x00\x00JUNK"), false},
		{"a.gif", []byte("GIF89a"), true},
		{"a.gif", []byte("GIF87a"), true},
		{"a.gif", []byte("GIFxxa"), false},
		{"a.bmp", []byte("BM\x00\x00"), true},
		{"a.bmp", []byte("MB\x00\x00"), false},
		// Pending families stay as they were, with no content gate.
		{"a.jpg", []byte("anything"), true},
		{"a.mp4", []byte("anything"), true},
	}
	for _, tc := range cases {
		got := sourceMatchesDecoder(tc.name, tc.signature, len(tc.signature))
		if got != tc.matches {
			t.Errorf("%s: matches = %v, want %v", tc.name, got, tc.matches)
		}
	}
}

func TestThumbnailRefusesMismatchedContent(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	source := filepath.Join(dir, "fake.png")
	if err := os.WriteFile(source, []byte("this is not a png"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, apiErr := thumbnailForContext(testCtx, source, 128)
	if apiErr == nil || apiErr.Code != errBadSource {
		t.Fatalf("error = %+v, want %s", apiErr, errBadSource)
	}
}
