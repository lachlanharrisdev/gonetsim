package cmd

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func runCheckCmd(t *testing.T, args ...string) (string, error) {
	t.Helper()
	var buf bytes.Buffer
	c := &cobra.Command{Use: "check"}
	c.SetOut(&buf)
	err := runCheck(c, args)
	return buf.String(), err
}

func writeScript(t *testing.T, src string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "handler.lua")
	require.NoError(t, os.WriteFile(path, []byte(src), 0o644))
	return path
}

func TestCheck(t *testing.T) {
	tests := []struct {
		name     string
		src      string
		wantOK   string // expected OK line content, empty when expecting failure
		wantFail string // expected substring of the failed line
	}{
		{name: "tcp entrypoint", src: "function handle(conn) end", wantOK: "(handle)"},
		{name: "both entrypoints", src: "function handle(conn) end\nfunction handle_packet(data, peer) end", wantOK: "(handle, handle_packet)"},
		{name: "no entrypoint", src: "function other() end", wantFail: "defines neither handle(conn) nor handle_packet(data)"},
		{name: "syntax error", src: "function handle(conn) if end", wantFail: "syntax error"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := writeScript(t, tt.src)
			out, err := runCheckCmd(t, path)
			if tt.wantOK != "" {
				require.NoError(t, err)
				assert.True(t, strings.HasPrefix(out, "ok: "), out)
				assert.Contains(t, out, tt.wantOK)
				return
			}
			require.Error(t, err)
			assert.True(t, strings.HasPrefix(out, "failed: "), out)
			assert.Contains(t, out, tt.wantFail)
			assert.True(t, strings.HasSuffix(out, "1 of 1 scripts failed\n"), "summary must be the last stdout line")

			var result *ResultError
			assert.True(t, errors.As(err, &result), "check failures must be result errors")
		})
	}
}

func TestCheckMultiple(t *testing.T) {
	good := writeScript(t, "function handle(conn) end")
	bad := writeScript(t, "function handle(conn) if end")
	bad2 := writeScript(t, "function other() end")
	out, err := runCheckCmd(t, good, bad, bad2)

	assert.Contains(t, out, "ok: "+good+" (handle)")
	assert.Contains(t, out, "failed: ")
	assert.Contains(t, out, "2 of 3 scripts failed")

	var result *ResultError
	require.True(t, errors.As(err, &result))
	assert.Equal(t, "2 of 3 scripts failed", result.Error())
}

func TestCheckNoPaths(t *testing.T) {
	_, err := runCheckCmd(t)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no script path provided")

	var usage *UsageError
	assert.True(t, errors.As(err, &usage), "missing arguments are usage errors")
}

func TestFlagErrorsAreUsageErrors(t *testing.T) {
	err := rootCmd.FlagErrorFunc()(nil, errors.New("unknown flag: --nope"))
	var usage *UsageError
	assert.True(t, errors.As(err, &usage))
}

func TestRunSpecErrorsAreUsageErrors(t *testing.T) {
	err := runTargets(&cobra.Command{Use: "gonetsim"}, []string{"bad"})
	var usage *UsageError
	assert.True(t, errors.As(err, &usage))
}
