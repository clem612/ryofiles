// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"encoding/binary"
	"encoding/json"
	"path/filepath"
	"reflect"
	"sync"
	"testing"

	"golang.org/x/sys/unix"
)

// TestWaylandClipboardSocketpair exercises the full Wayland wire framing,
// global binding, multi-MIME set/send, external offer receive, and cancelled
// ownership handoff over a real AF_UNIX socketpair.
func TestWaylandClipboardSocketpair(t *testing.T) {
	fds, err := unix.Socketpair(unix.AF_UNIX, unix.SOCK_STREAM|unix.SOCK_CLOEXEC, 0)
	if err != nil {
		t.Fatal(err)
	}
	clientFD, serverFD := fds[0], fds[1]
	defer unix.Close(serverFD)

	serverDone := make(chan struct{})
	go runMockWaylandServer(t, serverFD, serverDone)

	client := newWaylandClipboard()
	client.dialFn = func() (int, error) { return clientFD, nil }
	defer func() {
		client.mu.Lock()
		fd := client.fd
		client.mu.Unlock()
		if fd >= 0 {
			client.closeConn(fd, nil)
		}
		<-serverDone
	}()

	payloads, apiErr := buildClipboardOffer("cut", []string{"/tmp/alpha.txt"})
	if apiErr != nil {
		t.Fatal(apiErr)
	}
	ok, own, err := client.set(payloads, false)
	if err != nil || !ok || !own {
		t.Fatalf("set = %v, %v, %v", ok, own, err)
	}

	offer, ok, err := client.readOffer()
	if err != nil || !ok || !offer.own {
		t.Fatalf("readOffer own = %+v, %v, %v", offer, ok, err)
	}

	// Next readOffer triggers the mock server to replace selection with an
	// external offer and cancel our source.
	offer, ok, err = client.readOffer()
	if err != nil || !ok || offer.own {
		t.Fatalf("readOffer external = %+v, %v, %v", offer, ok, err)
	}
	res := parseDesktopOffer(offer)
	if !res.HasFiles || res.Mode != "copy" || !reflect.DeepEqual(res.Paths, []string{"/tmp/from-peer.txt"}) {
		t.Fatalf("parsed external offer = %+v", res)
	}
}

// TestWaylandClipboardTwoClientOwnership verifies over real Wayland wire
// framing that ifOwned operations update or clear Ryofiles's own selection
// while leaving another Wayland client's selection untouched once cancelled.
func TestWaylandClipboardTwoClientOwnership(t *testing.T) {
	broker := newTestWaylandBroker()
	defer broker.close()

	app := newWaylandClipboard()
	app.dialFn = broker.dial
	peer := newWaylandClipboard()
	peer.dialFn = broker.dial
	defer closeWaylandTestClient(app)
	defer closeWaylandTestClient(peer)

	// 1. Ryofiles copies [trashed.txt, keep.txt]; peer reads both.
	payloads1, apiErr := buildClipboardOffer("copy", []string{"/tmp/trash/trashed.txt", "/tmp/keep.txt"})
	if apiErr != nil {
		t.Fatal(apiErr)
	}
	if avail, own, err := app.set(payloads1, false); err != nil || !avail || !own {
		t.Fatalf("initial set = %v, %v, %v", avail, own, err)
	}
	offer, ok, err := peer.readOffer()
	if err != nil || !ok || offer.own {
		t.Fatalf("peer readOffer = %+v, %v, %v", offer, ok, err)
	}
	res := parseDesktopOffer(offer)
	if !res.HasFiles || !reflect.DeepEqual(res.Paths, []string{"/tmp/trash/trashed.txt", "/tmp/keep.txt"}) {
		t.Fatalf("peer parsed = %+v", res)
	}

	// 2. While Ryofiles still owns selection, pruning a mixed selection via
	// ifOwned=true replaces the Wayland offer with only keep.txt.
	payloadsPruned, apiErr := buildClipboardOffer("copy", []string{"/tmp/keep.txt"})
	if apiErr != nil {
		t.Fatal(apiErr)
	}
	if avail, own, err := app.set(payloadsPruned, true); err != nil || !avail || !own {
		t.Fatalf("owned prune set = %v, %v, %v", avail, own, err)
	}
	offer, ok, err = peer.readOffer()
	if err != nil || !ok || offer.own {
		t.Fatalf("peer after prune = %+v, %v, %v", offer, ok, err)
	}
	res = parseDesktopOffer(offer)
	if !res.HasFiles || !reflect.DeepEqual(res.Paths, []string{"/tmp/keep.txt"}) {
		t.Fatalf("peer after prune parsed = %+v", res)
	}

	// 3. Peer takes clipboard ownership; Ryofiles's source is cancelled in
	// compositor before Ryofiles runs an ifOwned clear or prune. Neither may
	// clear or overwrite the peer's selection.
	peerPayloads, apiErr := buildClipboardOffer("copy", []string{"/tmp/peer-owned.txt"})
	if apiErr != nil {
		t.Fatal(apiErr)
	}
	if avail, own, err := peer.set(peerPayloads, false); err != nil || !avail || !own {
		t.Fatalf("peer set = %v, %v, %v", avail, own, err)
	}

	if avail, own, err := app.clear(true); err != nil || !avail || own {
		t.Fatalf("app clear(ifOwned=true) = %v, %v, %v", avail, own, err)
	}
	if avail, own, err := app.set(payloadsPruned, true); err != nil || !avail || own {
		t.Fatalf("app set(ifOwned=true) = %v, %v, %v", avail, own, err)
	}

	// Peer still owns /tmp/peer-owned.txt and Ryofiles reads peer's offer.
	offer, ok, err = peer.readOffer()
	if err != nil || !ok || !offer.own {
		t.Fatalf("peer lost ownership: %+v, %v, %v", offer, ok, err)
	}
	offer, ok, err = app.readOffer()
	if err != nil || !ok || offer.own {
		t.Fatalf("app should read external offer: %+v, %v, %v", offer, ok, err)
	}
	res = parseDesktopOffer(offer)
	if !res.HasFiles || !reflect.DeepEqual(res.Paths, []string{"/tmp/peer-owned.txt"}) {
		t.Fatalf("app parsed after external takeover = %+v", res)
	}

	// 4. Explicit clear(ifOwned=false), used when consuming an external cut,
	// clears the selection.
	if avail, own, err := app.clear(false); err != nil || !avail || own {
		t.Fatalf("app clear(ifOwned=false) = %v, %v, %v", avail, own, err)
	}
	offer, ok, err = peer.readOffer()
	if err != nil || !ok || offer.own || len(offer.mimes) != 0 {
		t.Fatalf("peer offer after explicit clear = %+v, %v, %v", offer, ok, err)
	}
}

func TestHandleEmptyTrashWithWaylandClipboardOwnership(t *testing.T) {
	_, files := trashTestHome(t)
	trashed := makeTrashedItem(t, files, "gone.txt", "/tmp/gone.txt")
	keepPath := filepath.Join(t.TempDir(), "keep.txt")
	writeTestFile(t, keepPath, "keep")

	broker := newTestWaylandBroker()
	defer broker.close()
	app := newWaylandClipboard()
	app.dialFn = broker.dial
	peer := newWaylandClipboard()
	peer.dialFn = broker.dial
	defer closeWaylandTestClient(app)
	defer closeWaylandTestClient(peer)
	useFakeClipboard(t, app)

	// 1. Copy [trashed, keepPath] through HandleLine.
	reqLine, err := json.Marshal(Request{
		ID:    1,
		Cmd:   "setClipboard",
		Mode:  "copy",
		Paths: []string{trashed, keepPath},
	})
	if err != nil {
		t.Fatal(err)
	}
	replyBytes, err := HandleLine(string(reqLine))
	if err != nil {
		t.Fatal(err)
	}
	var stResp struct {
		OK     bool                 `json:"ok"`
		Result ClipboardStateResult `json:"result"`
	}
	if err := json.Unmarshal(replyBytes, &stResp); err != nil || !stResp.OK || !stResp.Result.Own {
		t.Fatalf("setClipboard reply = %s, err=%v", string(replyBytes), err)
	}

	// 2. Empty Trash via HandleLine and confirm removed paths include only trashed.
	emptyReply, err := HandleLine(`{"id":2,"cmd":"emptyTrash"}`)
	if err != nil {
		t.Fatal(err)
	}
	var emptyResp struct {
		OK     bool             `json:"ok"`
		Result EmptyTrashResult `json:"result"`
	}
	if err := json.Unmarshal(emptyReply, &emptyResp); err != nil || !emptyResp.OK {
		t.Fatalf("emptyTrash reply = %s, err=%v", string(emptyReply), err)
	}
	if !reflect.DeepEqual(emptyResp.Result.Removed, []string{trashed}) {
		t.Fatalf("emptyTrash removed = %v, want [%s]", emptyResp.Result.Removed, trashed)
	}

	// 3. Another client claims clipboard ownership; ifOwned set/clear must leave it intact.
	peerPath := filepath.Join(t.TempDir(), "external.txt")
	writeTestFile(t, peerPath, "external")
	peerPayloads, apiErr := buildClipboardOffer("copy", []string{peerPath})
	if apiErr != nil {
		t.Fatal(apiErr)
	}
	if avail, own, err := peer.set(peerPayloads, false); err != nil || !avail || !own {
		t.Fatalf("peer set = %v, %v, %v", avail, own, err)
	}

	pruneReq, err := json.Marshal(Request{
		ID:      3,
		Cmd:     "setClipboard",
		Mode:    "copy",
		Paths:   []string{keepPath},
		IfOwned: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	pruneReply, err := HandleLine(string(pruneReq))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(pruneReply, &stResp); err != nil || !stResp.OK || !stResp.Result.Available || stResp.Result.Own {
		t.Fatalf("ifOwned prune reply = %s, err=%v", string(pruneReply), err)
	}

	clearReply, err := HandleLine(`{"id":4,"cmd":"clearClipboard","ifOwned":true}`)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(clearReply, &stResp); err != nil || !stResp.OK || !stResp.Result.Available || stResp.Result.Own {
		t.Fatalf("ifOwned clear reply = %s, err=%v", string(clearReply), err)
	}

	offer, ok, err := peer.readOffer()
	if err != nil || !ok || !offer.own {
		t.Fatalf("peer lost ownership: %+v, %v, %v", offer, ok, err)
	}
	offer, ok, err = app.readOffer()
	if err != nil || !ok || offer.own {
		t.Fatalf("app should read external offer: %+v, %v, %v", offer, ok, err)
	}
	res := parseDesktopOffer(offer)
	if !res.HasFiles || !reflect.DeepEqual(res.Paths, []string{peerPath}) {
		t.Fatalf("app offer = %+v, want [%s]", res, peerPath)
	}
}

func closeWaylandTestClient(c *waylandClipboard) {
	c.mu.Lock()
	fd := c.fd
	c.mu.Unlock()
	if fd >= 0 {
		c.closeConn(fd, nil)
	}
}

type testWaylandBroker struct {
	mu      sync.Mutex
	clients []*brokerClient
	owner   *brokerClient
	srcID   uint32
	mimes   []string
	nextOff uint32
	closed  bool
}

type brokerClient struct {
	broker  *testWaylandBroker
	fd      int
	writeMu sync.Mutex
	regID   uint32
	mgrID   uint32
	devID   uint32
	sources map[uint32][]string
	offers  map[uint32]*brokerOffer
}

type brokerOffer struct {
	owner *brokerClient
	srcID uint32
}

func (c *brokerClient) send(data []byte, fds []int) {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	sendAll(c.fd, data, fds)
}

func newTestWaylandBroker() *testWaylandBroker {
	return &testWaylandBroker{nextOff: 0x80000000}
}

func (b *testWaylandBroker) dial() (int, error) {
	fds, err := unix.Socketpair(unix.AF_UNIX, unix.SOCK_STREAM|unix.SOCK_CLOEXEC, 0)
	if err != nil {
		return -1, err
	}
	clientFD, serverFD := fds[0], fds[1]
	bc := &brokerClient{
		broker:  b,
		fd:      serverFD,
		sources: make(map[uint32][]string),
		offers:  make(map[uint32]*brokerOffer),
	}
	b.mu.Lock()
	b.clients = append(b.clients, bc)
	b.mu.Unlock()
	go bc.serve()
	return clientFD, nil
}

func (b *testWaylandBroker) close() {
	b.mu.Lock()
	b.closed = true
	clients := append([]*brokerClient(nil), b.clients...)
	b.clients = nil
	b.mu.Unlock()
	for _, c := range clients {
		_ = unix.Shutdown(c.fd, unix.SHUT_RDWR)
		_ = unix.Close(c.fd)
	}
}

func (b *testWaylandBroker) setSelection(newOwner *brokerClient, srcID uint32) {
	type delivery struct {
		client *brokerClient
		data   []byte
	}

	b.mu.Lock()
	prevOwner := b.owner
	prevSrc := b.srcID
	var mimes []string
	if newOwner != nil && srcID != 0 {
		mimes = append([]string(nil), newOwner.sources[srcID]...)
	}
	b.owner = newOwner
	b.srcID = srcID
	b.mimes = mimes

	var cancelData []byte
	if prevOwner != nil && prevSrc != 0 && !(prevOwner == newOwner && prevSrc == srcID) {
		cancelData = encodeWL(prevSrc, dcSourceEventCancelled)
	}

	deliveries := make([]delivery, 0, len(b.clients))
	for _, c := range b.clients {
		if c.devID == 0 {
			continue
		}
		deliveries = append(deliveries, delivery{
			client: c,
			data:   b.buildOfferLocked(c, newOwner, srcID, mimes),
		})
	}
	b.mu.Unlock()

	if len(cancelData) > 0 {
		prevOwner.send(cancelData, nil)
	}
	for _, d := range deliveries {
		d.client.send(d.data, nil)
	}
}

func (b *testWaylandBroker) buildOfferLocked(c *brokerClient, owner *brokerClient, srcID uint32, mimes []string) []byte {
	if owner == nil || srcID == 0 {
		return encodeWL(c.devID, dcDeviceEventSelection, uint32(0))
	}
	b.nextOff++
	offerID := b.nextOff
	c.offers[offerID] = &brokerOffer{owner: owner, srcID: srcID}
	var ev []byte
	ev = append(ev, encodeWL(c.devID, dcDeviceEventDataOffer, offerID)...)
	for _, m := range mimes {
		ev = append(ev, encodeWL(offerID, dcOfferEventOffer, m)...)
	}
	ev = append(ev, encodeWL(c.devID, dcDeviceEventSelection, offerID)...)
	return ev
}

func (c *brokerClient) serve() {
	var buf []byte
	tmp := make([]byte, 8192)
	oob := make([]byte, unix.CmsgSpace(8*4))
	var recvFDs []int
	defer func() {
		for _, extra := range recvFDs {
			_ = unix.Close(extra)
		}
	}()
	for {
		n, oobn, _, _, err := unix.Recvmsg(c.fd, tmp, oob, unix.MSG_CMSG_CLOEXEC)
		if err != nil || n == 0 {
			return
		}
		if oobn > 0 {
			if msgs, perr := unix.ParseSocketControlMessage(oob[:oobn]); perr == nil {
				for _, m := range msgs {
					if r, rerr := unix.ParseUnixRights(&m); rerr == nil {
						recvFDs = append(recvFDs, r...)
					}
				}
			}
		}
		buf = append(buf, tmp[:n]...)
		for len(buf) >= 8 {
			objID := binary.LittleEndian.Uint32(buf[0:4])
			sizeOp := binary.LittleEndian.Uint32(buf[4:8])
			msgSize := int(sizeOp >> 16)
			opcode := uint16(sizeOp & 0xffff)
			if len(buf) < msgSize {
				break
			}
			payload := buf[8:msgSize]
			buf = buf[msgSize:]

			switch {
			case objID == wlDisplayID && opcode == wlDisplayGetRegistry:
				c.regID = binary.LittleEndian.Uint32(payload[0:4])
				var reply []byte
				reply = append(reply, encodeWL(c.regID, wlRegistryEventGlobal, uint32(1), "wl_seat", uint32(5))...)
				reply = append(reply, encodeWL(c.regID, wlRegistryEventGlobal, uint32(2), "ext_data_control_manager_v1", uint32(1))...)
				c.send(reply, nil)

			case objID == wlDisplayID && opcode == wlDisplaySync:
				cbID := binary.LittleEndian.Uint32(payload[0:4])
				c.send(encodeWL(cbID, wlCallbackEventDone, uint32(0)), nil)

			case objID == c.regID && opcode == wlRegistryBind:
				name := binary.LittleEndian.Uint32(payload[0:4])
				_, adv, _ := decodeWLString(payload[4:])
				newID := binary.LittleEndian.Uint32(payload[4+adv+4 : 4+adv+8])
				if name == 2 {
					c.mgrID = newID
				}

			case objID == c.mgrID && opcode == dcManagerCreateSource:
				srcID := binary.LittleEndian.Uint32(payload[0:4])
				c.broker.mu.Lock()
				c.sources[srcID] = nil
				c.broker.mu.Unlock()

			case objID == c.mgrID && opcode == dcManagerGetDataDevice:
				devID := binary.LittleEndian.Uint32(payload[0:4])
				c.broker.mu.Lock()
				c.devID = devID
				var ev []byte
				if c.broker.owner != nil && c.broker.srcID != 0 {
					ev = c.broker.buildOfferLocked(c, c.broker.owner, c.broker.srcID, c.broker.mimes)
				}
				c.broker.mu.Unlock()
				if len(ev) > 0 {
					c.send(ev, nil)
				}

			case objID == c.devID && opcode == dcDeviceSetSelection:
				srcID := binary.LittleEndian.Uint32(payload[0:4])
				if srcID == 0 {
					c.broker.setSelection(nil, 0)
				} else {
					c.broker.setSelection(c, srcID)
				}

			default:
				c.broker.mu.Lock()
				_, isSource := c.sources[objID]
				off := c.offers[objID]
				if isSource {
					switch opcode {
					case dcSourceOffer:
						if mime, _, okStr := decodeWLString(payload); okStr {
							c.sources[objID] = append(c.sources[objID], mime)
						}
					case dcSourceDestroy:
						delete(c.sources, objID)
					}
					c.broker.mu.Unlock()
					continue
				}
				if off != nil && opcode == dcOfferDestroy {
					delete(c.offers, objID)
				}
				c.broker.mu.Unlock()

				if off != nil && opcode == dcOfferReceive {
					mime, _, okStr := decodeWLString(payload)
					wfd := -1
					if len(recvFDs) > 0 {
						wfd = recvFDs[0]
						recvFDs = recvFDs[1:]
					}
					if okStr && wfd >= 0 {
						off.owner.send(encodeWL(off.srcID, dcSourceEventSend, mime), []int{wfd})
						_ = unix.Close(wfd)
					} else if wfd >= 0 {
						_ = unix.Close(wfd)
					}
				}
			}
		}
	}
}

func runMockWaylandServer(t *testing.T, fd int, done chan<- struct{}) {
	defer close(done)
	var buf []byte
	tmp := make([]byte, 8192)
	oob := make([]byte, unix.CmsgSpace(8*4))
	var recvFDs []int
	defer func() {
		for _, extra := range recvFDs {
			_ = unix.Close(extra)
		}
	}()

	var regID, mgrID, devID, srcID uint32
	var syncCount int
	const serverOfferID = uint32(0xff000001)

	for {
		n, oobn, _, _, err := unix.Recvmsg(fd, tmp, oob, unix.MSG_CMSG_CLOEXEC)
		if err != nil || n == 0 {
			return
		}
		if oobn > 0 {
			if msgs, perr := unix.ParseSocketControlMessage(oob[:oobn]); perr == nil {
				for _, m := range msgs {
					if r, rerr := unix.ParseUnixRights(&m); rerr == nil {
						recvFDs = append(recvFDs, r...)
					}
				}
			}
		}
		buf = append(buf, tmp[:n]...)
		for len(buf) >= 8 {
			objID := binary.LittleEndian.Uint32(buf[0:4])
			sizeOp := binary.LittleEndian.Uint32(buf[4:8])
			msgSize := int(sizeOp >> 16)
			opcode := uint16(sizeOp & 0xffff)
			if len(buf) < msgSize {
				break
			}
			payload := buf[8:msgSize]
			buf = buf[msgSize:]

			switch {
			case objID == wlDisplayID && opcode == wlDisplayGetRegistry:
				regID = binary.LittleEndian.Uint32(payload[0:4])
				var reply []byte
				reply = append(reply, encodeWL(regID, wlRegistryEventGlobal, uint32(1), "wl_seat", uint32(5))...)
				reply = append(reply, encodeWL(regID, wlRegistryEventGlobal, uint32(2), "ext_data_control_manager_v1", uint32(1))...)
				sendAll(fd, reply, nil)

			case objID == wlDisplayID && opcode == wlDisplaySync:
				cbID := binary.LittleEndian.Uint32(payload[0:4])
				syncCount++
				if syncCount == 5 && srcID != 0 {
					// Cancel client source and advertise an external offer.
					var ev []byte
					ev = append(ev, encodeWL(srcID, dcSourceEventCancelled)...)
					ev = append(ev, encodeWL(devID, dcDeviceEventDataOffer, serverOfferID)...)
					ev = append(ev, encodeWL(serverOfferID, dcOfferEventOffer, mimeURIList)...)
					ev = append(ev, encodeWL(devID, dcDeviceEventSelection, serverOfferID)...)
					ev = append(ev, encodeWL(cbID, wlCallbackEventDone, uint32(0))...)
					sendAll(fd, ev, nil)
				} else {
					sendAll(fd, encodeWL(cbID, wlCallbackEventDone, uint32(0)), nil)
				}

			case objID == regID && opcode == wlRegistryBind:
				name := binary.LittleEndian.Uint32(payload[0:4])
				_, adv, _ := decodeWLString(payload[4:])
				newID := binary.LittleEndian.Uint32(payload[4+adv+4 : 4+adv+8])
				if name == 2 {
					mgrID = newID
				}

			case objID == mgrID && opcode == dcManagerCreateSource:
				srcID = binary.LittleEndian.Uint32(payload[0:4])

			case objID == mgrID && opcode == dcManagerGetDataDevice:
				devID = binary.LittleEndian.Uint32(payload[0:4])

			case objID == devID && opcode == dcDeviceSetSelection:
				// Verify our source answers send requests cleanly.
				var pipeFDs [2]int
				if perr := unix.Pipe2(pipeFDs[:], unix.O_CLOEXEC); perr == nil {
					sendAll(fd, encodeWL(srcID, dcSourceEventSend, mimeURIList), []int{pipeFDs[1]})
					_ = unix.Close(pipeFDs[1])
					got, _ := readFDWithTimeout(pipeFDs[0], 4096, clipboardIOTimeout)
					_ = unix.Close(pipeFDs[0])
					if string(got) != "file:///tmp/alpha.txt\r\n" {
						t.Errorf("source sent %q", string(got))
					}
				}

			case objID == serverOfferID && opcode == dcOfferReceive:
				if len(recvFDs) > 0 {
					wfd := recvFDs[0]
					recvFDs = recvFDs[1:]
					go writeFDWithTimeout(wfd, []byte("file:///tmp/from-peer.txt\r\n"), clipboardIOTimeout)
				}
			}
		}
	}
}

func sendAll(fd int, data []byte, fds []int) {
	var oob []byte
	if len(fds) > 0 {
		oob = unix.UnixRights(fds...)
	}
	_, _ = unix.SendmsgN(fd, data, oob, nil, 0)
}
