# tinyhttpgo

A small Go HTTP/1.1 server built from the socket up. The project parses raw TCP requests, manages headers and bodies, and writes HTTP responses without using Go's `net/http` server.

## Features

- Incremental HTTP/1.1 request-line, header, and body parsing
- Case-insensitive header storage with duplicate header value merging
- Response writer for status lines, headers, fixed bodies, chunked bodies, and trailers
- Concurrent TCP server wrapper
- Demo routes for HTML responses, video serving, and a chunked `httpbin.org` proxy

## Requirements

- Go 1.26.2 or newer

## Run

Start the demo HTTP server:

```sh
go run ./cmd/httpserver
```

The server listens on `localhost:42069`.

Try a few routes:

```sh
curl -i http://localhost:42069/
curl -i http://localhost:42069/yourproblem
curl -i http://localhost:42069/myproblem
curl -i http://localhost:42069/video --output video.mp4
curl -i http://localhost:42069/httpbin/get
```

## Tests

```sh
go test ./...
```