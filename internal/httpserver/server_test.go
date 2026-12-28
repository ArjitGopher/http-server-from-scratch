package httpserver

import (
	"context"
	"io"
	"log"
	"net"
	"strings"
	"testing"
	"time"
)

func TestServerHandlesRawHTTPRequest(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}

	server := &Server{
		Handler: func(req *Request) *Response {
			if req.Method != "GET" || req.Path != "/health" {
				return TextResponse(StatusNotFound, "not found\n")
			}
			return JSONResponse(StatusOK, `{"status":"ok"}`+"\n")
		},
		Logger: log.New(io.Discard, "", 0),
	}

	done := make(chan error, 1)
	go func() {
		done <- server.Serve(ctx, listener)
	}()
	t.Cleanup(func() {
		cancel()
		if err := <-done; err != nil {
			t.Fatalf("server returned error: %v", err)
		}
	})

	conn, err := net.Dial("tcp", listener.Addr().String())
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.Close()

	if err := conn.SetDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatalf("set deadline: %v", err)
	}
	if _, err := io.WriteString(conn, "GET /health HTTP/1.1\r\nHost: example.test\r\n\r\n"); err != nil {
		t.Fatalf("write request: %v", err)
	}

	response, err := io.ReadAll(conn)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}
	got := string(response)
	if !strings.Contains(got, "HTTP/1.1 200 OK\r\n") {
		t.Fatalf("response missing status line:\n%s", got)
	}
	if !strings.Contains(got, `{"status":"ok"}`) {
		t.Fatalf("response missing JSON body:\n%s", got)
	}
}
