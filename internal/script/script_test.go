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

	lua "github.com/yuin/gopher-lua"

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

func roundTrip(t *testing.T, conn net.Conn, send, want string) {
	t.Helper()
	_, err := conn.Write([]byte(send))
	require.NoError(t, err)
	buf := make([]byte, len(want))
	_, err = io.ReadFull(conn, buf)
	require.NoError(t, err)
	assert.Equal(t, want, string(buf))
}

func TestSandbox(t *testing.T) {
	L := lua.NewState(lua.Options{SkipOpenLibs: true})
	defer L.Close()
	openLibs(L)

	for _, name := range []string{"io", "os", "dofile", "loadfile", "load", "loadstring",
		"require", "debug", "coroutine", "rawget", "rawset", "getfenv", "setfenv"} {
		assert.Equal(t, lua.LNil, L.GetGlobal(name), name)
	}
	for _, name := range []string{"string", "table", "math"} {
		assert.NotEqual(t, lua.LNil, L.GetGlobal(name), name)
	}
}

func TestNewLuaValidation(t *testing.T) {
	tests := []struct {
		name    string
		src     string
		wantErr string
	}{
		{name: "tcp entrypoint", src: "function handle(conn) end"},
		{name: "udp entrypoint", src: "function handle_packet(data, peer) end"},
		{name: "no entrypoint", src: "function other() end", wantErr: "defines neither handle(conn) nor handle_packet(data)"},
		{name: "syntax error", src: "function handle(conn) if end", wantErr: "compile lua script"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "handler.lua")
			require.NoError(t, os.WriteFile(path, []byte(tt.src), 0o644))
			_, err := NewLua(path, store.NewBudget(store.DefaultTotalLimit))
			if tt.wantErr != "" {
				require.ErrorContains(t, err, tt.wantErr)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestLuaHandlerTCP(t *testing.T) {
	h := newLuaHandler(t, `
function handle(conn)
    local line = conn:read_line()
    if not line then return end
    conn:write("echo: " .. line)
    local ok = pcall(function() conn:read(1048577) end)
    if ok then error("conn:read accepted an oversized request") end
end
	`)
	addr := freePort(t)
	errc := serveTCP(t, h, addr)
	conn := dialTCP(t, addr)
	roundTrip(t, conn, "ping\n", "echo: ping\n")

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

func TestRandomInt(t *testing.T) {
	L := lua.NewState(lua.Options{SkipOpenLibs: true})
	defer L.Close()
	openLibs(L)
	installRandom(L)

	err := L.DoString(`
		assert(random:int(5, 5) == 5, "fixed point")
		assert(random:int(-3, -3) == -3, "negative fixed point")
		for i = 1, 200 do
			local v = random:int(1, 10)
			assert(v >= 1 and v <= 10, "draw out of range")
		end
		local seen = {}
		for i = 1, 300 do seen[random:int(1, 4)] = true end
		assert(seen[1] and seen[2] and seen[3] and seen[4], "spread")
		assert(random:int(-5, 5) >= -5, "negative lower bound")
	`)
	assert.NoError(t, err)

	assert.Error(t, L.DoString("random:int(10, 1)"))
}

func TestRandomBytes(t *testing.T) {
	L := lua.NewState(lua.Options{SkipOpenLibs: true})
	defer L.Close()
	openLibs(L)
	installRandom(L)

	err := L.DoString(`
		assert(#random:bytes(0) == 0, "empty string")
		assert(#random:bytes(16) == 16, "length")
		assert(random:bytes(32) ~= random:bytes(32), "distinct draws")
	`)
	assert.NoError(t, err)

	assert.Error(t, L.DoString("random:bytes(-1)"))
	assert.Error(t, L.DoString("random:bytes(1048577)"))
}

func TestRandomUUID(t *testing.T) {
	L := lua.NewState(lua.Options{SkipOpenLibs: true})
	defer L.Close()
	openLibs(L)
	installRandom(L)

	err := L.DoString(`
		local id = random:uuid()
		assert(type(id) == "string", "returns a string")
		assert(id:match("^%x%x%x%x%x%x%x%x%-%x%x%x%x%-4%x%x%x%-[89ab]%x%x%x%-%x%x%x%x%x%x%x%x%x%x%x%x$"), "RFC 4122 v4 shape")
		assert(random:uuid() ~= random:uuid(), "distinct draws")
	`)
	assert.NoError(t, err)
}

func TestRandomInSandbox(t *testing.T) {
	L := lua.NewState(lua.Options{SkipOpenLibs: true})
	defer L.Close()
	openLibs(L)
	installRandom(L)

	assert.Equal(t, lua.LTTable, L.GetGlobal("random").Type())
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
