package httpserver

import (
	"fmt"
	"io"
	"sort"
	"time"
)

type Response struct {
	StatusCode int
	Reason     string
	Headers    Header
	Body       []byte
}

func NewResponse(statusCode int, body []byte) *Response {
	return &Response{
		StatusCode: statusCode,
		Reason:     StatusText(statusCode),
		Headers:    Header{},
		Body:       body,
	}
}

func TextResponse(statusCode int, body string) *Response {
	resp := NewResponse(statusCode, []byte(body))
	resp.Headers.Set("Content-Type", "text/plain; charset=utf-8")
	return resp
}

func JSONResponse(statusCode int, body string) *Response {
	resp := NewResponse(statusCode, []byte(body))
	resp.Headers.Set("Content-Type", "application/json; charset=utf-8")
	return resp
}

func HTMLResponse(statusCode int, body string) *Response {
	resp := NewResponse(statusCode, []byte(body))
	resp.Headers.Set("Content-Type", "text/html; charset=utf-8")
	return resp
}

func (r *Response) WriteTo(w io.Writer) error {
	if r == nil {
		r = NewResponse(StatusNoContent, nil)
	}
	if r.StatusCode == 0 {
		r.StatusCode = StatusOK
	}
	if r.Reason == "" {
		r.Reason = StatusText(r.StatusCode)
	}
	if r.Headers == nil {
		r.Headers = Header{}
	}

	r.Headers.Set("Date", time.Now().UTC().Format(time.RFC1123))
	r.Headers.Set("Server", "go-http-from-scratch")
	r.Headers.Set("Content-Length", fmt.Sprintf("%d", len(r.Body)))
	r.Headers.Set("Connection", "close")

	if _, err := fmt.Fprintf(w, "HTTP/1.1 %d %s\r\n", r.StatusCode, r.Reason); err != nil {
		return err
	}

	names := make([]string, 0, len(r.Headers))
	for name := range r.Headers {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, name := range names {
		for _, value := range r.Headers[name] {
			if _, err := fmt.Fprintf(w, "%s: %s\r\n", name, value); err != nil {
				return err
			}
		}
	}
	if _, err := io.WriteString(w, "\r\n"); err != nil {
		return err
	}
	if len(r.Body) == 0 {
		return nil
	}
	_, err := w.Write(r.Body)
	return err
}
