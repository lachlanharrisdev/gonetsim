package api

import (
	"bufio"
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"strings"

	lua "github.com/yuin/gopher-lua"
)

// caps every conn read (read, read_line, read_until) at 1 MiB
const maxReadLen = 1 << 20

type tlsState interface {
	ConnectionState() tls.ConnectionState
	HandshakeContext(ctx context.Context) error
}

type LuaConn struct {
	net.Conn
	br     *bufio.Reader
	logger *slog.Logger
}

func NewLuaConn(conn net.Conn, logger *slog.Logger) *LuaConn {
	return &LuaConn{Conn: conn, br: bufio.NewReader(conn), logger: logger}
}

func (lc *LuaConn) tls() tlsState {
	tc, _ := lc.Conn.(tlsState)
	return tc
}

func (lc *LuaConn) handshake(ctx context.Context) (tls.ConnectionState, bool) {
	tc := lc.tls()
	if tc == nil {
		return tls.ConnectionState{}, false
	}
	if !tc.ConnectionState().HandshakeComplete {
		if err := tc.HandshakeContext(ctx); err != nil && lc.logger != nil {
			lc.logger.Info("TLS handshake failed: " + err.Error())
		}
	}
	st := tc.ConnectionState()
	if st.Version == 0 {
		return tls.ConnectionState{}, false
	}
	return st, true
}

func (lc *LuaConn) read(n int) (lua.LValue, error) {
	buf := make([]byte, n)
	nr, err := lc.br.Read(buf)
	if nr > 0 {
		return lua.LString(buf[:nr]), nil
	}
	if errors.Is(err, io.EOF) {
		return lua.LNil, nil
	}
	return nil, err
}

func (lc *LuaConn) readLine() (lua.LValue, error) {
	var sb strings.Builder
	for {
		chunk, err := lc.br.ReadSlice('\n')
		sb.Write(chunk)
		if err == nil {
			return lua.LString(sb.String()), nil
		}
		if errors.Is(err, bufio.ErrBufferFull) {
			if sb.Len() > maxReadLen {
				return nil, fmt.Errorf("line exceeds %d bytes", maxReadLen)
			}
			continue
		}
		if errors.Is(err, io.EOF) {
			return eofValue(sb.String()), nil
		}
		return nil, err
	}
}

func (lc *LuaConn) readUntil(delim []byte) (lua.LValue, error) {
	var buf []byte
	for {
		if bytes.HasSuffix(buf, delim) {
			return lua.LString(buf), nil
		}
		if len(buf) > maxReadLen {
			return nil, fmt.Errorf("read exceeds %d bytes", maxReadLen)
		}
		b, err := lc.br.ReadByte()
		if err != nil {
			if errors.Is(err, io.EOF) {
				return eofValue(string(buf)), nil
			}
			return nil, err
		}
		buf = append(buf, b)
	}
}

type shortRead struct {
	got, want int
}

func (e *shortRead) Error() string {
	return fmt.Sprintf("connection closed after %d of %d bytes", e.got, e.want)
}

func (e *shortRead) Unwrap() error { return io.EOF }

func (lc *LuaConn) readExact(n int) ([]byte, error) {
	buf := make([]byte, n)
	got := 0
	for got < n {
		m, err := lc.br.Read(buf[got:])
		got += m
		if err != nil {
			if errors.Is(err, io.EOF) {
				return buf[:got], &shortRead{got: got, want: n}
			}
			return nil, err
		}
	}
	return buf, nil
}

func eofValue(s string) lua.LValue {
	if s != "" {
		return lua.LString(s)
	}
	return lua.LNil
}
