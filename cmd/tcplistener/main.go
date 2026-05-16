package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net"
)

func main() {
	listner, err := net.Listen("tcp", ":42069")

	if err != nil {
		log.Fatal(err)
	}

	defer listner.Close()

	for {
		conn, err := listner.Accept()
		if err != nil {
			fmt.Println("Error accepting connection:", err)
			continue
		}

		// fmt.Println("Connection Accepted !!")

		lines := getLinesChannel(conn)
		for line := range lines {
			fmt.Printf("read: %s\n", line)
		}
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