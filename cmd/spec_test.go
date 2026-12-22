package cmd

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseSpec(t *testing.T) {
	tests := []struct {
		arg         string
		name        string // expected display name
		handlerSpec string
		network     string
		addr        string
		wantErr     string
	}{
		{arg: "echo@:7777", name: "echo", handlerSpec: "builtin:echo", network: "tcp", addr: ":7777"},
		{arg: "sink@:9999/udp", name: "sink", handlerSpec: "builtin:sink", network: "udp", addr: ":9999"},
		{arg: "builtin:echo@0.0.0.0:7777", name: "echo", handlerSpec: "builtin:echo", network: "tcp", addr: "0.0.0.0:7777"},
		{arg: "lua:handlers/irc.lua@:6667", name: "irc", handlerSpec: "lua:handlers/irc.lua", network: "tcp", addr: ":6667"},
		{arg: "handlers/irc.lua@:6667", name: "irc", handlerSpec: "lua:handlers/irc.lua", network: "tcp", addr: ":6667"},

		{arg: "echo", wantErr: "invalid listener spec"},
		{arg: "@:7777", wantErr: "invalid listener spec"},
		{arg: "echo@", wantErr: "invalid listener spec"},
		{arg: "echo@:7777/sctp", wantErr: "must be /tcp or /udp"},
		{arg: "echo@:nope", wantErr: "invalid listen address"},
		{arg: "grpc:echo@:7777", wantErr: "unknown handler scheme"},
		{arg: "lua:@:7777", wantErr: "empty lua script"},
		{arg: "builtin:@:7777", wantErr: "empty builtin handler"},
	}
	for _, tt := range tests {
		t.Run(tt.arg, func(t *testing.T) {
			got, err := parseSpec(tt.arg)
			if tt.wantErr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.name, got.name)
			assert.Equal(t, tt.handlerSpec, got.handlerSpec)
			assert.Equal(t, tt.network, got.network)
			assert.Equal(t, tt.addr, got.addr)
		})
	}
}

func TestParseSpecs(t *testing.T) {
	specs, err := parseSpecs([]string{"echo@:7777", "sink@:9999/udp"})
	require.NoError(t, err)
	require.Len(t, specs, 2)
	assert.Equal(t, "echo", specs[0].name)

	specs, err = parseSpecs([]string{"echo@:7777", "bad"})
	assert.Error(t, err)
	assert.Nil(t, specs)
}
