// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
)

func channelFixture(t *testing.T, channel string) *fixture {
	t.Helper()
	f := newFixture(t)
	channelFile = channel + "\n"
	writeInstallTree(t, f.root, "0.13.0")
	return f
}

func TestEmbeddedChannel(t *testing.T) {
	if channelName() == "" {
		t.Fatalf("invalid embedded CHANNEL %q", channelFile)
	}
}

func TestChannelUpdate(t *testing.T) {
	for _, name := range []string{"stable", "unstable"} {
		t.Run(name, func(t *testing.T) {
			f := channelFixture(t, name)
			f.publish("2.0.1")
			if name == "unstable" {
				// Higher stable versions and drafts must not win. No download
				// for them should even be attempted.
				for _, version := range []string{"2.1.0", "3.0.0"} {
					r := f.releaseFor(version)
					pre, draft := version == "3.0.0", version == "3.0.0"
					r.Prerelease, r.Draft = &pre, &draft
					f.releases = append(f.releases, r)
				}
			}
			result, fail := runCheck(context.Background())
			if fail != nil || checkResultOf(t, result).Remote != "2.0.1" {
				t.Fatalf("check returned %+v / %+v", result, fail)
			}
			result, fail = runApply(context.Background())
			if fail != nil || !checkResultOf(t, result).Update {
				t.Fatalf("apply returned %+v / %+v", result, fail)
			}
			report, fail := runInfo()
			want := installReport{Install: installUser, Current: "2.0.1", Channel: name}
			if fail != nil || report != want {
				t.Fatalf("info returned %+v / %+v", report, fail)
			}
			assertNoLeftovers(t, filepath.Dir(f.root))
		})
	}
}

func TestChannelIgnoresOtherReleases(t *testing.T) {
	for _, name := range []string{"stable", "unstable"} {
		t.Run(name, func(t *testing.T) {
			f := channelFixture(t, name)
			for _, kind := range []string{"empty", "other", "draft", "snapshot", "no-draft-flag", "no-prerelease-flag", "older"} {
				f.publish("2.0.1")
				r := f.releases[0]
				switch kind {
				case "empty":
					f.releases = nil
				case "other":
					*r.Prerelease = !*r.Prerelease
				case "draft":
					*r.Draft = true
				case "snapshot":
					r.Tag = "v2.0.1.r2"
				case "no-draft-flag":
					r.Draft = nil
				case "no-prerelease-flag":
					r.Prerelease = nil
				case "older":
					r.Tag = "v0.12.0"
				}
				result, fail := runApply(context.Background())
				if fail != nil || checkResultOf(t, result).Update || !matchesChannel(f.root) {
					t.Fatalf("%s returned %+v / %+v", kind, result, fail)
				}
			}
			assertNoLeftovers(t, filepath.Dir(f.root))
		})
	}
}

func TestChannelRejectsMislabeledArchiveBeforeRename(t *testing.T) {
	for _, name := range []string{"stable", "unstable"} {
		t.Run(name, func(t *testing.T) {
			f := channelFixture(t, name)
			renameEntry = func(_, _ string) error {
				t.Fatal("attempted to swap a mismatched archive")
				return nil
			}
			for _, marker := range []string{"stable\n", "unstable\n", "", "stable\nextra"} {
				if marker == channelFile {
					continue
				}
				f.publishArchive("2.0.1", buildTarball(t, "2.0.1", map[string]string{
					filepath.Join(appDir, "CHANNEL"): marker,
				}))
				_, fail := runApply(context.Background())
				if fail == nil || fail.code != codeWrongChannel {
					t.Fatalf("archive channel %q returned %+v", marker, fail)
				}
				if got, _ := installedVersion(f.root); got != "0.13.0" || !matchesChannel(f.root) {
					t.Fatal("changed the original install")
				}
				assertNoLeftovers(t, filepath.Dir(f.root))
			}
		})
	}
}

func TestBadLocalChannelStopsBeforeNetwork(t *testing.T) {
	f := channelFixture(t, "stable")
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		http.NotFound(w, r)
	}))
	t.Cleanup(server.Close)
	releaseAPI = server.URL
	marker := filepath.Join(f.root, appDir, "CHANNEL")
	for _, kind := range []string{"missing", "symlink", "invalid", "mismatch", "invalid-build"} {
		if err := os.Remove(marker); err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		var err error
		switch kind {
		case "symlink":
			target := filepath.Join(t.TempDir(), "channel")
			if err = os.WriteFile(target, []byte(channelFile), 0o600); err == nil {
				err = os.Symlink(target, marker)
			}
		case "invalid":
			err = os.WriteFile(marker, []byte("stable\nextra"), 0o600)
		case "mismatch":
			err = os.WriteFile(marker, []byte("unstable\n"), 0o600)
		case "invalid-build":
			channelFile = "preview\n"
			err = os.WriteFile(marker, []byte(channelFile), 0o600)
		}
		if err != nil {
			t.Fatal(err)
		}
		if _, fail := runCheck(context.Background()); fail == nil || fail.code != codeBadChannel {
			t.Fatalf("%s returned %+v", kind, fail)
		}
	}
	if calls.Load() != 0 {
		t.Fatalf("made %d requests", calls.Load())
	}
}

func TestSwappedChannelMismatchRestoresOldTree(t *testing.T) {
	f := channelFixture(t, "stable")
	f.publish("2.0.1")
	renames := 0
	renameEntry = func(from, to string) error {
		renames++
		if renames == 2 {
			if err := os.WriteFile(filepath.Join(from, appDir, "CHANNEL"), []byte("unstable\n"), 0o644); err != nil {
				return err
			}
		}
		return os.Rename(from, to)
	}
	_, fail := runApply(context.Background())
	if fail == nil || fail.code != codeInstallFailed || renames != 4 {
		t.Fatalf("expected rollback, got %+v after %d renames", fail, renames)
	}
	if got, _ := installedVersion(f.root); got != "0.13.0" || !matchesChannel(f.root) {
		t.Fatal("rollback did not restore the old tree")
	}
	assertNoLeftovers(t, filepath.Dir(f.root))
}
