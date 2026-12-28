// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	_ "embed"
	"errors"
	"io"
	"os"
	"path/filepath"
	"syscall"
)

// The same tracked file is embedded in the updater and shipped in the tree.
// Neither an environment variable nor a rewritten marker can switch a build.
//
//go:embed CHANNEL
var channelFile string

var errWrongChannel = errors.New("release channel does not match this updater")

func channelName() string {
	switch channelFile {
	case "stable\n":
		return "stable"
	case "unstable\n":
		return "unstable"
	}
	return ""
}

func matchesChannel(root string) bool {
	if channelName() == "" {
		return false
	}
	file, err := os.OpenFile(filepath.Join(root, appDir, "CHANNEL"),
		os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return false
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return false
	}
	data, err := io.ReadAll(io.LimitReader(file, int64(len(channelFile)+1)))
	return err == nil && string(data) == channelFile
}

// Missing GitHub flags must never be taken as proof of a stable release.
func (r *releaseInfo) inChannel() bool {
	if r.Draft == nil || *r.Draft || r.Prerelease == nil {
		return false
	}
	switch channelName() {
	case "stable":
		return !*r.Prerelease
	case "unstable":
		return *r.Prerelease
	}
	return false
}
