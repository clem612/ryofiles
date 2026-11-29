# ryofiles

A private-first file manager for Ryoku, drawn in the desktop's live design
language. It is a Quickshell frontend over a small Go backend. This is a
standalone, pre-alpha repo; the code is public so it can be security reviewed.
Nothing is packaged yet.

## Install, step by step

Open a terminal and run these one at a time:

1. `git clone https://github.com/clem612/ryofiles.git`
2. `cd ryofiles`
3. `./install.sh`
4. If it asks for missing tools, copy and run the `sudo pacman` command it
   prints, then run `./install.sh` again.
5. Open your app menu and search for **Ryofiles**.

That is the whole install. The desktop entry points at the folder you cloned.

## NixOS

NixOS has no `/usr/bin`, so there `./install.sh` builds the flake package
instead. It links the build to `.nix-ryofiles` in this checkout and points the
app menu entry at it. Run `./install.sh` again after pulling changes. The
flake builds the backend with every helper tool pinned to its Nix store path,
and the launcher uses Ryoku's QML modules (Lithic, Ryoku.Ui) from the Ryoku
flake.

- Install for the app menu: `./install.sh`
- Try it once: `nix run .`
- Install for your user: `nix profile install .#ryofiles`
- Develop: `nix develop`, then `./run.sh` and
  `cd backend && go test -count=1 -ldflags "$RYOFILES_TEST_LDFLAGS" ./...`

In a system flake that already uses Ryoku, add the input and reuse its Ryoku
and nixpkgs, so the compiled QML plugins match the Qt that Quickshell uses:

```nix
inputs.ryofiles = {
  url = "github:clem612/ryofiles";
  inputs.nixpkgs.follows = "nixpkgs";
  inputs.ryoku.follows = "ryoku";
};
```

Then add `inputs.ryofiles.packages.x86_64-linux.ryofiles` to
`environment.systemPackages`, or apply `inputs.ryofiles.overlays.default`.
Only `x86_64-linux` builds for now.

## Run from the terminal

`./run.sh` builds the backend and opens the app from this checkout. Use this
when changing code instead of launching from the app menu.

## What install.sh does

- checks for Quickshell, Go, `gio` and `flock`, and prints the exact install
  command if one is missing
- builds `backend/ryofiles-backend`, so the app never shows the fallback listing
  (on NixOS it builds the flake package instead)
- writes a desktop entry with absolute paths to this clone and links the
  singleton lock helper into `~/.local/bin`

## Checks

- `cd backend && go test ./...` (on NixOS, `nix build` runs the suite with
  the pinned tools, or use the dev shell command above)
- `cd quickshell/lib && node *.test.mjs`
- launch the app and confirm there are no QML errors

## Security review

Start with `SECURITY.md`: threat model, hard rules and dated change log.
`FIXES.md` records each fixed bug, `OPEN-BUGS.md` lists what is still open, and
the `obNNN_test.go` files in `backend/` prove the individual fixes.

## Layout

- `quickshell/` - the Quickshell frontend and pure JS helpers
- `backend/` - the Go backend, line-delimited JSON over stdin and stdout
- `run.sh`, `install.sh` - private run and launcher install
- `flake.nix`, `nix/package.nix` - NixOS package, dev shell and checks
- `SECURITY.md`, `FIXES.md`, `OPEN-BUGS.md` - security record
- `ROADMAP.md`, `BACKLOG.md`, `CHANGELOG.md` - version plan and history

Shortcuts: Ctrl+L path, Ctrl+F search, Alt+Left/Right history, F2 rename,
Delete trash, Escape dismiss.

See `agents/` for the role contracts used while developing the app.
