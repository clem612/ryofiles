package main

import (
	"os"
	"path/filepath"
	"strings"
)

// expandPath turns a user-supplied path into a clean absolute one. An empty
// path means the home directory; ~ and ~/... are expanded.
func expandPath(path string) (string, *APIError) {
	if strings.Contains(path, "\x00") {
		return "", apiError(errBadPath, msgBadPath)
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return "", apiError(errNoHome, msgNoHome)
	}

	switch {
	case path == "" || path == "~":
		path = home
	case strings.HasPrefix(path, "~/"):
		path = filepath.Join(home, path[2:])
	}

	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", apiError(errBadPath, msgResolvePath)
	}
	return filepath.Clean(absolute), nil
}
