package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/jony-jas/gohttp/internal/request"
	"github.com/jony-jas/gohttp/internal/response"
	server "github.com/jony-jas/gohttp/internal/server"
)

const port = 42069

func myHandler(w *response.Writer, req *request.Request) {
	target := req.RequestLine.RequestTarget

	if strings.HasPrefix(target, "/httpbin/") {
		path := strings.TrimPrefix(target, "/httpbin/")
		url := "https://httpbin.org/" + path

		resp, err := http.Get(url)
		if err != nil {
			log.Println("Proxy error:", err)
			w.WriteStatusLine(response.StatusInternalServerError)
			w.WriteHeaders(response.GetDefaultHeaders(0))
			return
		}
		defer resp.Body.Close()

		headers := response.GetDefaultHeaders(0)
		headers.Del("Content-Length")
		headers.Set("Transfer-Encoding", "chunked")

		if ct := resp.Header.Get("Content-Type"); ct != "" {
			headers.Set("Content-Type", ct)
		}

		// Write our Status and Headers
		w.WriteStatusLine(response.StatusOK)
		w.WriteHeaders(headers)

		buf := make([]byte, 1024)
		for {
			n, err := resp.Body.Read(buf)
			if n > 0 {
				fmt.Printf("Read %d bytes from httpbin\n", n)
				
				w.WriteChunkedBody(buf[:n])
			}

			if err != nil {
				if err == io.EOF {
					break // Successfully finished reading the external body
				}
				log.Println("Error reading proxy body:", err)
				break
			}
		}

		w.WriteChunkedBodyDone()
		return
	}

	var status response.StatusCode
	var body string

	switch target {
	case "/yourproblem":
		status = response.StatusBadRequest
		body = `<html>
				<head>
					<title>400 Bad Request</title>
				</head>
				<body>
					<h1>Bad Request</h1>
					<p>Your request honestly kinda sucked.</p>
				</body></html>`
	case "/myproblem":
		status = response.StatusInternalServerError
		body = `<html>
				<head>
					<title>500 Internal Server Error</title>
				</head>
				<body>
					<h1>Internal Server Error</h1>
					<p>Okay, you know what? This one is on me.</p>
				</body></html>`
	default:
		status = response.StatusOK
		body = `<html>
				<head>
					<title>200 OK</title>
				</head>
				<body>
					<h1>Success!</h1>
					<p>Your request was an absolute banger.</p>
				</body></html>`
	}

	w.WriteStatusLine(status)

	headers := response.GetDefaultHeaders(len(body))
	headers.Set("Content-Type", "text/html")

	w.WriteHeaders(headers)

	w.WriteBody([]byte(body))
}

func main() {
	server, err := server.Serve(port, myHandler)
	if err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
	defer server.Close()
	log.Println("Server started on port", port)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
	log.Println("Server gracefully stopped")
}