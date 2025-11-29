package main

import (
	"fmt"
	"http-tcp/internal/request"
	"http-tcp/utils"
	"net"
)

func main() {
	// Start TCP listener
	tcpListen, err := net.Listen("tcp", "127.0.0.1:42069")
	utils.Check(err)
	defer tcpListen.Close()

	// Accept a single connection
	conn, err := tcpListen.Accept()
	utils.Check(err)
	defer conn.Close()
	fmt.Println("Accepted connection")

	// Parse HTTP request from the connection
	req, err := request.RequestFromReader(conn)
	utils.Check(err)

	fmt.Printf("Request line: \n - Method: %s\n - Target: %s\n - Version: %s\n",
		req.RequestLine.Method,
		req.RequestLine.RequestTarget,
		req.RequestLine.HttpVersion,
	)

	// --- OLD: Alternative way using GetLinesChannel ---
	// linesChannel := GetLinesChannel(conn)
	// for line := range linesChannel {
	// 	fmt.Println("read:", line)
	// }
}

// func GetLinesChannel(f io.ReadCloser) <-chan string {
// 	// Create a channel of strings
// 	linesChannel := make(chan string)
// 	// Do the reading loop inside a go routine
// 	go func() {
// 		currentLine := ""
// 		defer f.Close()
// 		defer close(linesChannel)

// 		// Make a byte slice to hold data of size 8 (we can hold 8 bytes)
// 		fileBytes := make([]byte, 8)

// 		for {
// 			content, err := f.Read(fileBytes)
// 			if err != nil && err != io.EOF {
// 				panic(err)
// 			}
// 			// Read up to len(fileBytes) bytes
// 			chunk := string(fileBytes[:content])
// 			parts := strings.Split(chunk, "\n")

// 			// Sends one line at a time to the channel.
// 			for _, part := range parts[:len(parts)-1] {
// 				currentLine = currentLine + part
// 				linesChannel <- currentLine
// 				currentLine = ""
// 			}

// 			// Add the last part to currentLine
// 			currentLine = currentLine + parts[len(parts)-1]

// 			// The goroutine exits when it reaches the end of the file, and the channel is closed.
// 			if err != nil {
// 				// end of file
// 				break
// 			}
// 		}
// 		if len(currentLine) > 0 {
// 			linesChannel <- currentLine
// 		}

// 	}()
// 	// The function returns the channel for immediate use by the caller
// 	fmt.Println("Connection closed")
// 	return linesChannel
// }
