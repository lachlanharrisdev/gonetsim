package api

import (
	"bytes"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
)

func capturedLog(t *testing.T) (*slog.Logger, *bytes.Buffer) {
	t.Helper()
	var buf bytes.Buffer
	opts := &slog.HandlerOptions{Level: slog.LevelDebug}
	logger := slog.New(slog.NewTextHandler(&buf, opts))
	return logger, &buf
}

func TestLogLevels(t *testing.T) {
	logger, buf := capturedLog(t)
	L := newTestState(t)
	installLog(L, Env{Logger: logger})

	err := L.DoString(`
		log:debug("d", 1)
		log:info("i", 2)
		log:warn("w", 3)
		log:error("e", 4)
	`)
	assert.NoError(t, err)

	out := buf.String()
	assert.Contains(t, out, `level=DEBUG msg="d 1"`)
	assert.Contains(t, out, `level=INFO msg="i 2"`)
	assert.Contains(t, out, `level=WARN msg="w 3"`)
	assert.Contains(t, out, `level=ERROR msg="e 4"`)
}

func TestLogSkipsReceiver(t *testing.T) {
	logger, buf := capturedLog(t)
	L := newTestState(t)
	installLog(L, Env{Logger: logger})

	err := L.DoString(`log:info("hello", "world")`)
	assert.NoError(t, err)
	assert.Contains(t, buf.String(), `msg="hello world"`)
	assert.NotContains(t, buf.String(), `msg=" hello`)

	buf.Reset()
	err = L.DoString(`print("plain", 1)`)
	assert.NoError(t, err)
	assert.Contains(t, buf.String(), `msg="plain 1"`)
}
