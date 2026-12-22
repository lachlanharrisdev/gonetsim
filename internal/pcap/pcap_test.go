package pcap

import (
	"encoding/binary"
	"net/netip"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func mustAddrPort(t *testing.T, s string) netip.AddrPort {
	t.Helper()
	ap, err := netip.ParseAddrPort(s)
	require.NoError(t, err)
	return ap
}

func writeSession(t *testing.T, r *Run, iface int, comment string) {
	t.Helper()
	ses, err := r.NewSession("tcp", mustAddrPort(t, "127.0.0.1:9999"), mustAddrPort(t, "127.0.0.1:44444"), iface)
	require.NoError(t, err)
	require.NotNil(t, ses)

	require.NoError(t, ses.Write([]byte("hello"), true))
	ses.Comment(comment)
	require.NoError(t, ses.Write([]byte("hi there"), false))
	require.NoError(t, ses.Close())
	require.NoError(t, r.Close())
}

func TestNewRun(t *testing.T) {
	path := filepath.Join(t.TempDir(), "case.pcapng")
	r, err := NewRun(path, `{"version":"test"}`)
	require.NoError(t, err)
	require.Equal(t, path, r.Path())

	iface, err := r.NewInterface("test tcp")
	require.NoError(t, err)
	assert.Equal(t, 0, iface)

	writeSession(t, r, iface, "flagged")

	packets, first, last := r.Stats()
	// SYN, SYN-ACK, request, reply, FIN, FIN-ACK
	assert.Equal(t, uint64(6), packets)
	assert.False(t, first.IsZero())
	assert.False(t, last.IsZero())
}

func TestCaptureFileIsValidPcapng(t *testing.T) {
	path := filepath.Join(t.TempDir(), "case.pcapng")
	r, err := NewRun(path)
	require.NoError(t, err)
	iface, err := r.NewInterface("test")
	require.NoError(t, err)
	writeSession(t, r, iface, "note")

	data, err := os.ReadFile(path)
	require.NoError(t, err)

	require.Greater(t, len(data), 28)
	assert.Equal(t, uint32(0x0A0D0D0A), binary.LittleEndian.Uint32(data[0:4]))
	assert.Equal(t, uint32(0x1A2B3C4D), binary.LittleEndian.Uint32(data[8:12]))

	total := uint64(len(data))
	off := uint64(0)
	blocks := 0
	for off < total {
		require.LessOrEqual(t, off+4, total)
		length := uint64(binary.LittleEndian.Uint32(data[off+4 : off+8]))
		require.GreaterOrEqual(t, length, uint64(4))
		off += length
		blocks++
	}
	assert.Equal(t, total, off, "block lengths must tile the file exactly")
	assert.Positive(t, blocks)
}

func TestDefaultPath(t *testing.T) {
	dir := t.TempDir()

	want := filepath.Join(dir, "sub", "case.pcapng")
	got, err := DefaultPath(want)
	require.NoError(t, err)
	assert.Equal(t, want, got)
	_, err = os.Stat(filepath.Join(dir, "sub"))
	assert.NoError(t, err)

	got, err = DefaultPath("")
	require.NoError(t, err)
	assert.Regexp(t, `^\d{8}-\d{6}-[0-9a-f]{4}\.pcapng$`, got)
}
