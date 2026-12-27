// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func stubDefaultApp(t *testing.T, answer func(context.Context, string) (string, error)) {
	t.Helper()
	original := gioDefaultApp
	gioDefaultApp = answer
	t.Cleanup(func() { gioDefaultApp = original })
}

func setupOpenFixture(t *testing.T, globs string) (home string) {
	t.Helper()
	home = t.TempDir()
	root := t.TempDir()
	writeMimeFixture(t, root, globs, "")
	if err := os.MkdirAll(filepath.Join(root, "applications"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "system"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_DATA_HOME", root)
	t.Setenv("XDG_DATA_DIRS", filepath.Join(root, "system"))
	return home
}

func writeTestDesktop(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("[Desktop Entry]\nType=Application\nName=Test Editor\nExec=true\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestParseDefaultApplication(t *testing.T) {
	withDefault := []byte("Default application for “text/plain”: writer.desktop\nRegistered applications:\n\tnvim.desktop\n")
	got, err := parseDefaultApplication(withDefault)
	if err != nil || got != "writer.desktop" {
		t.Fatalf("got %q, %v; want writer.desktop", got, err)
	}
	noDefault := []byte("No default applications for “application/x-zerosize”\n")
	if got, err := parseDefaultApplication(noDefault); err != nil || got != "" {
		t.Fatalf("got %q, %v; want no default", got, err)
	}
	if got, err := parseDefaultApplication(nil); err != nil || got != "" {
		t.Fatalf("empty output = %q, %v", got, err)
	}
	for _, bad := range []string{
		"Default application for “text/plain”: ../evil.desktop\n",
		"Default application for “text/plain”: writer\n",
		"Default application for “text/plain”: /tmp/evil.desktop\n",
	} {
		if _, err := parseDefaultApplication([]byte(bad)); err == nil {
			t.Errorf("accepted malformed default output %q", bad)
		}
	}
}

func TestValidDesktopID(t *testing.T) {
	for _, good := range []string{
		"writer.desktop",
		"org.gnome.Nautilus.desktop",
		"nested-app.desktop",
	} {
		if !validDesktopID(good) {
			t.Errorf("rejected %q", good)
		}
	}
	for _, bad := range []string{
		"", ".", "..", "writer", "../writer.desktop",
		"dir/writer.desktop", "writer.desktop\x00", "-bad.desktop\n",
	} {
		if validDesktopID(bad) {
			t.Errorf("accepted %q", bad)
		}
	}
}

func TestFindDesktopFile(t *testing.T) {
	home := t.TempDir()
	root := t.TempDir()
	system := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_DATA_HOME", root)
	t.Setenv("XDG_DATA_DIRS", system)

	direct := filepath.Join(root, "applications", "ryofiles-test.desktop")
	writeTestDesktop(t, direct)
	if got, ok := findDesktopFile("ryofiles-test.desktop"); !ok || got != direct {
		t.Fatalf("direct lookup = %q, %v; want %q", got, ok, direct)
	}

	nested := filepath.Join(root, "applications", "nested", "dir", "ryofiles-test.desktop")
	writeTestDesktop(t, nested)
	if got, ok := findDesktopFile("nested-dir-ryofiles-test.desktop"); !ok || got != nested {
		t.Fatalf("nested lookup = %q, %v; want %q", got, ok, nested)
	}

	target := filepath.Join(t.TempDir(), "linked.desktop")
	writeTestDesktop(t, target)
	link := filepath.Join(root, "applications", "ryofiles-link.desktop")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	if got, ok := findDesktopFile("ryofiles-link.desktop"); !ok || got != link {
		t.Fatalf("symlink lookup = %q, %v; want %q", got, ok, link)
	}

	shadow := filepath.Join(system, "applications", "ryofiles-test.desktop")
	writeTestDesktop(t, shadow)
	if got, ok := findDesktopFile("ryofiles-test.desktop"); !ok || got != direct {
		t.Fatalf("precedence lookup = %q, %v; want %q", got, ok, direct)
	}
	if _, ok := findDesktopFile("missing-ryofiles.desktop"); ok {
		t.Fatal("missing desktop file was found")
	}
	if _, ok := findDesktopFile("../ryofiles-test.desktop"); ok {
		t.Fatal("bad desktop id was accepted")
	}
}

func TestOpenEmptyTextFallsBackToExtensionDefault(t *testing.T) {
	home := setupOpenFixture(t, "50:text/plain:*.txt\n")
	desktop := filepath.Join(os.Getenv("XDG_DATA_HOME"), "applications", "ryofiles-test.desktop")
	writeTestDesktop(t, desktop)
	path := filepath.Join(home, "new.txt")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}

	stubContentType(t, func(context.Context, string) (string, error) {
		return zeroSizeContentType, nil
	})
	var asked []string
	stubDefaultApp(t, func(_ context.Context, mimeType string) (string, error) {
		asked = append(asked, mimeType)
		if mimeType == "text/plain" {
			return "ryofiles-test.desktop", nil
		}
		return "", nil
	})
	var calls [][]string
	useFakeGio(t, func(_ context.Context, args ...string) error {
		calls = append(calls, append([]string(nil), args...))
		return nil
	})

	if apiErr := openEntry(context.Background(), path); apiErr != nil {
		t.Fatalf("open empty file failed: %+v", apiErr)
	}
	if len(asked) != 2 || asked[0] != zeroSizeContentType || asked[1] != "text/plain" {
		t.Fatalf("asked default apps = %q, want %q then text/plain", asked, zeroSizeContentType)
	}
	want := []string{"launch", "--", desktop, path}
	if len(calls) != 1 || len(calls[0]) != len(want) {
		t.Fatalf("gio calls = %q, want %q", calls, want)
	}
	for i := range want {
		if calls[0][i] != want[i] {
			t.Fatalf("gio args = %q, want %q", calls[0], want)
		}
	}
}

func TestOpenEmptyFilePrefersZeroSizeDefault(t *testing.T) {
	home := setupOpenFixture(t, "50:text/plain:*.txt\n")
	desktop := filepath.Join(os.Getenv("XDG_DATA_HOME"), "applications", "ryofiles-zero.desktop")
	writeTestDesktop(t, desktop)
	path := filepath.Join(home, "new.txt")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}

	stubContentType(t, func(context.Context, string) (string, error) {
		return zeroSizeContentType, nil
	})
	var asked []string
	stubDefaultApp(t, func(_ context.Context, mimeType string) (string, error) {
		asked = append(asked, mimeType)
		if mimeType == zeroSizeContentType {
			return "ryofiles-zero.desktop", nil
		}
		t.Fatalf("asked default app for %q after the zero-size handler was found", mimeType)
		return "", nil
	})
	var calls [][]string
	useFakeGio(t, func(_ context.Context, args ...string) error {
		calls = append(calls, append([]string(nil), args...))
		return nil
	})

	if apiErr := openEntry(context.Background(), path); apiErr != nil {
		t.Fatalf("open empty file failed: %+v", apiErr)
	}
	if len(asked) != 1 || asked[0] != zeroSizeContentType {
		t.Fatalf("asked default apps = %q, want only %q", asked, zeroSizeContentType)
	}
	want := []string{"launch", "--", desktop, path}
	if len(calls) != 1 || len(calls[0]) != len(want) {
		t.Fatalf("gio calls = %q, want %q", calls, want)
	}
	for i := range want {
		if calls[0][i] != want[i] {
			t.Fatalf("gio args = %q, want %q", calls[0], want)
		}
	}
}

func TestOpenEmptyKnownExtensionWithoutDefaultReportsCause(t *testing.T) {
	home := setupOpenFixture(t, "50:text/plain:*.txt\n")
	desktop := filepath.Join(os.Getenv("XDG_DATA_HOME"), "applications", "ryofiles-test.desktop")
	writeTestDesktop(t, desktop)
	path := filepath.Join(home, "new.txt")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	stubContentType(t, func(context.Context, string) (string, error) {
		return zeroSizeContentType, nil
	})

	stubDefaultApp(t, func(context.Context, string) (string, error) { return "", nil })
	calls := useCountingGio(t)
	apiErr := openEntry(context.Background(), path)
	if apiErr == nil || apiErr.Code != errOperation || apiErr.Message != msgNoDefaultApp {
		t.Fatalf("error = %+v, want %s", apiErr, msgNoDefaultApp)
	}
	if *calls != 0 {
		t.Fatal("gio launch was called without a default app")
	}

	stubDefaultApp(t, func(context.Context, string) (string, error) {
		return "missing-ryofiles.desktop", nil
	})
	apiErr = openEntry(context.Background(), path)
	if apiErr == nil || apiErr.Code != errOperation || apiErr.Message != msgOpenAppMissing {
		t.Fatalf("error = %+v, want %s", apiErr, msgOpenAppMissing)
	}
	if *calls != 0 {
		t.Fatal("gio launch was called for a missing desktop file")
	}
}

func TestOpenEmptyUnknownExtensionWithoutDefaultReportsCause(t *testing.T) {
	home := setupOpenFixture(t, "50:text/plain:*.txt\n")
	path := filepath.Join(home, "new.unknown")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	stubContentType(t, func(context.Context, string) (string, error) {
		return zeroSizeContentType, nil
	})
	var asked []string
	stubDefaultApp(t, func(_ context.Context, mimeType string) (string, error) {
		asked = append(asked, mimeType)
		return "", nil
	})
	calls := useCountingGio(t)

	apiErr := openEntry(context.Background(), path)
	if apiErr == nil || apiErr.Code != errOperation || apiErr.Message != msgNoDefaultApp {
		t.Fatalf("error = %+v, want %s", apiErr, msgNoDefaultApp)
	}
	if len(asked) != 1 || asked[0] != zeroSizeContentType {
		t.Fatalf("asked default apps = %q, want only %q", asked, zeroSizeContentType)
	}
	if *calls != 0 {
		t.Fatal("gio was called without a default app")
	}
}

func TestOpenEmptyFileCannotResolveToDesktopType(t *testing.T) {
	home := setupOpenFixture(t, "50:application/x-desktop:*.safe\n")
	path := filepath.Join(home, "note.safe")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	stubContentType(t, func(context.Context, string) (string, error) {
		return zeroSizeContentType, nil
	})
	calls := useCountingGio(t)
	apiErr := openEntry(context.Background(), path)
	if apiErr == nil || apiErr.Code != errUnsafeFile || apiErr.Message != msgUnsafeDesktop {
		t.Fatalf("error = %+v, want %s", apiErr, msgUnsafeDesktop)
	}
	if *calls != 0 {
		t.Fatal("gio was called for an extension mapped to a desktop type")
	}
}

func TestOpenClassifiesGioFailures(t *testing.T) {
	path := openableFile(t)
	useFakeGio(t, func(context.Context, ...string) error {
		return &gioCommandError{
			err:    errors.New("exit status 2"),
			stderr: "gio: file:///x: Unable to find terminal required for application\n",
		}
	})
	apiErr := openEntry(context.Background(), path)
	if apiErr == nil || apiErr.Code != errOperation || apiErr.Message != msgOpenTerminal {
		t.Fatalf("terminal error = %+v, want %s", apiErr, msgOpenTerminal)
	}

	useFakeGio(t, func(context.Context, ...string) error {
		return errors.New("gio failed")
	})
	apiErr = openEntry(context.Background(), path)
	if apiErr == nil || apiErr.Code != errOperation || apiErr.Message != msgOpenFailed {
		t.Fatalf("generic open error = %+v, want %s", apiErr, msgOpenFailed)
	}
}

func TestRunGioCapturesStderr(t *testing.T) {
	original := gioBin
	t.Cleanup(func() { gioBin = original })
	script := filepath.Join(t.TempDir(), "gio")
	if err := os.WriteFile(script, []byte("#!/bin/sh\nprintf 'open failed\\n' >&2\nexit 2\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	gioBin = script

	err := runGio(context.Background(), "open", "--", "/tmp/x")
	if err == nil {
		t.Fatal("runGio succeeded")
	}
	var cmdErr *gioCommandError
	if !errors.As(err, &cmdErr) {
		t.Fatalf("error type = %T, want *gioCommandError", err)
	}
	if cmdErr.stderr != "open failed\n" {
		t.Fatalf("stderr = %q", cmdErr.stderr)
	}
}

func TestBoundedBufferCapsOutput(t *testing.T) {
	buf := &boundedBuffer{limit: 5}
	n, err := buf.Write([]byte("abcdefgh"))
	if err != nil || n != 8 {
		t.Fatalf("Write = %d, %v", n, err)
	}
	if buf.String() != "abcde" {
		t.Fatalf("buf = %q, want abcde", buf.String())
	}
}

func TestRealGioLaunchesEmptyFileWithExtensionDefault(t *testing.T) {
	if _, err := os.Stat(gioBin); err != nil {
		t.Skip("gio not installed")
	}
	home := setupOpenFixture(t, "50:text/plain:*.txt\n")
	root := os.Getenv("XDG_DATA_HOME")
	config := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", config)
	t.Setenv("XDG_CONFIG_DIRS", t.TempDir())

	helper := filepath.Join(root, "open-probe")
	body := "#!/bin/sh\ndir=$(dirname \"$0\")\nprintf '%s' \"$1\" > \"$dir/marker\"\n"
	if err := os.WriteFile(helper, []byte(body), 0o700); err != nil {
		t.Fatal(err)
	}
	desktop := filepath.Join(root, "applications", "ryofiles-open-probe.desktop")
	entry := "[Desktop Entry]\nType=Application\nName=Open probe\nExec=" + helper + "\n"
	if err := os.WriteFile(desktop, []byte(entry), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(config, "mimeapps.list"),
		[]byte("[Default Applications]\ntext/plain=ryofiles-open-probe.desktop;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(home, "empty.txt")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	stubContentType(t, realGioContentType)

	if apiErr := openEntry(context.Background(), path); apiErr != nil {
		t.Fatalf("open empty file failed: %+v", apiErr)
	}
	marker := filepath.Join(root, "marker")
	deadline := time.Now().Add(5 * time.Second)
	for {
		if data, err := os.ReadFile(marker); err == nil {
			if string(data) != path {
				t.Fatalf("opened %q, want %q", data, path)
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("default app did not receive the empty file")
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestRealGioEmptyFilePrefersZeroSizeDefault(t *testing.T) {
	if _, err := os.Stat(gioBin); err != nil {
		t.Skip("gio not installed")
	}
	home := setupOpenFixture(t, "50:text/plain:*.txt\n")
	root := os.Getenv("XDG_DATA_HOME")
	config := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", config)
	t.Setenv("XDG_CONFIG_DIRS", t.TempDir())

	writeProbe := func(name string) string {
		t.Helper()
		helper := filepath.Join(root, name+"-probe")
		body := "#!/bin/sh\ndir=$(dirname \"$0\")\nprintf '%s' \"$1\" > \"$dir/" + name + ".marker\"\n"
		if err := os.WriteFile(helper, []byte(body), 0o700); err != nil {
			t.Fatal(err)
		}
		desktop := filepath.Join(root, "applications", name+".desktop")
		entry := "[Desktop Entry]\nType=Application\nName=" + name + "\nExec=" + helper + "\n"
		if err := os.WriteFile(desktop, []byte(entry), 0o644); err != nil {
			t.Fatal(err)
		}
		return filepath.Join(root, name+".marker")
	}
	zeroMarker := writeProbe("ryofiles-zero-probe")
	textMarker := writeProbe("ryofiles-text-probe")
	mimeapps := "[Default Applications]\n" +
		"text/plain=ryofiles-text-probe.desktop;\n" +
		"application/x-zerosize=ryofiles-zero-probe.desktop;\n"
	if err := os.WriteFile(filepath.Join(config, "mimeapps.list"), []byte(mimeapps), 0o644); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(home, "empty.txt")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	stubContentType(t, realGioContentType)

	if apiErr := openEntry(context.Background(), path); apiErr != nil {
		t.Fatalf("open empty file failed: %+v", apiErr)
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		if data, err := os.ReadFile(zeroMarker); err == nil {
			if string(data) != path {
				t.Fatalf("zero-size app opened %q, want %q", data, path)
			}
			if _, err := os.Stat(textMarker); err == nil {
				t.Fatal("extension default ran despite a zero-size default")
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("zero-size default app did not receive the empty file")
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestRealGioLaunchesTerminalDesktopThroughTerminalExec(t *testing.T) {
	if _, err := os.Stat(gioBin); err != nil {
		t.Skip("gio not installed")
	}
	home := setupOpenFixture(t, "50:text/plain:*.txt\n")
	root := os.Getenv("XDG_DATA_HOME")
	config := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", config)
	t.Setenv("XDG_CONFIG_DIRS", t.TempDir())

	terminalDir := t.TempDir()
	terminal := filepath.Join(terminalDir, "xdg-terminal-exec")
	terminalBody := "#!/bin/sh\ndir=$(dirname \"$0\")\nprintf '%s\\n' \"$@\" > \"$dir/args\"\n"
	if err := os.WriteFile(terminal, []byte(terminalBody), 0o700); err != nil {
		t.Fatal(err)
	}
	original := terminalExecBin
	terminalExecBin = terminal
	t.Cleanup(func() { terminalExecBin = original })

	helper := filepath.Join(root, "terminal-open-probe")
	if err := os.WriteFile(helper, []byte("#!/bin/sh\nexit 0\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	desktop := filepath.Join(root, "applications", "ryofiles-terminal-probe.desktop")
	entry := "[Desktop Entry]\nType=Application\nName=Terminal probe\nExec=" + helper + " %f\nTerminal=true\n"
	if err := os.WriteFile(desktop, []byte(entry), 0o644); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(home, "empty.txt")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	stubContentType(t, realGioContentType)
	stubDefaultApp(t, func(_ context.Context, mimeType string) (string, error) {
		if mimeType == "text/plain" {
			return "ryofiles-terminal-probe.desktop", nil
		}
		return "", nil
	})

	if apiErr := openEntry(context.Background(), path); apiErr != nil {
		t.Fatalf("open terminal app failed: %+v", apiErr)
	}
	argsPath := filepath.Join(terminalDir, "args")
	deadline := time.Now().Add(5 * time.Second)
	for {
		data, err := os.ReadFile(argsPath)
		if err == nil {
			lines := strings.Split(strings.TrimSpace(string(data)), "\n")
			if len(lines) != 2 || lines[0] != helper || lines[1] != path {
				t.Fatalf("terminal args = %q, want [%q %q]", lines, helper, path)
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("xdg-terminal-exec was not called")
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestRealGioDefaultApp(t *testing.T) {
	if _, err := os.Stat(gioBin); err != nil {
		t.Skip("gio not installed")
	}
	home := t.TempDir()
	root := t.TempDir()
	config := t.TempDir()
	system := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_DATA_HOME", root)
	t.Setenv("XDG_CONFIG_HOME", config)
	t.Setenv("XDG_DATA_DIRS", system)
	writeTestDesktop(t, filepath.Join(root, "applications", "ryofiles-test.desktop"))
	if err := os.WriteFile(filepath.Join(config, "mimeapps.list"),
		[]byte("[Default Applications]\ntext/plain=ryofiles-test.desktop;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := realGioDefaultApp(context.Background(), "text/plain")
	if err != nil {
		t.Fatal(err)
	}
	if got != "ryofiles-test.desktop" {
		t.Fatalf("default app = %q, want ryofiles-test.desktop", got)
	}
	if got, err := realGioDefaultApp(context.Background(), "application/x-ryofiles-no-handler"); err != nil || got != "" {
		t.Fatalf("missing default = %q, %v", got, err)
	}
}
