package api

import (
	"testing"

	"github.com/stretchr/testify/assert"

	lua "github.com/yuin/gopher-lua"
)

func newTestState(t *testing.T) *lua.LState {
	t.Helper()
	L := lua.NewState(lua.Options{SkipOpenLibs: true})
	t.Cleanup(L.Close)
	lua.OpenBase(L)
	lua.OpenString(L)
	return L
}

func TestRandomInt(t *testing.T) {
	L := newTestState(t)
	installRandom(L, Env{})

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
	L := newTestState(t)
	installRandom(L, Env{})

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
	L := newTestState(t)
	installRandom(L, Env{})

	err := L.DoString(`
		local id = random:uuid()
		assert(type(id) == "string", "returns a string")
		assert(id:match("^%x%x%x%x%x%x%x%x%-%x%x%x%x%-4%x%x%x%-[89ab]%x%x%x%-%x%x%x%x%x%x%x%x%x%x%x%x$"), "RFC 4122 v4 shape")
		assert(random:uuid() ~= random:uuid(), "distinct draws")
	`)
	assert.NoError(t, err)
}
