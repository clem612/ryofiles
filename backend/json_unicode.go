// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"strconv"
	"unicode/utf16"
	"unicode/utf8"
)

// encoding/json replaces both invalid bytes and unpaired surrogate escapes
// with U+FFFD. Never dispatch a path after such a substitution. Unmarshal
// first to retain the request id in an error reply and establish JSON syntax.
func unmarshalIdentityJSON(data []byte, dst any) error {
	if err := json.Unmarshal(data, dst); err != nil {
		return err
	}
	if !utf8.Valid(data) {
		return errors.New("invalid UTF-8")
	}
	for {
		i := bytes.IndexByte(data, '\\')
		if i < 0 {
			return nil
		}
		data = data[i+1:]
		if data[0] != 'u' {
			data = data[1:]
			continue
		}
		code, _ := strconv.ParseUint(string(data[1:5]), 16, 16)
		data = data[5:]
		if !utf16.IsSurrogate(rune(code)) {
			continue
		}
		if code > 0xdbff || len(data) < 6 || !bytes.HasPrefix(data, []byte(`\u`)) {
			return errors.New("unpaired surrogate")
		}
		low, _ := strconv.ParseUint(string(data[2:6]), 16, 16)
		if low < 0xdc00 || low > 0xdfff {
			return errors.New("unpaired surrogate")
		}
		data = data[6:]
	}
}
