// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"os"
	"testing"
)

// TestMain gives every test a neutral content-type answer, so the Open tests
// do not depend on the host's MIME database. TestGioClassifiesKdelnk runs the
// real query on its own. GVfs enumeration is also disabled by default so a
// phone mounted on the host cannot change device fixture counts.
func TestMain(m *testing.M) {
	gioContentType = func(context.Context, string) (string, error) {
		return "text/plain", nil
	}
	gvfsListPhoneVolumes = func(context.Context) ([]gvfsPhoneVolume, error) {
		return nil, nil
	}
	gvfsMountPhoneVolume = func(context.Context, string) error {
		return nil
	}
	startGVFSVolumeMonitor = func(context.Context, func(), func(string, bool)) func() {
		return func() {}
	}
	gvfsVolumeState.known = true
	gvfsVolumeState.ok = true
	emptyGVFS, err := os.MkdirTemp("", "ryofiles-empty-gvfs-")
	if err != nil {
		gvfsRootOverride = "/nonexistent-ryofiles-gvfs-test"
	} else {
		gvfsRootOverride = emptyGVFS
	}
	// serve watches the jobs folder, which must not be the person's own
	state, err := os.MkdirTemp("", "ryofiles-test-*")
	if err != nil {
		panic(err)
	}
	os.Setenv("XDG_STATE_HOME", state)
	code := m.Run()
	os.RemoveAll(state)
	if emptyGVFS != "" {
		os.RemoveAll(emptyGVFS)
	}
	os.Exit(code)
}
