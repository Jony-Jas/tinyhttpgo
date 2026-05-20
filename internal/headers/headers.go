package headers

import (
	"bytes"
	"errors"
	"strings"
)

type Headers map[string]string

func NewHeaders() Headers {
	return make(Headers)
}

var (
	LINE_ENDING   = []byte("\r\n")
	HEADER_ENDING = []byte("\r\n\r\n")
)

func isTchar(b byte) bool {
	if b >= 'a' && b <= 'z' { return true }
	if b >= 'A' && b <= 'Z' { return true }
	if b >= '0' && b <= '9' { return true }
	
	switch b {
	case '!', '#', '$', '%', '&', '\'', '*', '+', '-', '.', '^', '_', '`', '|', '~':
		return true
	}
	
	return false
}

func isValidToken(s string) bool {
	if len(s) == 0 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if !isTchar(s[i]) {
			return false
		}
	}
	return true
}

func (h Headers) Get(key string) string {
	return h[strings.ToLower(key)]
}

func (h Headers) Set(key, value string) {
	key = strings.ToLower(key)
	h[key] = value
}

func (h Headers) Del(key string) {
	delete(h, strings.ToLower(key))
}

func (h Headers) Parse(data []byte) (n int, done bool, err error) {
	crlfPos := bytes.Index(data, LINE_ENDING)

	if crlfPos == -1 {
		return 0, false, nil
	}

	if crlfPos == 0 {
		return 2, true, nil
	}

	line := data[:crlfPos]

	if line[0] == byte(' ') {
		return 0, false, errors.New("invalid header")
	}

	colonPos := bytes.Index(line, []byte(":"))

	if colonPos == -1 || line[colonPos-1] == byte(' ') {
		return 0, false, errors.New("invalid header")
	}

	key := string(line[:colonPos])
	
	if !isValidToken(key) {
		return 0, false, errors.New("invalid header key")
	}

	key = strings.ToLower(key)
	value := strings.TrimSpace(string(line[colonPos+1:]))

	// Check if the header already exists, and append if it does
	if existingValue, exists := h[key]; exists {
		h[key] = existingValue + ", " + value
	} else {
		h[key] = value
	}

	return crlfPos + 2, false, nil
}