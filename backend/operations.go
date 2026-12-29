// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"

	"golang.org/x/sys/unix"
)

const (
	maxNameBytes = 255
	// One MiB keeps MTP writes fast without buffering a whole file. The
	// buffer is pooled so many small copies share the same allocation.
	copyBufferBytes  = 1 << 20
	readlinkBufBytes = 4096
	headerProbeBytes = 512
)

var copyBuffers = sync.Pool{New: func() any {
	buf := make([]byte, copyBufferBytes)
	return &buf
}}

// Conflict choices for copy and move. The empty value keeps the default
// no-overwrite refusal; replace is only ever chosen explicitly.
const (
	conflictRefuse   = ""
	conflictSkip     = "skip"
	conflictKeepBoth = "keep-both"
	conflictReplace  = "replace"
)

func validConflict(conflict string) *APIError {
	switch conflict {
	case conflictRefuse, conflictSkip, conflictKeepBoth, conflictReplace:
		return nil
	}
	return apiError(errBadRequest, msgBadConflict)
}

// validNewName rejects names that could escape the parent directory.
func validNewName(name string) *APIError {
	if !utf8.ValidString(name) {
		return apiError(errBadName, msgUnsupportedName)
	}
	if strings.TrimSpace(name) == "" {
		return apiError(errBadName, msgEnterName)
	}
	if !staysInFolder(name) || strings.Contains(name, "\\") {
		return apiError(errBadName, msgBadName)
	}
	return nil
}

// staysInFolder is all that is asked of a name a file had already, which an
// undo gives back to it: Linux lets it be blank or hold a backslash.
func staysInFolder(name string) bool {
	return name != "" && name != "." && name != ".." && !strings.ContainsAny(name, "/\x00") && len(name) <= maxNameBytes
}

// openDestinationFolder opens the target folder as a confined root. The
// final component must be a real directory, not a symlink: a symlink here
// could point into ~/.config/autostart and turn a copy into code execution at
// next login. os.Root keeps every later write inside that folder even if a
// component is swapped while we work.
func openDestinationFolder(target string) (*os.Root, string, *APIError) {
	cleanTarget, pathErr := expandTargetPath(target)
	if pathErr != nil {
		return nil, "", pathErr
	}
	if apiErr := refusePhoneWritePath(cleanTarget); apiErr != nil {
		return nil, "", apiErr
	}
	info, err := os.Lstat(cleanTarget)
	if err != nil {
		return nil, "", apiError(errBadTarget, msgBadFolder)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return nil, "", apiError(errBadTarget, msgShortcutFolder)
	}
	if !info.IsDir() {
		return nil, "", apiError(errBadTarget, msgBadFolder)
	}
	// OB-002: resolve ancestor symlinks before opening, so the folder that is
	// opened is the folder the check validated.
	realTarget, err := filepath.EvalSymlinks(cleanTarget)
	if err != nil {
		return nil, "", apiError(errBadTarget, msgBadFolder)
	}
	if apiErr := refusePhoneWritePath(realTarget); apiErr != nil {
		return nil, "", apiErr
	}
	if !utf8.ValidString(realTarget) {
		return nil, "", apiError(errBadTarget, msgUnsupportedName)
	}
	original := info
	info, err = os.Lstat(realTarget)
	if err != nil || !info.IsDir() || !os.SameFile(original, info) {
		return nil, "", apiError(errBadTarget, msgBadFolder)
	}
	root, err := os.OpenRoot(realTarget)
	if err != nil {
		return nil, "", apiError(errBadTarget, msgUnusableFolder)
	}
	if pinned, err := root.Stat("."); err != nil || !os.SameFile(original, pinned) {
		root.Close()
		return nil, "", apiError(errBadTarget, msgDestinationChanged)
	}
	return root, realTarget, nil
}

// destinationFor is the no-clobber destination used by Link Here.
func destinationFor(path, target string) (*os.Root, string, string, *APIError) {
	dest, apiErr := selectDestination(path, target, conflictRefuse, "")
	if apiErr != nil {
		return nil, "", "", apiErr
	}
	dest.dir.Close()
	return dest.root, dest.name, dest.path(), nil
}

// trimNameBytes cuts a name to at most max bytes without splitting a UTF-8
// character.
func trimNameBytes(name string, max int) string {
	for len(name) > max {
		_, size := utf8.DecodeLastRuneInString(name)
		if size <= 0 {
			size = 1
		}
		name = name[:len(name)-size]
	}
	return name
}

// keepBothName builds "name (n).ext" within NAME_MAX bytes.
func keepBothName(name string, n int) string {
	suffix := " (" + strconv.Itoa(n) + ")"
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)
	if base == "" {
		base = name
		ext = ""
	}
	if len(ext)+len(suffix) >= maxNameBytes {
		base = name
		ext = ""
	}
	room := maxNameBytes - len(suffix) - len(ext)
	if room < 1 {
		room = 1
	}
	base = trimNameBytes(base, room)
	if base == "" {
		base = trimNameBytes("copy", room)
	}
	return base + suffix + ext
}

// freeName finds the first free "name (n).ext" inside the pinned root.
func freeName(root *os.Root, name string) (string, *APIError) {
	for n := 1; n <= 10000; n++ {
		candidate := keepBothName(name, n)
		if _, err := root.Lstat(candidate); os.IsNotExist(err) {
			return candidate, nil
		} else if err != nil {
			return "", apiError(errBadTarget, msgCannotCheck)
		}
	}
	return "", apiError(errOperation, msgNoFreeName)
}

// conflictDestinationName resolves a keep-both clash. An empty choice
// auto-numbers to the first free name; an explicit choice is validated and
// must be free inside the pinned destination root.
func conflictDestinationName(root *os.Root, name, chosen string) (string, *APIError) {
	if chosen == "" {
		return freeName(root, name)
	}
	if nameErr := validNewName(chosen); nameErr != nil {
		return "", nameErr
	}
	if _, err := root.Lstat(chosen); err == nil {
		return "", apiError(errExists, msgExists)
	} else if !os.IsNotExist(err) {
		return "", apiError(errBadTarget, msgCannotCheck)
	}
	return chosen, nil
}

// openDirNoSymlinks pins a directory before a rename. The path must already
// be resolved; RESOLVE_NO_SYMLINKS makes a late symlink swap fail instead of
// silently redirecting the rename.
func openDirNoSymlinks(path string) (int, error) {
	return unix.Openat2(unix.AT_FDCWD, path, &unix.OpenHow{
		Flags:   uint64(unix.O_RDONLY | unix.O_DIRECTORY | unix.O_CLOEXEC),
		Resolve: unix.RESOLVE_NO_SYMLINKS,
	})
}

// renameNoReplaceAt is an atomic no-replace rename between two pinned
// directories. AT_FDCWD absolute paths would be resolved again at call time,
// which can differ from the path that was checked.
// OB-003: dirfds make the rename use the same directories as the check.
// A var so a test can force EXDEV and exercise the cross-device path
// without a second filesystem.
var renameNoReplaceAt = func(oldDirFd int, oldName string, newDirFd int, newName string) error {
	return unix.Renameat2(oldDirFd, oldName, newDirFd, newName, unix.RENAME_NOREPLACE)
}

func renameError(err error) *APIError {
	if errors.Is(err, unix.EEXIST) {
		return apiError(errExists, msgExists)
	}
	return classifyOpError(err)
}

// classifyOpError maps a filesystem failure from a copy, move or rename to
// one distinct pinned message per cause (OB-033), so the notice explains
// itself instead of collapsing everything into "Operation failed". Messages
// carry no paths (OB-009); an unrecognized cause stays the generic failure.
func classifyOpError(err error) *APIError {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return apiError(errCancelled, msgCancelled)
	case errors.Is(err, unix.EROFS):
		return apiError(errOperation, msgReadOnly)
	case errors.Is(err, unix.EACCES), errors.Is(err, unix.EPERM):
		return apiError(errOperation, msgWriteDenied)
	case errors.Is(err, unix.ENOSPC), errors.Is(err, unix.EDQUOT):
		return apiError(errOperation, msgNoSpace)
	case errors.Is(err, unix.ENOENT):
		return apiError(errBadSource, msgSourceGone)
	case errors.Is(err, unix.EEXIST):
		return apiError(errExists, msgExists)
	}
	if apiErr, ok := err.(*APIError); ok {
		return apiErr
	}
	return apiError(errOperation, msgOperation)
}

// checkSourceExists reports a vanished source before any guard that would
// mask it with a destination-worded message. The checks below re-validate
// through pinned descriptors, so this is an honest message, not a trust.
func checkSourceExists(clean string) *APIError {
	if _, err := os.Lstat(clean); err != nil {
		if errors.Is(err, unix.ENOENT) {
			return apiError(errBadSource, msgSourceGone)
		}
		return apiError(errBadSource, msgBadSource)
	}
	return nil
}

// renameEntry renames within the same folder. It never overwrites.
func renameEntry(path, name string) (string, *APIError) {
	return renameEntryWithHistory(path, name, nil)
}

func renameEntryWithHistory(path, name string, h *historyGuard) (string, *APIError) {
	clean, pathErr := expandTargetPath(path)
	if pathErr != nil {
		return "", pathErr
	}
	if apiErr := refusePhoneWritePath(clean); apiErr != nil {
		return "", apiErr
	}
	if nameErr := validNewName(name); nameErr != nil {
		return "", nameErr
	}
	sourceDir, err := filepath.EvalSymlinks(filepath.Dir(clean))
	if err != nil {
		return "", apiError(errBadSource, msgBadSource)
	}
	if !utf8.ValidString(sourceDir) {
		return "", apiError(errBadSource, msgUnsupportedName)
	}
	dirFd, err := openDirNoSymlinks(sourceDir)
	if err != nil {
		return "", apiError(errBadSource, msgBadSource)
	}
	defer unix.Close(dirFd)
	if err := h.check(dirFd, filepath.Base(clean)); err != nil {
		return "", err
	}
	if err := renameNoReplaceAt(dirFd, filepath.Base(clean), dirFd, name); err != nil {
		return "", renameError(err)
	}
	return filepath.Join(sourceDir, name), nil
}

// targetInsideSource checks the real destination, not the path string the UI
// sent. A symlinked ancestor can make a path look outside the source while it
// resolves back inside it; copying through that alias recurses forever.
func targetInsideSource(source, target string) bool {
	realSource, err := filepath.EvalSymlinks(source)
	if err != nil {
		return true
	}
	realTarget, err := filepath.EvalSymlinks(target)
	if err != nil {
		return true
	}
	if realTarget == realSource || strings.HasPrefix(realTarget, realSource+string(os.PathSeparator)) {
		return true
	}
	sourceInfo, err := os.Stat(realSource)
	if err != nil {
		return true
	}
	targetInfo, err := os.Stat(realTarget)
	if err != nil {
		return true
	}
	// OB-006: compare identity too, so an alias cannot fool the path check.
	return os.SameFile(sourceInfo, targetInfo)
}

// safeLinkTarget refuses absolute links and relative links that climb above
// the destination root. Root.Symlink writes the target verbatim, so a link
// that escapes here would point outside the folder the user chose.
func safeLinkTarget(relative, target string) bool {
	if target == "" || filepath.IsAbs(target) || strings.Contains(target, "\x00") {
		return false
	}
	joined := filepath.Clean(filepath.Join(filepath.Dir(relative), target))
	if joined == ".." || strings.HasPrefix(joined, ".."+string(os.PathSeparator)) {
		return false
	}
	return true
}

// copyWithContext checks cancellation and a pause between reads so a long file
// copy can stop at a bounded granularity without wrapping the reader.
func copyWithContext(ctx context.Context, dst io.Writer, src io.Reader) error {
	pooled := copyBuffers.Get().(*[]byte)
	defer copyBuffers.Put(pooled)
	buf := *pooled
	far := progressOf(ctx)
	for {
		if err := waitWhilePaused(ctx); err != nil {
			return err
		}
		n, readErr := src.Read(buf)
		if n > 0 {
			if wrote, err := dst.Write(buf[:n]); err != nil {
				return err
			} else if wrote != n {
				return io.ErrShortWrite
			}
			far.add(int64(n))
		}
		if readErr == io.EOF {
			return nil
		}
		if readErr != nil {
			return readErr
		}
	}
}

func trashEntry(ctx context.Context, path string) (string, *APIError) {
	return trashEntryWithHistory(ctx, path, nil)
}

func trashEntryWithHistory(ctx context.Context, path string, h *historyGuard) (string, *APIError) {
	clean, pathErr := expandTargetPath(path)
	if pathErr != nil {
		return "", pathErr
	}
	if rootPath, _, _, locErr := gvfsPhoneStoragePath(clean); locErr != nil {
		return "", locErr
	} else if rootPath != "" {
		return "", apiError(errTrashUnsupported, msgTrashUnsupported)
	}
	// the record may name the place a link on the way leads to
	real := clean
	if dir, err := filepath.EvalSymlinks(filepath.Dir(clean)); err == nil {
		real = filepath.Join(dir, filepath.Base(clean))
	}
	want := map[string]bool{clean: true, real: true}
	itemsOf := func(skip map[string]bool) []string {
		found := lookInTrash(want, skip)
		if real == clean {
			return found[clean]
		}
		return append(found[clean], found[real]...)
	}
	was, mode, statErr := stampAt(clean)
	before := trashEntryPaths(trashRootsOf(clean))
	// OB-010: a stuck gio call must release its worker on cancel or timeout.
	timed, cancel := gioContext(ctx)
	defer cancel()
	if err := h.check(unix.AT_FDCWD, clean); err != nil {
		return "", err
	}
	if err := gioRunner(timed, "trash", "--", clean); err != nil {
		if trashUnsupportedError(timed, err) {
			return "", apiError(errTrashUnsupported, msgTrashUnsupported)
		}
		return "", gioError(timed, err)
	}
	// Without one it is in the Trash all the same, only no Undo is offered.
	trashed := ""
	if found := itemsOf(before); len(found) > 0 {
		trashed = found[0]
	} else if statErr == nil {
		kind := KindFile
		if mode == unix.S_IFDIR {
			kind = KindDir
		}
		trashed = onlyAmong(itemsOf(nil), was, kind)
	}
	if h != nil && (trashed == "" || historyIDAt(unix.AT_FDCWD, trashed) != h.id) {
		h.id = ""
	}
	return trashed, nil
}

// openTargetInfo is a verified file path plus the content type that decides how
// it is opened. emptyFile is set when GIO called the file
// application/x-zerosize; extensionType holds the type resolved from the
// filename, if any, for the fallback when no zero-size handler is configured.
type openTargetInfo struct {
	path          string
	contentType   string
	emptyFile     bool
	extensionType string
}

// unsafeToOpen returns the path GIO should actually open, or the reason the
// path cannot be verified. Only a verified safe path may be handed to GIO:
// the string returned on failure must never be opened downstream.
// OB-008: the resolved path, not the supplied name, is what GIO opens.
// F4/F5: the check runs under the request deadline and refuses non-regular
// files, so a FIFO cannot block a worker before the deadline exists.
var openCheckedFile = func(ctx context.Context, name string, flag int, perm os.FileMode) (*os.File, error) {
	return os.OpenFile(name, flag, perm)
}

func inspectOpenTarget(ctx context.Context, path string) (openTargetInfo, *APIError) {
	refuse := func() (openTargetInfo, *APIError) {
		return openTargetInfo{}, apiError(errBadTarget, msgCannotCheck)
	}
	clean, pathErr := expandPath(path)
	if pathErr != nil {
		return refuse()
	}
	if hasDesktopExtension(clean) {
		return openTargetInfo{}, apiError(errUnsafeFile, msgUnsafeDesktop)
	}
	resolved, linkErr := filepath.EvalSymlinks(clean)
	if linkErr != nil {
		return refuse()
	}
	if hasDesktopExtension(resolved) {
		return openTargetInfo{}, apiError(errUnsafeFile, msgUnsafeDesktop)
	}
	info, err := os.Lstat(resolved)
	if err != nil || !info.Mode().IsRegular() {
		return refuse()
	}
	if err := ctx.Err(); err != nil {
		return openTargetInfo{}, apiError(errCancelled, msgCancelled)
	}
	file, err := openCheckedFile(ctx, resolved, os.O_RDONLY|unix.O_NOFOLLOW|unix.O_NONBLOCK, 0)
	if err != nil {
		return refuse()
	}
	defer file.Close()
	buf := make([]byte, headerProbeBytes)
	n, err := file.Read(buf)
	if err != nil && err != io.EOF {
		return refuse()
	}
	if err := ctx.Err(); err != nil {
		return openTargetInfo{}, apiError(errCancelled, msgCancelled)
	}
	if hasDesktopMarker(buf[:n]) {
		return openTargetInfo{}, apiError(errUnsafeFile, msgUnsafeDesktop)
	}
	// The last word is GIO's: it is the type `gio open` will act on. A query
	// that fails or times out refuses the open rather than guessing.
	// OB-027: GIO's own classification catches .kdelnk and other variants.
	contentType, err := gioContentType(ctx, resolved)
	if err != nil {
		if ctx.Err() != nil {
			return openTargetInfo{}, apiError(errCancelled, msgCancelled)
		}
		return refuse()
	}
	if desktopContentTypes[contentType] {
		return openTargetInfo{}, apiError(errUnsafeFile, msgUnsafeDesktop)
	}
	target := openTargetInfo{path: resolved, contentType: contentType}
	if contentType == zeroSizeContentType {
		target.emptyFile = true
		target.extensionType = extensionContentType(filepath.Base(resolved))
		if target.extensionType != "" && desktopContentTypes[target.extensionType] {
			return openTargetInfo{}, apiError(errUnsafeFile, msgUnsafeDesktop)
		}
	}
	return target, nil
}

func unsafeToOpen(ctx context.Context, path string) (string, *APIError) {
	target, apiErr := inspectOpenTarget(ctx, path)
	if apiErr != nil {
		return "", apiErr
	}
	return target.path, nil
}

func openEntry(ctx context.Context, path string) *APIError {
	clean, pathErr := expandTargetPath(path)
	if pathErr != nil {
		return pathErr
	}
	// Desktop entries can carry Exec lines. Nautilus and Dolphin both had
	// CVEs where opening one ran a command without a real prompt. We never
	// auto-execute one; the user can inspect it as text instead. This also
	// checks the target of a symlink whose name ends in something harmless.
	// OB-017: one deadline covers the guard and the activation. OB-004/F5:
	// it is created before the guard so a stuck check cannot hold a worker.
	timed, cancel := gioContext(ctx)
	defer cancel()
	// A folder is a legitimate open target. It has no desktop-entry payload,
	// so it goes straight to GIO; the content guard is only for files.
	if info, err := os.Stat(clean); err == nil && info.IsDir() {
		if err := gioRunner(timed, "open", "--", clean); err != nil {
			return openGioError(timed, err)
		}
		return nil
	}
	target, apiErr := inspectOpenTarget(timed, clean)
	if apiErr != nil {
		return apiErr
	}
	if target.emptyFile {
		return openEmptyFile(timed, target)
	}
	if err := gioRunner(timed, "open", "--", target.path); err != nil {
		return openGioError(timed, err)
	}
	return nil
}
