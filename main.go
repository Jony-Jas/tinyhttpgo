package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	file, err := os.Open("messages.txt")

	if err != nil {
		log.Fatal(err)
	}

	defer file.Close()
	
	
	for {
		buffer := make([]byte, 8)
		n, err := file.Read(buffer)

		if err != nil {
			break
		}

		fmt.Printf("read: %s\n",string(buffer[:n]))
	}

}