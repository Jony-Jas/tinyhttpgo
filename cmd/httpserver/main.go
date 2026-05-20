package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"

	"github.com/jony-jas/gohttp/internal/headers"
	"github.com/jony-jas/gohttp/internal/request"
	"github.com/jony-jas/gohttp/internal/response"
	server "github.com/jony-jas/gohttp/internal/server"
)

const port = 42069

func myHandler(w *response.Writer, req *request.Request) {
	target := req.RequestLine.RequestTarget

	if target == "/video" {
		videoData, err := os.ReadFile("assets/video.mp4")
		if err != nil {
			log.Println("Error reading video file:", err)
			
			w.WriteStatusLine(response.StatusInternalServerError)
			errorHeaders := response.GetDefaultHeaders(0)
			w.WriteHeaders(errorHeaders)
			return
		}

		w.WriteStatusLine(response.StatusOK)

		headersMap := response.GetDefaultHeaders(len(videoData))
		
		headersMap.Set("Content-Type", "video/mp4")
		w.WriteHeaders(headersMap)

		w.WriteBody(videoData)
		return
	}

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

		headersMap := response.GetDefaultHeaders(0)
		headersMap.Del("Content-Length")
		headersMap.Set("Transfer-Encoding", "chunked")

		headersMap.Set("Trailer", "X-Content-SHA256, X-Content-Length")
		
		if ct := resp.Header.Get("Content-Type"); ct != "" {
			headersMap.Set("Content-Type", ct)
		}
		
		// Write our Status and headersMap
		w.WriteStatusLine(response.StatusOK)
		w.WriteHeaders(headersMap)
		
		buf := make([]byte, 1024)
		var fullBody []byte
		for {
			n, err := resp.Body.Read(buf)
			if n > 0 {
				chunk := buf[:n]
				fmt.Printf("Read %d bytes from httpbin\n", n)
				w.WriteChunkedBody(chunk)
				
				fullBody = append(fullBody, chunk...)
			}

			if err != nil {
				if err == io.EOF {
					break // Successfully finished reading the external body
				}
				log.Println("Error reading proxy body:", err)
				break
			}
		}

		hashBytes := sha256.Sum256(fullBody)
		hashHex := fmt.Sprintf("%x", hashBytes)
		lengthStr := strconv.Itoa(len(fullBody))

		trailers := headers.NewHeaders()
		trailers.Set("X-Content-SHA256", hashHex)
		trailers.Set("X-Content-Length", lengthStr)

		w.WriteTrailers(trailers)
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