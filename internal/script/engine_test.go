package script

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	lua "github.com/yuin/gopher-lua"

	"github.com/lachlanharrisdev/gonetsim/internal/store"
)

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
