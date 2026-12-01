# Changelog: ryoku/apps/

## Unreleased
- `ryofiles/`: **Clicking the blank file pane ends path and search editing.** The path field and the sidebar search drop focus instead of keeping a caret; the path shows the current folder again and the search keeps its filter but follows the app's text again.
- `ryofiles/`: **A failed copy no longer leaves a half-finished folder behind.** Copying a folder with a read-only subfolder now works, and any failure removes what the copy had written so the destination stays clean.
- `ryofiles/`: **The state wash covers the whole row or tile, and previews stay inside it.** The list wash runs edge to edge like Dolphin's details view, the grid wash spans its tile but ends below the type line, and the column count gives way before a preview can spill into its neighbour.
- `ryofiles/`: **The README shows real screenshots in dark and light palettes.** The list, grid, hidden files and properties have captures, and the light preview shows the whole desktop.
- `ryofiles/`: **List and grid share one icon size at every view size.** The ladder runs from the compact list icon to the large grid preview, so switching views keeps the same pixel size.
- `ryofiles/`: **Hidden files look dimmer than normal files.** When Ctrl+H reveals dot-prefixed entries, their icon and text are dimmed while selection and hover stay clear.
- `ryofiles/`: **Ctrl+H shows or hides dot-prefixed files.** Hidden entries stay hidden until you ask for them, including in the Trash and in search results.
- `ryofiles/`: **A hostile decoder cannot point the app at another file.** The rendered thumbnail is opened without following links and must be a regular file within the size cap, so a planted symlink or FIFO in the decoder's output is refused.
- `ryofiles/`: **Open refuses every kind of desktop entry.** `.kdelnk` files and `[KDE Desktop Entry]` or `[Desktop Action` headers are refused too, and the app asks GIO what type a file is before opening it, refusing anything GIO would treat as a launcher.
- `ryofiles/`: **Actions only touch files you can see.** A search filter used to leave hidden files selected, so Delete in Trash could permanently remove files that were filtered out of view. Selection now drops hidden rows and every action reads only visible ones.
- `ryofiles/`: **The list shows files two across in compact rows.** Each row is only as tall as its icon plus a small inset instead of growing with the grid tile, and a narrow pane falls back to one column.
- `ryofiles/`: **Ryofiles runs on NixOS.** A flake builds and launches it with `nix run`, pins every helper tool to its store path instead of `/usr/bin`, and gives the decoder sandbox only the store paths the decoders need. Thumbnails, Trash and the device list work there too, and `./install.sh` builds the flake and adds a working app menu entry.
- `ryofiles/`: **A decoder probing for NUMA support no longer gets killed.** The sandbox answers `get_mempolicy` with "not supported" instead of killing the process, which broke every thumbnail with the Nix build of ffmpeg.
- `ryofiles/`: **Fixed a fallback-listing regression after the search change.** The window now imports the protocol helper it uses to reject stale listings.
- `ryofiles/`: **Search no longer follows you into another folder.** Opening Trash or any other place clears the filter, and a filtered view shows how many of the folder items are visible.
- `ryofiles/`: **Opening a folder works again.** The file content guard no longer refuses directories, so Open hands a folder straight to the desktop handler.
- `ryofiles/`: **A file whose contents do not match its type is refused before decoding.** PNG, WebP, GIF, BMP and PDF previews check their documented signatures first.
- `ryofiles/`: **Permanent delete refuses a redirected Trash folder.** A symlinked or non-directory Trash root is rejected instead of deleting through the link.
- `ryofiles/`: **Open refuses files it cannot verify.** Unreadable, unusual or raced paths are no longer handed to the desktop handler, and the check cannot stall on a special file.
- `ryofiles/`: **A request with no path can no longer target the home folder.** Destructive commands refuse an empty path, and the fallback listing carries a display-only sentinel instead of a real target.
- `ryofiles/`: **One command installs the app launcher.** `./install.sh` builds the backend, adds a launcher that opens this checkout, and prints the exact package command if a tool is missing.
- `ryofiles/`: **Grid previews grow with the tile at every view size.** Columns fill the pane with no half-empty gap, the preview keeps a 10 px inset, and the list uses that same preview size so switching views does not change it.
- `ryofiles/`: **Open now waits for the desktop to finish launching the file.** A failed or timed-out activation is reported instead of showing success early.
- `ryofiles/`: **The launcher lock moved out of `/tmp`.** It now lives in the per-user runtime directory and a symlinked lock path is refused.
- `ryofiles/`: **The thumbnail failure cache stays bounded.** Failed preview markers are pruned amortized, without a scan on every failure.
- `ryofiles/`: **Cancel now tells the truth.** It stops cancellable work, including long copies, and reports when it could not stop a command.
- `ryofiles/`: **Trash calls now time out and honour cancel.** A stuck desktop trash command releases its worker after 15 seconds.
- `ryofiles/`: **Backend failures now show short, safe messages.** File paths and system error text no longer reach notices or logs.
- `ryofiles/`: **The Open guard checks the resolved file and its content.** A shortcut or renamed desktop payload is refused before the desktop handler is asked to open it.
- `ryofiles/`: **A failed destination lookup is no longer treated as a free name.** Copy and move report a safe bad-target error instead of failing later.
- `ryofiles/`: **Copy refuses shortcuts that would point outside the chosen folder.** Safe relative shortcuts are still copied as shortcuts.
- `ryofiles/`: **Recursive copy no longer reopens source paths while it walks.** Directory handles pin the source tree so a parent swap cannot redirect the copied bytes.
- `ryofiles/`: **Move and rename now rename inside the folders they checked.** Directory handles pin both sides so a symlinked parent cannot redirect the operation.
- `ryofiles/`: **Copy destinations are resolved before they are opened.** A symlinked parent can no longer make the app open a different folder from the one it checked.
- `ryofiles/`: **Copy and move refuse a destination that reaches back into the source through a symlink.** The old check only saw the path text and could recurse until it failed.
- `ryofiles/`: **A right-click on an item in Trash offers Delete permanently.** It asks first and removes only the selected item or group.
- `ryofiles/`: **The context menu hides actions that cannot work.** Empty space shows only Paste when there is clipboard content, plus Empty Trash in Trash. A file row hides Paste when the clipboard is empty, and a group keeps Copy, Cut, Move to Trash and Properties.
- `ryofiles/`: **Seven view sizes are available from one toolbar button.** The ladder runs from compact to maximum, where grid tiles reach about 300 px and previews fill the tile with even padding. Selection and thumbnails survive each change.
- `ryofiles/`: **A folder refresh no longer clears the selected file.** Selection details stay in the footer beside the item count.
- `ryofiles/`: **Selected-file details sit beside the item count again.** The footer keeps the folder count and shows the selected name, size and date next to it.
- `ryofiles/`: **Removed the duplicate status text from the masthead.** File details now appear only in the footer at the bottom of the file pane.
- `ryofiles/`: **A Properties dialog shows what a file or folder is.** Right-click Properties or press Alt+Enter to see size, modified date, owner and permissions. A folder also shows its direct file and subfolder counts, and a group shows a combined summary. Folder sizes are summed recursively in the background, so the status line and the dialog show the real amount of data instead of the directory entry size. The dialog uses compact grouped sections with the name in the hero card and shows recursive file and folder counts without a redundant direct-children row.
- `ryofiles/`: **A folded group keeps its selected row in view.** The selection mark follows that row instead of floating where a hidden row used to be, and the row hides when you select something else.
- `ryofiles/`: **Hover no longer blinks while a job is running.** Progress updates no longer rebuild the work rows, so the hover wash stays steady while the pointer is still.
- `ryofiles/`: **A sidebar work panel shows copy, move and move to trash progress.** It uses theme colors, draws each row inside its own idle card with a separate hover wash, keeps text inside the card in every shell design, gives the close glyph its own hover highlight, turns failed work red, expands when more than two jobs are active, and lets any row be closed. When expanded it shows six rows at a time and scrolls
  to the rest, with a `+N` count for jobs past the viewport; the mouse wheel now
  scrolls both the work panel and the navigation tree. A Clear completed
  button in the panel footer removes every finished job, including failed
  ones, leaving work that is still running untouched. The footer washes on
  hover and uses the same expand glyphs as Lithic's own disclosures.
- `ryofiles/`: **A cancelled thumbnail no longer wedges that image forever.** Cleanup now runs on every exit path, so later requests are not left blocked.
- `ryofiles/`: **Bulk copy and trash no longer hit the backend request limit.** Operations run four at a time, errors show immediately in red, and large selections no longer half-move.
- `ryofiles/`: **Roadmap and backlog now match the standalone release plan.** The app reports version 0.13.0, the last completed milestone, after the maintainer confirmed the view sizing hand-test.
- `ryofiles/`: **Files can be selected in groups.** Ctrl+click toggles a file, Shift+click selects a range, and Ctrl+A selects the folder. Copy, Cut and Trash work on every selected file.
- `ryofiles/`: **The Trash folder has an Empty Trash button.** It asks for confirmation before permanently deleting everything in the desktop Trash.
- `ryofiles/`: **Move to Trash works again.** A missing name variable stopped the confirmation from sending the request.
- `ryofiles/`: **Copy and move replies are no longer discarded.** The reply parser now accepts a plain path string as a successful result, so operations finish and the folder refreshes.
- `ryofiles/`: **Copy and Cut now remember the chosen file; Paste puts it in the folder you are viewing.** Right-click a file for Copy or Cut, then right-click empty space for Paste or use Ctrl+C, Ctrl+X and Ctrl+V. The destination text boxes for copy and move are gone. The folder refreshes after a successful paste. The backend still validates every path.
- `ryofiles/`: **One place now owns each shared concept.** Frame geometry lives in `FrameMetrics`, sidebar state in one `nav` object, reply kinds and validators in `protocol.js`, and backend error codes and messages in `errors.go`. Removed the debug IPC handler, the unused Compact bar and Places group, and the dead fold branch. No visual change.
- `ryofiles/`: **A private file manager drawn in Ryoku's own design language.** It browses folders in list or grid, searches by name, and previews images, video and PDFs. Every preview is decoded in a bwrap sandbox with no network, a seccomp allowlist and resource limits, then cached privately under `~/.cache` with metadata checks and failure markers. File operations refuse overwrite and use trash; rendering can be cancelled when you leave a folder (`quickshell/MainWindow.qml`, `backend/thumbnails.go`, `backend/seccomp.go`, `SECURITY.md`).
- `ryofiles/`: **The Places tree follows the native frame classes.** The toggle closes it fully in Wide and Medium, with no folded rail; in Compact a toolbar toggle opens it as a drawer over the file pane. Devices lists mounted disks and partitions with sizes and display names derived from filesystem labels, mount points, hardware models and kernel names. RTL languages mirror the frame with full width hover washes (`quickshell/MainWindow.qml`, `quickshell/Sidebar.qml`, `RailHead.qml`, `nav/TreeRow.qml`, `backend/devices.go`).
