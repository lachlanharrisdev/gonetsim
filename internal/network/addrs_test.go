package network

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseAddr(t *testing.T) {
	for _, addr := range []string{":7777", "127.0.0.1:7777", "[::1]:7777"} {
		got, err := ParseAddr(addr)
		assert.NoError(t, err)
		assert.Equal(t, addr, got)
	}

	for _, addr := range []string{"", "no-port", ":too-high:7777"} {
		_, err := ParseAddr(addr)
		assert.Error(t, err, addr)
	}
}
