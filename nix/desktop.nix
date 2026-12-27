# SPDX-FileCopyrightText: 2026 Ryofiles contributors
# SPDX-License-Identifier: GPL-3.0-only

# Local checkout only. Pin the running Ryoku QML runtime as a Nix dependency.
# Quickshell stays on the checkout's locked nixpkgs so the UI keeps the Qt
# version its QML expects when the running generation is older.
let
  qmlRoot = builtins.getEnv "RYOFILES_QML_ROOT";
  project = builtins.getFlake ("path:" + toString ../.);
  package = project.packages.${builtins.currentSystem}.ryofiles.override {
    ryokuQmlRuntime = builtins.storePath qmlRoot;
  };
in
package.drvPath
