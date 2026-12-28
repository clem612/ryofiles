// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
)

// info must classify locally without touching the release API.
func TestInfoReportsUserInstallWithoutNetwork(t *testing.T) {
	newFixture(t)
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		http.Error(w, "unexpected network access", http.StatusInternalServerError)
	}))
	t.Cleanup(server.Close)
	releaseAPI = server.URL
	apiClient, assetClient = server.Client(), server.Client()

	value, fail := runInfo()
	if fail != nil {
		t.Fatalf("info failed: %+v", fail)
	}
	report, ok := value.(installReport)
	if !ok {
		t.Fatalf("result is %T, want installReport", value)
	}
	if report.Install != installUser || report.Current != "0.13.0" || report.Channel != "unstable" {
		t.Fatalf("report = %+v", report)
	}
	if requests.Load() != 0 {
		t.Fatalf("info made %d network requests", requests.Load())
	}
}

func TestInfoRefusesSystemInstall(t *testing.T) {
	newFixture(t)
	// The same tree, but no longer inside the running user's home: this is
	// the /usr shape a distro package uses.
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", "")
	_, fail := runInfo()
	if fail == nil || fail.code != codeSystemInstall {
		t.Fatalf("failure = %+v", fail)
	}
}

func TestInfoRefusesNixOS(t *testing.T) {
	newFixture(t)
	marker := filepath.Join(t.TempDir(), "NIXOS")
	if err := os.WriteFile(marker, []byte("1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	nixosMarker = marker
	_, fail := runInfo()
	if fail == nil || fail.code != codeNixos {
		t.Fatalf("failure = %+v", fail)
	}
}

func TestInfoRefusesSourceBuild(t *testing.T) {
	newFixture(t)
	t.Setenv(envInstallRoot, "")
	_, fail := runInfo()
	if fail == nil || fail.code != codeSourceBuild {
		t.Fatalf("failure = %+v", fail)
	}
}
