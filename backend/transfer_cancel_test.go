// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

// Hold a real request on either side of the publication boundary while
// the serve loop answers cancel. Check both wire replies and disk contents.
func TestTransferCancellationOnWire(t *testing.T) {
	for _, phase := range []string{"during copy", "inside Trash", "after publication"} {
		t.Run(phase, func(t *testing.T) {
			forceExdev(t)
			home, files := trashTestHome(t)
			src, dst := filepath.Join(home, "input"), t.TempDir()
			final := filepath.Join(dst, "input")
			writeTestFile(t, src, "content")
			reached, release := make(chan struct{}), make(chan struct{})
			var once sync.Once
			unblock := func() { once.Do(func() { close(release) }) }
			defer unblock()
			wait := func() {
				close(reached)
				select {
				case <-release:
				case <-time.After(5 * time.Second):
					t.Error("timed out waiting for cancel")
				}
			}
			req := Request{ID: 1, Cmd: "move", Path: src, Target: dst}
			if phase == "inside Trash" {
				req.Conflict = conflictReplace
				writeTestFile(t, final, "old")
				useFakeGio(t, func(ctx context.Context, args ...string) error {
					wait()
					return os.Rename(args[2], filepath.Join(files, "old"))
				})
			} else {
				var hold sync.Once
				hookTransferSync(t, func(fd int) error {
					_, err := os.Stat(final)
					if phase == "during copy" || err == nil {
						hold.Do(wait)
					}
					return unix.Fsync(fd)
				})
			}
			in, write := io.Pipe()
			out, reply := io.Pipe()
			done := make(chan struct{})
			go func() { serve(in, reply, HandleContext); reply.Close(); close(done) }()
			replies := make(chan Response, 16)
			readDone := make(chan error, 1)
			go func() {
				scanner := bufio.NewScanner(out)
				for scanner.Scan() {
					var resp Response
					if err := json.Unmarshal(scanner.Bytes(), &resp); err != nil {
						readDone <- err
						return
					}
					if resp.ID == 0 {
						continue
					}
					replies <- resp
				}
				readDone <- scanner.Err()
			}()
			defer func() {
				unblock()
				write.Close()
				out.Close()
				<-done
				<-readDone
			}()
			enc := json.NewEncoder(write)
			if err := enc.Encode(req); err != nil {
				t.Fatal(err)
			}
			select {
			case <-reached:
			case <-time.After(5 * time.Second):
				t.Fatal("transfer did not reach requested phase")
			}
			if err := enc.Encode(Request{ID: 2, Cmd: "cancel", CancelID: 1}); err != nil {
				t.Fatal(err)
			}
			var ack, transfer Response
			var stopped CancelResult
			select {
			case ack = <-replies:
			case <-time.After(5 * time.Second):
				t.Fatal("timed out waiting for cancel ack")
			}
			if ack.ID != 2 || !ack.OK || json.Unmarshal(ack.Result, &stopped) != nil || stopped.Stopped != (phase == "during copy") {
				t.Fatalf("cancel: %+v", ack)
			}
			unblock()
			select {
			case transfer = <-replies:
			case <-time.After(5 * time.Second):
				t.Fatal("timed out waiting for transfer reply")
			}
			if transfer.ID != 1 {
				t.Fatalf("transfer: %+v", transfer)
			}
			if phase == "during copy" {
				if transfer.OK || transfer.Code != errCancelled {
					t.Fatalf("transfer: %+v", transfer)
				}
				checkBody(t, src, "content")
				if _, err := os.Stat(final); !os.IsNotExist(err) {
					t.Fatal("cancelled copy was published")
				}
			} else {
				if !transfer.OK || !transfer.CrossDevice {
					t.Fatalf("transfer: %+v", transfer)
				}
				checkBody(t, final, "content")
				if _, err := os.Stat(src); !os.IsNotExist(err) {
					t.Fatal("committed move left source")
				}
			}
			assertNoStage(t, dst)
		})
	}
}
