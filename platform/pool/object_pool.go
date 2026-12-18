package pool

import (
	"bytes"
	"encoding/json"
	"strings"
	"sync"

	"github.com/golang-jwt/jwt/v5"
)

var (
	// For response body buffering
	bytesBufferPool = sync.Pool{
		New: func() interface{} { return new(bytes.Buffer) },
	}

	// For query string building
	stringBuilderPool = sync.Pool{
		New: func() interface{} { return new(strings.Builder) },
	}

	// For JWT claims
	claimsPool = sync.Pool{
		New: func() interface{} { return &jwt.RegisteredClaims{} },
	}
)

func GetBytesBuffer() *bytes.Buffer {
	buf := bytesBufferPool.Get().(*bytes.Buffer)
	buf.Reset()
	return buf
}

func PutBytesBuffer(buf *bytes.Buffer) {
	bytesBufferPool.Put(buf)
}

func GetStringBuilder() *strings.Builder {
	sb := stringBuilderPool.Get().(*strings.Builder)
	sb.Reset()
	return sb
}

func PutStringBuilder(sb *strings.Builder) {
	stringBuilderPool.Put(sb)
}

func GetJSONEncoder() *json.Encoder {
	buf := GetBytesBuffer()
	return json.NewEncoder(buf)
}