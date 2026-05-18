package headers

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHeadersParsing(t *testing.T) {
	t.Run("Valid single header", func(t *testing.T) {
		headers := NewHeaders()
		data := []byte("Host: localhost:42069\r\n\r\n")

		n, done, err := headers.Parse(data)

		require.NoError(t, err)
		require.NotNil(t, headers)
		assert.Equal(t, "localhost:42069", headers["host"]) 
		assert.Equal(t, 23, n)
		assert.False(t, done)
	})

	t.Run("Valid single header with extra whitespace", func(t *testing.T) {
		headers := NewHeaders()
		data := []byte("Host:    localhost:42069    \r\n")

		n, done, err := headers.Parse(data)

		require.NoError(t, err)
		assert.Equal(t, "localhost:42069", headers["host"])
		assert.Equal(t, 30, n)
		assert.False(t, done)
	})

	t.Run("Valid 2 headers with existing headers", func(t *testing.T) {
		headers := NewHeaders()
		headers["existing"] = "value"

		data := []byte("Host: localhost:42069\r\nAccept: */*\r\n\r\n")

		// First pass
		n, done, err := headers.Parse(data)
		require.NoError(t, err)
		assert.Equal(t, 23, n)
		assert.False(t, done)
		assert.Equal(t, "localhost:42069", headers["host"])

		// Advance buffer
		data = data[n:]

		// Second pass
		n, done, err = headers.Parse(data)
		require.NoError(t, err)
		assert.Equal(t, 13, n)
		assert.False(t, done)
		assert.Equal(t, "*/*", headers["accept"])
		assert.Equal(t, "value", headers["existing"])
	})

	t.Run("Valid done", func(t *testing.T) {
		headers := NewHeaders()
		data := []byte("\r\nSome Body Data")

		n, done, err := headers.Parse(data)

		require.NoError(t, err)
		assert.Equal(t, 2, n)
		assert.True(t, done)
	})

	t.Run("Invalid spacing header", func(t *testing.T) {
		headers := NewHeaders()

		// Test 1: Space before colon
		data := []byte("Host : localhost:42069\r\n\r\n")
		n, done, err := headers.Parse(data)
		require.Error(t, err)
		assert.Equal(t, 0, n)
		assert.False(t, done)

		// Test 2: Space at the beginning
		data2 := []byte(" Host: localhost:42069\r\n\r\n")
		n2, done2, err2 := headers.Parse(data2)
		require.Error(t, err2)
		assert.Equal(t, 0, n2)
		assert.False(t, done2)
	})

	t.Run("Invalid character in header", func(t *testing.T) {
		headers := NewHeaders()
		
		data := []byte("H©st: localhost:42069\r\n\r\n")
		
		n, done, err := headers.Parse(data)
		
		require.Error(t, err)
		assert.Equal(t, 0, n)
		assert.False(t, done)
	})

	// NEW TEST: Multiple values appended to the same header key
	t.Run("Multiple values for same header", func(t *testing.T) {
		headers := NewHeaders()
		
		// Setup an existing header value
		headers["set-person"] = "lane-loves-go"

		data := []byte("Set-Person: prime-loves-zig\r\n\r\n")

		n, done, err := headers.Parse(data)

		require.NoError(t, err)
		assert.Equal(t, 29, n) // 27 chars + 2 for \r\n
		assert.False(t, done)
		
		// Assert that the new value was properly appended with a comma and a space
		assert.Equal(t, "lane-loves-go, prime-loves-zig", headers["set-person"])
	})
}

