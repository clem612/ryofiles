// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import "os"

// installReport is the local answer to how this copy is installed. It never
// touches the network; Settings uses it to tell a package-managed copy apart
// from a user-requested RYOFILES_AUTOUPDATE=0 opt-out.
type installReport struct {
	Install string `json:"install"`
	Channel string `json:"channel"`
	Current string `json:"current"`
}

// installUser means this is a per-user release tree the in-app updater may
// swap. Every other classification arrives as a permanent failure code
// (system_install, nixos, source_build, not_writable, no_runtime_dir,
// bad_install) so Settings can name the owner without a network check.
const installUser = "user"

// localInstall runs every gate that does not need the network. check and
// apply share it, and info exposes its classification on its own.
func localInstall() (root, current string, fail *failure) {
	if _, err := os.Stat(nixosMarker); err == nil {
		return "", "", &failure{codeNixos, "the flake owns updates on NixOS"}
	}
	root, err := installRoot()
	if err != nil {
		return "", "", &failure{codeSourceBuild, err.Error()}
	}
	if systemInstall(root) {
		return "", "", &failure{codeSystemInstall, "the install tree is not under your home directory"}
	}
	if !writable(root) {
		return "", "", &failure{codeNotWritable, "the install directory is not writable"}
	}
	if _, err := statePath(); err != nil {
		return "", "", &failure{codeNoRuntimeDir, err.Error()}
	}
	current, err = installedVersion(root)
	if err != nil {
		return "", "", &failure{codeBadInstall, err.Error()}
	}
	if _, ok := parseVersion(current); !ok {
		return "", "", &failure{codeBadInstall, "VERSION is not a version"}
	}
	if !matchesChannel(root) {
		return "", "", &failure{codeBadChannel, errWrongChannel.Error()}
	}
	return root, current, nil
}

// runInfo answers the local install type so Settings can explain a
// package-managed copy without enabling a network check.
func runInfo() (any, *failure) {
	_, current, fail := localInstall()
	if fail != nil {
		return nil, fail
	}
	return installReport{Install: installUser, Current: current, Channel: channelName()}, nil
}
