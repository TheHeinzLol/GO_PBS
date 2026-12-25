package request

import (
	"pbs.http/internal/request"
	"strings"
	"testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRequestLineParse(t *testing.T) {
	// Valid request
	r, err := request.RequestFromReader(strings.NewReader("GET / HTTP/1.1\r\nHost: localhost:8080\r\nHeaders: Content-Type: text/plain\r\nAccept: */*\r\n\r\n"))

	require.NoError(t, err)
	require.NotNil(t, r)
	assert.Equal(t, "GET", r.RequestLine.Method)
	assert.Equal(t, "/", r.RequestLine.RequestTarget)
	assert.Equal(t, "1.1", r.RequestLine.HttpVersion)
	
	// Valid request with path which is not root
	r, err = request.RequestFromReader(strings.NewReader("GET /teapot HTTP/1.1\r\nHost: localhost:8080\r\nHeaders: Content-Type: text/plain\r\nAccept: */*\r\n\r\n"))
	require.NoError(t, err)
	require.NotNil(t, r)
	assert.Equal(t, "GET", r.RequestLine.Method)
	assert.Equal(t, "/teapot", r.RequestLine.RequestTarget)
	assert.Equal(t, "1.1", r.RequestLine.HttpVersion)
	
	// invalid number of parts in request line
	_, err = request.RequestFromReader(strings.NewReader("/teapot HTTP/1.1\r\nHost: localhost:8080\r\nHeaders: Content-Type: text/plain\r\nAccept: */*\r\n\r\n"))
	require.Error(t, err)

}
