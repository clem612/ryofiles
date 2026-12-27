// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const maxDesktopScanEntries = 10000

// gioDefaultApp asks GIO which desktop file it would use for a MIME type. It
// is a variable so tests can answer without the host's default applications.
var gioDefaultApp = realGioDefaultApp

func realGioDefaultApp(ctx context.Context, contentType string) (string, error) {
	cmd, stdout, stderr := capturedGioCommand(ctx, "mime", contentType)
	// No application is launched here, so forcing the C locale makes GIO's
	// one-line answer predictable without affecting any editor's language.
	cmd.Env = append(cmd.Environ(), "LC_ALL=C")
	if err := cmd.Run(); err != nil {
		return "", &gioCommandError{err: err, stderr: stderr.String()}
	}
	return parseDefaultApplication(stdout.Bytes())
}

func parseDefaultApplication(output []byte) (string, error) {
	scanner := bufio.NewScanner(bytes.NewReader(output))
	scanner.Buffer(make([]byte, 0, 4096), 64*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		cut := strings.LastIndex(line, ":")
		if cut < 0 {
			// "No default applications for ..." has no colon.
			return "", nil
		}
		id := strings.TrimSpace(line[cut+1:])
		if id == "" {
			return "", nil
		}
		if !validDesktopID(id) {
			return "", errors.New("invalid default application id")
		}
		return id, nil
	}
	return "", nil
}

func validDesktopID(id string) bool {
	if id == "" || len(id) > maxDesktopIDBytes || !strings.HasSuffix(id, ".desktop") {
		return false
	}
	if id == "." || id == ".." || id == "/" {
		return false
	}
	for _, r := range id {
		if r == '/' || r == '\\' || r == 0 || r < 0x20 || r == 0x7f {
			return false
		}
	}
	return true
}

func findDesktopFile(id string) (string, bool) {
	if !validDesktopID(id) {
		return "", false
	}
	for _, dataDir := range xdgDataDirs() {
		apps := filepath.Join(dataDir, "applications")
		direct := filepath.Join(apps, id)
		if isRegularDesktopFile(direct) {
			return direct, true
		}
		if found, ok := findNestedDesktopFile(apps, id); ok {
			return found, true
		}
	}
	return "", false
}

func isRegularDesktopFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

// Nested desktop files get an ID with each directory separator replaced by a
// hyphen, matching the desktop entry spec. The scan is bounded because user
// and system application directories can be large.
func findNestedDesktopFile(apps, id string) (string, bool) {
	entries := 0
	found := ""
	_ = filepath.WalkDir(apps, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			if entry != nil && entry.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		entries++
		if entries > maxDesktopScanEntries {
			return fs.SkipAll
		}
		if entry.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(apps, path)
		if err != nil || !strings.Contains(rel, string(filepath.Separator)) {
			return nil
		}
		desktopID := strings.ReplaceAll(filepath.ToSlash(rel), "/", "-")
		if desktopID == id && isRegularDesktopFile(path) {
			found = path
			return fs.SkipAll
		}
		return nil
	})
	return found, found != ""
}

func defaultAppID(ctx context.Context, contentType string) (string, *APIError) {
	desktopID, err := gioDefaultApp(ctx, contentType)
	if err != nil {
		return "", openGioError(ctx, err)
	}
	return desktopID, nil
}

func launchDesktopApp(ctx context.Context, desktopID, filePath string) *APIError {
	desktopPath, ok := findDesktopFile(desktopID)
	if !ok {
		return apiError(errOperation, msgOpenAppMissing)
	}
	if err := gioRunner(ctx, "launch", "--", desktopPath, filePath); err != nil {
		return openGioError(ctx, err)
	}
	return nil
}

func launchDefaultApp(ctx context.Context, contentType, filePath string) *APIError {
	desktopID, apiErr := defaultAppID(ctx, contentType)
	if apiErr != nil {
		return apiErr
	}
	if desktopID == "" {
		return apiError(errOperation, msgNoDefaultApp)
	}
	return launchDesktopApp(ctx, desktopID, filePath)
}

// openEmptyFile follows GNOME Files by using the desktop's handler for
// application/x-zerosize when one is configured. If none is set, it falls
// back to the default app for the filename's extension so a new empty text
// file can still open in a text editor.
func openEmptyFile(ctx context.Context, target openTargetInfo) *APIError {
	desktopID, apiErr := defaultAppID(ctx, zeroSizeContentType)
	if apiErr != nil {
		return apiErr
	}
	if desktopID != "" {
		return launchDesktopApp(ctx, desktopID, target.path)
	}
	if target.extensionType == "" || target.extensionType == zeroSizeContentType {
		return apiError(errOperation, msgNoDefaultApp)
	}
	return launchDefaultApp(ctx, target.extensionType, target.path)
}

// openGioError maps GIO's known open failures to pinned messages. It never
// forwards raw stderr because it contains the user's path and may be localized.
func openGioError(ctx context.Context, err error) *APIError {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) || ctx.Err() != nil {
		return apiError(errCancelled, msgCancelled)
	}
	if apiErr, ok := err.(*APIError); ok {
		return apiErr
	}
	var cmdErr *gioCommandError
	if errors.As(err, &cmdErr) {
		lower := strings.ToLower(cmdErr.stderr)
		switch {
		case strings.Contains(lower, "unable to find terminal"):
			return apiError(errOperation, msgOpenTerminal)
		case strings.Contains(lower, "failed to find default application"),
			strings.Contains(lower, "no default application"):
			return apiError(errOperation, msgNoDefaultApp)
		case strings.Contains(lower, "unable to find application"),
			strings.Contains(lower, "application not found"):
			return apiError(errOperation, msgOpenAppMissing)
		}
	}
	return apiError(errOperation, msgOpenFailed)
}
