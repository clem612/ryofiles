package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"sync"
)

const (
	requestWorkers = 4
	requestQueue   = 256
)

type activeRequest struct {
	cancel     context.CancelFunc
	cancelable bool
}

// cancelableCommand lists commands whose work checks the request context.
// Everything else can only be stopped while still queued, so cancel must not
// claim it stopped running work.
func cancelableCommand(cmd string) bool {
	switch cmd {
	case "thumbnail", "trash", "emptyTrash", "deleteTrashItem", "copy", "open":
		return true
	default:
		return false
	}
}

type requestJob struct {
	req    Request
	ctx    context.Context
	cancel context.CancelFunc
	active *activeRequest
}

// serve reads requests on one goroutine and handles them on a bounded pool.
// Cancel is handled on the reader goroutine so it can stop a busy worker
// without waiting for a free slot. Replies are matched by id in QML.
func serve(in io.Reader, out io.Writer, handle func(context.Context, Request) (any, *APIError)) {
	jobs := make(chan requestJob, requestQueue)
	var active sync.Map // request id -> *activeRequest
	var workers sync.WaitGroup
	var output sync.Mutex

	reply := func(id int, result any, apiErr *APIError) {
		var line []byte
		var err error
		if apiErr != nil {
			line, err = errorResponse(id, apiErr)
		} else {
			line, err = okResponse(id, result)
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return
		}
		output.Lock()
		fmt.Fprintln(out, string(line))
		output.Unlock()
	}

	for i := 0; i < requestWorkers; i++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for job := range jobs {
				req := job.req
				ctx := job.ctx
				if ctx == nil {
					ctx = context.Background()
				}
				// A queued request may have been cancelled while it waited.
				// Do not start a decoder for it.
				if ctx.Err() != nil {
					if job.active != nil {
						active.CompareAndDelete(req.ID, job.active)
					}
					if job.cancel != nil {
						job.cancel()
					}
					reply(req.ID, nil, apiError(errCancelled, msgCancelled))
					continue
				}
				result, apiErr := handle(ctx, req)
				if job.active != nil {
					active.CompareAndDelete(req.ID, job.active)
				}
				if job.cancel != nil {
					job.cancel()
				}
				reply(req.ID, result, apiErr)
			}
		}()
	}

	reader := bufio.NewReader(in)
	for {
		line, err := readLine(reader)
		if err != nil {
			break
		}
		req, parseErr := parseRequest(line)
		if parseErr != nil {
			reply(req.ID, nil, parseErr)
			continue
		}
		if req.Cmd == "cancel" {
			stopped := false
			if value, ok := active.Load(req.CancelID); ok {
				if entry, ok := value.(*activeRequest); ok {
					stopped = entry.cancelable
					if entry.cancel != nil {
						entry.cancel()
					}
				}
			}
			// OB-011: a cancel reply states whether work was actually stopped.
			reply(req.ID, CancelResult{Stopped: stopped}, nil)
			continue
		}
		// Register cancel before queueing, so a request waiting in the
		// queue can be stopped too, not only the four running ones.
		jobCtx := context.Background()
		var cancel context.CancelFunc
		var entry *activeRequest
		if req.ID > 0 {
			jobCtx, cancel = context.WithCancel(context.Background())
			entry = &activeRequest{cancel: cancel, cancelable: cancelableCommand(req.Cmd)}
			// F2: a reused id must not overwrite a running request's cancel
			// function. Refuse it instead of losing access to the first job.
			if _, loaded := active.LoadOrStore(req.ID, entry); loaded {
				cancel()
				reply(req.ID, nil, apiError(errBadRequest, msgInvalidRequest))
				continue
			}
		}
		job := requestJob{req: req, ctx: jobCtx, cancel: cancel, active: entry}
		select {
		case jobs <- job:
		default:
			if cancel != nil {
				active.CompareAndDelete(req.ID, entry)
				cancel()
			}
			reply(req.ID, nil, apiError(errBusy, msgBusy))
		}
	}
	close(jobs)
	workers.Wait()
}
