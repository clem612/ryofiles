// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"time"
)

// Handle runs one request with a background context. Tests use this directly.
func Handle(req Request) (any, *APIError) {
	return HandleContext(context.Background(), req)
}

// HandleContext runs one request. A cancel command can stop a decoder through
// the context passed here.
func HandleContext(ctx context.Context, req Request) (any, *APIError) {
	if req.Cmd == "history" || req.RecordHistory {
		return handleHistory(ctx, req)
	}
	return handleCommand(ctx, req, nil)
}

func handleCommand(ctx context.Context, req Request, h *historyGuard) (any, *APIError) {
	switch req.Cmd {
	case "ping":
		return PingResult{Pong: true, API: apiVersion, Window: windowToken}, nil
	case "listDir":
		return listDir(req.Path, req.Dates)
	case "search":
		return searchFiles(ctx, req)
	case "stat":
		return statPaths(ctx, req.Paths)
	case "folderSize":
		return folderSizes(ctx, req.Paths)
	case "devices":
		return listDevices(ctx)
	case "mountDevice":
		return wrapDeviceActionReply(mountDeviceExpected(ctx, req.Device, req.DeviceExpected))
	case "unmountDevice":
		return wrapDeviceActionReply(unmountDeviceExpected(ctx, req.Device, req.DeviceExpected))
	case "ejectDevice":
		return wrapDeviceActionReply(ejectDeviceExpected(ctx, req.Device, req.DeviceExpected))
	case "listTrash":
		return listTrash()
	case "startPath":
		path, apiErr := startPath()
		if apiErr != nil {
			return nil, apiErr
		}
		return StartPathResult{Path: path, Folders: startFolders(path), Wallpaper: canSetWallpaper()}, nil
	case "rename":
		return renameEntryWithHistory(req.Path, req.Name, h)
	case "renameAll":
		if h == nil {
			return renameAll(req.Paths, req.Names)
		}
		if h.expectedList == nil {
			for _, name := range req.Names {
				if nameErr := validNewName(name); nameErr != nil {
					return nil, nameErr
				}
			}
		}
		return renameAllWithHistory(req.Paths, req.Names, h)
	case "createFile", "createFolder", "createDocument":
		return createEntryWithHistory(req, h)
	case "copy", "move":
		return handleTransfer(ctx, req, h)
	case "listArchive":
		return listArchive(ctx, req.Path)
	case "extract":
		return extractArchiveWithHistory(ctx, req.Path, req.Target, req.Name, req.Text, h)
	case "lookInto":
		return lookInto(ctx, req.Path, req.Name, req.Text)
	case "compress":
		return compressEntriesWithHistory(ctx, req.Paths, req.Target, req.Name, h)
	case "gitStatus":
		return gitStatus(ctx, req.Path)
	case "gitDiff":
		return gitDiff(ctx, req.Path, req.Paths, req.Mode == "new")
	case "gitAdd", "gitDrop":
		return gitPick(ctx, req.Path, req.Paths, req.Cmd == "gitAdd", req.Mode)
	case "gitCommit":
		return gitCommit(ctx, req.Path, req.Text, req.Mode)
	case "gitUncommit":
		return gitUncommit(ctx, req.Path, req.Name, req.Mode)
	case "gitBranches":
		return gitBranches(ctx, req.Path)
	case "gitSwitch", "gitBranch":
		return gitSwitch(ctx, req.Path, req.Name, req.Cmd == "gitBranch", req.Mode)
	case "shrink":
		return shrinkPictureWithHistory(ctx, req.Path, req.Longest, req.Quality, h)
	case "link":
		return linkEntryWithHistory(req.Path, req.Target, h)
	case "trash":
		path, apiErr := trashEntryWithHistory(ctx, req.Path, h)
		return path, apiErr
	case "emptyTrash":
		return emptyTrashItems(ctx)
	case "deleteTrashItem":
		return struct{}{}, deleteTrashItem(ctx, req.Path)
	case "deletePhoneItem":
		return struct{}{}, deletePhoneItem(ctx, req.Path)
	case "documents":
		return documentsSetting(req.Mode)
	case "restoreTrashItem":
		return restoreTrashItemWithHistory(ctx, req.Path, h)
	case "jobAsk":
		return jobAsk(ctx, req)
	case "jobView":
		return jobView(req.Name)
	case "jobUndo":
		return jobUndo(ctx, req.Name)
	case "jobAgain":
		return jobAgain(ctx, req.Name)
	case "open":
		var apiErr *APIError
		if req.DesktopID != "" {
			apiErr = openEntryWithApp(ctx, req.Path, req.DesktopID)
		} else {
			apiErr = openEntry(ctx, req.Path)
		}
		return struct{}{}, apiErr
	case "setWallpaper":
		apiErr := setWallpaper(ctx, req.Path)
		return struct{}{}, apiErr
	case "openWith":
		return openWithHandlers(ctx, req.Path)
	case "setOpenWithDefault":
		return setOpenWithDefault(ctx, req.Path, req.DesktopID, req.ExpectedContentType)
	case "clearOpenWithDefault":
		return clearOpenWithDefault(ctx, req.Path, req.ExpectedContentType)
	case "openWithApps":
		return listDesktopApps(), nil
	case commandThumbnail:
		return thumbnailForContext(ctx, req.Path, req.Size)
	case "mediaInfo":
		return mediaInfoForContext(ctx, req.Path)
	case commandPeek:
		return peekFolder(ctx, req.Path)
	case "copies":
		return copiesIn(ctx, req.Path)
	case "alike":
		return alikeAmong(ctx, req.Paths)
	case "space":
		return spaceOf(ctx, req.Path)
	case commandShapes:
		return pictureShapes(ctx, req.Paths)
	case commandOverview:
		return overview(ctx, req.Path, time.Now())
	case "editText":
		return editText(req.Path, req.Mode == modeReveal)
	case "saveText":
		return saveText(req.Path, req.Text, req.Stamp, req.Mode == modeForce)
	case "inkText":
		return inkText(req.Path, req.Text, req.From, req.Size)
	case commandReadText:
		return readTextFor(ctx, req.Path, req.Size, req.Mode == modeReveal)
	case "refreshThumbnail":
		return struct{}{}, refreshThumbnail(req.Path)
	case "clearThumbnailCache":
		return struct{}{}, clearThumbnailCache()
	case "setClipboard":
		return setClipboardCmd(req.Mode, req.Paths, req.IfOwned)
	case "getClipboard":
		return getClipboardCmd()
	case "clearClipboard":
		return clearClipboardCmd(req.IfOwned)
	case "setPermissions":
		return setPermissionsEntryWithHistory(req.Path, req.Perm, h)
	default:
		return nil, apiError(errUnknownCommand, msgUnknownCommand)
	}
}

// HandleLine is the full stdin-to-stdout step, kept separate so it is testable
// without starting a process.
func HandleLine(line string) ([]byte, error) {
	req, parseErr := parseRequest(line)
	if parseErr != nil {
		return replyLine(req.ID, nil, parseErr)
	}

	result, apiErr := Handle(req)
	return replyLine(req.ID, result, apiErr)
}
