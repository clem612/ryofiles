package main

import (
	"bufio"
	"strings"
	"testing"
)

func TestReadLineShort(t *testing.T) {
	line, err := readLine(bufio.NewReader(strings.NewReader(`{"id":1,"cmd":"ping"}` + "\n")))
	if err != nil || !strings.Contains(line, "ping") {
		t.Fatalf("line = %q, err = %v", line, err)
	}
}

func TestReadLineAcrossBufferFull(t *testing.T) {
	payload := strings.Repeat("x", 12000)
	input := `{"id":1,"cmd":"ping","path":"` + payload + `"}` + "\n"
	line, err := readLine(bufio.NewReader(strings.NewReader(input)))
	if err != nil || !strings.Contains(line, payload) {
		t.Fatalf("long line was not assembled: len=%d err=%v", len(line), err)
	}
}

func TestReadLineSurvivesOversizedRequest(t *testing.T) {
	input := `{"id":123,"cmd":"thumbnail","path":"` + strings.Repeat("x", maxRequestBytes+100) + `"}` + "\n" +
		`{"id":2,"cmd":"ping"}` + "\n"
	reader := bufio.NewReader(strings.NewReader(input))

	first, err := readLine(reader)
	if err != nil {
		t.Fatal(err)
	}
	req, apiErr := parseRequest(first)
	if apiErr == nil || apiErr.Code != "request_too_large" {
		t.Fatalf("oversized line was not rejected: %+v", apiErr)
	}
	if req.ID != 123 {
		t.Fatalf("reply id = %d, want 123", req.ID)
	}

	second, err := readLine(reader)
	if err != nil || !strings.Contains(second, "ping") {
		t.Fatalf("next request was lost: %q, err = %v", second, err)
	}
}

func TestReadLineLastLineWithoutNewline(t *testing.T) {
	line, err := readLine(bufio.NewReader(strings.NewReader(`{"id":3,"cmd":"ping"}`)))
	if err != nil || !strings.Contains(line, "ping") {
		t.Fatalf("last line = %q, err = %v", line, err)
	}
}
