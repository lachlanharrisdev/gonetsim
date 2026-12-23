package script

import (
	"context"
	"io"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lachlanharrisdev/gonetsim/internal/network"
	"github.com/lachlanharrisdev/gonetsim/internal/pcap"
	"github.com/lachlanharrisdev/gonetsim/internal/store"
)

func testEnv() Env {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return Env{Logger: logger, Global: store.NewStore(nil)}
}

func newLuaHandler(t *testing.T, src string) *LuaHandler {
	t.Helper()
	path := filepath.Join(t.TempDir(), "handler.lua")
	require.NoError(t, os.WriteFile(path, []byte(src), 0o644))
	h, err := NewLua(path, store.NewBudget(store.DefaultTotalLimit))
	require.NoError(t, err)
	return h
}

func freePort(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer func() { _ = ln.Close() }()
	return ln.Addr().String()
}

func serveTCP(t *testing.T, h *LuaHandler, addr string) <-chan error {
	t.Helper()
	errc := make(chan error, 1)
	env := testEnv()
	go func() {
		err := network.ServeTCP(context.Background(), "test", addr, nil, nil, 0, env.Logger,
			func(_ context.Context, conn net.Conn, _ *pcap.Session) error {
				err := h.ServeTCP(context.Background(), conn, env)
				errc <- err
				return err
			})
		if err != nil {
			t.Logf("network.ServeTCP: %v", err)
		}
	}()
	return errc
}

// dialTCP connects to addr, retrying until the listener is up.
func dialTCP(t *testing.T, addr string) net.Conn {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		conn, err := net.Dial("tcp", addr)
		if err == nil {
			t.Cleanup(func() { _ = conn.Close() })
			require.NoError(t, conn.SetReadDeadline(time.Now().Add(5*time.Second)))
			return conn
		}
		if time.Now().After(deadline) {
			t.Fatalf("dial %s: %v", addr, err)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// roundTrip sends a line and reads the reply.
func roundTrip(t *testing.T, conn net.Conn, send, want string) {
	t.Helper()
	_, err := conn.Write([]byte(send))
	require.NoError(t, err)
	buf := make([]byte, len(want))
	_, err = io.ReadFull(conn, buf)
	require.NoError(t, err)
	assert.Equal(t, want, string(buf))
}

func TestLuaHandlerTCP(t *testing.T) {
	h := newLuaHandler(t, `
function handle(conn)
    local line = conn:read_line()
    if not line then return end
    conn:write("echo: " .. line)

    -- the 1 MiB read cap must apply to conn:read too.
    local ok = pcall(function() conn:read(1048577) end)
    if ok then error("conn:read accepted an oversized request") end
end
	`)
	addr := freePort(t)
	errc := serveTCP(t, h, addr)
	conn := dialTCP(t, addr)
	roundTrip(t, conn, "ping\n", "echo: ping\n")

	// the handler closes cleanly once the client closes.
	assert.NoError(t, conn.SetReadDeadline(time.Now().Add(5*time.Second)))
	_ = conn.Close()
	select {
	case err := <-errc:
		require.NoError(t, err)
	case <-time.After(5 * time.Second):
		t.Fatal("handler did not return")
	}
}

func TestLuaHandlerStore(t *testing.T) {
	// the handler store outlives connections; the conn store does not.
	h := newLuaHandler(t, `
function handle(conn)
    local n = tonumber(handler:get("visits") or "0") + 1
    handler:set("visits", tostring(n))
    conn:write("n=" .. n .. "\n")
end
	`)
	addr := freePort(t)
	errc := serveTCP(t, h, addr)
	roundTrip(t, dialTCP(t, addr), "\n", "n=1\n")
	roundTrip(t, dialTCP(t, addr), "\n", "n=2\n")
	assert.NoError(t, <-errc)
}

func TestLuaHandlerUDP(t *testing.T) {
	h := newLuaHandler(t, `
function handle_packet(data, peer)
    log:info("packet from", peer.ip, peer.port)
    return "pong:" .. data
end
	`)
	addr := freePort(t)
	env := testEnv()
	go func() {
		err := network.ServeUDP(context.Background(), "test", addr, nil, 0, env.Logger,
			func(_ context.Context, data []byte, from net.Addr, _ *pcap.Session) ([]byte, error) {
				return h.ServeUDP(context.Background(), data, from, env)
			})
		if err != nil {
			t.Logf("network.ServeUDP: %v", err)
		}
	}()

	// the listener may not be up yet, so retry the round trip briefly.
	var got string
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		conn, err := net.Dial("udp", addr)
		require.NoError(t, err)
		require.NoError(t, conn.SetReadDeadline(time.Now().Add(100*time.Millisecond)))
		_, err = conn.Write([]byte("ping"))
		require.NoError(t, err)
		buf := make([]byte, 64)
		n, readErr := conn.Read(buf)
		_ = conn.Close()
		if readErr == nil {
			got = string(buf[:n])
			break
		}
	}
	assert.Equal(t, "pong:ping", got)
}

func TestBuiltinEcho(t *testing.T) {
	h, err := New("builtin:echo", t.TempDir(), store.NewBudget(store.DefaultTotalLimit))
	require.NoError(t, err)
	addr := freePort(t)
	env := testEnv()
	go func() {
		err := network.ServeTCP(context.Background(), "test", addr, nil, nil, 0, env.Logger,
			func(_ context.Context, conn net.Conn, _ *pcap.Session) error {
				return h.ServeTCP(context.Background(), conn, env)
			})
		if err != nil {
			t.Logf("network.ServeTCP: %v", err)
		}
	}()
	conn := dialTCP(t, addr)
	roundTrip(t, conn, "hello", "hello")
}

func TestNewUnknownBuiltin(t *testing.T) {
	_, err := New("builtin:nope", t.TempDir(), nil)
	assert.ErrorContains(t, err, "unknown builtin handler")
}

func TestRandomUsableFromHandler(t *testing.T) {
	h := newLuaHandler(t, `
		function handle(conn)
			conn:write(random:uuid())
		end
	`)
	addr := freePort(t)
	serveTCP(t, h, addr)
	conn := dialTCP(t, addr)

	buf := make([]byte, 36)
	_, err := io.ReadFull(conn, buf)
	require.NoError(t, err)
	assert.Regexp(t, `^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`, string(buf))
}

func TestReadUntilKeepsRemainder(t *testing.T) {
	h := newLuaHandler(t, `
function handle(conn)
    local a = conn:read_until("\n")
    if not a then return end
    local b = conn:read_until("\n")
    conn:write(a .. "|" .. (b or "nil"))
end
	`)
	addr := freePort(t)
	serveTCP(t, h, addr)
	roundTrip(t, dialTCP(t, addr), "one\ntwo\n", "one\n|two\n")
}

func TestReadExact(t *testing.T) {
	h := newLuaHandler(t, `
function handle(conn)
    local n = tonumber(conn:read_line())
    if not n then return end
    local data = conn:read_exact(n)
    if not data then return end
    conn:write("got:" .. data)
end
	`)
	addr := freePort(t)
	serveTCP(t, h, addr)
	roundTrip(t, dialTCP(t, addr), "5\nhello", "got:hello")
}

func TestReadExactShortRead(t *testing.T) {
	h := newLuaHandler(t, `
function handle(conn)
    local data, err = conn:read_exact(10)
    if not data then
        conn:write("short:" .. err)
    end
end
	`)
	addr := freePort(t)
	serveTCP(t, h, addr)
	conn := dialTCP(t, addr)

	_, err := conn.Write([]byte("abc"))
	require.NoError(t, err)
	require.NoError(t, conn.(*net.TCPConn).CloseWrite())

	want := "short:connection closed after 3 of 10 bytes"
	buf := make([]byte, len(want))
	_, err = io.ReadFull(conn, buf)
	require.NoError(t, err)
	assert.Equal(t, want, string(buf))
}
