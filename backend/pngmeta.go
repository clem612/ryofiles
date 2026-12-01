package main

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"sort"
	"strings"
)

var pngSignature = []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}

// tinyPNG is the failure marker from the freedesktop spec: a valid but empty
// looking one-pixel PNG. It lets other readers recognise a failed thumbnail.
var tinyPNG = func() []byte {
	data, err := base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==")
	if err != nil {
		panic(err)
	}
	return data
}()

const (
	maxPNGChunk = 64 * 1024
	maxPNGText  = 16 * 1024
)

// pngChunkLength reads and bounds checks the chunk header at offset, which
// must have room for the 12 byte header. The reader and the writer must agree
// on what a chunk may claim before either touches its payload.
func pngChunkLength(data []byte, offset int) (int, bool) {
	length := int(binary.BigEndian.Uint32(data[offset : offset+4]))
	if length < 0 || length > maxPNGChunk || offset+12+length > len(data) {
		return 0, false
	}
	return length, true
}

// readPNGMetadata reads tEXt chunks only. It does not decode pixels, so a
// hostile PNG cannot reach an image decoder here. Lengths are checked before
// every slice, and the work is bounded.
func readPNGMetadata(data []byte) (map[string]string, error) {
	if !bytes.HasPrefix(data, pngSignature) || len(data) < 12 {
		return nil, errors.New("not a PNG")
	}
	meta := make(map[string]string)
	for offset := len(pngSignature); offset+12 <= len(data); {
		length, ok := pngChunkLength(data, offset)
		if !ok {
			return nil, errors.New("bad PNG chunk")
		}
		want := binary.BigEndian.Uint32(data[offset+8+length : offset+12+length])
		if crc32.ChecksumIEEE(data[offset+4:offset+8+length]) != want {
			return nil, errors.New("bad PNG checksum")
		}
		kind := string(data[offset+4 : offset+8])
		if kind == "tEXt" && length <= maxPNGText {
			part := bytes.SplitN(data[offset+8:offset+8+length], []byte{0}, 2)
			if len(part) == 2 {
				meta[string(part[0])] = string(part[1])
			}
		}
		if kind == "IEND" {
			return meta, nil
		}
		offset += 12 + length
	}
	return nil, errors.New("PNG has no end")
}

// writePNGMetadata inserts tEXt chunks just before IEND and leaves the image
// data untouched. Keys are sorted so the same input always yields the same
// output. This is only ever called on a PNG produced by the sandbox decoder.
func writePNGMetadata(data []byte, values map[string]string) ([]byte, error) {
	if !bytes.HasPrefix(data, pngSignature) {
		return nil, errors.New("not a PNG")
	}
	keys := make([]string, 0, len(values))
	for key := range values {
		if strings.ContainsAny(key, "\x00\n\r") || len(key) > 128 {
			return nil, errors.New("bad metadata key")
		}
		keys = append(keys, key)
	}
	sort.Strings(keys)

	var chunks bytes.Buffer
	for _, key := range keys {
		value := values[key]
		if strings.ContainsAny(value, "\x00") || len(value) > maxPNGText {
			return nil, errors.New("bad metadata value")
		}
		payload := append([]byte(key), 0)
		payload = append(payload, value...)
		var chunk bytes.Buffer
		binary.Write(&chunk, binary.BigEndian, uint32(len(payload)))
		chunk.WriteString("tEXt")
		chunk.Write(payload)
		checksum := crc32.ChecksumIEEE(chunk.Bytes()[4:])
		binary.Write(&chunk, binary.BigEndian, checksum)
		chunks.Write(chunk.Bytes())
	}

	iend := -1
	for offset := len(pngSignature); offset+12 <= len(data); {
		length, ok := pngChunkLength(data, offset)
		if !ok {
			return nil, errors.New("bad PNG chunk")
		}
		if string(data[offset+4:offset+8]) == "IEND" {
			iend = offset
			break
		}
		offset += 12 + length
	}
	if iend < 0 {
		return nil, errors.New("PNG has no end")
	}

	result := make([]byte, 0, len(data)+chunks.Len())
	result = append(result, data[:iend]...)
	result = append(result, chunks.Bytes()...)
	result = append(result, data[iend:]...)
	return result, nil
}

// metadataMatches verifies that a cached PNG belongs to the file we are
// asking about. A stale or swapped cache entry is a miss, never a hit.
func metadataMatches(meta map[string]string, uri, mtime, size string) bool {
	return meta["Thumb::URI"] == uri &&
		meta["Thumb::MTime"] == mtime &&
		meta["Thumb::Size"] == size
}
