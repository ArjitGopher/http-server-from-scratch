# HTTP Server from Scratch

An educational HTTP/1.1 server written in Go without using `net/http` as the server.

The goal is to make the HTTP protocol visible: a TCP listener accepts raw socket connections, the code parses request lines and headers by hand, reads request bodies with `Content-Length`, and serializes HTTP responses back to the client.

## What This Project Teaches

- How an HTTP server starts as a normal TCP server.
- How HTTP request lines are structured.
- How headers are parsed and stored case-insensitively.
- How request bodies are read from `Content-Length`.
- How response status lines, headers, and bodies are written.
- Why real HTTP servers need size limits, timeouts, and protocol validation.

## Features

- Raw TCP accept loop using Go's `net` package.
- Manual HTTP request parsing:
  - request line: `METHOD request-target HTTP-version`
  - CRLF line endings
  - repeated headers
  - case-insensitive header lookup
  - query string parsing
  - `Content-Length` request bodies
- Manual HTTP response handling:
  - status line
  - headers
  - `Content-Length`
  - `Date`
  - `Server`
  - `Connection: close`
- Request size limits for headers and bodies.
- Read timeout for slow or stuck clients.
- Tests for parser behavior, response formatting, and end-to-end raw socket handling.

## Requirements

- Go 1.26.1 or newer

Check your version:

```bash
go version
```

## Run the Server

```bash
go run ./cmd/http-server-from-scratch -addr :8080
```

The server listens on port `8080` by default.

Open `http://localhost:8080` in a browser or use `curl`.

## Example Requests

Health check:

```bash
curl -i http://localhost:8080/health
```

Echo a query parameter:

```bash
curl -i "http://localhost:8080/echo?message=hello"
```

Echo a POST body:

```bash
curl -i -X POST http://localhost:8080/echo --data "hello from the body"
```

Inspect how the server parsed your request:

```bash
curl -i http://localhost:8080/request
```

## Raw HTTP Example

HTTP is plain text over TCP. You can send a request manually with `nc` or `ncat`.

```bash
printf "GET /health HTTP/1.1\r\nHost: localhost\r\n\r\n" | nc localhost 8080
```

On Windows, `ncat` from Nmap is a convenient replacement:

```powershell
'GET /health HTTP/1.1' + "`r`nHost: localhost`r`n`r`n" | ncat localhost 8080
```

Expected response shape:

```text
HTTP/1.1 200 OK
Connection: close
Content-Length: 16
Content-Type: application/json; charset=utf-8
Date: ...
Server: go-http-from-scratch

{"status":"ok"}
```

## Routes

| Method | Path | Description |
| --- | --- | --- |
| `GET` | `/` | HTML landing page with available routes. |
| `GET` | `/health` | JSON health response. |
| `GET` | `/echo?message=hello` | Echoes the `message` query parameter. |
| `POST` | `/echo` | Echoes the request body. |
| `GET` | `/request` | Prints the parsed request fields and headers. |
| `OPTIONS` | `*` or any path | Returns supported methods in the `Allow` header. |

## Project Layout

```text
cmd/http-server-from-scratch/main.go     CLI entry point and demo routes
internal/httpserver/header.go            Header storage and lookup helpers
internal/httpserver/request.go           HTTP request parser
internal/httpserver/response.go          HTTP response serializer
internal/httpserver/server.go            TCP listener and connection handling
internal/httpserver/*_test.go            Parser, response, and integration tests
```

## How It Works

### 1. TCP Listener

HTTP does not require a special socket type. The server starts with a normal TCP listener:

```go
listener, err := net.Listen("tcp", ":8080")
```

Every accepted connection is handled in its own goroutine. This lets multiple clients connect at the same time.

### 2. Request Line Parsing

The first line of an HTTP request identifies the method, request target, and protocol version:

```text
GET /health HTTP/1.1
```

The parser requires exactly three space-separated parts. It accepts `HTTP/1.0` and `HTTP/1.1`, and rejects unsupported versions with `505 HTTP Version Not Supported`.

### 3. Header Parsing

Headers continue until an empty CRLF line:

```text
Host: localhost
Content-Length: 11

```

The parser stores headers in a map where names are canonicalized, so `host`, `Host`, and `HOST` can be looked up consistently. Repeated headers are preserved as multiple values.

### 4. Body Reading

This project supports fixed-size request bodies with `Content-Length`.

If the request contains:

```text
Content-Length: 11

hello world
```

the parser reads exactly 11 bytes after the header section.

Transfer encodings such as `chunked` are intentionally not implemented, so requests with `Transfer-Encoding` receive `501 Not Implemented`.

### 5. Response Writing

Responses are serialized manually:

```text
HTTP/1.1 200 OK
Content-Length: 16
Content-Type: application/json; charset=utf-8

{"status":"ok"}
```

The response writer calculates `Content-Length`, writes standard headers, writes a blank line, then writes the body bytes.

## Protocol Scope

Implemented:

- HTTP/1.0 and HTTP/1.1 request line parsing
- CRLF-delimited header parsing
- repeated request headers
- `Content-Length`
- basic status codes
- one request per TCP connection
- `Connection: close`

Not implemented:

- TLS/HTTPS
- persistent keep-alive connections
- chunked transfer encoding
- request trailers
- header line folding
- compression
- multipart form parsing
- static file serving

These omissions keep the code small enough to study while still showing the important parts of request parsing and response handling.

## Test and Build

Run all tests:

```bash
go test ./...
```

Build the server:

```bash
go build ./cmd/http-server-from-scratch
```

## Try Breaking the Parser

Send an unsupported HTTP version:

```bash
printf "GET / HTTP/2\r\nHost: localhost\r\n\r\n" | nc localhost 8080
```

Expected result:

```text
HTTP/1.1 505 HTTP Version Not Supported
...
only HTTP/1.0 and HTTP/1.1 are supported
```

Send LF-only lines instead of CRLF:

```bash
printf "GET / HTTP/1.1\nHost: localhost\n\n" | nc localhost 8080
```

Expected result:

```text
HTTP/1.1 400 Bad Request
...
HTTP lines must end with CRLF
```

## Why Not Use `net/http`?

Go's `net/http` package is the right choice for production services. This project avoids it so the protocol mechanics are visible. Once you understand this version, `net/http` becomes easier to appreciate because you know what it handles for you: parsing, validation, keep-alive, chunking, trailers, TLS, routing integration, graceful shutdown, and many edge cases.
