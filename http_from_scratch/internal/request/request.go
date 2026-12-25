package request

import ( 
	"fmt"
	"io"
	"strings"
)

type RequestLine struct {
	Method, RequestTarget, HttpVersion string
}

type Request struct {
	RequestLine RequestLine
}

var ERROR_MALFORMED_START_LINE = fmt.Errorf("bad start line")
var ERROR_UNSUPPORTED_PROTOCOL = fmt.Errorf("parser only supports HTTP/1.1")
var SEPARATOR = "\r\n"

func parseRequestLine(b string) (*RequestLine, string,  error) {
	idx := strings.Index(b, SEPARATOR)
	
	if idx == -1 {
		return nil, b, nil
	}
	startLine := b[:idx]
	restOfMsg := b[idx+len(SEPARATOR):]
	
	parts := strings.Split(startLine, " ")
	if len(parts) !=3 {
		return nil, b, ERROR_MALFORMED_START_LINE
	}
	
	httpParts := strings.Split(parts[2], "/")
	if len(httpParts) != 2 || httpParts[0] != "HTTP" || httpParts[1] != "1.1" {
		return nil, b, ERROR_UNSUPPORTED_PROTOCOL
	}

	return &RequestLine{
		Method: parts[0],
		RequestTarget: parts[1],
		HttpVersion: httpParts[1],
	}, restOfMsg, nil
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, err
	}

	str := string(data)

	rl, _, err := parseRequestLine(str)
	if err != nil {
		return nil, err
	}

	return &Request{
		RequestLine: *rl,
	}, nil
}
