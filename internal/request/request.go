package request

import (
	"bytes"
	"fmt"
	"io"
	"strconv"

	"github.com/jony-jas/gohttp/internal/headers"
)

type parserState string

const (
	requestStateInit           parserState = "init"
	requestStateParsingHeaders parserState = "parsing_headers"
	requestStateParsingBody    parserState = "parsing_body"
	requestStateDone           parserState = "done"
)

type Request struct {
	RequestLine RequestLine
	Headers     headers.Headers
	Body        []byte // NEW FIELD
	State       parserState
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

var ERROR_MALFORMED_REQUEST_LINE = fmt.Errorf("Malformed Request line")
var SEPERATOR = []byte("\r\n")

func (r *RequestLine) ValidHTTP() bool {
	return r.HttpVersion == "1.1"
}

func parseRequestLine(b []byte) (*RequestLine, int, error) {
	idx := bytes.Index(b, SEPERATOR)
	if idx == -1 {
		return nil, 0, nil
	}

	startLine := b[:idx]
	read := idx + len(SEPERATOR)

	parts := bytes.Split(startLine, []byte(" "))
	if len(parts) != 3 {
		return nil, 0, ERROR_MALFORMED_REQUEST_LINE
	}

	httpParts := bytes.Split(parts[2], []byte("/"))

	if len(httpParts) != 2 || string(httpParts[0]) != "HTTP" || string(httpParts[1]) != "1.1" {
		return nil, 0, ERROR_MALFORMED_REQUEST_LINE
	}

	rl := &RequestLine{
		Method:        string(parts[0]),
		RequestTarget: string(parts[1]),
		HttpVersion:   string(httpParts[1]),
	}

	return rl, read, nil
}

func newRequest() *Request {
	return &Request{
		Headers: headers.NewHeaders(),
		State:   requestStateInit,
	}
}

func (r *Request) parseSingle(data []byte) (int, error) {
	switch r.State {
	case requestStateInit:
		rl, n, err := parseRequestLine(data)
		if err != nil {
			return 0, err
		}
		if n == 0 {
			return 0, nil 
		}
		r.RequestLine = *rl
		r.State = requestStateParsingHeaders 
		return n, nil

	case requestStateParsingHeaders:
		n, done, err := r.Headers.Parse(data)
		if err != nil {
			return 0, err
		}
		if n == 0 {
			return 0, nil 
		}
		if done {
			r.State = requestStateParsingBody 
		}
		return n, nil

	case requestStateParsingBody:
		contentLengthStr := r.Headers.Get("Content-Length")
		if contentLengthStr == "" {
			r.State = requestStateDone
			return 0, nil
		}

		contentLength, err := strconv.Atoi(contentLengthStr)
		if err != nil {
			return 0, fmt.Errorf("invalid Content-Length: %w", err)
		}

		r.Body = append(r.Body, data...)

		if len(r.Body) > contentLength {
			return 0, fmt.Errorf("body is longer than reported Content-Length")
		}

		if len(r.Body) == contentLength {
			r.State = requestStateDone
		}

		return len(data), nil
		
	case requestStateDone:
		return 0, nil
	}

	return 0, nil
}

func (r *Request) parse(data []byte) (int, error) {
	totalBytesParsed := 0

	for r.State != requestStateDone {
		n, err := r.parseSingle(data[totalBytesParsed:])
		if err != nil {
			return totalBytesParsed, err
		}

		if n == 0 {
			break
		}

		totalBytesParsed += n
	}

	return totalBytesParsed, nil
}

func (r *Request) done() bool {
	return r.State == requestStateDone
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	request := newRequest()

	buf := make([]byte, 1024)
	bufLen := 0

	for !request.done() {
		n, err := reader.Read(buf[bufLen:])
		if err != nil {
			if err == io.EOF {
				if !request.done() {
					return nil, io.ErrUnexpectedEOF
				}
				break
			}
			return nil, err
		}

		bufLen += n
		readN, err := request.parse(buf[:bufLen])

		if err != nil {
			return nil, err
		}

		copy(buf, buf[readN:bufLen])
		bufLen -= readN
	}

	return request, nil
}