package httpserver

import (
	"strings"
	"testing"
)

func TestResponseWriteToSerializesStatusHeadersAndBody(t *testing.T) {
	resp := TextResponse(StatusOK, "hello\n")
	resp.Headers.Set("X-Test", "yes")

	var builder strings.Builder
	if err := resp.WriteTo(&builder); err != nil {
		t.Fatalf("write response: %v", err)
	}

	got := builder.String()
	assertContains(t, got, "HTTP/1.1 200 OK\r\n")
	assertContains(t, got, "Content-Length: 6\r\n")
	assertContains(t, got, "Content-Type: text/plain; charset=utf-8\r\n")
	assertContains(t, got, "X-Test: yes\r\n")
	assertContains(t, got, "\r\nhello\n")
}

func assertContains(t *testing.T, got string, want string) {
	t.Helper()

	if !strings.Contains(got, want) {
		t.Fatalf("response did not contain %q:\n%s", want, got)
	}
}
