package httpserver

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strconv"
	"strings"
)

const (
	DefaultMaxHeaderBytes = 16 * 1024
	DefaultMaxBodyBytes   = 1 * 1024 * 1024
)

type ProtocolError struct {
	StatusCode int
	Message    string
}

func (e *ProtocolError) Error() string {
	return e.Message
}

type Request struct {
	Method     string
	Target     string
	Proto      string
	Path       string
	RawQuery   string
	Query      url.Values
	Headers    Header
	Body       []byte
	RemoteAddr string
}

func ParseRequest(reader *bufio.Reader, maxHeaderBytes int64, maxBodyBytes int64) (*Request, error) {
	if maxHeaderBytes <= 0 {
		maxHeaderBytes = DefaultMaxHeaderBytes
	}
	if maxBodyBytes <= 0 {
		maxBodyBytes = DefaultMaxBodyBytes
	}

	requestLine, err := readNonEmptyRequestLine(reader, maxHeaderBytes)
	if err != nil {
		return nil, err
	}

	method, target, proto, err := parseRequestLine(requestLine)
	if err != nil {
		return nil, err
	}

	path, rawQuery, query, err := parseRequestTarget(method, target)
	if err != nil {
		return nil, err
	}

	headers := Header{}
	remaining := maxHeaderBytes - int64(len(requestLine)+2)
	for {
		line, err := readCRLFLine(reader, remaining)
		if err != nil {
			return nil, err
		}
		remaining -= int64(len(line) + 2)
		if line == "" {
			break
		}
		if strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t") {
			return nil, badRequest("folded headers are not supported")
		}

		name, value, ok := strings.Cut(line, ":")
		if !ok || strings.TrimSpace(name) == "" {
			return nil, badRequest("malformed header line")
		}
		name = strings.TrimSpace(name)
		if !isToken(name) {
			return nil, badRequest("invalid header name")
		}
		headers.Add(name, strings.TrimSpace(value))
	}

	body, err := readBody(reader, headers, maxBodyBytes)
	if err != nil {
		return nil, err
	}

	return &Request{
		Method:   method,
		Target:   target,
		Proto:    proto,
		Path:     path,
		RawQuery: rawQuery,
		Query:    query,
		Headers:  headers,
		Body:     body,
	}, nil
}

func readNonEmptyRequestLine(reader *bufio.Reader, maxBytes int64) (string, error) {
	for attempts := 0; attempts < 4; attempts++ {
		line, err := readCRLFLine(reader, maxBytes)
		if err != nil {
			return "", err
		}
		if line != "" {
			return line, nil
		}
	}
	return "", badRequest("missing request line")
}

func readCRLFLine(reader *bufio.Reader, maxBytes int64) (string, error) {
	line, err := reader.ReadString('\n')
	if err != nil {
		if errors.Is(err, io.EOF) {
			return "", badRequest("unexpected end of request")
		}
		return "", err
	}
	if int64(len(line)) > maxBytes {
		return "", &ProtocolError{StatusCode: StatusRequestHeaderFieldsTooLarge, Message: "request headers are too large"}
	}
	if !strings.HasSuffix(line, "\r\n") {
		return "", badRequest("HTTP lines must end with CRLF")
	}
	return strings.TrimSuffix(line, "\r\n"), nil
}

func parseRequestLine(line string) (string, string, string, error) {
	parts := strings.Split(line, " ")
	if len(parts) != 3 || parts[0] == "" || parts[1] == "" || parts[2] == "" {
		return "", "", "", badRequest("malformed request line")
	}
	if !isToken(parts[0]) {
		return "", "", "", badRequest("invalid method")
	}
	if parts[2] != "HTTP/1.0" && parts[2] != "HTTP/1.1" {
		return "", "", "", &ProtocolError{StatusCode: StatusHTTPVersionNotSupported, Message: "only HTTP/1.0 and HTTP/1.1 are supported"}
	}
	return parts[0], parts[1], parts[2], nil
}

func parseRequestTarget(method string, target string) (string, string, url.Values, error) {
	if method == "OPTIONS" && target == "*" {
		return "*", "", url.Values{}, nil
	}

	parsed, err := url.ParseRequestURI(target)
	if err != nil {
		return "", "", nil, badRequest("invalid request target")
	}
	if parsed.Path == "" {
		return "", "", nil, badRequest("request target must include a path")
	}
	return parsed.Path, parsed.RawQuery, parsed.Query(), nil
}

func readBody(reader *bufio.Reader, headers Header, maxBodyBytes int64) ([]byte, error) {
	if headers.Has("Transfer-Encoding") {
		return nil, &ProtocolError{StatusCode: StatusNotImplemented, Message: "transfer encodings are not implemented"}
	}

	values := headers.Values("Content-Length")
	if len(values) == 0 {
		return nil, nil
	}

	length, err := parseContentLength(values)
	if err != nil {
		return nil, err
	}
	if length > maxBodyBytes {
		return nil, &ProtocolError{StatusCode: StatusPayloadTooLarge, Message: "request body is too large"}
	}
	if length == 0 {
		return nil, nil
	}

	body := make([]byte, length)
	if _, err := io.ReadFull(reader, body); err != nil {
		return nil, badRequest("request body ended before Content-Length bytes were read")
	}
	return body, nil
}

func parseContentLength(values []string) (int64, error) {
	var parsed int64 = -1
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" || strings.HasPrefix(value, "-") || strings.HasPrefix(value, "+") {
			return 0, badRequest("invalid Content-Length")
		}
		n, err := strconv.ParseInt(value, 10, 64)
		if err != nil || n < 0 {
			return 0, badRequest("invalid Content-Length")
		}
		if parsed >= 0 && parsed != n {
			return 0, badRequest("conflicting Content-Length headers")
		}
		parsed = n
	}
	return parsed, nil
}

func badRequest(message string) *ProtocolError {
	return &ProtocolError{StatusCode: StatusBadRequest, Message: message}
}

func isToken(value string) bool {
	if value == "" {
		return false
	}
	for _, r := range value {
		if r > 127 || !isTokenChar(byte(r)) {
			return false
		}
	}
	return true
}

func isTokenChar(ch byte) bool {
	if ch >= 'a' && ch <= 'z' {
		return true
	}
	if ch >= 'A' && ch <= 'Z' {
		return true
	}
	if ch >= '0' && ch <= '9' {
		return true
	}
	return strings.ContainsRune("!#$%&'*+-.^_`|~", rune(ch))
}

func formatProtocolError(err error) string {
	var protocolErr *ProtocolError
	if errors.As(err, &protocolErr) {
		return protocolErr.Message
	}
	return fmt.Sprintf("unexpected protocol error: %v", err)
}
