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

## Run from the terminal

`./run.sh` builds the backend and opens the app from this checkout. Use this
when changing code instead of launching from the app menu.

## What install.sh does

- checks for Quickshell, Go, `gio` and `flock`, and prints the exact install
  command if one is missing
- builds `backend/ryofiles-backend`, so the app never shows the fallback listing
- writes a desktop entry with absolute paths to this clone and links the
  singleton lock helper into `~/.local/bin`

## Checks

- `cd backend && go test ./...`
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
- `SECURITY.md`, `FIXES.md`, `OPEN-BUGS.md` - security record
- `ROADMAP.md`, `BACKLOG.md`, `CHANGELOG.md` - version plan and history

Shortcuts: Ctrl+L path, Ctrl+F search, Alt+Left/Right history, F2 rename,
Delete trash, Escape dismiss.

See `agents/` for the role contracts used while developing the app.
