package ui

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIntro(t *testing.T) {
	intro := Intro("1.2.3")
	assert.Regexp(t, `^Starting GoNetSim 1\.2\.3 \( https://gonetsim\.lachlanharris\.au \) at \d{4}-\d{2}-\d{2} \d{2}:\d{2} [A-Z]{3,4}$`, intro)
}

func TestRenderError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want []string // expected lines
	}{
		{
			name: "plain error",
			err:  errors.New("capture failed"),
			want: []string{"gonetsim: capture failed"},
		},
		{
			name: "wrapped chain",
			err: fmt.Errorf("listener \"irc\" handler: %w",
				fmt.Errorf("read lua script: %w",
					errors.New("open handlers/irc.lua: no such file or directory"))),
			want: []string{
				"gonetsim: listener \"irc\" handler",
				"  read lua script",
				"  open handlers/irc.lua: no such file or directory",
			},
		},
		{
			name: "transparent wrapper",
			err:  &transparent{errors.New("same message")},
			want: []string{"gonetsim: same message"},
		},
		{
			name: "trailing newline",
			err:  errors.New("lua diagnostic\n"),
			want: []string{"gonetsim: lua diagnostic"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := RenderError(tt.err)
			assert.Equal(t, strings.Join(tt.want, "\n")+"\n", got)
		})
	}
}

type transparent struct{ inner error }

func (t *transparent) Error() string { return t.inner.Error() }

func (t *transparent) Unwrap() error { return t.inner }

func TestResultLines(t *testing.T) {
	assert.Equal(t, "ok: handlers/x.lua (handle)", OKLine("handlers/x.lua (handle)"))
	assert.Equal(t, "failed: bad thing", FailLine("bad thing"))

	_, err := time.Parse("2006-01-02 15:04 MST", strings.TrimPrefix(Intro("dev"), "Starting GoNetSim dev ( https://gonetsim.lachlanharris.au ) at "))
	require.NoError(t, err, "intro timestamp must be parseable")
}
