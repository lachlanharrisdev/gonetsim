package script

import (
	"context"
	"io"
	"net"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	lua "github.com/yuin/gopher-lua"

	"github.com/lachlanharrisdev/gonetsim/internal/network"
	"github.com/lachlanharrisdev/gonetsim/internal/pcap"
)

func TestConfigViewDefaultDeny(t *testing.T) {
	raw := map[string]string{"addr": ":6667", "timeout": "30s", "api_token": "x"}

	assert.Empty(t, NewConfigView(raw, nil))
	assert.Equal(t, ConfigView{"addr": ":6667"}, NewConfigView(raw, []string{"addr"}))
}

func TestConfigViewCredentialBackstop(t *testing.T) {
	raw := map[string]string{"api_token": "x", "tls_key": "k", "password": "p", "addr": ":1"}
	view := NewConfigView(raw, []string{"api_token", "tls_key", "password", "addr"})
	assert.Equal(t, ConfigView{"addr": ":1"}, view)
}

func TestConfigViewTrimsAllowlist(t *testing.T) {
	view := NewConfigView(map[string]string{"addr": ":1"}, []string{" addr ", ""})
	assert.Equal(t, ConfigView{"addr": ":1"}, view)
}

func TestConfigGetAndKeys(t *testing.T) {
	L := lua.NewState(lua.Options{SkipOpenLibs: true})
	defer L.Close()
	openLibs(L)
	installConfig(L, ConfigView{"addr": ":6667", "timeout": "30s"})

	assert.Equal(t, lua.LTTable, L.GetGlobal("config").Type())
	require.NoError(t, L.DoString(`
		assert(config:get("addr") == ":6667")
		assert(config:get("timeout") == "30s")
		assert(config:get("missing") == nil)
		local keys = config:keys()
		assert(#keys == 2 and keys[1] == "addr" and keys[2] == "timeout")
	`))
}

func TestConfigNilViewIsInert(t *testing.T) {
	L := lua.NewState(lua.Options{SkipOpenLibs: true})
	defer L.Close()
	openLibs(L)
	installConfig(L, nil)

	require.NoError(t, L.DoString(`
		assert(config:get("addr") == nil)
		assert(#config:keys() == 0)
	`))
}

func TestConfigInSandbox(t *testing.T) {
	L := lua.NewState(lua.Options{SkipOpenLibs: true})
	defer L.Close()
	openLibs(L)
	installConfig(L, ConfigView{"addr": ":6667"})

	assert.Equal(t, lua.LTTable, L.GetGlobal("config").Type())
}

func TestConfigUsableFromHandler(t *testing.T) {
	h := newLuaHandler(t, `
		function handle(conn)
			conn:write(config:get("addr") or "none")
		end
	`)
	addr := freePort(t)
	env := testEnv()
	env.Config = ConfigView{"addr": addr}

	errc := make(chan error, 1)
	go func() {
		_ = network.ServeTCP(context.Background(), "test", addr, nil, nil, 0, env.Logger,
			func(_ context.Context, conn net.Conn, _ *pcap.Session) error {
				err := h.ServeTCP(context.Background(), conn, env)
				errc <- err
				return err
			})
	}()

	conn := dialTCP(t, addr)
	buf := make([]byte, len(addr))
	_, err := io.ReadFull(conn, buf)
	require.NoError(t, err)
	assert.Equal(t, addr, string(buf))
}
