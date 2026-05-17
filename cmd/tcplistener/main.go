package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net"

	"github.com/jony-jas/gohttp/internal/request"
)

func main() {
	listener, err := net.Listen("tcp", ":42069")
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close()

	fmt.Println("Server is listening on port 42069...")

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Error accepting connection:", err)
			continue
		}

		// Handle each connection in a goroutine to support concurrent clients
		go func(c net.Conn) {
			// ALWAYS close the connection when done
			defer c.Close() 

			r, err := request.RequestFromReader(c)
			if err != nil {
				fmt.Println("Error parsing request:", err)
				return 
			}

			fmt.Printf("Successfully parsed request: %+v\n", r.RequestLine)
		}(conn)
	}
}

func getLinesChannel(file io.ReadCloser) <-chan string {
	
	out := make(chan string, 1)

	go func() {
		defer close(out)
		defer file.Close()

		buffer := make([]byte, 8)
		line := ""
		for {
			n, err := file.Read(buffer)
			if n > 0 {
				chunk := buffer[:n]
				for len(chunk) > 0 {
					if i := bytes.IndexByte(chunk, '\n'); i != -1 {
						line += string(chunk[:i])
						out <- line
						line = ""
						chunk = chunk[i+1:]
						continue
					}

					line += string(chunk)
					break
				}
			}

			if err != nil {
				break
			}
		}

		if line != "" {
			out <- line
		}
	}()

	return out
}