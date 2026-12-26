// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import "testing"

func TestRequestFilenameIdentity(t *testing.T) {
	for _, path := range []string{"a\xff", `a\ud800`, `a\uDFFF`, `a\uD800\u0012`, `a\ud800\\udc00`} {
		req, err := parseRequest(`{"id":45,"cmd":"listDir","path":"` + path + `"}`)
		if err == nil || err.Code != errBadJSON || req.ID != 45 {
			t.Fatalf("path %q id %d error %v", path, req.ID, err)
		}
	}
	for input, want := range map[string]string{`\uD83D\uDE80`: "🚀", `\\ud800`: `\ud800`, `\ufffd`: "�", "文�": "文�"} {
		req, err := parseRequest(`{"id":46,"cmd":"listDir","path":"` + input + `"}`)
		if err != nil || req.Path != want {
			t.Fatalf("path %q got %q %v", input, req.Path, err)
		}
	}
}

func TestDeviceMountpointFilenameIdentity(t *testing.T) {
	if _, err := devicesFromJSON([]byte(`{"blockdevices":[{"name":"sdb1","type":"part","mountpoint":"/mnt/\ud800"}]}`)); err == nil {
		t.Fatal("invalid device path accepted")
	}
	rows, err := devicesFromJSON([]byte(`{"blockdevices":[{"name":"sdb1","type":"part","mountpoint":"/mnt/文�"}]}`))
	if err != nil || len(rows) != 1 || rows[0].Path != "/mnt/文�" || rows[0].Name != "文�" {
		t.Fatalf("devices %+v, %v", rows, err)
	}
}
