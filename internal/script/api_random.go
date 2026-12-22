package script

import (
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"math"

	lua "github.com/yuin/gopher-lua"
)

// maxRandomBytes caps random:bytes at the same 1 MiB limit that caps every
// conn read, so a script cannot allocate an unbounded string through the
// randomness API.
const maxRandomBytes = 1 << 20

// installRandom registers the random table (random:int/bytes/uuid). Every
// draw comes from the host CSPRNG rather than a seeded math/rand source: the
// sandbox deliberately exposes no other unpredictability, and a PRNG seeded
// at process start would let one handler predict another's tokens, nonces or
// salts.
func installRandom(L *lua.LState) {
	t := L.NewTable()

	L.SetField(t, "int", L.NewFunction(func(L *lua.LState) int {
		lo, hi := L.CheckInt64(2), L.CheckInt64(3)
		if lo > hi {
			L.RaiseError("random:int: min must not exceed max")
		}
		n, err := randInt(lo, hi)
		if err != nil {
			L.RaiseError("random:int: %v", err)
		}
		L.Push(lua.LNumber(n))
		return 1
	}))

	L.SetField(t, "bytes", L.NewFunction(func(L *lua.LState) int {
		n := L.CheckInt(2)
		if n < 0 {
			L.RaiseError("random:bytes: count must not be negative")
		}
		if n > maxRandomBytes {
			L.RaiseError("random:bytes: count exceeds the %d byte cap", maxRandomBytes)
		}
		buf := make([]byte, n)
		if _, err := rand.Read(buf); err != nil {
			L.RaiseError("random:bytes: %v", err)
		}
		L.Push(lua.LString(buf))
		return 1
	}))

	L.SetField(t, "uuid", L.NewFunction(func(L *lua.LState) int {
		var b [16]byte
		if _, err := rand.Read(b[:]); err != nil {
			L.RaiseError("random:uuid: %v", err)
		}
		b[6] = (b[6] & 0x0f) | 0x40 // version 4
		b[8] = (b[8] & 0x3f) | 0x80 // RFC 4122 variant
		var out [36]byte
		hex.Encode(out[0:8], b[0:4])
		out[8] = '-'
		hex.Encode(out[9:13], b[4:6])
		out[13] = '-'
		hex.Encode(out[14:18], b[6:8])
		out[18] = '-'
		hex.Encode(out[19:23], b[8:10])
		out[23] = '-'
		hex.Encode(out[24:36], b[10:16])
		L.Push(lua.LString(out[:]))
		return 1
	}))

	L.SetGlobal("random", t)
}

// randInt returns a uniform integer in [lo, hi] drawn from crypto/rand.
// Rejection sampling removes the modulo bias a plain %span shortcut would
// add, and the offset is folded back in uint64 wraparound so the full int64
// range works.
func randInt(lo, hi int64) (int64, error) {
	if lo == hi {
		return lo, nil
	}
	span := uint64(hi) - uint64(lo) + 1
	if span == 0 { // the full int64 range: every 64-bit draw is usable
		var b [8]byte
		if _, err := rand.Read(b[:]); err != nil {
			return 0, err
		}
		return int64(binary.BigEndian.Uint64(b[:])), nil
	}
	limit := math.MaxUint64 - (math.MaxUint64 % span)
	for {
		var b [8]byte
		if _, err := rand.Read(b[:]); err != nil {
			return 0, err
		}
		if r := binary.BigEndian.Uint64(b[:]); r < limit {
			return int64(uint64(lo) + r%span), nil
		}
	}
}
