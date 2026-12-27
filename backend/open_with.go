// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"os"
	"strings"
)

const maxOpenWithHandlers = 128

// OpenWithApp is one application offered for a file. Default marks the
// desktop's configured handler for the file's effective MIME type.
// Eligible means the app declares this type or an alias. GIO associations
// alone allow a one-off launch, but cannot authorize saving a default.
type OpenWithApp struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Default  bool   `json:"default,omitempty"`
	Eligible bool   `json:"eligible"`
}

// OpenWithResult is the reply to openWith. ContentType is the effective MIME
// type after the empty-file fallback, so the frontend never guesses it.
// TypeLabel is the bounded human description from shared-mime-info, falling
// back to ContentType. CanSetDefault is false for generic or unknown types
// where a persistent default would affect unrelated files. DefaultID is the
// effective handler, and DefaultOverridden says whether the user's
// mimeapps.list pins it explicitly.
type OpenWithResult struct {
	ContentType       string        `json:"contentType"`
	TypeLabel         string        `json:"typeLabel"`
	CanSetDefault     bool          `json:"canSetDefault"`
	DefaultID         string        `json:"defaultId,omitempty"`
	DefaultOverridden bool          `json:"defaultOverridden,omitempty"`
	Handlers          []OpenWithApp `json:"handlers"`
}

type mimeAssociations struct {
	Default     string
	Registered  []string
	Recommended []string
}

// gioMimeInfo asks GIO for the handlers of a MIME type. It is a variable so
// tests can answer without the host's MIME database.
var gioMimeInfo = realGioMimeInfo

func realGioMimeInfo(ctx context.Context, contentType string) (mimeAssociations, error) {
	cmd, stdout, stderr := capturedGioCommand(ctx, "mime", contentType)
	cmd.Env = append(cmd.Environ(), "LC_ALL=C")
	if err := cmd.Run(); err != nil {
		return mimeAssociations{}, &gioCommandError{err: err, stderr: stderr.String()}
	}
	return parseMimeAssociations(stdout.Bytes())
}

func parseMimeAssociations(output []byte) (mimeAssociations, error) {
	var assoc mimeAssociations
	section := ""
	seen := map[string]bool{}
	add := func(id string) {
		if id == "" || !validDesktopID(id) || seen[id] || len(assoc.Registered)+len(assoc.Recommended) >= maxOpenWithHandlers {
			return
		}
		seen[id] = true
		if section == "recommended" {
			assoc.Recommended = append(assoc.Recommended, id)
		} else {
			assoc.Registered = append(assoc.Registered, id)
		}
	}
	scanner := bufio.NewScanner(bytes.NewReader(output))
	scanner.Buffer(make([]byte, 0, 4096), 64*1024)
	for scanner.Scan() {
		raw := strings.TrimSuffix(scanner.Text(), "\r")
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		switch {
		case strings.HasPrefix(line, "Default application for"):
			section = ""
			cut := strings.LastIndex(line, ":")
			if cut < 0 {
				return mimeAssociations{}, errors.New("invalid default application output")
			}
			id := strings.TrimSpace(line[cut+1:])
			if id == "" {
				continue
			}
			if !validDesktopID(id) {
				return mimeAssociations{}, errors.New("invalid default application id")
			}
			assoc.Default = id
		case strings.HasPrefix(line, "No default applications for"):
			section = ""
		case line == "Registered applications:":
			section = "registered"
		case line == "Recommended applications:":
			section = "recommended"
		default:
			if section != "" && (strings.HasPrefix(raw, "\t") || strings.HasPrefix(raw, " ")) {
				id := strings.TrimSpace(line)
				if validDesktopID(id) {
					add(id)
				}
			}
		}
	}
	if scanner.Err() != nil {
		return mimeAssociations{}, scanner.Err()
	}
	return assoc, nil
}

// inspectOpenWithTarget applies the guarded-open checks and refuses folders,
// which only the plain Open path launches.
func inspectOpenWithTarget(ctx context.Context, path string) (openTargetInfo, *APIError) {
	clean, pathErr := expandTargetPath(path)
	if pathErr != nil {
		return openTargetInfo{}, pathErr
	}
	if info, err := os.Stat(clean); err == nil && info.IsDir() {
		return openTargetInfo{}, apiError(errBadTarget, msgOpenWithFile)
	}
	return inspectOpenTarget(ctx, clean)
}

// openWithHandlers lists the installed handlers for one file. It applies the
// same guarded-open checks as opening the file, so a desktop entry, shortcut
// loop or non-regular file is refused before any handler is shown.
func openWithHandlers(ctx context.Context, path string) (OpenWithResult, *APIError) {
	timed, cancel := gioContext(ctx)
	defer cancel()
	target, apiErr := inspectOpenWithTarget(timed, path)
	if apiErr != nil {
		return OpenWithResult{}, apiErr
	}
	return openWithResultForTarget(timed, target)
}

func openWithResultForTarget(ctx context.Context, target openTargetInfo) (OpenWithResult, *APIError) {
	contentType, assoc, apiErr := openWithAssociations(ctx, target)
	if apiErr != nil {
		return OpenWithResult{}, apiErr
	}
	return OpenWithResult{
		ContentType:       contentType,
		TypeLabel:         mimeTypeLabel(contentType),
		CanSetDefault:     canSetDefaultForMimeType(contentType),
		DefaultID:         assoc.Default,
		DefaultOverridden: hasUserMimeDefault(contentType),
		Handlers:          resolveOpenWithHandlers(contentType, assoc),
	}, nil
}

// A chooser may stay open while another file takes this path. Only the
// effective MIME type the user saw can be changed, including on Reset.
func checkedDefaultTarget(ctx context.Context, path, expectedType string) (openTargetInfo, string, *APIError) {
	target, apiErr := inspectOpenWithTarget(ctx, path)
	if apiErr != nil {
		return openTargetInfo{}, "", apiErr
	}
	contentType, _, apiErr := openWithAssociations(ctx, target)
	if apiErr != nil {
		return openTargetInfo{}, "", apiErr
	}
	if expectedType == "" || contentType != expectedType {
		return openTargetInfo{}, "", apiError(errChanged, msgOpenWithTypeChanged)
	}
	return target, contentType, nil
}

// setOpenWithDefault pins one installed application as the user's default
// for this file's effective MIME type. The application must declare that type
// (or one of its aliases) in its desktop entry; Hidden entries are refused,
// while NoDisplay entries remain valid because they can be configured
// handlers.
func setOpenWithDefault(ctx context.Context, path, desktopID, expectedType string) (OpenWithResult, *APIError) {
	if !validDesktopID(desktopID) {
		return OpenWithResult{}, apiError(errBadRequest, msgOpenAppInvalid)
	}
	timed, cancel := gioContext(ctx)
	defer cancel()
	target, contentType, apiErr := checkedDefaultTarget(timed, path, expectedType)
	if apiErr != nil {
		return OpenWithResult{}, apiErr
	}
	if !canSetDefaultForMimeType(contentType) {
		return OpenWithResult{}, apiError(errUnsupported, msgOpenWithDefaultGeneric)
	}
	desktopPath, ok := findDesktopFile(desktopID)
	if !ok {
		return OpenWithResult{}, apiError(errOperation, msgOpenAppMissing)
	}
	parsed, ok := parseDesktopEntryFile(desktopPath)
	if !ok || parsed.Hidden {
		return OpenWithResult{}, apiError(errOperation, msgOpenAppMissing)
	}
	if !parsed.handlesMimeType(contentType, loadMimeAliases()) {
		return OpenWithResult{}, apiError(errUnsupported, msgOpenWithDefaultUnsupported)
	}
	if err := setUserMimeDefault(contentType, desktopID); err != nil {
		return OpenWithResult{}, apiError(errOperation, msgOpenWithDefaultSave)
	}
	return openWithResultForTarget(timed, target)
}

// clearOpenWithDefault removes the user's explicit default for this file's
// effective MIME type, letting the desktop's system default apply again.
func clearOpenWithDefault(ctx context.Context, path, expectedType string) (OpenWithResult, *APIError) {
	timed, cancel := gioContext(ctx)
	defer cancel()
	target, contentType, apiErr := checkedDefaultTarget(timed, path, expectedType)
	if apiErr != nil {
		return OpenWithResult{}, apiErr
	}
	if !validMimeTypeName(contentType) {
		return OpenWithResult{}, apiError(errUnsupported, msgOpenWithDefaultUnsupported)
	}
	if err := setUserMimeDefault(contentType, ""); err != nil {
		return OpenWithResult{}, apiError(errOperation, msgOpenWithDefaultSave)
	}
	return openWithResultForTarget(timed, target)
}

// openWithAssociations mirrors openEmptyFile's MIME choice: a configured
// empty-file default keeps application/x-zerosize, otherwise the extension's
// type is used.
func openWithAssociations(ctx context.Context, target openTargetInfo) (string, mimeAssociations, *APIError) {
	if !target.emptyFile {
		assoc, err := gioMimeInfo(ctx, target.contentType)
		if err != nil {
			return "", mimeAssociations{}, openGioError(ctx, err)
		}
		return target.contentType, assoc, nil
	}
	zero, err := gioMimeInfo(ctx, zeroSizeContentType)
	if err != nil {
		return "", mimeAssociations{}, openGioError(ctx, err)
	}
	if zero.Default != "" {
		return zeroSizeContentType, zero, nil
	}
	if target.extensionType != "" && target.extensionType != zeroSizeContentType {
		ext, err := gioMimeInfo(ctx, target.extensionType)
		if err != nil {
			return "", mimeAssociations{}, openGioError(ctx, err)
		}
		return target.extensionType, ext, nil
	}
	return zeroSizeContentType, zero, nil
}

func resolveOpenWithHandlers(contentType string, assoc mimeAssociations) []OpenWithApp {
	aliases := loadMimeAliases()
	out := make([]OpenWithApp, 0, len(assoc.Registered))
	seenIDs := map[string]bool{}
	seenApps := map[string]bool{}
	addApp := func(app DesktopApp, isDefault, eligible bool) {
		if app.ID == "" || !validDesktopID(app.ID) || seenIDs[app.ID] || len(out) >= maxOpenWithHandlers {
			return
		}
		key := app.Name + "\n" + app.Command
		seenIDs[app.ID] = true
		if seenApps[key] {
			return
		}
		seenApps[key] = true
		out = append(out, OpenWithApp{ID: app.ID, Name: app.Name, Default: isDefault, Eligible: eligible})
	}
	addID := func(id string, isDefault bool) {
		if id == "" || !validDesktopID(id) || seenIDs[id] || len(out) >= maxOpenWithHandlers {
			return
		}
		app, parsed, ok := desktopAppDetails(id)
		if !ok {
			return
		}
		if parsed.NoDisplay && !isDefault {
			seenIDs[id] = true
			return
		}
		addApp(app, isDefault, parsed.handlesMimeType(contentType, aliases))
	}
	addID(assoc.Default, true)
	for _, id := range assoc.Registered {
		addID(id, false)
	}
	for _, id := range assoc.Recommended {
		addID(id, false)
	}
	for _, app := range discoverDesktopMimeApps(contentType, aliases) {
		addApp(app, false, true)
	}
	return out
}

// openEntryWithApp launches one validated installed application with a
// guarded file target. The application ID is validated and resolved before
// the fixed-argv gio launch, and the file gets the same desktop-entry and
// regular-file checks as a normal open.
func openEntryWithApp(ctx context.Context, path, desktopID string) *APIError {
	if !validDesktopID(desktopID) {
		return apiError(errBadRequest, msgOpenAppInvalid)
	}
	desktopPath, ok := findDesktopFile(desktopID)
	if !ok {
		return apiError(errOperation, msgOpenAppMissing)
	}
	if parsed, ok := parseDesktopEntryFile(desktopPath); !ok || parsed.Hidden {
		return apiError(errOperation, msgOpenAppMissing)
	}
	timed, cancel := gioContext(ctx)
	defer cancel()
	target, apiErr := inspectOpenWithTarget(timed, path)
	if apiErr != nil {
		return apiErr
	}
	if err := gioRunner(timed, "launch", "--", desktopPath, target.path); err != nil {
		return openGioError(timed, err)
	}
	return nil
}
