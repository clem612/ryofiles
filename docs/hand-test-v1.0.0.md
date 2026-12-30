# Ryofiles v1.0.0 alpha hand test

Run this before the v1.0.0 alpha goes to testers. Date: 2026-12-15. Tick each
line, note what failed, and keep the notes with the release. Use a scratch
folder with files you can lose, plus at least one image (a JPEG with EXIF if
possible), one video, one audio file and one PDF. Devices need a removable
drive or a secondary disk. Check `docs/known-limitations.md` before marking a
line failed: a documented limit is not a bug.

## Install from the package

- [ ] `./package.sh` stages a tree under `dist/ryofiles-$(cat VERSION)/usr`
- [ ] `cmp LICENSE "dist/ryofiles-$(cat VERSION)/usr/share/licenses/ryofiles/LICENSE"` finds no differences
- [ ] In **⋮ → About Ryofiles**, the version matches `VERSION`. **View license** works offline, **Back** returns to About and **Source code** opens the Ryofiles repository
- [ ] `sudo cp -a dist/ryofiles-$(cat VERSION)/usr/. /usr/` installs it
- [ ] `update-desktop-database` and `gtk-update-icon-cache` run if present
- [ ] Ryofiles appears in the app menu with its icon
- [ ] Launching from the menu with no saved session opens the home folder
- [ ] Reopening the app restores the tabs from the last closure
- [ ] The same build starts from a terminal with `ryofiles`
- [ ] Auto-update stays quiet and names the system copy in Settings → Updates: a `/usr` install updates through the package manager
- [ ] On NixOS, `./install.sh` builds the flake and the app menu entry launches it
- [ ] Install with `./install.sh --adaptive-icon` in a Ryoku user session, pin Ryofiles and close it. Switch through Lithic, Material, Adwaita and Fluent in Settings → Appearance → Style. The pin and app menu show the matching transparent folder
- [ ] Open the pin and check that the window uses the same dock slot. Close it, run `systemctl --user disable --now ryofiles-icon.path` and check that the folder now stays fixed when switching styles

### Release tarball and in-app update

- [ ] `./package.sh --tarball` writes `dist/ryofiles-$(cat VERSION)-x86_64.tar.gz` and its `.sha256`
- [ ] `sha256sum -c` passes beside the archive
- [ ] Unpack it in a scratch home and run `./install.sh`; it installs under `~/.local/share/ryofiles`, links `~/.local/bin/ryofiles` and writes the app-menu entry
- [ ] Launching the installed copy opens Ryofiles, and About reports the tarball version
- [ ] On the next release, Settings → Updates shows the new version and **Update now** replaces the tree and reloads the window
- [ ] After an update, About reports the new version and the backend restarts
- [ ] Check the [channel migration](release-channels.md) from the published 0.36.1 tarball to a new unstable tarball. The version row shows unstable after reload.
- [ ] With newer releases on both channels, verify each tarball offers only its own channel, skips drafts and snapshots, and keeps its channel after restart.
- [ ] Use a disposable release fixture to check that an incorrect channel or checksum leaves the original install working.
- [ ] Confirm that an approved stable workflow run leaves an unpublished draft with all four assets verified.
- [ ] With the network off, the update check fails with a sentence and leaves the running copy alone
- [ ] On v0.36.1 or later with an update available, go offline before clicking **Update now**. Settings reports the failure and offers **Retry update**. About still shows the original version. Reconnect and retry, then check that About shows the new version and the saved tabs reopen.

## Browse

- [ ] Double-click a folder to enter it, then use Back and Forward
- [ ] Ctrl+L, type a path, press Enter
- [ ] Ctrl+F opens the search bar above the file list pane and focuses the field; Escape clears the text then closes the bar
- [ ] A click in the bar at the foot starts a search, and typing `~/` goes to a path instead
- [ ] Opening another folder or place clears search and closes the bar
- [ ] Ctrl+H shows hidden files dimmed, and hides them again
- [ ] Places opens home, Documents, Pictures and Downloads
- [ ] In a disposable profile, check that Home, the sidebar and search find the same localized folders after restoring a session. Include a name with a quote or backslash and a folder on a different disk.
- [ ] Home does not report a missing Downloads folder as empty.
- [ ] Switch between 12-hour and 24-hour time with a window open. Check List, Details, the preview and Home. A narrow Details column shows just the date if the complete time cannot fit.
- [ ] A long notice or find bar sentence wraps to its end in a narrow window instead of cutting off
- [ ] Ask on a file where Ryoni is unavailable says so as an error, names Ryoni, and starts no plan
- [ ] A plan that sorts named files leaves same-named sidecar files alone unless they are named too, and says which files go along
- [ ] F9 and the side bar button at the foot of the icons expand and close the side bar, and the side bar has no New Tab button; a restart keeps it and its folded groups as they were
- [ ] In a window under 980 wide the side bar lies over the files, and a pick, Escape or a press beside it puts it away
- [ ] A drive row in the side bar shows its free space under its name; a long name keeps its words and shows the amount on hover, and an unmounted drive says it is not mounted
- [ ] When the side bar is taller than the window, its scroll bar says there is more and scrolling reaches the last row
- [ ] Hovering a row shows a plate that stops before the scroll bar, and keyboard focus on a drive stays while its free space changes
- [ ] Devices shows mounted disks and opens one
- [ ] Right-click blank space pins the open folder; right-click a folder pins that folder
- [ ] A folder already in Places shows the pin action disabled; right-clicking a pinned row removes it
- [ ] Pinned rows open the same way as the built-in places

## Search

- [ ] Ctrl+Shift+F, the bar at the foot and **⋮ → Search files** start a search with the field focused and Here selected
- [ ] The bar is one slim line at rest, grows upwards for scope and filters, and never covers the last row for good
- [ ] Typing waits briefly, then searches the current folder recursively and shows relative names
- [ ] Enter commits immediately and moves focus to the file list; Down does the same
- [ ] Clearing the text and pressing Enter restores the folder listing while the bar stays open
- [ ] The Filter button opens the filter popup; type, minimum and maximum size, modified date and text content narrow the results and show chips
- [ ] Invalid size input shows a reason and keeps the previous filter; Clear filters removes them
- [ ] Content search finds matching text in regular files, skips binary and large files, and the status line counts large skipped files
- [ ] Hidden files and folders appear in results only when Ctrl+H is on
- [ ] The status line shows the result count and any truncation warning
- [ ] Here searches the open folder and Everywhere searches from the root, skipping system virtual folders; the scope persists across restarts
- [ ] Each tab keeps its own search bar state and results across tab switches
- [ ] Activating a folder result leaves search and opens that folder
- [ ] The close button hides the bar and restores the folder listing
- [ ] Search is unavailable in Trash and says so

## Tabs

- [ ] With one tab the files start under the path. Open a second with + or Ctrl+T. The sheet slides down to reveal the previous folder above it. The vertical tab at the left still opens the parent folder
- [ ] With two or more tabs, check that the thin separator line starts under the open folder's shoulder and runs to the far edge. Point near it and check that the accent light follows the pointer like the sheet's rim
- [ ] Open five folders and click the third background tab twice in quick succession. The same spot switches back and the other tabs stay put
- [ ] Hover over the sloped edges. Check that the folder lifts slightly and that clicking either side of an overlap opens the folder under the pointer
- [ ] Open the preview and the second folder in turn. Resize the window and the divider. Check that the view controls stay clear of the folder name, tabs and side panel
- [ ] Close tabs down to one, then immediately reopen one with Ctrl+Shift+T. Check that the sheet, path and files move together and no empty row remains. Repeat with reduced motion and check that changes are immediate
- [ ] Hold Alt and drag a test file onto each side of an overlap. Check the destination and cancel both drops
- [ ] Narrow the window. Use the wheel and arrows to reach the last tab, then switch back in the same slot. Check both reading directions. With a clicky mouse wheel, confirm one click moves the row one tab right away. A touchpad swipe still scrolls smoothly, and a mostly vertical scroll with a slight sideways drift still advances the row
- [ ] At 480 pixels wide with five tabs, check that one background tab fits and the tab search opens beside the arrows
- [ ] Search open tabs by folder name and by parent path. Enter opens the match and Escape leaves the current tab and files alone
- [ ] Two folders with the same name show their parents. Two tabs on the same path have different numbers
- [ ] Shift+Left or Shift+Right moves a focused background tab. Delete closes it and leaves the selected file alone. Escape cancels a drag
- [ ] Switch away from a scrolled folder and back in Tiles and Details. Check the scroll position, selection and drop targets
- [ ] Check Home with several tabs, then close the others and check that the original Home layout returns
- [ ] A folder tile shows its first pictures and its count; hovering lifts them, and opening it deals the files out of it
- [ ] A right-click menu near the foot lies over the bar
- [ ] Drag a tab across two others, release it and move the pointer away. The other tabs slide aside, the active folder stays open and no tab looks pressed
- [ ] Right-clicking a folder in the file pane offers Open in New Tab and opens it in a new tab
- [ ] Right-clicking a sidebar place, pinned folder or mounted device offers Open in New Tab, opens the menu at the pointer and opens the folder in a new tab
- [ ] Right-clicking another sidebar item outside an open menu switches the menu in one click, and only one menu is open at a time
- [ ] On Ryoku, right-clicking one picture offers Set as Wallpaper: the wallpaper changes and stays after the stick the picture was on is gone; a damaged picture is refused, and an SVG or two pictures offer nothing
- [ ] Navigating in the second tab leaves the first tab's folder and listing alone
- [ ] Switching tabs restores each tab's folder, search bar state and selection
- [ ] Back and Forward follow the active tab's own history
- [ ] Ctrl+T opens a new tab in the current folder and Ctrl+W closes the active tab; closing the last tab does nothing
- [ ] Clicking a tab switches to it, clicking its close button closes it, and closing an inactive tab keeps the active tab
- [ ] Closing the app and reopening restores every tab: folders, order, active tab, back and forward history, search bar state and selection
- [ ] A restored tab with an active search reruns it and keeps the restored selection; a tab whose folder no longer opens shows the notice instead of inventing rows
- [ ] Closing the active tab returns to the previous folder. Undo and Ctrl+Shift+T reopen closed tabs with fresh listings
- [ ] A file operation with its own Undo keeps that action when a tab closes

## Live refresh

- [ ] Creating a file in the open folder from another app makes it appear without pressing Refresh
- [ ] Renaming or deleting a file in the open folder from another app updates the listing
- [ ] Editing the selected file from another app updates its size and modified details, and an edited image shows fresh pixels
- [ ] Navigating to another folder moves the watch, and changes in the old folder no longer disturb the new one
- [ ] An open search refreshes its results when the searched folder changes
- [ ] Trash is not watched and its listing stays stable until refreshed
- [ ] Refresh (F5 / Ctrl+R) still reloads on demand

## Views and sizing

- [ ] The toolbar shows Tiles, List, By day and Details in every window size; clicking Details opens the table layout
- [ ] Layout offers Tiles, List, By day and Details; List offers one, two and three columns
- [ ] Narrowing the window drops columns without clipping names
- [ ] Details shows Name, Type, Size and Modified; clicking a heading sorts and clicking again reverses
- [ ] Dragging a Details divider resizes two columns; the last has none
- [ ] Dragging a heading moves it; Name stays first
- [ ] Right-click the Details header or use Layout → Choose columns to add Owner and Permissions
- [ ] The column chooser stays open across toggles, and Reset columns restores the defaults
- [ ] Details columns, order and widths persist across a restart
- [ ] The size button opens a slider, and minus and plus step it
- [ ] The three-dot menu's View size row opens the same slider
- [ ] Ctrl+scroll up and down changes item size one step in List, Grid and Details; ordinary scrolling still scrolls the folder
- [ ] Ctrl+scroll stops at the smallest and largest item sizes
- [ ] All seven sizes change List, Grid and Details in the same order
- [ ] Grid names wrap across up to three lines and keep their ending
- [ ] Grid gaps stay even at the pane edges as the window resizes
- [ ] Selection and loaded previews survive every size change
- [ ] Escape closes the size slider and leaves the selection alone
- [ ] The scrollbar appears when a folder overflows and disappears when everything fits
- [ ] Dragging the scrollbar or using the wheel over it keeps the selection
- [ ] Sort A to Z / Z to A persists across a restart
- [ ] Show hidden files persists across a restart

## Selection and drag

- [ ] Ctrl+click toggles individual items and Shift+click selects a range in List, Grid and Details
- [ ] Clicking blank space clears the selection
- [ ] Drag from blank space or a gap to draw a selection box; edges scroll while dragging
- [ ] Escape cancels a drag box and restores the original selection
- [ ] Starting a drag box with Ctrl toggles items and with Shift adds them
- [ ] Dragging a selected item carries the group and shows its icon or thumbnail under the pointer
- [ ] Dropping on a folder or a Place opens Copy Here, Move Here, Link Here and Cancel
- [ ] Escape cancels the drop menu
- [ ] Holding Ctrl while dropping copies without the menu
- [ ] Dropping one folder on the free space of the rail pins it
- [ ] Dragging out of Ryofiles to another app offers local files and stays copy-only
- [ ] Dropping local files from another app onto a folder, Place or the open pane opens the drop menu, then a confirmation listing paths and destination
- [ ] Cancelling the external-drop confirmation leaves both sides alone
- [ ] Trash takes no drops
- [ ] Linking creates a shortcut without replacing an existing entry; a link clash refuses with the existing-name message

## Create New

- [ ] Right-click blank space and choose Create New → Folder; the dialog selects the base name
- [ ] Right-click a single folder and choose Create New to create inside it without opening it
- [ ] Ctrl+Shift+N creates a folder in the open folder
- [ ] File offers Text File, Empty File, Word, Excel, Markdown and CSV
- [ ] Show More switches to the extra formats in the same list, and Show Less or reopening returns to the first list
- [ ] Text, Empty, Markdown, CSV and extra formats create a file with the expected name and extension
- [ ] Word and Excel create blank documents that open in an office app
- [ ] An existing name keeps the dialog open with the cause and the draft; edit it and retry
- [ ] Creation is unavailable in Trash

## Open with

- [ ] Right-click one local file and choose Open with; the submenu lists only apps that handle its type, with the default marked, plus **Other Apps...**. Folders, multiple selected files and Trash do not offer Open with
- [ ] Hover over **Open with**, then use Home, Down and Enter. Hover leaves navigation in the main menu until Enter. Escape closes one level at a time, including under **Create New**
- [ ] At 480 by 560, the type, app list, checkbox, Cancel and Open fit in the window
- [ ] Choosing a handler in the submenu opens the file in that app and closes the menu
- [ ] **Other Apps...** opens a picker whose first list contains only the type's handlers; **Show all apps** loads and shows the full installed catalog
- [ ] The full catalog is searchable by name, generic name, keywords or command, and hidden or non-menu apps are left out
- [ ] Arrow keys move the highlighted app, Enter or double-click opens it, and Escape closes the dialog or submenu first
- [ ] The picker shows the file's type and current default app; the default handler starts checked and locked, while another handler starts unchecked and can be ticked before Open
- [ ] Ticking **Always use**, then Open, saves only that MIME type in `mimeapps.list` and opens the file; reopening shows it as the default with **Reset to system default**
- [ ] **Reset to system default** appears only for a type changed in `mimeapps.list`, and resetting restores the system default without changing other types
- [ ] An app that does not handle the selected file type says so and cannot be made default, but can still be opened once after Show all apps
- [ ] A desktop recommendation with no matching MIME declaration stays usable once, with **Always use** disabled in both lists
- [ ] Replace a disposable text file with an image at the same path while the dialog is open. Both saving and resetting the previous type must stop with a clear error and leave both defaults untouched
- [ ] A generic or unknown type such as `application/octet-stream` cannot set a default, but Show all apps still lets another app open it once
- [ ] If saving the default fails, the picker stays open with the cause and launches nothing; retrying after the obstacle clears works
- [ ] Opening a non-video file with another non-video app launches that chosen app, not a video player
- [ ] For video, music-only apps with no video association appear only under **Show all apps** and cannot become the video default. An app declaring MP3 support appears for an MP3
- [ ] `.mp4` and `.mkv` keep independent handler lists and defaults, and changing one leaves the other unchanged
- [ ] A file with no configured handler still offers **Other Apps...**, and a failed open names the cause

## Copy

- [ ] Copy one file and paste it into another folder
- [ ] Copy several files and paste them together
- [ ] Copy a folder with subfolders
- [ ] Copy a folder between two disks. Linked names inside the copy must still share edits. The original must stay unchanged.
- [ ] Cancel a large copy; nothing half-written remains
- [ ] A read-only destination names the cause
- [ ] A full disk names the cause

## Move

- [ ] Cut and paste one file into another folder
- [ ] Cut and paste a group
- [ ] Move a folder between disks with two hard links and a third in a subfolder. All three names must share the destination file, the source must disappear only after success and any outside link must retain the original data.
- [ ] Cut and paste into the same folder says the items are already there
- [ ] A failed move leaves the source in place and names the cause

### Interrupted moves between filesystems

Use a large test file on one filesystem and a disposable destination on
another. Record the source file's SHA-256 with `sha256sum` before each attempt.
Use a fresh destination name so it is clear which file this move created.

- [ ] Move to a test volume with some free space but too little for the file. The move reports that the destination ran out of space, the source stays at its original path with the same SHA-256, and no partial file remains at the destination.
- [ ] Disconnect a spare destination drive or test volume while the copy phase is still running. The move reports that it failed, and the source stays at its original path with the same SHA-256. Reconnect the destination and check that Ryofiles has left no incomplete file under the requested name. Record any leftovers, or mark destination cleanup unverified if the volume cannot be read.

## Conflicts

- [ ] Copying or moving onto an existing name opens the dialog with Skip, Keep Both and Replace
- [ ] Skip leaves both sides alone, skipped cut items stay in the clipboard, and the notice stays visible after the refresh
- [ ] Keep Both with the prefilled name creates a numbered copy such as `name (1).ext`
- [ ] A second clash suggests the next free number
- [ ] Undo and Redo of a Keep Both copy or move keeps both exact names. Undo of a custom-name move restores the original name, and Redo uses the chosen name again
- [ ] Editing the New name field uses the chosen name; clearing it lets Ryofiles number automatically
- [ ] An occupied or invalid New name keeps the dialog open with the cause; fixing it succeeds
- [ ] Closing the conflict dialog skips safely
- [ ] Multiple clashes are asked one at a time
- [ ] Replace moves the existing item to Trash first and then places the new item; the old item is recoverable from Trash
- [ ] Copying or moving an item onto itself is refused instead of trashing the source
- [ ] Closing the dialog on a cut clash keeps the cut items in the clipboard
- [ ] Conflict dialog times follow the desktop's 12 or 24 hour setting and fit without clipping

## Trash

- [ ] Delete moves selected items to the Trash after confirmation
- [ ] The Trash view shows items from the home trash and another mounted disk
- [ ] In a disposable profile with spaces in `XDG_DATA_HOME`, trash same-named files from different folders. Check both original locations, Undo and Redo, then restart and restore each file. Verify both contents.
- [ ] Right-click Restore on one item or a group puts it back in its original folder and name without overwriting
- [ ] Restore explains itself when the original folder is gone or the Trash record is missing or corrupt
- [ ] Delete in Trash permanently deletes selected items after confirmation
- [ ] Delete in Trash with nothing selected opens Empty Trash
- [ ] Empty Trash asks first, then removes everything
- [ ] Permanent delete asks first and names the file
- [ ] A trashed item disappears from the clipboard, and pasting into Trash is refused
- [ ] Deleting a file on one drive does not wait for another busy or asleep drive, and Undo is offered right away
- [ ] Undo and Redo work for a file thrown away through a link to another drive, and Undo is offered after an Undo and a delete happen at the same moment

## Desktop clipboard

- [ ] Copy or Cut in Ryofiles, then Paste in another Wayland app, receives the files
- [ ] Copying or cutting files in another app and pasting in Ryofiles opens the confirmation dialog with paths and destination before copying or moving
- [ ] A plain-text or image clipboard is ignored when pasting into Ryofiles
- [ ] File shortcuts still work after a menu or dialog closes, or while the sidebar is focused
- [ ] Text fields keep their own editing shortcuts: Ctrl+C in the path field copies text, not files
- [ ] With Wayland data-control unavailable, the clipboard falls back to working inside Ryofiles

## Undo and Redo

- [ ] Ctrl+Z undoes and Ctrl+Shift+Z redoes; the menus show descriptive labels and disable unavailable actions
- [ ] Undo and Redo work for Rename and same-filesystem Move. After a rename, move the file aside externally and put another file at the renamed path. Ctrl+Z should warn and leave both files in place.
- [ ] Undo Trash puts an item back in Trash; Redo Trash trashes it again
- [ ] Undo Restore and Redo Restore update the Trash path and listing
- [ ] Undo Create moves the created item to Trash; Redo Create recreates it with the same type and name
- [ ] Undo Copy and Undo Link trash the new item and Redo recreates it from the original source. Replace one of two copies externally. Undo and Redo should affect only the untouched copy.
- [ ] Undo and Redo Permissions restore and reapply the previous and new mode, and Properties shows it
- [ ] Permanent delete and Empty Trash are never offered as undoable
- [ ] Undo or Redo of a cross-device move is refused with a plain message
- [ ] Undo Create keeps copy sources in the clipboard and prunes only the trashed created path
- [ ] Closing and reopening the app clears the session history
- [ ] A kept search, workspace or recipe forgotten and taken back with Undo stays after a restart, including when the window closes soon after

## Properties and permissions

- [ ] Alt+Enter opens Properties for one file
- [ ] A folder shows its direct file and subfolder counts
- [ ] A group shows count, total size and shared parent
- [ ] Owner and permissions show for one file
- [ ] A mixed group says so where owner or permissions differ
- [ ] Recursive folder size appears only where the dialog promises it
- [ ] A symlink shows its Target row
- [ ] The Access card always appears, and toggles Owner, Group and Others Read, Write and Execute for a file, a folder and a uniform-mode group
- [ ] A toggle changes the mode on disk and preserves special bits; ownership is never changed
- [ ] A symlink, a Trash item and a mixed-mode group stay read-only and name the reason inline
- [ ] An error from the backend shows its cause inside Properties

## Devices

- [ ] An unmounted filesystem on a removable drive or secondary disk shows under Devices with its size and a mount icon
- [ ] Clicking the mount icon mounts it and opens it; clicking the unmounted row opens a mount prompt, and Confirm mounts and opens
- [ ] A mounted user filesystem shows an unmount icon; clicking it unmounts and navigates away when it is the open mount
- [ ] A removable drive shows an eject icon; clicking it asks for confirmation
- [ ] Confirm eject unmounts every filesystem on the drive and powers it off
- [ ] A system partition such as root cannot be unmounted or ejected, and says why
- [ ] Unmount and eject refuse while a Ryofiles task is running
- [ ] With the side bar open, keyboard focus on a drive stays there while its free space changes, moves to a neighbor when the drive goes, and does not fall through to the file list
- [ ] A mount, unmount or eject question updated by a device scan names the refreshed drive, and closes with a plain notice if that drive changed or went away
- [ ] Holding a button on a work row, path step, shelf row, recipe step or the open-drive button keeps its original target when rows move or leave; if another item takes the place, nothing happens
- [ ] Starting a drag from a shelf row after its file was removed or shuffled does not carry a different file
- [ ] Hovering a mount, unmount or eject icon names the action
- [ ] Boot, swap, encrypted, kernel volume members and unmounted partitions on the operating-system disk stay hidden
- [ ] The device list refreshes when returning to the window and while the window is active
- [ ] A connected Android phone in MTP or PTP mode shows its internal storage and microSD card under Devices with their sizes promptly, even when nothing has mounted the phone yet and no other file manager is open
- [ ] Clicking phone storage opens it, Refresh updates its contents, and the row has no mount, unmount or eject icon
- [ ] Right-clicking phone storage offers Open in New Tab, which opens the storage in a new tab
- [ ] Disconnecting the phone returns an open phone folder Home and marks an inactive phone tab as unavailable after two device scans
- [ ] Reconnecting the phone shows its storage rows again promptly without restarting Ryofiles
- [ ] Copying plain files, empty files and nested folders between the computer and phone storage verifies matching names and bytes; moving the same items removes the source only after verification and leaves no hidden staging folder
- [ ] Copying a selection of 72 files to phone storage completes, shows the file-details notice when metadata was adapted, and leaves no hidden staging folder
- [ ] A large paste to phone storage is not interrupted by repeated device scans or folder refreshes and finishes much faster than before
- [ ] Copying a large file to or from phone storage shows byte progress from the start and says **Verifying** while Ryofiles reads it back; Pause during the copy or verification holds still and Go on finishes with matching bytes
- [ ] Moving a large file off the phone verifies the copy before removing the source, and Pause during the post-publish check holds cleanup until Go on
- [ ] Very large files show the right size and progress past 4 GiB without wrapping
- [ ] A phone conflict offers Skip and Keep Both but not Replace; Keep Both preserves the existing phone item
- [ ] Copying a file with a user attribute or restricted permissions to phone storage asks before Copy File Contents; Cancel keeps the original, and Confirm copies it; Move keeps the original instead
- [ ] Stopping a phone transfer leaves the source intact and does not publish a partial destination
- [ ] Copying, moving and permanently deleting items inside the microSD card storage all work, report the card as its own storage row, and refuse to delete the card root itself
- [ ] After a folder move off the phone, the local copy matches the phone original's tree and bytes, the phone folder is gone, and no hidden `.ryofiles-move-*` folder remains
- [ ] A connected PTP camera or AFC iPhone/iPad shows one storage row for its mount root (or its app/storage folders for AFC house-arrest), opens and refreshes, and disconnects cleanly
- [ ] Copying and moving files and folders from PTP or AFC storage to the computer verifies matching names and bytes; Move removes the device source only after verification, leaves no hidden stage and keeps local files without executable bits
- [ ] Permanently deleting a PTP or AFC file or folder asks for confirmation and removes it, while the mount or storage root itself is refused
- [ ] Copying or moving to PTP or AFC storage, creating or renaming there, linking, changing permissions and saving text there are refused with the clear message that writing to cameras and iPhones is not supported yet
- [x] Real PTP hardware: verified on a realme RMX3636 in PTP mode on 2026-12-27 for device row and label, browse and refresh, copy, move, confirmed permanent delete with private local modes, all write refusals, and mount/store-root delete and transfer protection
- [ ] Real hardware only: test an ordinary AFC iPhone/iPad and AFC house-arrest app mounts for copy, move, permanent delete, disconnect/reconnect and connection loss during move cleanup

## Preview pane

- [ ] The three-dot menu's Preview pane entry and Ctrl+I toggle the pane; it starts on by default
- [ ] The pane choice persists across a restart
- [ ] Settings → View → Listing → Preview pane reflects the same toggle, and the shortcut is listed in Settings
- [ ] Selecting a PNG or JPEG shows its thumbnail, type, dimensions, size and modified time
- [ ] A JPEG with EXIF also shows camera and capture date
- [ ] Selecting a video or audio file shows duration
- [ ] Selecting a folder shows recursive size and item counts
- [ ] Selecting a text file invents no media rows; unknown metadata shows placeholders
- [ ] Selecting multiple items shows the selection count; an empty selection shows a placeholder
- [ ] Changing the selection or closing the pane cancels the old request and never shows stale metadata
- [ ] A compact window hides the pane; widening restores it
- [ ] Showing the pane narrows the listing without clipping names

## Settings and menu

- [ ] The three-dot menu has New Tab, Layout, View size, Sort, Search files, Show hidden files, Refresh, Preview pane, Keyboard shortcuts, Settings, Undo/Redo and About
- [ ] The long menu scrolls and every row is reachable
- [ ] Refresh (F5 or Ctrl+R) reloads changes made outside Ryofiles
- [ ] Ctrl+, opens Settings with a searchable sidebar and pages for View, Thumbnails, Updates and Shortcuts
- [ ] Ctrl+Tab and Ctrl+Shift+Tab switch folder tabs, and cycle Settings pages while Settings is open
- [ ] Ctrl+K or / focuses Settings search; Ctrl+F focuses it while Settings is open
- [ ] Searching in Settings filters the sidebar and pages; the Shortcuts page also filters
- [ ] Refreshing one thumbnail and clearing the thumbnail cache both ask for confirmation; Cancel changes nothing, Confirm works and previews reload
- [ ] Updates shows the auto-update toggle and Check now; the preference persists
- [ ] View settings for size, sort, hidden files and preview pane persist across a restart
- [ ] The Documents switch in Settings shows the last press after quick repeated presses and writes that value
- [ ] Keyboard shortcuts in Settings match the keys the app actually uses, including Ctrl+T, Ctrl+W and Ctrl+Shift+F

## Previews

- [ ] An image folder fills in previews without freezing the window
- [ ] Scrolling fast never leaves a tile without its preview
- [ ] A video and a PDF get a preview
- [ ] A corrupt image leaves the listing intact and shows no preview
- [ ] Leaving a folder stops its previews
- [ ] An edited image shows fresh pixels after leaving and returning, or right away when edited in the open folder

## Designs

- [ ] With `LITHIC_DESIGN=material`, `adwaita` and `fluent`, the window, sidebar, menus, dialogs and Settings follow the design
- [ ] Engraved ornaments appear only in Lithic
- [ ] Settings → View → Sidebar switches icon colours between the wallpaper accent and fixed category hues
- [ ] The sheet, its folder tab and the bay for the bar follow each style: one 45 degree cut in Lithic, curves elsewhere

## Report

- Version: `cat VERSION`
- Machine and session:
- Failed lines, with the exact steps:
- Anything the app said that was wrong or unclear:
- Known limitations that surprised you or blocked a task:
