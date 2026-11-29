package main

import (
	"io/fs"
	"testing"
)

type fakeEntry struct {
	name string
	dir  bool
}

func (e fakeEntry) Name() string               { return e.name }
func (e fakeEntry) IsDir() bool                { return e.dir }
func (e fakeEntry) Type() fs.FileMode          { return 0 }
func (e fakeEntry) Info() (fs.FileInfo, error) { return nil, nil }

func TestKindOf(t *testing.T) {
	for _, test := range []struct {
		name string
		dir  bool
		want Kind
	}{
		{"Documents", true, KindDir},
		{"photo.PNG", false, KindImage},
		{"notes.md", false, KindText},
		{"song.flac", false, KindAudio},
		{"clip.mkv", false, KindVideo},
		{"archive.tar.gz", false, KindArchive},
		{"unknown.xyz", false, KindFile},
	} {
		got := kindOf(fakeEntry{name: test.name, dir: test.dir})
		if got != test.want {
			t.Errorf("kindOf(%q) = %q, want %q", test.name, got, test.want)
		}
	}
}
