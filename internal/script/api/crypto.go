package api

import (
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"hash"

	lua "github.com/yuin/gopher-lua"
)

// hashers maps hash algorithm names to their constructors. The list is every
// hash in Go's standard crypto library.
var hashers = map[string]func() hash.Hash{
	"md5":        md5.New,
	"sha1":       sha1.New,
	"sha224":     sha256.New224,
	"sha256":     sha256.New,
	"sha384":     sha512.New384,
	"sha512":     sha512.New,
	"sha512_224": sha512.New512_224,
	"sha512_256": sha512.New512_256,
}

func installCrypto(L *lua.LState, _ Env) {
	t := L.NewTable()
	installBase64(L, t)
	installHex(L, t)
	installHashes(L, t)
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

// installHashes registers one flat function per hash algorithm, plus the
// generic crypto:hmac. All return the digest as a lowercase hex string; the
// binary digest is one crypto.hex:decode away.
func installHashes(L *lua.LState, parent *lua.LTable) {
	for name, newHash := range hashers {
		newHash := newHash
		L.SetField(parent, name, L.NewFunction(func(L *lua.LState) int {
			data := []byte(checkStringArg(L, 2))
			h := newHash()
			_, _ = h.Write(data) // hash.Write never returns an error
			L.Push(lua.LString(hex.EncodeToString(h.Sum(nil))))
			return 1
		}))
	}

	L.SetField(parent, "hmac", L.NewFunction(func(L *lua.LState) int {
		name := checkStringArg(L, 2)
		newHash, ok := hashers[name]
		if !ok {
			// the algorithm name is written by the script, so a wrong one is
			// a script bug: hard error
			L.ArgError(2, "unknown hash \""+name+"\" (must be one of md5, sha1, sha224, sha256, sha384, sha512, sha512_224, sha512_256)")
		}
		key := []byte(checkStringArg(L, 3))
		data := []byte(checkStringArg(L, 4))
		mac := hmac.New(newHash, key)
		_, _ = mac.Write(data)
		L.Push(lua.LString(hex.EncodeToString(mac.Sum(nil))))
		return 1
	}))
}
