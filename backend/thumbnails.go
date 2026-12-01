package main

import (
	"bytes"
	"context"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

const (
	thumbnailSize      = 128
	thumbnailMaxSize   = 256
	thumbnailMax       = 1024
	thumbnailTimeout   = 8 * time.Second
	failRecordTTL      = 7 * 24 * time.Hour
	maxCachedPNG       = 4 << 20
	maxConcurrentThumb = 2
	failurePruneEvery  = uint64(64)
)

// One render per key at a time, and a hard ceiling on decoders in flight. A
// folder with 1000 files must not start 1000 ffmpeg processes.
var (
	thumbnailSlots   = make(chan struct{}, maxConcurrentThumb)
	failureWrites    atomic.Uint64
	thumbnailFlights = struct {
		sync.Mutex
		byKey map[string]*thumbnailFlight
	}{byKey: make(map[string]*thumbnailFlight)}
)

type thumbnailFlight struct {
	done   chan struct{}
	result ThumbnailResult
	err    *APIError
}

// thumbnailCacheDir is private to the app and under the user's cache, never
// beside the source file. We keep our own namespace so we never display a PNG
// another app wrote and never prune another app's cache.
func thumbnailCacheDir() (string, *APIError) {
	base := os.Getenv("XDG_CACHE_HOME")
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil || home == "" {
			return "", apiError(errNoCache, msgNoCache)
		}
		base = filepath.Join(home, ".cache")
	}
	return filepath.Join(base, "ryofiles", "thumbnails"), nil
}

// thumbnailDirs returns the cache and failure directories, both 0700.
func thumbnailDirs() (string, string, *APIError) {
	root, err := thumbnailCacheDir()
	if err != nil {
		return "", "", err
	}
	normal := filepath.Join(root, "normal")
	failed := filepath.Join(root, "fail", "ryofiles-1.0")
	for _, dir := range []string{normal, failed} {
		if mkdirErr := os.MkdirAll(dir, 0o700); mkdirErr != nil {
			return "", "", apiError(errCache, msgCacheFailed)
		}
		// MkdirAll does not change the mode of a directory that already
		// exists, so enforce the private mode on every call.
		if chmodErr := os.Chmod(dir, 0o700); chmodErr != nil {
			return "", "", apiError(errCache, msgCacheFailed)
		}
	}
	removeLegacyCache(root)
	return normal, failed, nil
}

// removeLegacyCache drops flat PNGs from the old unsandboxed cache layout.
// They are 32 hex characters plus .png and live at the old cache root. The
// current layout never reads them, and the old decoder was not sandboxed, so
// they are removed instead of migrated.
func removeLegacyCache(root string) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return
	}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || len(name) != 36 || !strings.HasSuffix(name, ".png") {
			continue
		}
		if _, err := hex.DecodeString(name[:32]); err == nil {
			os.Remove(filepath.Join(root, name))
		}
	}
}

// thumbnailKey is the MD5 of the canonical file URI, as the freedesktop
// thumbnail standard specifies. Validity is checked through PNG metadata.
func thumbnailKey(path string) string {
	sum := md5.Sum([]byte(fileURI(path)))
	return hex.EncodeToString(sum[:])
}

// cachePath keeps a cache key a single path element, so a join cannot escape
// the cache root. The key is checked rather than assumed because callers can
// pass one that did not come from thumbnailKey.
func cachePath(root, key string) (string, bool) {
	if key == "" || key == "." || key == ".." || filepath.Base(key) != key || strings.ContainsAny(key, `/\`) {
		return "", false
	}
	path := filepath.Join(root, key+".png")
	if !strings.HasPrefix(path, filepath.Clean(root)+string(os.PathSeparator)) {
		return "", false
	}
	return path, true
}

// decoderFor refuses extensions we do not handle, and keeps the decoder
// choice outside the parsed file name.
func decoderFor(path string) string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".pdf":
		return "pdftoppm"
	case ".mp4", ".mkv", ".webm", ".avi", ".mov":
		return "ffmpeg"
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".bmp", ".avif":
		// Even still images are decoded in the sandbox. QML never loads
		// bytes from the original file into an image decoder.
		return "ffmpeg"
	}
	return ""
}

// sourceMatchesDecoder checks the leading bytes for the families whose format
// signatures are documented and short. Every render still runs in the sandbox;
// this refuses an obvious mismatch before a decoder is chosen by filename.
// F10: JPEG, AVIF and video containers remain pending because their checks
// need deeper parsing that has not been verified from primary sources.
func sourceMatchesDecoder(path string, signature []byte, n int) bool {
	ext := strings.ToLower(filepath.Ext(path))
	has := func(prefix string) bool {
		return n >= len(prefix) && bytes.Equal(signature[:len(prefix)], []byte(prefix))
	}
	switch ext {
	case ".pdf":
		return has("%PDF-")
	case ".png":
		return n >= 8 && bytes.Equal(signature[:8], []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a})
	case ".webp":
		return n >= 12 && has("RIFF") && bytes.Equal(signature[8:12], []byte("WEBP"))
	case ".gif":
		return has("GIF87a") || has("GIF89a")
	case ".bmp":
		return has("BM")
	default:
		return true
	}
}

func thumbnailFor(path string, size int) (ThumbnailResult, *APIError) {
	return thumbnailForContext(context.Background(), path, size)
}

func thumbnailForContext(ctx context.Context, path string, size int) (ThumbnailResult, *APIError) {
	clean, pathErr := expandPath(path)
	if pathErr != nil {
		return ThumbnailResult{}, pathErr
	}
	root, rootErr := thumbnailCacheDir()
	if rootErr != nil {
		return ThumbnailResult{}, rootErr
	}
	// Never thumbnail the cache itself, as the standard requires.
	if clean == root || strings.HasPrefix(clean, root+string(os.PathSeparator)) {
		return ThumbnailResult{}, apiError(errBadSource, msgCacheSource)
	}

	info, err := os.Stat(clean)
	if err != nil || !info.Mode().IsRegular() {
		return ThumbnailResult{}, apiError(errBadSource, msgBadSource)
	}
	// Check the source is readable before touching the cache at all, or a
	// permission change would be hidden by an old success or failure marker.
	file, err := os.Open(clean)
	if err != nil {
		return ThumbnailResult{}, apiError(errBadSource, msgBadSource)
	}
	signature := make([]byte, 12)
	n, _ := file.Read(signature)
	file.Close()
	decoder := decoderFor(clean)
	if decoder == "" {
		return ThumbnailResult{}, apiError(errUnsupported, msgUnsupported)
	}
	if !sourceMatchesDecoder(clean, signature, n) {
		if decoder == "pdftoppm" {
			return ThumbnailResult{}, apiError(errBadSource, msgNotPDF)
		}
		return ThumbnailResult{}, apiError(errBadSource, msgBadFormat)
	}
	if size <= 0 || size > thumbnailMaxSize {
		size = thumbnailSize
	}

	normal, failed, dirErr := thumbnailDirs()
	if dirErr != nil {
		return ThumbnailResult{}, dirErr
	}
	key := thumbnailKey(clean)
	uri := fileURI(clean)

	// Single flight: every tile asking for the same file waits on one render.
	thumbnailFlights.Lock()
	if flight, ok := thumbnailFlights.byKey[key]; ok {
		thumbnailFlights.Unlock()
		select {
		case <-flight.done:
			return flight.result, flight.err
		case <-ctx.Done():
			return ThumbnailResult{}, apiError(errCancelled, msgCancelled)
		}
	}
	flight := &thumbnailFlight{done: make(chan struct{})}
	thumbnailFlights.byKey[key] = flight
	thumbnailFlights.Unlock()
	// OB-001: cleanup must run on every exit, including an already-cancelled leader.
	defer func() {
		thumbnailFlights.Lock()
		delete(thumbnailFlights.byKey, key)
		thumbnailFlights.Unlock()
		close(flight.done)
	}()

	if err := ctx.Err(); err != nil {
		flight.err = apiError(errCancelled, msgCancelled)
		return ThumbnailResult{}, flight.err
	}
	thumbnailSlots <- struct{}{}
	if hit, ok := cachedThumbnail(normal, key, uri, info); ok {
		flight.result = ThumbnailResult{Path: clean, File: hit}
	} else if failRecorded(failed, key, uri, info) {
		flight.err = apiError(errThumbnail, msgNoPreview)
	} else {
		flight.result, flight.err = renderThumbnail(ctx, clean, info, decoder, normal, failed, key, uri, size)
	}
	<-thumbnailSlots

	return flight.result, flight.err
}

// cacheEntryInfo returns the cache path and its metadata after the checks
// shared by hits and failure markers: a regular private file owned by this
// user. Each caller applies its own lifetime policy before reading.
func cacheEntryInfo(root, key string) (string, os.FileInfo, bool) {
	path, ok := cachePath(root, key)
	if !ok {
		return "", nil, false
	}
	stat, err := os.Lstat(path)
	if err != nil || !stat.Mode().IsRegular() || stat.Mode().Perm() != 0o600 {
		return "", nil, false
	}
	if raw, ok := stat.Sys().(*syscall.Stat_t); ok && raw.Uid != uint32(os.Getuid()) {
		return "", nil, false
	}
	return path, stat, true
}

// cacheMetadataMatches reads the generated PNG and checks the metadata that
// ties it to the source file. Seconds are in the spec, but two same-size edits
// in one second would otherwise keep showing the old pixels. New entries also
// carry the nanosecond value; older entries without it are still accepted.
func cacheMetadataMatches(path, uri string, info os.FileInfo) bool {
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	meta, err := readPNGMetadata(data)
	if err != nil {
		return false
	}
	mtime := strconv.FormatInt(info.ModTime().Unix(), 10)
	size := strconv.FormatInt(info.Size(), 10)
	if !metadataMatches(meta, uri, mtime, size) {
		return false
	}
	if nano, ok := meta["X-Ryofiles::MTimeNano"]; ok && nano != strconv.FormatInt(info.ModTime().UnixNano(), 10) {
		return false
	}
	return true
}

// cachedThumbnail accepts a cache file only when it is a regular, private,
// owned file with metadata that still matches the source.
func cachedThumbnail(normal, key, uri string, info os.FileInfo) (string, bool) {
	path, stat, ok := cacheEntryInfo(normal, key)
	if !ok {
		return "", false
	}
	if stat.Size() == 0 || stat.Size() > maxCachedPNG {
		return "", false
	}
	if !cacheMetadataMatches(path, uri, info) {
		return "", false
	}
	return path, true
}

func renderThumbnail(parent context.Context, source string, info os.FileInfo, decoder, normal, failed, key, uri string, size int) (ThumbnailResult, *APIError) {
	ctx, cancel := context.WithTimeout(parent, thumbnailTimeout)
	defer cancel()
	// A cancelled or timed-out render is not a broken file. Only record a
	// failure marker when the context is still live.
	fail := func() {
		if ctx.Err() == nil {
			writeFailRecord(failed, key, uri, info)
		}
	}

	out, err := os.MkdirTemp(normal, ".render-")
	if err != nil {
		return ThumbnailResult{}, apiError(errCache, msgCacheFailed)
	}
	defer os.RemoveAll(out)

	var args []string
	produced := "thumb.png"
	if decoder == "pdftoppm" {
		args = []string{"-f", "1", "-l", "1", "-singlefile", "-png", "-scale-to", fmt.Sprint(size), "/in", "/out/page"}
		produced = "page.png"
	} else {
		// One thread keeps the 1 GiB address-space cap usable. Larger ffmpeg
		// thread pools reserve a stack per thread and hit EAGAIN.
		args = []string{"-nostdin", "-v", "error", "-y", "-i", "/in", "-threads", "1", "-filter_threads", "1",
			"-frames:v", "1", "-vf", fmt.Sprintf("scale=%d:%d:force_original_aspect_ratio=decrease", size, size),
			"-update", "1", "-f", "image2", "/out/thumb.png"}
	}

	command, cmdErr := sandboxCommand(ctx, decoder, args, source, out)
	if cmdErr != nil {
		return ThumbnailResult{}, apiError(errSandbox, msgSandbox)
	}
	if cmdErr := runSandbox(command); cmdErr != nil {
		fail()
		return ThumbnailResult{}, apiError(errThumbnail, msgCouldNotRead)
	}

	// OB-028: the decoder owns this directory, so never follow what it left.
	image, err := readRendered(filepath.Join(out, produced))
	if err != nil || !bytes.HasPrefix(image, pngSignature) {
		fail()
		return ThumbnailResult{}, apiError(errThumbnail, msgNoRender)
	}
	// Fully decode the generated PNG in Go before caching it. Go's PNG reader
	// is memory safe and checks every chunk, so Qt only ever sees a PNG we
	// have already validated.
	config, err := png.DecodeConfig(bytes.NewReader(image))
	if err != nil || config.Width > 512 || config.Height > 512 {
		fail()
		return ThumbnailResult{}, apiError(errThumbnail, msgInvalidPreview)
	}
	if _, err := png.Decode(bytes.NewReader(image)); err != nil {
		fail()
		return ThumbnailResult{}, apiError(errThumbnail, msgInvalidPreview)
	}
	image, err = writePNGMetadata(image, map[string]string{
		"Thumb::URI":            uri,
		"Thumb::MTime":          strconv.FormatInt(info.ModTime().Unix(), 10),
		"Thumb::Size":           strconv.FormatInt(info.Size(), 10),
		"X-Ryofiles::MTimeNano": strconv.FormatInt(info.ModTime().UnixNano(), 10),
		"Software":              "ryofiles 1.0",
	})
	if err != nil || len(image) > maxCachedPNG {
		fail()
		return ThumbnailResult{}, apiError(errThumbnail, msgNoRender)
	}

	target, ok := cachePath(normal, key)
	if !ok {
		return ThumbnailResult{}, apiError(errThumbnail, msgNoRender)
	}
	if err := writePrivateFile(target, image); err != nil {
		return ThumbnailResult{}, apiError(errCache, msgCacheFailed)
	}
	pruneThumbnails(normal)
	pruneThumbnails(failed)
	return ThumbnailResult{Path: source, File: target}, nil
}

// writePrivateFile writes to a temp file in the same directory and renames it,
// so a cache entry is always complete or absent, never half written.
func writePrivateFile(target string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(target), ".tmp-")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), target)
}

// writeFailRecord stores why a file failed, not just its key. A stale or
// swapped marker must never suppress previews for a different file.
func writeFailRecord(failed, key, uri string, info os.FileInfo) {
	data, err := writePNGMetadata(tinyPNG, map[string]string{
		"Thumb::URI":            uri,
		"Thumb::MTime":          strconv.FormatInt(info.ModTime().Unix(), 10),
		"Thumb::Size":           strconv.FormatInt(info.Size(), 10),
		"X-Ryofiles::MTimeNano": strconv.FormatInt(info.ModTime().UnixNano(), 10),
	})
	if err != nil {
		return
	}
	path, ok := cachePath(failed, key)
	if !ok {
		return
	}
	if err := writePrivateFile(path, data); err != nil {
		return
	}
	// OB-013: prune amortized, never on every failure, so a burst of bad
	// files cannot make one worker scan the cache for each request.
	if failureWrites.Add(1)%failurePruneEvery == 0 {
		pruneThumbnails(failed)
	}
}

func failRecorded(failed, key, uri string, info os.FileInfo) bool {
	path, stat, ok := cacheEntryInfo(failed, key)
	if !ok {
		return false
	}
	if time.Since(stat.ModTime()) >= failRecordTTL {
		os.Remove(path)
		return false
	}
	return cacheMetadataMatches(path, uri, info)
}

// pruneThumbnails keeps both cache areas bounded. Hidden temporary files are
// left alone because a render may still be using them.
func pruneThumbnails(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	type cached struct {
		path string
		time time.Time
	}
	files := make([]cached, 0, len(entries))
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || strings.HasPrefix(name, ".") || !strings.HasSuffix(name, ".png") {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		files = append(files, cached{path: filepath.Join(dir, name), time: info.ModTime()})
	}
	if len(files) <= thumbnailMax {
		return
	}
	sort.Slice(files, func(i, j int) bool { return files[i].time.Before(files[j].time) })
	for _, file := range files[:len(files)-thumbnailMax] {
		os.Remove(file.path)
	}
}
