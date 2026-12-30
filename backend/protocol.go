// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"encoding/json"
	"fmt"
	"strconv"
)

// One request must fit in one line. A larger one is rejected instead of being
// buffered without limit. Copying a big selection sends every path at once, so
// the line has room for thousands of them.
const maxRequestBytes = 4 << 20

// Command names used in more than one place. A typo in one of these would
// silently route a request to the wrong pool or cancel kind.
const (
	commandThumbnail = "thumbnail"
	commandCancel    = "cancel"
	commandPause     = "pause"
	commandResume    = "resume"
	// The reads that only decorate a tile, routed to their own lane by decor.go.
	commandPeek     = "peekFolder"
	commandShapes   = "shapes"
	commandOverview = "overview"
	commandReadText = "readText"
)

// Request is one line in. Every request carries an id so replies can be
// matched up when several are in flight.
type Request struct {
	RecordHistory       bool            `json:"recordHistory,omitempty"`
	HistoryCmd          string          `json:"historyCmd,omitempty"`
	HistoryID           string          `json:"historyId,omitempty"`
	HistoryDestination  string          `json:"historyDestination,omitempty"`
	HistoryName         string          `json:"historyName,omitempty"`
	HistoryIDs          []string        `json:"historyIds,omitempty"`
	ID                  int             `json:"id"`
	Cmd                 string          `json:"cmd"`
	Path                string          `json:"path,omitempty"`
	Dates               bool            `json:"dates,omitempty"`
	Paths               []string        `json:"paths,omitempty"`
	Names               []string        `json:"names,omitempty"`
	Mode                string          `json:"mode,omitempty"`
	IfOwned             bool            `json:"ifOwned,omitempty"`
	Perm                *int            `json:"perm,omitempty"`
	Name                string          `json:"name,omitempty"`
	DesktopID           string          `json:"desktopId,omitempty"`
	ExpectedContentType string          `json:"expectedContentType,omitempty"`
	Target              string          `json:"target,omitempty"`
	Conflict            string          `json:"conflict,omitempty"`
	NoCrossDevice       bool            `json:"noCrossDevice,omitempty"`
	PhoneContentsOnly   bool            `json:"phoneContentsOnly,omitempty"`
	Device              string          `json:"device,omitempty"`
	DeviceExpected      *DeviceIdentity `json:"deviceExpected,omitempty"`
	Size                int             `json:"size,omitempty"`
	Priority            int             `json:"priority,omitempty"`
	// Tile says the ask only decorates a file tile, so it waits in its own lane and
	// is dropped when the tiles are left behind. The same command without it is what
	// the reader opened and must not be stopped.
	Tile           bool      `json:"tile,omitempty"`
	CancelID       int       `json:"cancelId,omitempty"`
	CancelKind     string    `json:"cancelKind,omitempty"`
	Query          string    `json:"query,omitempty"`
	FilterType     string    `json:"filterType,omitempty"`
	MinSize        int64     `json:"minSize,omitempty"`
	MaxSize        int64     `json:"maxSize,omitempty"`
	MaxSizeSet     bool      `json:"maxSizeSet,omitempty"` // explicit maximum, including zero
	ModifiedAfter  int64     `json:"modifiedAfter,omitempty"`
	ModifiedBefore int64     `json:"modifiedBefore,omitempty"`
	Content        string    `json:"content,omitempty"`
	ShowHidden     bool      `json:"showHidden,omitempty"`
	Text           string    `json:"text,omitempty"`
	Stamp          string    `json:"stamp,omitempty"`
	From           int       `json:"from,omitempty"`
	Longest        int       `json:"longest,omitempty"`
	Quality        int       `json:"quality,omitempty"`
	Box            []float64 `json:"box,omitempty"`
}

// DeviceIdentity captures the device attributes the user confirmed before a
// mount, unmount or eject action so a swapped or changed block device is refused.
type DeviceIdentity struct {
	Kind      *string `json:"kind,omitempty"`
	Label     *string `json:"label,omitempty"`
	Size      *string `json:"size,omitempty"`
	Model     *string `json:"model,omitempty"`
	FSType    *string `json:"fsType,omitempty"`
	UUID      *string `json:"uuid,omitempty"`
	PartUUID  *string `json:"partUuid,omitempty"`
	Serial    *string `json:"serial,omitempty"`
	Removable *bool   `json:"removable,omitempty"`
	Mounted   *bool   `json:"mounted,omitempty"`
}

// Response is one line out. Result stays raw so a new command never has to
// change this envelope.
type Response struct {
	HistoryID            string          `json:"historyId,omitempty"`
	HistorySourceID      string          `json:"historySourceId,omitempty"`
	HistoryIDs           []string        `json:"historyIds,omitempty"`
	ID                   int             `json:"id"`
	OK                   bool            `json:"ok"`
	Error                string          `json:"error,omitempty"`
	Code                 string          `json:"code,omitempty"`
	Source               string          `json:"source,omitempty"`
	CrossDevice          bool            `json:"crossDevice,omitempty"`
	PhoneMetadataChanged bool            `json:"phoneMetadataChanged,omitempty"`
	PhoneDestination     bool            `json:"phoneDestination,omitempty"`
	NotesLost            bool            `json:"notesLost,omitempty"`
	Result               json.RawMessage `json:"result,omitempty"`
}

type transferResult struct {
	path                 string
	source               string
	crossDevice          bool
	phoneMetadataChanged bool
	phoneDestination     bool
	notesLost            bool
}

// A failed phone transfer can still have published a copy or left a
// recoverable source. Only verified paths are reported.
type transferDetails struct {
	PublishedPath      string `json:"publishedPath,omitempty"`
	RecoveryPath       string `json:"recoveryPath,omitempty"`
	DestinationChanged bool   `json:"destinationChanged,omitempty"`
	CleanupIncomplete  bool   `json:"cleanupIncomplete,omitempty"`
}

func (transferDetails) keepResultOnError() {}

// APIError is a stable, machine-readable failure with a human message.
type APIError struct {
	Code    string
	Message string
}

func (e *APIError) Error() string { return e.Message }

func apiError(code, message string) *APIError {
	return &APIError{Code: code, Message: message}
}

func parseRequest(line string) (Request, *APIError) {
	var req Request
	if len(line) > maxRequestBytes {
		return req, apiError(errBadRequest, msgTooLarge)
	}
	data := []byte(line)
	if err := unmarshalIdentityJSON(data, &req); err != nil {
		return req, apiError(errBadJSON, msgInvalidRequest)
	}
	if req.Cmd == tooLongCommand {
		return req, apiError(errRequestLarge, msgTooLarge)
	}
	if req.Cmd == "" {
		return req, apiError(errBadRequest, msgMissingCmd)
	}
	return req, nil
}

func encodeResponse(resp Response) ([]byte, error) {
	return json.Marshal(resp)
}

func okResponse(id int, result any) ([]byte, error) {
	payload := result
	var source string
	var crossDevice, phoneMetadataChanged, phoneDestination, notesLost bool
	var historyID, historySourceID string
	var historyIDs []string
	if recorded, ok := result.(historyResult); ok {
		payload, historyID, historySourceID, historyIDs = recorded.value, recorded.id, recorded.sourceID, recorded.ids
	}
	if transferred, ok := payload.(transferResult); ok {
		payload = transferred.path
		source = transferred.source
		crossDevice = transferred.crossDevice
		phoneMetadataChanged = transferred.phoneMetadataChanged
		phoneDestination = transferred.phoneDestination
		notesLost = transferred.notesLost
	}
	var raw []byte
	var err error
	// Marshal would read a listing a second time to check it
	if list, ok := payload.(ListResult); ok {
		raw = list.appendJSON(nil)
	} else if raw, err = json.Marshal(payload); err != nil {
		return nil, fmt.Errorf("marshal result: %w", err)
	}
	return appendResponse(make([]byte, 0, len(raw)+128), Response{
		HistoryID:            historyID,
		HistorySourceID:      historySourceID,
		HistoryIDs:           historyIDs,
		ID:                   id,
		OK:                   true,
		Source:               source,
		CrossDevice:          crossDevice,
		PhoneMetadataChanged: phoneMetadataChanged,
		PhoneDestination:     phoneDestination,
		NotesLost:            notesLost,
		Result:               raw,
	}), nil
}

// by hand so a big result, already the encoder's own output, is not read a second time
func appendResponse(line []byte, r Response) []byte {
	line = append(line, '{')
	first := true
	text := func(name, value string) {
		if value == "" {
			return
		}
		if !first {
			line = append(line, ',')
		}
		first = false
		line = append(line, '"')
		line = append(line, name...)
		line = append(line, `":`...)
		quoted, _ := json.Marshal(value)
		line = append(line, quoted...)
	}
	text("historyId", r.HistoryID)
	text("historySourceId", r.HistorySourceID)
	if len(r.HistoryIDs) > 0 {
		if !first {
			line = append(line, ',')
		}
		first = false
		line = append(line, `"historyIds":`...)
		ids, _ := json.Marshal(r.HistoryIDs)
		line = append(line, ids...)
	}
	if !first {
		line = append(line, ',')
	}
	line = strconv.AppendInt(append(line, `"id":`...), int64(r.ID), 10)
	first = false
	line = strconv.AppendBool(append(line, `,"ok":`...), r.OK)
	text("error", r.Error)
	text("code", r.Code)
	text("source", r.Source)
	if r.CrossDevice {
		line = append(line, `,"crossDevice":true`...)
	}
	if r.PhoneMetadataChanged {
		line = append(line, `,"phoneMetadataChanged":true`...)
	}
	if r.PhoneDestination {
		line = append(line, `,"phoneDestination":true`...)
	}
	if r.NotesLost {
		line = append(line, `,"notesLost":true`...)
	}
	if len(r.Result) > 0 {
		line = append(append(line, `,"result":`...), r.Result...)
	}
	return append(line, '}')
}

func errorResponse(id int, err *APIError) ([]byte, error) {
	return encodeResponse(Response{ID: id, OK: false, Code: err.Code, Error: err.Message})
}

// resultOnError lets a command keep its structured result in an error reply
// when the operation changed state before failing. Only commands whose UI
// needs to reconcile partial progress should implement it.
type resultOnError interface {
	keepResultOnError()
}

func errorResponseWithResult(id int, err *APIError, result any) ([]byte, error) {
	raw, marshalErr := json.Marshal(result)
	if marshalErr != nil {
		return nil, fmt.Errorf("marshal result: %w", marshalErr)
	}
	return encodeResponse(Response{
		ID:     id,
		OK:     false,
		Code:   err.Code,
		Error:  err.Message,
		Result: raw,
	})
}

// replyLine is the one place that decides between the ok and error envelope.
// Callers own the output writer, its lock and stderr routing.
func replyLine(id int, result any, apiErr *APIError) ([]byte, error) {
	if apiErr != nil {
		if partial, ok := result.(resultOnError); ok {
			return errorResponseWithResult(id, apiErr, partial)
		}
		return errorResponse(id, apiErr)
	}
	return okResponse(id, result)
}
