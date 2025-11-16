package request

import (
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type chunkReader struct {
	data            string
	numBytesPerRead int
	pos             int
}

func (cr *chunkReader) Read(p []byte) (n int, err error) {
	if cr.pos >= len(cr.data) {
		return 0, io.EOF
	}

	endIndex := cr.pos + cr.numBytesPerRead
	if endIndex > len(cr.data) {
		endIndex = len(cr.data)
	}

	n = copy(p, cr.data[cr.pos:endIndex])
	cr.pos = cr.pos + n
	/*if n > cr.numBytesPerRead {
		n = cr.numBytesPerRead
		cr.pos -= n - cr.numBytesPerRead
	}*/

	return n, nil
}

func TestRequestLineParse(t *testing.T) {
	//r, err := RequestFromReader(strings.NewReader("POST /abcdnefgh HTTP/1.1\r\nHost: localhost:42069\r\nUser-Agent: curl/7.68.0\r\nAccept: */*\r\nContent-Type:application/json\r\nContent-Length: 17\r\n\r\n{\"name\":\"hitesh\"}"))
	reader := &chunkReader{
		data:            "POST /abcdnefgh HTTP/1.1\r\nHost: localhost:42069\r\nUser-Agent: curl/7.68.0\r\nAccept: */*\r\nContent-Type:application/json\r\nContent-Length: 17\r\n\r\n{\"name\":\"hitesh\"}",
		numBytesPerRead: 5,
	}
	r, err := RequestFromReader(reader)
	require.NoError(t, err)
	require.NotNil(t, r)
	assert.Equal(t, "POST", r.RequestLine.RequestMethod)
	assert.Equal(t, "/abcdnefgh", r.RequestLine.RequestTarget)
	assert.Equal(t, "1.1", r.RequestLine.HttpVersion)

	//r, err = RequestFromReader(strings.NewReader("GET / HTTP/1.1\r\nHost: localhost:42069\r\nUser-Agent: curl/7.68.0\r\nAccept: */*\r\nContent-Type:application/json\r\nContent-Length: 17\r\n\r\n"))
	reader = &chunkReader{
		data:            "GET / HTTP/1.1\r\nHost: localhost:42069\r\nUser-Agent: curl/7.68.0\r\nAccept: */*\r\nContent-Type:application/json\r\nContent-Length: 17\r\n\r\n",
		numBytesPerRead: 3,
	}
	r, err = RequestFromReader(reader)
	require.NoError(t, err)
	require.NotNil(t, r)
	assert.Equal(t, "GET", r.RequestLine.RequestMethod)
	assert.Equal(t, "/", r.RequestLine.RequestTarget)
	assert.Equal(t, "1.1", r.RequestLine.HttpVersion)

	//r, err = RequestFromReader(strings.NewReader("/coffee HTTP/1.1\r\nHost: localhost:42069\r\nUser-Agent: curl/7.68.0\r\nAccept: */*\r\nContent-Type:application/json\r\nContent-Length: 17\r\n\r\n"))
	reader = &chunkReader{
		data:            "/coffee HTTP/1.1\r\nHost: localhost:42069\r\nUser-Agent: curl/7.68.0\r\nAccept: */*\r\nContent-Type:application/json\r\nContent-Length: 17\r\n\r\n",
		numBytesPerRead: 2,
	}
	_, err = RequestFromReader(reader)
	require.Error(t, err)
}
