package api

import (
	"errors"
	"io"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	lua "github.com/yuin/gopher-lua"
)

func pipeConn(t *testing.T) (*LuaConn, net.Conn) {
	t.Helper()
	server, client := net.Pipe()
	t.Cleanup(func() {
		_ = server.Close()
		_ = client.Close()
	})
	return NewLuaConn(server, nil), client
}

func TestReadUntilRemainder(t *testing.T) {
	lc, client := pipeConn(t)
	go func() { _, _ = client.Write([]byte("one\ntwo\n")) }()

	a, err := lc.readUntil([]byte("\n"))
	require.NoError(t, err)
	assert.Equal(t, lua.LString("one\n"), a)

	b, err := lc.readUntil([]byte("\n"))
	require.NoError(t, err)
	assert.Equal(t, lua.LString("two\n"), b)
}

func TestReadUntilEOFPartial(t *testing.T) {
	lc, client := pipeConn(t)
	go func() { _, _ = client.Write([]byte("abc")) }()
	time.AfterFunc(100*time.Millisecond, func() { _ = client.Close() })

	v, err := lc.readUntil([]byte("\n"))
	require.NoError(t, err)
	assert.Equal(t, lua.LString("abc"), v) // unterminated text arrives as a partial line

	v, err = lc.readUntil([]byte("\n"))
	require.NoError(t, err)
	assert.Equal(t, lua.LNil, v) // nothing left
}

func TestReadExact(t *testing.T) {
	lc, client := pipeConn(t)
	go func() { _, _ = client.Write([]byte("hello")) }()

	buf, err := lc.readExact(5)
	require.NoError(t, err)
	assert.Equal(t, "hello", string(buf))
}

func TestReadExactShortRead(t *testing.T) {
	lc, client := pipeConn(t)
	go func() { _, _ = client.Write([]byte("ab")) }()
	time.AfterFunc(100*time.Millisecond, func() { _ = client.Close() })

	_, err := lc.readExact(5)
	require.Error(t, err)
	assert.Equal(t, "connection closed after 2 of 5 bytes", err.Error())
	assert.ErrorIs(t, err, io.EOF, "short reads unwrap to io.EOF")
}

func TestReadExactNothingArrived(t *testing.T) {
	lc, client := pipeConn(t)
	time.AfterFunc(100*time.Millisecond, func() { _ = client.Close() })

	_, err := lc.readExact(4)
	require.Error(t, err)
	assert.Equal(t, "connection closed after 0 of 4 bytes", err.Error())
}

func TestShortReadUnwrapsToEOF(t *testing.T) {
	err := &shortRead{got: 1, want: 9}
	assert.ErrorIs(t, err, io.EOF)
	assert.True(t, errors.Is(err, io.EOF))
}
