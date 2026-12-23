package api

import (
	"encoding/base64"
	"encoding/hex"

	lua "github.com/yuin/gopher-lua"
)

func installCrypto(L *lua.LState, _ Env) {
	t := L.NewTable()
	installBase64(L, t)
	installHex(L, t)
	L.SetGlobal("crypto", t)
}

func installBase64(L *lua.LState, parent *lua.LTable) {
	t := L.NewTable()

	L.SetField(t, "encode", L.NewFunction(func(L *lua.LState) int {
		encoded := base64.StdEncoding.EncodeToString([]byte(checkStringArg(L, 2)))
		L.Push(lua.LString(encoded))
		return 1
	}))

	decodings := []*base64.Encoding{
		base64.StdEncoding,
		base64.RawStdEncoding,
		base64.URLEncoding,
		base64.RawURLEncoding,
	}
	L.SetField(t, "decode", L.NewFunction(func(L *lua.LState) int {
		ciphertext := checkStringArg(L, 2)
		var decoded []byte
		var err error
		for _, enc := range decodings {
			decoded, err = enc.DecodeString(ciphertext)
			if err == nil {
				L.Push(lua.LString(decoded))
				return 1
			}
		}
		L.Push(lua.LNil)
		L.Push(lua.LString(err.Error()))
		return 2
	}))

	L.SetField(parent, "base64", t)
}

func installHex(L *lua.LState, parent *lua.LTable) {
	t := L.NewTable()

	L.SetField(t, "encode", L.NewFunction(func(L *lua.LState) int {
		encoded := hex.EncodeToString([]byte(checkStringArg(L, 2)))
		L.Push(lua.LString(encoded))
		return 1
	}))

	L.SetField(t, "decode", L.NewFunction(func(L *lua.LState) int {
		ciphertext := checkStringArg(L, 2)
		decoded, err := hex.DecodeString(ciphertext)

		if err == nil {
			L.Push(lua.LString(decoded))
			return 1
		}
		L.Push(lua.LNil)
		L.Push(lua.LString(err.Error()))
		return 2
	}))

	L.SetField(parent, "hex", t)
}
