package httpserver

import (
	"bufio"
	"errors"
	"strings"
	"testing"
)

func TestParseRequestParsesRequestLineHeadersAndQuery(t *testing.T) {
	raw := "GET /search?q=golang HTTP/1.1\r\nHost: example.test\r\nUser-Agent: raw-client\r\n\r\n"

	req, err := ParseRequest(bufio.NewReader(strings.NewReader(raw)), 0, 0)
	if err != nil {
		t.Fatalf("parse request: %v", err)
	}

	if req.Method != "GET" {
		t.Fatalf("method = %q, want GET", req.Method)
	}
	if req.Path != "/search" {
		t.Fatalf("path = %q, want /search", req.Path)
	}
	if req.Query.Get("q") != "golang" {
		t.Fatalf("query q = %q, want golang", req.Query.Get("q"))
	}
	if req.Headers.Get("host") != "example.test" {
		t.Fatalf("host = %q, want example.test", req.Headers.Get("host"))
	}
}

func TestParseRequestReadsContentLengthBody(t *testing.T) {
	raw := "POST /echo HTTP/1.1\r\nHost: example.test\r\nContent-Length: 11\r\n\r\nhello world"

	req, err := ParseRequest(bufio.NewReader(strings.NewReader(raw)), 0, 0)
	if err != nil {
		t.Fatalf("parse request: %v", err)
	}

	if string(req.Body) != "hello world" {
		t.Fatalf("body = %q, want hello world", string(req.Body))
	}
}

func TestParseRequestRejectsUnsupportedHTTPVersion(t *testing.T) {
	raw := "GET / HTTP/2\r\nHost: example.test\r\n\r\n"

	_, err := ParseRequest(bufio.NewReader(strings.NewReader(raw)), 0, 0)
	if err == nil {
		t.Fatal("expected error")
	}

	var protocolErr *ProtocolError
	if !errors.As(err, &protocolErr) {
		t.Fatalf("error type = %T, want *ProtocolError", err)
	}
	if protocolErr.StatusCode != StatusHTTPVersionNotSupported {
		t.Fatalf("status = %d, want %d", protocolErr.StatusCode, StatusHTTPVersionNotSupported)
	}
}

func TestParseRequestRejectsLFOnlyLines(t *testing.T) {
	raw := "GET / HTTP/1.1\nHost: example.test\n\n"

	_, err := ParseRequest(bufio.NewReader(strings.NewReader(raw)), 0, 0)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestParseRequestRejectsConflictingContentLength(t *testing.T) {
	raw := "POST / HTTP/1.1\r\nContent-Length: 3\r\nContent-Length: 4\r\n\r\nabcd"

	_, err := ParseRequest(bufio.NewReader(strings.NewReader(raw)), 0, 0)
	if err == nil {
		t.Fatal("expected error")
	}
}
