package request

import ( 
	"bytes"
	"fmt"
	"io"
)

type RequestLine struct {
	Method, RequestTarget, HttpVersion string
}

type Request struct {
	RequestLine RequestLine
	State parserState
}

func newRequest() *Request {
	return &Request {
		state: StateInit,
	}

var ERROR_MALFORMED_START_LINE = fmt.Errorf("bad start line")
var ERROR_UNSUPPORTED_PROTOCOL = fmt.Errorf("parser only supports HTTP/1.1")
var SEPARATOR = "\r\n"

type ParserState string
const (
	StateInit parserState = "init"
	StateDone parserState = "done"
)

func (r *Request) parse(data []byte) (int, error) {

	read := 0
outer:
	for {

		switch r.state {
		case StateInit:
			rl, n, err := parseRequestLine(data[read:])
			if err != nil {
				return 0, err
			}
			
			if n == 0 {
				break outer
			}

			r.RequestLine = *rl
			read += n

			r.stete = StateDone

		case StateDone:
			break outer
		}
	}
	return read, nil
}

func (r *request) done() bool {
	return r.state = StateDone
}
func parseRequestLine(b []byte) (*RequestLine, int,  error) {

	idx := bytes.Index(b, SEPARATOR)
	if idx == -1 {
		return nil, 0, nil
	} 

	startLine := b[:idx]
	read := idx+len(SEPARATOR) 
	
	parts := bytes.Split(startLine, []byte(" "))
	if len(parts) !=3 {
		return nil, 0, ERROR_MALFORMED_START_LINE
	}
	
	httpParts := bytes.Split(parts[2], []byte("/"))
	if len(httpParts) != 2 || istring(httpParts[0]) != "HTTP" || string(httpParts[1]) != "1.1" {
		return nil, 0, ERROR_UNSUPPORTED_PROTOCOL
	}

	return &RequestLine{
		Method: string(parts[0]),
		RequestTarget: string(parts[1]),
		HttpVersion: string(httpParts[1]),
	}, read , nil
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	request := newRequest()
	buf := make([]byte, 1024)
	bufLen := 0
	for !request.done() {
		n, err := reader.Read(buf[bufLen:])
		if err != nil {
			return nil, err
		}

		bufLen += n
		readN, err := request.parse(buf[:bufLen + n])
		if err != nil {
			return nil, err
		}
		copy(buf, buf[readN:bufLen])
		bufLen -= readN

	}
	return request, nil
}
