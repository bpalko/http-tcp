package request

import (
	"errors"
	"fmt"
	"io"
	"strings"
)

var ErrInvalidRequestLine = errors.New("invalid request line")

const ( // ReqState enum
	Initialized ReqState = iota // 0
	Done
)
const bufferSize = 8

type ReqState int // Enum for request parsing state
type Request struct {
	RequestLine RequestLine
	State       ReqState
}
type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

// RequestFromReader reads from the given io.Reader and constructs a Request.
// It returns the constructed Request and an error if any occurred during reading or parsing.
func RequestFromReader(reader io.Reader) (*Request, error) {
	// Create buffer with initial size
	buf := make([]byte, bufferSize)
	readToIndex := 0

	// Create new Request struct with initialized state
	r := &Request{
		State: Initialized,
	}

	// Loop while parser is not done
	for r.State != Done {
		// If buffer is full, grow it
		if readToIndex == len(buf) {
			newBuf := make([]byte, len(buf)*2)
			copy(newBuf, buf)
			buf = newBuf
		}

		// Read from io.Reader into buffer starting at readToIndex
		n, err := reader.Read(buf[readToIndex:])

		// Check for EOF
		if err != nil {
			if errors.Is(err, io.EOF) {
				r.State = Done
				break
			}
			return nil, err
		}

		// Update readToIndex with bytes actually read
		readToIndex += n

		// Parse the data we've read so far
		bytesConsumed, err := r.parse(buf[:readToIndex])
		if err != nil {
			return nil, err
		}

		// Remove parsed data from buffer
		if bytesConsumed > 0 {
			copy(buf, buf[bytesConsumed:readToIndex])
			readToIndex -= bytesConsumed
		}
	}

	return r, nil
}

// parse processes the given data based on the current state of the Request.
// It returns the number of bytes consumed and an error if any.
func (r *Request) parse(data []byte) (int, error) {
	switch r.State {
	case Initialized:
		rl, bytesConsumed, err := parseRequestLine(data)
		if err != nil {
			return 0, err
		}
		if bytesConsumed == 0 {
			return 0, nil // Need more data
		}

		r.RequestLine = rl
		r.State = Done
		return bytesConsumed, nil
	case Done:
		return 0, fmt.Errorf("trying to parse request in Done state")
	default:
		return 0, fmt.Errorf("unknown request state")
	}
}

// parseRequestLine attempts to parse the request line from the given data.
// It returns the parsed RequestLine, number of bytes consumed, and an error if any.
// If not enough data is available to parse the line, it returns 0 bytes consumed and no error.
func parseRequestLine(data []byte) (RequestLine, int, error) {
	// Look for \r\n
	crlfIndex := -1
	for i := 0; i < len(data)-1; i++ {
		if data[i] == '\r' && data[i+1] == '\n' {
			crlfIndex = i
			break
		}
	}

	// If \r\n not found, return 0 bytes consumed and no error (need more data)
	if crlfIndex == -1 {
		return RequestLine{}, 0, nil
	}

	// Extract the line (everything before \r\n)
	line := string(data[:crlfIndex])
	bytesConsumed := crlfIndex + 2 // Include \r\n in the count

	fmt.Printf("Consuming %v number of bytes\n", bytesConsumed)

	parts := splitBySpace(line)
	if len(parts) != 3 {
		return RequestLine{}, 0, ErrInvalidRequestLine
	}

	httpVersion, err := trimHTTPPrefix(parts[2])
	if err != nil {
		return RequestLine{}, 0, err
	}

	return RequestLine{
		Method:        parts[0],
		RequestTarget: parts[1],
		HttpVersion:   httpVersion,
	}, bytesConsumed, nil
}

// trimHTTPPrefix removes the "HTTP/" prefix from the version string
// and returns the version number (we only accept "1.1"). If the prefix is not present,
func trimHTTPPrefix(version string) (string, error) {
	const prefix = "HTTP/"
	if len(version) >= len(prefix) && version[:len(prefix)] == prefix && version[len(prefix):] == "1.1" {
		return version[len(prefix):], nil
	} else {
		return "", ErrInvalidRequestLine
	}
}

// splitBySpace splits a string by spaces and returns the parts as a slice of strings.
func splitBySpace(s string) []string {
	parts := strings.Split(s, " ")
	return parts
}
