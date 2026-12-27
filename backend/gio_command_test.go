// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestGioEnvironmentPrependsPinnedTerminalExec(t *testing.T) {
	dir := t.TempDir()
	terminal := filepath.Join(dir, "xdg-terminal-exec")
	if err := os.WriteFile(terminal, []byte("#!/bin/sh\nexit 0\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	original := terminalExecBin
	terminalExecBin = terminal
	t.Cleanup(func() { terminalExecBin = original })
	t.Setenv("PATH", "/usr/bin:/bin")

	wantPath := "PATH=" + dir + ":/usr/bin:/bin"
	for _, command := range []string{"open", "launch"} {
		env := gioEnvironment(nil, []string{command, "--", "/tmp/x"})
		if len(env) != 1 || env[0] != wantPath {
			t.Fatalf("%s env = %q, want %q", command, env, wantPath)
		}
	}
	for _, command := range []string{"trash", "mime", "info"} {
		if env := gioEnvironment(nil, []string{command, "/tmp/x"}); len(env) != 0 {
			t.Fatalf("%s env = %q, want none", command, env)
		}
	}

	terminalExecBin = filepath.Join(dir, "missing-xdg-terminal-exec")
	if env := gioEnvironment(nil, []string{"open", "/tmp/x"}); len(env) != 0 {
		t.Fatalf("missing terminal env = %q, want none", env)
	}
}

func TestRunGioPassesTerminalExecInPATH(t *testing.T) {
	dir := t.TempDir()
	terminal := filepath.Join(dir, "xdg-terminal-exec")
	if err := os.WriteFile(terminal, []byte("#!/bin/sh\nexit 0\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	originalTerminal := terminalExecBin
	terminalExecBin = terminal
	t.Cleanup(func() { terminalExecBin = originalTerminal })
	t.Setenv("PATH", "/usr/bin:/bin")

	logPath := filepath.Join(dir, "path")
	gio := filepath.Join(dir, "gio")
	body := "#!/bin/sh\nprintf '%s' \"$PATH\" > \"" + logPath + "\"\n"
	if err := os.WriteFile(gio, []byte(body), 0o700); err != nil {
		t.Fatal(err)
	}
	originalGio := gioBin
	gioBin = gio
	t.Cleanup(func() { gioBin = originalGio })

	if err := runGio(context.Background(), "open", "--", "/tmp/x"); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != dir+":/usr/bin:/bin" {
		t.Fatalf("gio PATH = %q", data)
	}
}

func TestRunGioDoesNotWaitForChildHoldingStderr(t *testing.T) {
	original := gioBin
	t.Cleanup(func() { gioBin = original })

	dir := t.TempDir()
	script := filepath.Join(dir, "gio")
	body := `#!/bin/sh
dir=$(dirname "$0")
(
  set -e
  sleep 0.3
  echo child-wrote >&2
  printf survived > "$dir/marker"
  exec sleep 2
) &
echo $! > "$dir/pid"
exit 0
`
	if err := os.WriteFile(script, []byte(body), 0o700); err != nil {
		t.Fatal(err)
	}
	gioBin = script
	t.Cleanup(func() {
		data, err := os.ReadFile(filepath.Join(dir, "pid"))
		if err != nil {
			return
		}
		pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
		if err != nil {
			return
		}
		if process, err := os.FindProcess(pid); err == nil {
			_ = process.Kill()
		}
	})

	started := time.Now()
	if err := runGio(context.Background(), "open", "--", filepath.Join(dir, "file")); err != nil {
		t.Fatalf("runGio failed: %v", err)
	}
	if elapsed := time.Since(started); elapsed > 500*time.Millisecond {
		t.Fatalf("runGio waited %s for the launched child", elapsed)
	}

	deadline := time.Now().Add(2 * time.Second)
	for {
		if data, err := os.ReadFile(filepath.Join(dir, "marker")); err == nil {
			if string(data) != "survived" {
				t.Fatalf("marker = %q", data)
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("child did not finish writing after runGio returned")
		}
		time.Sleep(20 * time.Millisecond)
	}
}
