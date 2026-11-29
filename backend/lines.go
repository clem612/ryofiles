package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
)

// A rejected line still answers with the request's id, so QML can retire the
// pending callback instead of waiting forever.
const tooLongCommand = "__too_long__"

var requestIDPattern = regexp.MustCompile(`"id"\s*:\s*(-?\d+)`)

// tooLongLine builds the rejection from the part of the line we did read.
func tooLongLine(prefix []byte) string {
	id := 0
	if match := requestIDPattern.FindSubmatch(prefix); len(match) == 2 {
		if parsed, err := strconv.Atoi(string(match[1])); err == nil {
			id = parsed
		}
	}
	return fmt.Sprintf(`{"id":%d,"cmd":"%s"}`, id, tooLongCommand)
}

// readLine reads one request with a hard size bound. A line that is too long
// is consumed in full and replaced with a rejection, so a single oversized
// request cannot end the session or leave the next request glued to its tail.
func readLine(reader *bufio.Reader) (string, error) {
	var out bytes.Buffer
	var prefix []byte
	tooLong := false
	for {
		part, err := reader.ReadSlice('\n')
		if !tooLong && out.Len()+len(part) <= maxRequestBytes {
			out.Write(part)
		} else {
			if !tooLong {
				prefix = append([]byte(nil), out.Bytes()...)
			}
			tooLong = true
			out.Reset()
		}
		if errors.Is(err, bufio.ErrBufferFull) {
			continue
		}
		if err != nil {
			if errors.Is(err, io.EOF) && out.Len() > 0 && !tooLong {
				return strings.TrimRight(out.String(), "\r\n"), nil
			}
			if tooLong {
				return tooLongLine(prefix), nil
			}
			return "", err
		}
		if tooLong {
			return tooLongLine(prefix), nil
		}
		return strings.TrimRight(out.String(), "\r\n"), nil
	}
}
