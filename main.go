package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

func getLinesChannel(f io.ReadCloser) <-chan string {
	// Create a channel of strings
	linesChannel := make(chan string)
	// Do the reading loop inside a go routine
	go func() {
		currentLine := ""
		defer f.Close()
		defer close(linesChannel)

		// Make a byte slice to hold data of size 8 (we can hold 8 bytes)
		fileBytes := make([]byte, 8)

		for {
			content, err := f.Read(fileBytes)
			// Handle any error other than EOF
			if err != nil && !errors.Is(err, io.EOF) {
				fmt.Println(err)
				break
			}

			chunk := string(fileBytes[:content])
			parts := strings.Split(chunk, "\n")

			// Sends one line at a time to the channel.
			for _, part := range parts[:len(parts)-1] {
				currentLine = currentLine + part
				linesChannel <- currentLine
				currentLine = ""
			}

			// Add the last part to currentLine
			currentLine = currentLine + parts[len(parts)-1]

			// The goroutine exits when it reaches the end of the file, and the channel is closed.
			if err != nil {
				// end of file
				break
			}
		}
		if len(currentLine) > 0 {
			linesChannel <- currentLine
		}

	}()
	// The function returns the channel for immediate use by the caller
	return linesChannel
}

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func main() {
	file, err := os.Open("message.txt")
	check(err)

	linesChannel := getLinesChannel(file)
	for line := range linesChannel {
		fmt.Println("read:", line)
	}
}
