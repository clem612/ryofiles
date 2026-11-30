# Changelog: ryoku/apps/

## Unreleased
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
  Alt+Space bar's Tools, which became the download manager in Kit. Right-click
  Compress and Install in the file manager keep working (`tools/`).
  commands stay intact with or without the Xfce preferred-app helper.

### Changed

### Added
- `ryofiles/`: **A private file manager drawn in Ryoku's own design language.** It browses folders in list or grid, searches by name, and previews images, video and PDFs. Every preview is decoded in a bwrap sandbox with no network, a seccomp allowlist and resource limits, then cached privately under `~/.cache` with metadata checks and failure markers. File operations refuse overwrite and use trash; rendering can be cancelled when you leave a folder (`quickshell/MainWindow.qml`, `backend/thumbnails.go`, `backend/seccomp.go`, `SECURITY.md`).
- `ryofiles/`: **The Places tree follows the native frame classes.** The toggle closes it fully in Wide and Medium, with no folded rail; in Compact a toolbar toggle opens it as a drawer over the file pane. Devices lists mounted disks and partitions with sizes and display names derived from filesystem labels, mount points, hardware models and kernel names. RTL languages mirror the frame with full width hover washes (`quickshell/MainWindow.qml`, `quickshell/Sidebar.qml`, `RailHead.qml`, `nav/TreeRow.qml`, `backend/devices.go`).
  add <url>` checks a store's index and every registry first, and items from it
  carry the store's name as a badge with a warning that Ryoku does not review
  them. A store you add serves only plugins, subshells, bar styles and the
  shell QML categories, its installs live in their own folders, and only one
  copy of an id is installed at a time (`backend/sources.go`,
  `backend/sources_cli.go`, `quickshell/ProductCard.qml`,
  `quickshell/ProductDetail.qml`).
  catalogue and stay packed until used.** Installed ones show Apply, Orpheus and
  Kairos show as shipped and cannot be removed, and bar styles installed by an
  older release are reinstalled packed from the catalogue.
  official definitions from `ryostore-revamped`, installs them separately from
  account activation, and hands Create account to Global > Users in the Hub.
  featured shelf, a row of Flathub category plates with counts, a Trending /
  Popular / New / Updated strip, a filter field, and compact icon and text
  tiles that fit several apps per row; every other category keeps the artwork
  grid. The plates and the filter narrow the loaded catalogue in place, and
  the shelf steps aside while either is active. The strip sorts the union of
  Flathub's popular, trending, recently added and recently updated
  collections, so a tab describes the catalogue instead of reshuffling one
  popular page. The union is cached as one snapshot, a partial fetch still
  serves what answered and leaves the complete cache in place, and search
  keeps its relevance order (`ryostore/backend/provider_flatpak.go`,
  `ryostore/quickshell/AppsHero.qml`, `AppsTile.qml`, `AppsSearch.qml`,
  `lib/store.js`).
  category lists popular and installed applications, searches the wider Flathub
  catalogue, and labels Flathub verification. New apps use the doctor's shared
  system remote when available, or an existing canonical user remote; the
  store checks remote identity and leaves unrelated runtimes alone
  (`ryostore/backend/provider_flatpak.go`, `ryostore/quickshell/App.qml`,
  `ryostore/quickshell/ProductDetail.qml`).
  Kairos are `light`; QS Bar, Python, Nomarchy, Shima and Sumi are `heavy`,
  so the Hub can say which styles may cost more. A catalogue snapshot from an
  older binary with different tiers is rebuilt like a renamed built-in
  (`ryostore/backend/provider_bars.go`).
  registry entry, or a single bundle item, may carry `packageManagers`
  (`pacman`, `dnf`, `xbps`) and a `packageManagersReason`; on any other
  edition the item comes back unavailable with `unavailableEdition` set, the
  store tags it *Not on this system*, and install is refused on a fresh
  registry read. A window-manager gate wins when both apply. Bundle parts the
  running edition does not ship, by the catalogue's `bundles/packages/` table,
  stay listed in the detail greyed out with the reason, cannot be selected,
  and drop out of **Install all** and the part count. `ryostore internal
  package-table` serves that table to the actuator
  (`backend/host_package_manager.go`, `backend/provider_bundles.go`,
  `quickshell/ProductDetail.qml`).
  ryostore `docks/` registry and publish `docks.json` with a content-addressed
  view per dock. Install never selects one; removing the dock in use moves
  `shell.json` `dock.design` back to `ryoku` in the same journaled transaction,
  and the ids of the shipped designs are reserved. A dock's **Open in Settings**
  opens the Stage Editor's Dock section in the running shell instead of the Hub.
  Launchers and docks are one shell-QML provider now, with one generic index
  and test suite, and the worn-product fallback reaches a setting inside a
  section of its file such as `dock.design` (`backend/provider_shell_qml.go`,
  `backend/product_selection.go`, `backend/routing.go`).
  installs community launchers from the ryostore `launchers/` registry through
  the common transaction engine and publishes `launchers.json` with a
  content-addressed view per launcher. Install never selects one; removing the
  launcher in use resets `launcher.json` `variant` to the default in the same
  journaled transaction, and the ids of the shipped launchers are reserved. The
  view publishing and the worn-product fallback that bar styles already had are
  now shared by plugins, bar styles and launchers instead of copied
  (`backend/provider_shell_qml.go`, `backend/product_views.go`,
  `backend/product_selection.go`).
  The shared shell-QML provider installs `osds`, `notifications`, and `sidebars`
  and publishes their `Osd.qml`, `Card.qml`, and `Sidebar.qml` entry points in
  content-addressed `osd-views`, `notification-views`, and `sidebar-views`.
  Each category reserves its shipped `ryoku` design. Install never selects a
  design; removing the worn one resets `shell.json` `designs.osd`,
  `designs.notification`, or `designs.sidebar` to `ryoku` in the same journaled
  transaction. **Open in Settings** and `ryostore settings <category>` open the
  Hub's Overlays page (`backend/provider_shell_qml.go`,
  `backend/product_selection.go`, `backend/product_views.go`,
  `backend/routing.go`).
  Ron's Ryoku theme (ryoku-discord v3.0.0) ships as `ryoku-discord.theme.css`
  beside Matugen's Midnight (`matugen.css`), and a profile with no Vencord
  settings yet starts with it turned on. An existing profile switches once on
  update: Midnight, the Palette Bridge's Midnight base or no theme at all
  becomes the Ryoku theme, and a theme picked from elsewhere stays. An open
  client takes the switch at its next start, and a later choice in its theme
  settings is kept. The Flathub Vesktop that Fedora and Void use gets the same
  switch once it has run, with a copy of the theme in its own folder that the
  doctor keeps current. The Ryostore copy of the theme gives way to the
  shipped one once no open client can still be showing it, and a Palette
  Bridge setup no longer layers Midnight under it (`vesktop/`,
  `../cli/internal/doctor/reconcile_discord_theme.go`,
  `../cli/internal/updater/materialize.go`,
  `../palette-bridge/install-integrations.sh`).
  store moves to the Hub's rail, page head and action bar, with Discover,
  categories, search and Library in the rail. An opened product leads with its
  media: screenshots are decoded at the size they are shown, never stretched
  or cropped, GIFs and animated WebP play only while visible and focused, video
  previews play muted, and the lightbox switches between Fit and 100% with
  panning. Products with a newer version show UPDATE, and a preview that is
  missing or fails falls back to the product's initials instead of an endless
  placeholder (`ryostore/quickshell/ProductDetail.qml`,
  `ryostore/quickshell/ProductMedia.qml`).
  hover and press in on click, the rail's selection plate slides between
  categories, results settle in with a short stagger when you change category,
  search, provider or sort, the hero crossfades, an opened product settles in,
  and Install shows its progress and a brief installed check. Everything rests
  still and sharp, and follows the reduced-motion setting
  (`ryostore/quickshell/ProductCard.qml`, `ryostore/quickshell/InstallAction.qml`).
  the bar style, an Omarchy plugins category lists the plugins.omarchy.org
  catalogue (cached, with Popular, New and Verified orders and search), shows
  each plugin's preview, licence, repository and verification state with an
  unsandboxed-code warning, and installs, updates, enables or removes through
  the `omarchy` CLI. A plugin the running compositor cannot host is refused
  with the reason (`ryostore/backend/provider_omarchy_plugins.go`).
  VMs and remotes in one resource list with a fleet summary strip, and the
  selected resource gets CPU, memory, disk and network graphs beside its facts.
  Activity is now scoped to that resource, explains what it records, and shows
  observed machine state and remote health transitions with warning reasons
  alongside connects, tunnels, snapshots and other actions. VM and remote
  details are tabbed (Overview, Access, Networking, Snapshots or Workloads,
  Settings, Activity), the empty Machines and Passthrough plates lead with
  their setup action, and sampling runs only while a plate is on screen.
  `ryovm-mon` reports disk, network and uptime, `ryossh` samples CPU and I/O,
  and `ryovm lg stats` covers passthrough VMs
  (`ryovm/quickshell/Dashboard.qml`, `ryovm/quickshell/Singletons/{Vm,Remotes}.qml`).
  consoles.** The health probe now tells a dead box from a box that merely
  wants a credential: a host that answers on the SSH port but needs a password
  reads "authentication required" with a SAVE-password action beside every
  empty graph, so the dashboard never shows a silent wall of flat lines. The
  Alerts count on the dashboard and the new rail annunciator open the harbour
  log: every alert with its reason, every fleet event newest-first, and a
  one-tap jump to the machine behind it. A new experimental Consoles section
  reaches switches and desktops straight from the harbour: serial console
  cables through picocom, telnet logins through inetutils, RDP desktops
  through FreeRDP, and VNC screens through TigerVNC - each a saved berth with
  its own reachability probe. Passwords live only in the login keyring and are
  fed to the client at launch (FreeRDP over a private fd, TigerVNC through the
  child's environment), never in argv, a file, or the profile book; a missing
  client shows the install command instead of a dead button
  (`ryovm/remote/ryossh.go`, `ryovm/quickshell/{HarbourLog,ConsolesPage,AddConsole}.qml`,
  `ryovm/quickshell/Singletons/Remotes.qml`).
  wallpaper.** Starship ships five layouts (Pill, Minimal, Two line, Powerline,
  Lean), picked in Ryoku Hub > Keybinds with rendered previews, and either keeps
  its fixed palette or follows the wallpaper through matugen. Fastfetch follows
  the wallpaper by default: matugen writes `fastfetch/ryoku-colors.json` and
  `ryoku-fastfetch` merges it into a cached copy of your config, so the readout
  matches the theme out of the box and Hub and store edits to `config.jsonc` are
  never overwritten. Pin a fixed palette in Ryoku Hub > Fastfetch to keep the
  brand colours; both choices survive updates
  (`../hub/backend/starship.go`, `../hub/backend/fastfetch.go`).
  machine agent; Chat and the new Wiki sheet sit beside it.
  the brand seal (`assets/brand/rashin-mark.svg`), which the package and the
  dev deploy both install as `rashin-app` in the hicolor theme; it was
  falling back to the Ryoku 力 mark.
  host for the console `ryoku-rashin` serves: it waits on a paper boot page
  until the daemon answers, loads the chat, opens outside links in the
  browser, grants notifications, remembers its size, and stays single
  instance. The console itself is `ryoku/rashin/web` (Svelte 5 + bits-ui +
  the Libraries.dev effects): the shared agent chat as a workspace, the
  fast-lane Ask, and every dashboard sheet. It opens from Super+Alt+Space or
  the launcher and wears the desktop's live palette. Every fact is the
  daemon's; the app only asks and paints (`apps/rashin-app/`).
  needs to draw something fastfetch cannot (icat PNGs, for one) names an
  executable in its own product folder with a `// ryoku:renderer` comment and
  `ryoku-fastfetch` hands off to it; anything invalid falls through to
  fastfetch (`fastfetch/ryoku-fastfetch`).
  bar-style provider now lists the shell's island-clock style beside Sumi and QS
  Bar, so Ryoku Settings' Bar Studio shows it as an installed, selectable card
  and `ryostore install` / `remove` refuse it as built-in
  (`backend/provider_bars.go`).
  install; taking something back off meant leaving the app. The product dossier
  and the showroom hero now show a REMOVE action whenever an item is installed
  (any category -- theme, decor, lock, bundle, plugin -- since every provider
  backend already implements remove), wired to `ryostore remove <category> <id>`
  through a new `Store.remove` that reuses the install lifecycle and refreshes
  the catalogue when it is done (`Singletons/Store.qml`, `ProductDetail.qml`,
  `ShowroomStage.qml`, `App.qml`).
  fourth section (rail + `Ctrl+4`) that manages passthrough machines: point it
  at an install ISO and pick the guest, and it defines a tuned `ryoku-<name>`
  libvirt domain (CPU pinning, Hyper-V enlightenments for Windows, virtio disk,
  the dGPU + its audio as vfio hostdevs, the kvmfr Looking Glass shared-memory
  device); one button starts it (the vfio hook binds the dGPU) and opens
  `looking-glass-client`. The lane gates on the GPU page's readiness verdict and
  states the blocker when passthrough is not ready, and a standing checklist
  names the guest-side steps that cannot be automated (OS, virtio drivers, the
  Looking Glass host app, and a virtual-display driver for laptop dGPUs). CLI:
  `ryovm lg <name>` (or the `ryoport` alias) starts a machine and opens Looking
  Glass. Strictly passthrough, always Looking Glass -- quickemu cannot pass a
  GPU through, so this is a separate engine (`Singletons/Lg.qml`,
  `PassthroughPage.qml`, `bin/ryovm` lg verb, `bin/ryoport`).
  v0.56.0-beta.19") via `ryoku version --pretty` (`config.jsonc`).

### Removed

### Fixed

### Removed

### Fixed

### Added




### Fixed

### Added

### Changed

### Fixed

### Changed

### Fixed

### Added

### Changed

### Fixed
