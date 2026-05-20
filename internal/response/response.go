package response

import (
	"fmt"
	"io"
	"strconv"

	"github.com/jony-jas/gohttp/internal/headers"
)

type StatusCode int

const (
	StatusOK                  StatusCode = 200
	StatusBadRequest          StatusCode = 400
	StatusInternalServerError StatusCode = 500
)

type writerState int

const (
	stateInit writerState = iota
	stateStatusWritten
	stateHeadersWritten
)

type Writer struct {
	conn  io.Writer
	state writerState
}

func NewWriter(w io.Writer) *Writer {
	return &Writer{
		conn:  w,
		state: stateInit,
	}
}

func (w *Writer) WriteStatusLine(statusCode StatusCode) error {
	if w.state != stateInit {
		return fmt.Errorf("status line already written")
	}

	var reason string
	switch statusCode {
	case StatusOK:
		reason = "OK"
	case StatusBadRequest:
		reason = "Bad Request"
	case StatusInternalServerError:
		reason = "Internal Server Error"
	}

	var line string
	if reason == "" {
		line = fmt.Sprintf("HTTP/1.1 %d\r\n", statusCode)
	} else {
		line = fmt.Sprintf("HTTP/1.1 %d %s\r\n", statusCode, reason)
	}

	_, err := w.conn.Write([]byte(line))
	if err == nil {
		w.state = stateStatusWritten
	}
	return err
}

func (w *Writer) WriteBody(p []byte) (int, error) {
	if w.state != stateHeadersWritten {
		return 0, fmt.Errorf("must write headers before body")
	}
	return w.conn.Write(p)
}

func GetDefaultHeaders(contentLen int) headers.Headers {
	h := headers.NewHeaders()
	h.Set("Content-Length", strconv.Itoa(contentLen))
	h.Set("Connection", "close")
	h.Set("Content-Type", "text/plain")
	return h
}
func (w *Writer) WriteHeaders(h headers.Headers) error {
	if w.state != stateStatusWritten {
		return fmt.Errorf("must write status line before headers")
	}

	for key, value := range h {
		line := fmt.Sprintf("%s: %s\r\n", key, value)
		if _, err := w.conn.Write([]byte(line)); err != nil {
			return err
		}
	}

	_, err := w.conn.Write([]byte("\r\n"))
	if err == nil {
		w.state = stateHeadersWritten
	}
	return err
}

func (w *Writer) WriteChunkedBody(p []byte) (int, error) {
	if w.state != stateHeadersWritten {
		return 0, fmt.Errorf("must write headers before body")
	}

	chunkSizeStr := fmt.Sprintf("%x\r\n", len(p))
	if _, err := w.conn.Write([]byte(chunkSizeStr)); err != nil {
		return 0, err
	}

	if _, err := w.conn.Write(p); err != nil {
		return 0, err
	}

	if _, err := w.conn.Write([]byte("\r\n")); err != nil {
		return 0, err
	}

	return len(p), nil
}

func (w *Writer) WriteChunkedBodyDone() (int, error) {
	if w.state != stateHeadersWritten {
		return 0, fmt.Errorf("must write headers before body")
	}

	n, err := w.conn.Write([]byte("0\r\n\r\n"))
	return n, err
}

func (w *Writer) WriteTrailers(h headers.Headers) error {
	if w.state != stateHeadersWritten {
		return fmt.Errorf("must write headers before body")
	}

	if _, err := w.conn.Write([]byte("0\r\n")); err != nil {
		return err
	}

	for key, value := range h {
		line := fmt.Sprintf("%s: %s\r\n", key, value)
		if _, err := w.conn.Write([]byte(line)); err != nil {
			return err
		}
	}

	_, err := w.conn.Write([]byte("\r\n"))
	return err
}