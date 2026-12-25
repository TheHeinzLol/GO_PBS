package request

import (
	"io"
	"pbs.http/internal/request"
	"testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type chunkReader struct {
	data string
	numBytesPerRead int
	pos int
}

func (cr *chunkReader) Read(p []byte) (n int, err error) {
	
	if cr.pos >= len(cr.data) {
		return 0, io.EOF
	}
	
	endIndex := min(cr.pos + cr.numBytesPerRead, len(cr.data))

	// how is n int?
	n = copy(p, cr.data[cr.pos:endIndex])
	cr.pos += n
	if n > cr.numBytesPerRead {
		n = cr.numBytesPerRead
		cr.pos -= n - cr.numBytesPerRead
	}
	return n, nil
}

func TestRequestLineParse(t *testing.T) {
	reader := &chunkReader {
		data: "GET / HTTP/1.1\r\nHost: localhost:8080\r\nHeaders: Content-Type: text/plain\r\nAccept: */*\r\n\r\n",
		numBytesPerRead: 3,
	}

	// Valid request
	r, err := request.RequestFromReader(reader)
	require.NoError(t, err)
	require.NotNil(t, r)
	assert.Equal(t, "GET", r.RequestLine.Method)
	assert.Equal(t, "/", r.RequestLine.RequestTarget)
	assert.Equal(t, "1.1", r.RequestLine.HttpVersion)
	
	reader = &chunkReader {
		data: "GET /teapot HTTP/1.1\r\nHost: localhost:8080\r\nHeaders: Content-Type: text/plain\r\nAccept: */*\r\n\r\n",
		numBytesPerRead: 1,
	}
	// Valid request with path which is not root
	r, err = request.RequestFromReader(reader)
	require.NoError(t, err)
	require.NotNil(t, r)
	assert.Equal(t, "GET", r.RequestLine.Method)
	assert.Equal(t, "/teapot", r.RequestLine.RequestTarget)
	assert.Equal(t, "1.1", r.RequestLine.HttpVersion)
	
	// invalid number of parts in request line
	
	reader = &chunkReader {
		data: "/teapot HTTP/1.1\r\nHost: localhost:8080\r\nHeaders: Content-Type: text/plain\r\nAccept: */*\r\n\r\n",
		numBytesPerRead: 3,
	}
	_, err = request.RequestFromReader(reader)
	require.Error(t, err)

}
