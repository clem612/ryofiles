// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func stubGioMimeInfo(t *testing.T, answer func(context.Context, string) (mimeAssociations, error)) {
	t.Helper()
	original := gioMimeInfo
	gioMimeInfo = answer
	t.Cleanup(func() { gioMimeInfo = original })
}

func writeOpenWithDesktop(t *testing.T, id, name, exec string) string {
	t.Helper()
	path := filepath.Join(os.Getenv("XDG_DATA_HOME"), "applications", id)
	body := "[Desktop Entry]\nType=Application\nName=" + name + "\nExec=" + exec + "\n"
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestParseMimeAssociations(t *testing.T) {
	output := []byte("Default application for “text/plain”: writer.desktop\n" +
		"Registered applications:\n" +
		"\twriter.desktop\n" +
		"\tvim.desktop\n" +
		"\t../evil.desktop\n" +
		"Recommended applications:\n" +
		"\tgedit.desktop\n" +
		"\tvim.desktop\n")
	assoc, err := parseMimeAssociations(output)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if assoc.Default != "writer.desktop" {
		t.Fatalf("default = %q", assoc.Default)
	}
	if strings.Join(assoc.Registered, ",") != "writer.desktop,vim.desktop" {
		t.Fatalf("registered = %q", assoc.Registered)
	}
	if strings.Join(assoc.Recommended, ",") != "gedit.desktop" {
		t.Fatalf("recommended = %q", assoc.Recommended)
	}

	noDefault, err := parseMimeAssociations([]byte("No default applications for “application/x-zerosize”\nRegistered applications:\n\tnvim.desktop\n"))
	if err != nil {
		t.Fatalf("no-default parse failed: %v", err)
	}
	if noDefault.Default != "" || len(noDefault.Registered) != 1 || noDefault.Registered[0] != "nvim.desktop" {
		t.Fatalf("no-default associations = %+v", noDefault)
	}
	if empty, err := parseMimeAssociations(nil); err != nil || empty.Default != "" || len(empty.Registered) != 0 {
		t.Fatalf("empty parse = %+v, %v", empty, err)
	}
	for _, bad := range []string{
		"Default application for “text/plain”: ../evil.desktop\n",
		"Default application for “text/plain”: no-extension\n",
		"Default application for “text/plain”\n",
	} {
		if _, err := parseMimeAssociations([]byte(bad)); err == nil {
			t.Errorf("accepted malformed mime output %q", bad)
		}
	}
}

func TestOpenWithHandlersListsDefaultFirst(t *testing.T) {
	home := setupOpenFixture(t, "50:text/plain:*.txt\n")
	// GIO can offer Vim and Text Editor without a matching MimeType line.
	// Only the explicitly declared Writer can be saved as a new default.
	writeCatalogDesktop(t, filepath.Join(os.Getenv("XDG_DATA_HOME"), "applications", "writer.desktop"),
		"[Desktop Entry]\nType=Application\nName=Writer\nExec=writer %F\nMimeType=text/plain;\n")
	writeOpenWithDesktop(t, "vim.desktop", "Vim", "vim %F")
	writeOpenWithDesktop(t, "gedit.desktop", "Text Editor", "gedit %F")
	writeOpenWithDesktop(t, "missing.desktop", "Missing", "missing")
	if err := os.Remove(filepath.Join(os.Getenv("XDG_DATA_HOME"), "applications", "missing.desktop")); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(home, "notes.txt")
	if err := os.WriteFile(path, []byte("plain words\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	stubContentType(t, func(context.Context, string) (string, error) { return "text/plain", nil })
	var asked string
	stubGioMimeInfo(t, func(_ context.Context, mimeType string) (mimeAssociations, error) {
		asked = mimeType
		return mimeAssociations{
			Default:     "writer.desktop",
			Registered:  []string{"writer.desktop", "vim.desktop", "missing.desktop"},
			Recommended: []string{"gedit.desktop", "vim.desktop"},
		}, nil
	})
	calls := useCountingGio(t)

	result, apiErr := openWithHandlers(context.Background(), path)
	if apiErr != nil {
		t.Fatalf("openWithHandlers failed: %+v", apiErr)
	}
	if asked != "text/plain" || result.ContentType != "text/plain" {
		t.Fatalf("mime = %q, result type = %q", asked, result.ContentType)
	}
	if result.TypeLabel != "text/plain" || !result.CanSetDefault {
		t.Fatalf("type metadata = %q, canSetDefault=%v; want fallback MIME and settable", result.TypeLabel, result.CanSetDefault)
	}
	if len(result.Handlers) != 3 {
		t.Fatalf("handlers = %+v, want 3 resolved apps", result.Handlers)
	}
	want := []OpenWithApp{
		{ID: "writer.desktop", Name: "Writer", Default: true, Eligible: true},
		{ID: "vim.desktop", Name: "Vim"},
		{ID: "gedit.desktop", Name: "Text Editor"},
	}
	for i := range want {
		if result.Handlers[i] != want[i] {
			t.Fatalf("handler[%d] = %+v, want %+v", i, result.Handlers[i], want[i])
		}
	}
	if *calls != 0 {
		t.Fatal("listing handlers launched a command")
	}
}

func TestOpenWithHandlersEmptyFileUsesZeroSizeOrExtension(t *testing.T) {
	home := setupOpenFixture(t, "50:text/plain:*.txt\n")
	writeOpenWithDesktop(t, "zero.desktop", "Zero Handler", "zero %F")
	writeOpenWithDesktop(t, "editor.desktop", "Editor", "editor %F")
	path := filepath.Join(home, "new.txt")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	stubContentType(t, func(context.Context, string) (string, error) { return zeroSizeContentType, nil })

	var asked []string
	stubGioMimeInfo(t, func(_ context.Context, mimeType string) (mimeAssociations, error) {
		asked = append(asked, mimeType)
		if mimeType == "text/plain" {
			return mimeAssociations{Default: "editor.desktop", Registered: []string{"editor.desktop"}}, nil
		}
		return mimeAssociations{Registered: []string{"zero.desktop"}}, nil
	})

	result, apiErr := openWithHandlers(context.Background(), path)
	if apiErr != nil {
		t.Fatalf("empty openWithHandlers failed: %+v", apiErr)
	}
	if len(asked) != 2 || asked[0] != zeroSizeContentType || asked[1] != "text/plain" {
		t.Fatalf("asked = %q, want zero-size then extension", asked)
	}
	if result.ContentType != "text/plain" || len(result.Handlers) != 1 || result.Handlers[0].ID != "editor.desktop" || !result.Handlers[0].Default {
		t.Fatalf("extension result = %+v", result)
	}

	asked = nil
	stubGioMimeInfo(t, func(_ context.Context, mimeType string) (mimeAssociations, error) {
		asked = append(asked, mimeType)
		if mimeType == zeroSizeContentType {
			return mimeAssociations{Default: "zero.desktop", Registered: []string{"zero.desktop"}}, nil
		}
		t.Fatalf("asked for %q after the zero-size default was found", mimeType)
		return mimeAssociations{}, nil
	})
	result, apiErr = openWithHandlers(context.Background(), path)
	if apiErr != nil {
		t.Fatalf("zero default openWithHandlers failed: %+v", apiErr)
	}
	if len(asked) != 1 || asked[0] != zeroSizeContentType {
		t.Fatalf("asked = %q, want only zero-size", asked)
	}
	if result.ContentType != zeroSizeContentType || len(result.Handlers) != 1 || result.Handlers[0].ID != "zero.desktop" || !result.Handlers[0].Default {
		t.Fatalf("zero result = %+v", result)
	}
}

func TestOpenWithHandlersDiscoversDesktopMimeDeclarations(t *testing.T) {
	home := setupOpenFixture(t, "50:video/mp4:*.mp4\n")
	apps := filepath.Join(os.Getenv("XDG_DATA_HOME"), "applications")
	writeCatalogDesktop(t, filepath.Join(apps, "mpv.desktop"),
		"[Desktop Entry]\nType=Application\nName=mpv Media Player\nExec=mpv -- %U\nMimeType=video/mp4;\n")
	writeCatalogDesktop(t, filepath.Join(apps, "umpv.desktop"),
		"[Desktop Entry]\nType=Application\nName=umpv Media Player\nExec=umpv %U\nNoDisplay=true\nMimeType=video/mp4;\n")
	writeCatalogDesktop(t, filepath.Join(apps, "vlc.desktop"),
		"[Desktop Entry]\nType=Application\nName=VLC media player\nExec=vlc %U\nMimeType=video/mp4;\n")
	writeCatalogDesktop(t, filepath.Join(apps, "z-vlc-copy.desktop"),
		"[Desktop Entry]\nType=Application\nName=VLC media player\nExec=vlc %U\nMimeType=video/mp4;\n")
	writeCatalogDesktop(t, filepath.Join(apps, "hidden.desktop"),
		"[Desktop Entry]\nType=Application\nName=Hidden Player\nExec=hidden %U\nHidden=true\nMimeType=video/mp4;\n")
	writeCatalogDesktop(t, filepath.Join(apps, "audio.desktop"),
		"[Desktop Entry]\nType=Application\nName=Audio Player\nExec=audio %U\nMimeType=audio/mpeg;\n")
	writeCatalogDesktop(t, filepath.Join(apps, "valen.desktop"),
		"[Desktop Entry]\nType=Application\nName=Valen\nExec=valen %U\nCategories=AudioVideo;Audio;Player;\nMimeType=x-scheme-handler/valen;\n")
	path := filepath.Join(home, "clip.mp4")
	if err := os.WriteFile(path, []byte("fake video\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	stubContentType(t, func(context.Context, string) (string, error) { return "video/mp4", nil })
	stubGioMimeInfo(t, func(context.Context, string) (mimeAssociations, error) {
		return mimeAssociations{
			Default:    "mpv.desktop",
			Registered: []string{"mpv.desktop", "umpv.desktop"},
		}, nil
	})

	result, apiErr := openWithHandlers(context.Background(), path)
	if apiErr != nil {
		t.Fatalf("openWithHandlers failed: %+v", apiErr)
	}
	want := []OpenWithApp{
		{ID: "mpv.desktop", Name: "mpv Media Player", Default: true, Eligible: true},
		{ID: "vlc.desktop", Name: "VLC media player", Eligible: true},
	}
	if len(result.Handlers) != len(want) {
		t.Fatalf("handlers = %+v, want %+v", result.Handlers, want)
	}
	for i := range want {
		if result.Handlers[i] != want[i] {
			t.Fatalf("handler[%d] = %+v, want %+v", i, result.Handlers[i], want[i])
		}
	}
}

func TestOpenWithHandlersDiscoversAliasedDesktopMime(t *testing.T) {
	home := setupOpenFixture(t, "50:video/matroska:*.mkv\n")
	dataHome := os.Getenv("XDG_DATA_HOME")
	writeMimeAliases(t, dataHome, "video/x-matroska video/matroska\n")
	apps := filepath.Join(dataHome, "applications")
	writeCatalogDesktop(t, filepath.Join(apps, "mpv.desktop"),
		"[Desktop Entry]\nType=Application\nName=mpv Media Player\nExec=mpv -- %U\nMimeType=video/matroska;\n")
	writeCatalogDesktop(t, filepath.Join(apps, "vlc.desktop"),
		"[Desktop Entry]\nType=Application\nName=VLC media player\nExec=vlc %U\nMimeType=video/x-matroska;\n")
	path := filepath.Join(home, "clip.mkv")
	if err := os.WriteFile(path, []byte("fake video\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	stubContentType(t, func(context.Context, string) (string, error) { return "video/matroska", nil })
	stubGioMimeInfo(t, func(context.Context, string) (mimeAssociations, error) {
		return mimeAssociations{Default: "mpv.desktop", Registered: []string{"mpv.desktop"}}, nil
	})

	result, apiErr := openWithHandlers(context.Background(), path)
	if apiErr != nil {
		t.Fatalf("openWithHandlers failed: %+v", apiErr)
	}
	want := []OpenWithApp{
		{ID: "mpv.desktop", Name: "mpv Media Player", Default: true, Eligible: true},
		{ID: "vlc.desktop", Name: "VLC media player", Eligible: true},
	}
	if len(result.Handlers) != len(want) {
		t.Fatalf("handlers = %+v, want %+v", result.Handlers, want)
	}
	for i := range want {
		if result.Handlers[i] != want[i] {
			t.Fatalf("handler[%d] = %+v, want %+v", i, result.Handlers[i], want[i])
		}
	}
}

func TestOpenWithHandlersKeepsNoDisplayDefaultOnce(t *testing.T) {
	home := setupOpenFixture(t, "50:image/png:*.png\n")
	apps := filepath.Join(os.Getenv("XDG_DATA_HOME"), "applications")
	writeCatalogDesktop(t, filepath.Join(apps, "com.google.Chrome.desktop"),
		"[Desktop Entry]\nType=Application\nName=Google Chrome\nExec=chrome %U\nNoDisplay=true\nMimeType=image/png;\n")
	writeCatalogDesktop(t, filepath.Join(apps, "google-chrome.desktop"),
		"[Desktop Entry]\nType=Application\nName=Google Chrome\nExec=chrome %U\nMimeType=image/png;\n")
	writeCatalogDesktop(t, filepath.Join(apps, "org.kde.gwenview.desktop"),
		"[Desktop Entry]\nType=Application\nName=Gwenview\nExec=gwenview %F\nMimeType=image/png;\n")
	writeCatalogDesktop(t, filepath.Join(apps, "ryoku-set-wallpaper.desktop"),
		"[Desktop Entry]\nType=Application\nName=Set as Ryoku Wallpaper\nExec=ryogami wallpaper import %f\nMimeType=image/png;\n")
	path := filepath.Join(home, "shot.png")
	if err := os.WriteFile(path, []byte("fake image\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	stubContentType(t, func(context.Context, string) (string, error) { return "image/png", nil })
	stubGioMimeInfo(t, func(context.Context, string) (mimeAssociations, error) {
		return mimeAssociations{
			Default:    "com.google.Chrome.desktop",
			Registered: []string{"com.google.Chrome.desktop", "google-chrome.desktop"},
		}, nil
	})

	result, apiErr := openWithHandlers(context.Background(), path)
	if apiErr != nil {
		t.Fatalf("openWithHandlers failed: %+v", apiErr)
	}
	want := []OpenWithApp{
		{ID: "com.google.Chrome.desktop", Name: "Google Chrome", Default: true, Eligible: true},
		{ID: "org.kde.gwenview.desktop", Name: "Gwenview", Eligible: true},
		{ID: "ryoku-set-wallpaper.desktop", Name: "Set as Ryoku Wallpaper", Eligible: true},
	}
	if len(result.Handlers) != len(want) {
		t.Fatalf("handlers = %+v, want %+v", result.Handlers, want)
	}
	for i := range want {
		if result.Handlers[i] != want[i] {
			t.Fatalf("handler[%d] = %+v, want %+v", i, result.Handlers[i], want[i])
		}
	}
}

func TestOpenWithRefusesFoldersAndUnsafeTargets(t *testing.T) {
	home := setupOpenFixture(t, "50:text/plain:*.txt\n")
	desktop := writeOpenWithDesktop(t, "editor.desktop", "Editor", "editor %F")
	folder := filepath.Join(home, "folder")
	if err := os.Mkdir(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	desktopEntry := filepath.Join(home, "thing.desktop")
	if err := os.WriteFile(desktopEntry, []byte("[Desktop Entry]\nType=Application\nName=X\nExec=true\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(home, "notes.txt")
	if err := os.WriteFile(marker, []byte("[Desktop Entry]\nExec=true\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	plain := filepath.Join(home, "plain.txt")
	if err := os.WriteFile(plain, []byte("plain words\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	linkDir := filepath.Join(home, "link-folder")
	if err := os.Symlink(folder, linkDir); err != nil {
		t.Fatal(err)
	}
	stubContentType(t, func(context.Context, string) (string, error) { return "text/plain", nil })
	stubGioMimeInfo(t, func(context.Context, string) (mimeAssociations, error) {
		return mimeAssociations{Default: "editor.desktop"}, nil
	})
	launchCalls := new([][]string)
	useFakeGio(t, func(_ context.Context, args ...string) error {
		*launchCalls = append(*launchCalls, append([]string(nil), args...))
		return nil
	})

	for _, folderPath := range []string{folder, linkDir} {
		if _, apiErr := openWithHandlers(context.Background(), folderPath); apiErr == nil || apiErr.Code != errBadTarget || apiErr.Message != msgOpenWithFile {
			t.Fatalf("openWithHandlers(%q) = %+v, want %s", folderPath, apiErr, msgOpenWithFile)
		}
		if apiErr := openEntryWithApp(context.Background(), folderPath, "editor.desktop"); apiErr == nil || apiErr.Code != errBadTarget || apiErr.Message != msgOpenWithFile {
			t.Fatalf("openEntryWithApp(%q) = %+v, want %s", folderPath, apiErr, msgOpenWithFile)
		}
	}
	for _, unsafe := range []string{desktopEntry, marker} {
		if _, apiErr := openWithHandlers(context.Background(), unsafe); apiErr == nil || apiErr.Code != errUnsafeFile || apiErr.Message != msgUnsafeDesktop {
			t.Fatalf("openWithHandlers(%q) = %+v, want %s", unsafe, apiErr, msgUnsafeDesktop)
		}
		if apiErr := openEntryWithApp(context.Background(), unsafe, "editor.desktop"); apiErr == nil || apiErr.Code != errUnsafeFile || apiErr.Message != msgUnsafeDesktop {
			t.Fatalf("openEntryWithApp(%q) = %+v, want %s", unsafe, apiErr, msgUnsafeDesktop)
		}
	}
	if apiErr := openEntryWithApp(context.Background(), plain, "editor.desktop"); apiErr != nil {
		t.Fatalf("plain launch failed: %+v", apiErr)
	}
	if len(*launchCalls) != 1 {
		t.Fatalf("launch calls = %q, want one", *launchCalls)
	}
	wantArgs := []string{"launch", "--", desktop, plain}
	for i := range wantArgs {
		if (*launchCalls)[0][i] != wantArgs[i] {
			t.Fatalf("launch args = %q, want %q", (*launchCalls)[0], wantArgs)
		}
	}
}

func TestOpenWithAppLaunchValidationAndSymlink(t *testing.T) {
	home := setupOpenFixture(t, "50:text/plain:*.txt\n")
	desktop := writeOpenWithDesktop(t, "editor.desktop", "Editor", "editor %F")
	hiddenPath := filepath.Join(os.Getenv("XDG_DATA_HOME"), "applications", "hidden.desktop")
	if err := os.WriteFile(hiddenPath, []byte("[Desktop Entry]\nType=Application\nName=Hidden\nExec=hidden %F\nHidden=true\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	real := filepath.Join(home, "real.txt")
	if err := os.WriteFile(real, []byte("plain words\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(home, "link.txt")
	if err := os.Symlink(real, link); err != nil {
		t.Fatal(err)
	}
	stubContentType(t, func(context.Context, string) (string, error) { return "text/plain", nil })
	var calls [][]string
	useFakeGio(t, func(ctx context.Context, args ...string) error {
		if _, ok := ctx.Deadline(); !ok {
			t.Error("launch has no deadline")
		}
		calls = append(calls, append([]string(nil), args...))
		return nil
	})

	if apiErr := openEntryWithApp(context.Background(), link, "../evil.desktop"); apiErr == nil || apiErr.Code != errBadRequest || apiErr.Message != msgOpenAppInvalid {
		t.Fatalf("invalid id = %+v, want %s", apiErr, msgOpenAppInvalid)
	}
	if apiErr := openEntryWithApp(context.Background(), link, "missing.desktop"); apiErr == nil || apiErr.Code != errOperation || apiErr.Message != msgOpenAppMissing {
		t.Fatalf("missing app = %+v, want %s", apiErr, msgOpenAppMissing)
	}
	if apiErr := openEntryWithApp(context.Background(), link, "hidden.desktop"); apiErr == nil || apiErr.Code != errOperation || apiErr.Message != msgOpenAppMissing {
		t.Fatalf("hidden app = %+v, want %s", apiErr, msgOpenAppMissing)
	}
	if len(calls) != 0 {
		t.Fatalf("gio called before validation: %q", calls)
	}
	if apiErr := openEntryWithApp(context.Background(), link, "editor.desktop"); apiErr != nil {
		t.Fatalf("launch failed: %+v", apiErr)
	}
	if len(calls) != 1 {
		t.Fatalf("launch calls = %q, want one", calls)
	}
	want := []string{"launch", "--", desktop, real}
	for i := range want {
		if calls[0][i] != want[i] {
			t.Fatalf("launch args = %q, want %q", calls[0], want)
		}
	}
}

func TestResolveOpenWithHandlersCapsAtLimit(t *testing.T) {
	setupOpenFixture(t, "50:text/plain:*.txt\n")
	registered := make([]string, 0, maxOpenWithHandlers)
	writeOpenWithDesktop(t, "default.desktop", "Default", "default %F")
	for i := 0; i < maxOpenWithHandlers; i++ {
		id := "app-" + strconv.Itoa(i) + ".desktop"
		writeOpenWithDesktop(t, id, "App "+strconv.Itoa(i), "app %F")
		registered = append(registered, id)
	}
	handlers := resolveOpenWithHandlers("text/plain", mimeAssociations{
		Default:    "default.desktop",
		Registered: registered,
	})
	if len(handlers) != maxOpenWithHandlers {
		t.Fatalf("handlers = %d, want cap %d", len(handlers), maxOpenWithHandlers)
	}
	if !handlers[0].Default || handlers[0].ID != "default.desktop" {
		t.Fatalf("first handler = %+v, want default first", handlers[0])
	}
}

func TestOpenWithMapsGioErrorsAndCancellation(t *testing.T) {
	home := setupOpenFixture(t, "50:text/plain:*.txt\n")
	writeOpenWithDesktop(t, "editor.desktop", "Editor", "editor %F")
	path := filepath.Join(home, "note.txt")
	if err := os.WriteFile(path, []byte("plain words\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	stubContentType(t, func(context.Context, string) (string, error) { return "text/plain", nil })

	stubGioMimeInfo(t, func(context.Context, string) (mimeAssociations, error) {
		return mimeAssociations{}, &gioCommandError{err: errors.New("exit status 1"), stderr: "gio: No default applications"}
	})
	if _, apiErr := openWithHandlers(context.Background(), path); apiErr == nil || apiErr.Code != errOperation || apiErr.Message != msgNoDefaultApp {
		t.Fatalf("mime error = %+v, want %s", apiErr, msgNoDefaultApp)
	}
	stubGioMimeInfo(t, func(context.Context, string) (mimeAssociations, error) {
		return mimeAssociations{}, context.Canceled
	})
	if _, apiErr := openWithHandlers(context.Background(), path); apiErr == nil || apiErr.Code != errCancelled || apiErr.Message != msgCancelled {
		t.Fatalf("mime cancelled = %+v, want %s", apiErr, msgCancelled)
	}

	useFakeGio(t, func(context.Context, ...string) error { return context.Canceled })
	if apiErr := openEntryWithApp(context.Background(), path, "editor.desktop"); apiErr == nil || apiErr.Code != errCancelled || apiErr.Message != msgCancelled {
		t.Fatalf("launch cancelled = %+v, want %s", apiErr, msgCancelled)
	}
	useFakeGio(t, func(context.Context, ...string) error { return errors.New("gio failed") })
	if apiErr := openEntryWithApp(context.Background(), path, "editor.desktop"); apiErr == nil || apiErr.Code != errOperation || apiErr.Message != msgOpenFailed {
		t.Fatalf("launch failure = %+v, want %s", apiErr, msgOpenFailed)
	}
}

func defaultDesktopBody(name, mimeType string, extra string) string {
	return "[Desktop Entry]\nType=Application\nName=" + name + "\nExec=" + strings.ToLower(name) + " %F\n" + extra + "MimeType=" + mimeType + ";\n"
}

func TestOpenWithDefaultRequiresDisplayedType(t *testing.T) {
	home := setupOpenFixture(t, "")
	apps := filepath.Join(os.Getenv("XDG_DATA_HOME"), "applications")
	writeCatalogDesktop(t, filepath.Join(apps, "both.desktop"), defaultDesktopBody("Both", "text/plain;image/png", ""))
	path := filepath.Join(home, "item")
	if err := os.WriteFile(path, []byte("replacement"), 0o600); err != nil {
		t.Fatal(err)
	}
	config, err := userMimeAppsPath()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(config), 0o700); err != nil {
		t.Fatal(err)
	}
	const original = "[Default Applications]\ntext/plain=writer.desktop\nimage/png=viewer.desktop\n"
	stubContentType(t, func(context.Context, string) (string, error) { return "image/png", nil })
	stubGioMimeInfo(t, func(context.Context, string) (mimeAssociations, error) {
		return mimeAssociations{}, nil
	})
	// The path now holds a PNG. Even an app that handles both types cannot
	// turn a choice made for text into a preference for every PNG.
	for _, cmd := range []string{"setOpenWithDefault", "clearOpenWithDefault"} {
		for _, extra := range []string{`,"expectedContentType":"text/plain"`, ""} {
			if err := os.WriteFile(config, []byte(original), 0o600); err != nil {
				t.Fatal(err)
			}
			line := `{"id":1,"cmd":"` + cmd + `","path":` + strconv.Quote(path) + extra
			if cmd == "setOpenWithDefault" {
				line += `,"desktopId":"both.desktop"`
			}
			req, err := parseRequest(line + "}")
			if err != nil {
				t.Fatal(err)
			}
			if _, failure := Handle(req); failure == nil || failure.Code != errChanged {
				t.Errorf("%s %q returned %+v, want a changed type error", cmd, extra, failure)
			}
			if contents, err := os.ReadFile(config); err != nil || string(contents) != original {
				t.Errorf("%s %q changed defaults: %q, %v", cmd, extra, contents, err)
			}
		}
	}
}

func TestOpenWithDefaultSetAndClearPerType(t *testing.T) {
	home := setupOpenFixture(t, "50:text/plain:*.txt\n")
	apps := filepath.Join(os.Getenv("XDG_DATA_HOME"), "applications")
	writeCatalogDesktop(t, filepath.Join(apps, "writer.desktop"), defaultDesktopBody("Writer", "text/plain", ""))
	writeCatalogDesktop(t, filepath.Join(apps, "vim.desktop"), defaultDesktopBody("Vim", "text/plain", ""))
	writeCatalogDesktop(t, filepath.Join(apps, "headless.desktop"), defaultDesktopBody("Headless", "text/plain", "NoDisplay=true\n"))
	writeCatalogDesktop(t, filepath.Join(apps, "hidden.desktop"), defaultDesktopBody("Hidden", "text/plain", "Hidden=true\n"))
	writeCatalogDesktop(t, filepath.Join(apps, "editor.desktop"), defaultDesktopBody("Editor", "text/html", ""))
	writeCatalogDesktop(t, filepath.Join(apps, "firefox.desktop"), defaultDesktopBody("Firefox", "text/html", ""))
	writeCatalogDesktop(t, filepath.Join(apps, "mpv.desktop"), defaultDesktopBody("mpv", "video/mp4", ""))
	path := filepath.Join(home, "notes.txt")
	if err := os.WriteFile(path, []byte("plain words\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	configPath, err := userMimeAppsPath()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(configPath), 0o755); err != nil {
		t.Fatal(err)
	}
	initial := "[Default Applications]\ntext/html=firefox.desktop;\nvideo/mp4=mpv.desktop;\n[Added Associations]\ntext/html=firefox.desktop;\n"
	if err := os.WriteFile(configPath, []byte(initial), 0o600); err != nil {
		t.Fatal(err)
	}
	stubContentType(t, func(context.Context, string) (string, error) { return "text/plain", nil })
	stubGioMimeInfo(t, func(_ context.Context, mimeType string) (mimeAssociations, error) {
		data, _ := os.ReadFile(configPath)
		switch mimeType {
		case "text/plain":
			if strings.Contains(string(data), "text/plain=vim.desktop") {
				return mimeAssociations{Default: "vim.desktop", Registered: []string{"vim.desktop", "writer.desktop"}}, nil
			}
			if strings.Contains(string(data), "text/plain=headless.desktop") {
				return mimeAssociations{Default: "headless.desktop", Registered: []string{"headless.desktop", "writer.desktop"}}, nil
			}
			return mimeAssociations{Default: "writer.desktop", Registered: []string{"writer.desktop", "vim.desktop"}}, nil
		case "application/x-zerosize":
			return mimeAssociations{Registered: []string{"writer.desktop"}}, nil
		default:
			return mimeAssociations{}, nil
		}
	})

	result, apiErr := openWithHandlers(context.Background(), path)
	if apiErr != nil {
		t.Fatalf("openWithHandlers failed: %+v", apiErr)
	}
	if result.ContentType != "text/plain" || result.DefaultID != "writer.desktop" || result.DefaultOverridden {
		t.Fatalf("initial result = %+v, want system default not overridden", result)
	}

	result, apiErr = setOpenWithDefault(context.Background(), path, "vim.desktop", "text/plain")
	if apiErr != nil {
		t.Fatalf("setOpenWithDefault failed: %+v", apiErr)
	}
	if result.ContentType != "text/plain" || result.DefaultID != "vim.desktop" || !result.DefaultOverridden {
		t.Fatalf("set result = %+v, want vim override", result)
	}
	if len(result.Handlers) == 0 || result.Handlers[0].ID != "vim.desktop" || !result.Handlers[0].Default {
		t.Fatalf("handlers after set = %+v, want vim first and default", result.Handlers)
	}
	wantSet := "[Default Applications]\ntext/html=firefox.desktop;\nvideo/mp4=mpv.desktop;\ntext/plain=vim.desktop\n[Added Associations]\ntext/html=firefox.desktop;\n"
	assertFileText(t, configPath, wantSet)

	result, apiErr = setOpenWithDefault(context.Background(), path, "headless.desktop", "text/plain")
	if apiErr != nil {
		t.Fatalf("NoDisplay default rejected: %+v", apiErr)
	}
	if result.DefaultID != "headless.desktop" || !result.DefaultOverridden {
		t.Fatalf("headless result = %+v, want NoDisplay default", result)
	}

	if _, apiErr := setOpenWithDefault(context.Background(), path, "editor.desktop", "text/plain"); apiErr == nil || apiErr.Code != errUnsupported || apiErr.Message != msgOpenWithDefaultUnsupported {
		t.Fatalf("unsupported app = %+v, want %s", apiErr, msgOpenWithDefaultUnsupported)
	}
	if _, apiErr := setOpenWithDefault(context.Background(), path, "hidden.desktop", "text/plain"); apiErr == nil || apiErr.Code != errOperation || apiErr.Message != msgOpenAppMissing {
		t.Fatalf("hidden app = %+v, want %s", apiErr, msgOpenAppMissing)
	}
	if _, apiErr := setOpenWithDefault(context.Background(), path, "missing.desktop", "text/plain"); apiErr == nil || apiErr.Code != errOperation || apiErr.Message != msgOpenAppMissing {
		t.Fatalf("missing app = %+v, want %s", apiErr, msgOpenAppMissing)
	}
	if _, apiErr := setOpenWithDefault(context.Background(), path, "../vim.desktop", "text/plain"); apiErr == nil || apiErr.Code != errBadRequest || apiErr.Message != msgOpenAppInvalid {
		t.Fatalf("invalid app = %+v, want %s", apiErr, msgOpenAppInvalid)
	}
	if _, apiErr := setOpenWithDefault(context.Background(), path, "", "text/plain"); apiErr == nil || apiErr.Code != errBadRequest || apiErr.Message != msgOpenAppInvalid {
		t.Fatalf("empty app = %+v, want %s", apiErr, msgOpenAppInvalid)
	}
	// The rejected attempts must not have changed the working override.
	data, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "text/plain=headless.desktop\n") {
		t.Fatalf("rejected set altered config: %q", data)
	}
	if strings.Contains(string(data), "hidden.desktop") || strings.Contains(string(data), "editor.desktop") {
		t.Fatalf("rejected app leaked into config: %q", data)
	}

	result, apiErr = clearOpenWithDefault(context.Background(), path, "text/plain")
	if apiErr != nil {
		t.Fatalf("clearOpenWithDefault failed: %+v", apiErr)
	}
	if result.DefaultID != "writer.desktop" || result.DefaultOverridden {
		t.Fatalf("clear result = %+v, want system default", result)
	}
	wantClear := "[Default Applications]\ntext/html=firefox.desktop;\nvideo/mp4=mpv.desktop;\n[Added Associations]\ntext/html=firefox.desktop;\n"
	assertFileText(t, configPath, wantClear)
}

func TestOpenWithReportsTypeLabelAndRefusesGenericDefault(t *testing.T) {
	home := setupOpenFixture(t, "50:application/octet-stream:*.bin\n")
	writeMimePackages(t, os.Getenv("XDG_DATA_HOME"), `<mime-info xmlns="http://www.freedesktop.org/standards/shared-mime-info">
  <mime-type type="application/octet-stream">
    <comment>Binary data</comment>
  </mime-type>
</mime-info>
`)
	apps := filepath.Join(os.Getenv("XDG_DATA_HOME"), "applications")
	writeCatalogDesktop(t, filepath.Join(apps, "writer.desktop"), defaultDesktopBody("Writer", "application/octet-stream", ""))
	path := filepath.Join(home, "blob.bin")
	if err := os.WriteFile(path, []byte{1, 2, 3}, 0o600); err != nil {
		t.Fatal(err)
	}
	stubContentType(t, func(context.Context, string) (string, error) { return "application/octet-stream", nil })
	stubGioMimeInfo(t, func(context.Context, string) (mimeAssociations, error) {
		return mimeAssociations{Default: "writer.desktop", Registered: []string{"writer.desktop"}}, nil
	})

	result, apiErr := openWithHandlers(context.Background(), path)
	if apiErr != nil {
		t.Fatalf("openWithHandlers failed: %+v", apiErr)
	}
	if result.ContentType != "application/octet-stream" || result.TypeLabel != "Binary data" || result.CanSetDefault {
		t.Fatalf("generic result = %+v, want label and no default support", result)
	}
	if _, apiErr := setOpenWithDefault(context.Background(), path, "writer.desktop", "application/octet-stream"); apiErr == nil || apiErr.Code != errUnsupported || apiErr.Message != msgOpenWithDefaultGeneric {
		t.Fatalf("generic default = %+v, want %s", apiErr, msgOpenWithDefaultGeneric)
	}
	configPath, err := userMimeAppsPath()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(configPath); !os.IsNotExist(err) {
		t.Fatalf("generic default wrote config: %v", err)
	}
}

func TestOpenWithDefaultAcceptsAliasAndReportsSaveFailure(t *testing.T) {
	home := setupOpenFixture(t, "50:video/matroska:*.mkv\n")
	dataHome := os.Getenv("XDG_DATA_HOME")
	writeMimeAliases(t, dataHome, "video/x-matroska video/matroska\n")
	apps := filepath.Join(dataHome, "applications")
	writeCatalogDesktop(t, filepath.Join(apps, "mpv.desktop"), defaultDesktopBody("mpv", "video/matroska", ""))
	writeCatalogDesktop(t, filepath.Join(apps, "vlc.desktop"), defaultDesktopBody("VLC", "video/x-matroska", ""))
	path := filepath.Join(home, "clip.mkv")
	if err := os.WriteFile(path, []byte("fake video\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	stubContentType(t, func(context.Context, string) (string, error) { return "video/matroska", nil })
	stubGioMimeInfo(t, func(context.Context, string) (mimeAssociations, error) {
		return mimeAssociations{Default: "vlc.desktop", Registered: []string{"mpv.desktop", "vlc.desktop"}}, nil
	})
	result, apiErr := setOpenWithDefault(context.Background(), path, "vlc.desktop", "video/matroska")
	if apiErr != nil {
		t.Fatalf("alias default rejected: %+v", apiErr)
	}
	if result.DefaultID != "vlc.desktop" || !result.DefaultOverridden {
		t.Fatalf("alias result = %+v", result)
	}
	configPath, err := userMimeAppsPath()
	if err != nil {
		t.Fatal(err)
	}
	assertFileText(t, configPath, "[Default Applications]\nvideo/matroska=vlc.desktop\n")

	if err := os.Remove(configPath); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(configPath, 0o700); err != nil {
		t.Fatal(err)
	}
	if _, apiErr := setOpenWithDefault(context.Background(), path, "mpv.desktop", "video/matroska"); apiErr == nil || apiErr.Code != errOperation || apiErr.Message != msgOpenWithDefaultSave {
		t.Fatalf("save failure = %+v, want %s", apiErr, msgOpenWithDefaultSave)
	}
	if _, apiErr := clearOpenWithDefault(context.Background(), path, "video/matroska"); apiErr == nil || apiErr.Code != errOperation || apiErr.Message != msgOpenWithDefaultSave {
		t.Fatalf("clear save failure = %+v, want %s", apiErr, msgOpenWithDefaultSave)
	}
}
