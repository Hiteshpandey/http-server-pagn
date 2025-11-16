package request

import (
	"bytes"
	"fmt"
	"io"
	"strings"
	"unicode"
)

type parserState string

const (
	StateInit  parserState = "initialized"
	StateDone  parserState = "done"
	StateError parserState = "error"
)

type RequestLine struct {
	RequestMethod string
	RequestTarget string
	HttpVersion   string
}

type Request struct {
	RequestLine RequestLine
	//Headers     map[string]string
	//Body        []byte
	State parserState
}

var ERR_BAD_START_LINE error = fmt.Errorf("bad start line")
var ERR_INVALID_HTTP_REQUEST error = fmt.Errorf("invalid reqest format")
var ERR_INVALID_HTTTP_VERSION error = fmt.Errorf("http version not supported")
var ERR_PARSING_LINE error = fmt.Errorf("unable to parse http request line")
var SEPARATOR = []byte("\r\n")

func isUpperCase(word string) bool {
	for _, char := range word {
		if !unicode.IsUpper(char) {
			return false
		}
	}
	return true
}

func validHttpVersion(httpStr string) (bool, string) {
	var httpParts []string
	if strings.Index(httpStr, "/") != -1 {
		if httpParts = strings.Split(httpStr, "/"); httpParts[1] != "1.1" || httpParts[0] != "HTTP" {
			return false, httpParts[1]
		}
	} else {
		return false, ""
	}
	return true, httpParts[1]
}

func newRequest() *Request {
	return &Request{
		State: StateInit,
	}
}

func (r *Request) parse(data []byte) (int, error) {
	read := 0
outer:
	for {
		switch r.State {
		case StateError:
			return 0, ERR_BAD_START_LINE
		case StateInit:
			rl, rd, err := parseRequestLine(data[read:])
			if err != nil {
				return 0, err
			}

			if rd == 0 {
				break outer
			}
			r.RequestLine = *rl
			read += rd

			r.State = StateDone

		case StateDone:
			break outer
		}
	}
	return read, nil
}

func (r *Request) isDone() bool {
	return r.State == StateDone
}

func parseRequestLine(data []byte) (*RequestLine, int, error) {
	idx := bytes.Index(data, SEPARATOR)
	if idx == -1 {
		return nil, 0, nil
	}

	line := data[:idx]
	read := idx + len(SEPARATOR)

	var requestLine = &RequestLine{}
	if len(data) == 0 {
		return requestLine, 0, nil
	}

	headerParts := bytes.Split(line, []byte(" "))
	if len(headerParts) < 3 {
		return requestLine, 0, ERR_BAD_START_LINE
	}
	requestLine.RequestMethod = string(headerParts[0])
	requestLine.RequestTarget = string(headerParts[1])

	// validate request mehtod
	if !isUpperCase(requestLine.RequestMethod) {
		return requestLine, 0, ERR_INVALID_HTTP_REQUEST
	}

	// validate http version
	httpStatus, httpVersion := validHttpVersion(string(headerParts[2]))
	if !httpStatus {
		return requestLine, 0, ERR_INVALID_HTTTP_VERSION
	}

	requestLine.HttpVersion = httpVersion

	return requestLine, read, nil
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	var request = newRequest()
	buffer := make([]byte, 1024)
	bufIdx := 0
	for !request.isDone() {
		n, err := reader.Read(buffer[bufIdx:])
		if err != nil {
			return nil, err
		}

		bufIdx += n

		nBytesRead, err := request.parse(buffer[:bufIdx])
		if err != nil {
			return nil, err
		}

		// Storing next bytes to read in buffer
		copy(buffer, buffer[nBytesRead:bufIdx])

		bufIdx -= nBytesRead

	}

	return request, nil
}
