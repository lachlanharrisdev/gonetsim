package api

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBase64(t *testing.T) {
	L := newTestState(t)
	installCrypto(L, Env{})

	err := L.DoString(`
		local plain = "username\0password"
		assert(crypto.base64:encode(plain) == "dXNlcm5hbWUAcGFzc3dvcmQ=", "encode")
		assert(crypto.base64:decode("dXNlcm5hbWUAcGFzc3dvcmQ=") == plain, "decode")
		assert(crypto.base64:encode("") == "", "empty encode")
	`)
	assert.NoError(t, err)
}

func TestBase64DecodeLenient(t *testing.T) {
	L := newTestState(t)
	installCrypto(L, Env{})

	err := L.DoString(`
		assert(crypto.base64:decode("dXNlcm5hbWUAcGFzc3dvcmQ") ~= nil, "missing padding")
		assert(crypto.base64:decode("dXNlcm5hbWUAcGFzc3dvcmQ=") ~= nil, "padded")
		assert(crypto.base64:decode("-_8") ~= nil, "url-safe alphabet")
		assert(crypto.base64:decode("-_8-") ~= nil, "url-safe, unpadded")
		assert(crypto.base64:decode("") == "", "empty input decodes to empty")
	`)
	assert.NoError(t, err)
}

func TestBase64DecodeFailure(t *testing.T) {
	L := newTestState(t)
	installCrypto(L, Env{})

	err := L.DoString(`
		local s, reason = crypto.base64:decode("!!!not-base64!!!")
		assert(s == nil, "returns nil")
		assert(type(reason) == "string" and #reason > 0, "returns a reason")
	`)
	assert.NoError(t, err)
}

func TestBase64UsageErrorsRaise(t *testing.T) {
	L := newTestState(t)
	installCrypto(L, Env{})

	err := L.DoString(`
		assert(not pcall(function() crypto.base64:encode(nil) end), "encode(nil) must raise")
		assert(crypto.base64:encode(5) == "NQ==", "numbers coerce to strings")
		local s, reason = crypto.base64:decode(5)
		assert(s == nil and type(reason) == "string", "coerced number decodes softly")
	`)
	assert.NoError(t, err)
}

func TestHex(t *testing.T) {
	L := newTestState(t)
	installCrypto(L, Env{})

	err := L.DoString(`
		local plain = "username\0password"
		assert(crypto.hex:encode(plain) == "757365726e616d650070617373776f7264", "encode")
		assert(crypto.hex:decode("757365726e616d650070617373776f7264") == plain, "decode")
		assert(crypto.hex:encode("") == "", "empty encode")
	`)
	assert.NoError(t, err)
}

func TestHexDecodeFailure(t *testing.T) {
	L := newTestState(t)
	installCrypto(L, Env{})

	err := L.DoString(`
		local s, reason = crypto.hex:decode("not-hex")
		assert(s == nil, "invalid bytes return nil")
		assert(type(reason) == "string" and #reason > 0, "returns a reason")

		local s2, reason2 = crypto.hex:decode("abc")
		assert(s2 == nil and type(reason2) == "string", "odd length fails softly")
	`)
	assert.NoError(t, err)
}

func TestHexUsageErrors(t *testing.T) {
	L := newTestState(t)
	installCrypto(L, Env{})

	err := L.DoString(`
		assert(not pcall(function() crypto.hex:encode(nil) end), "encode(nil) must raise")
		assert(not pcall(function() crypto.hex:decode(nil) end), "decode(nil) must raise")
		assert(crypto.hex:encode(5) == "35", "numbers coerce to strings")
		local s, reason = crypto.hex:decode(7)
		assert(s == nil and type(reason) == "string", "odd-length coercion fails softly")
	`)
	assert.NoError(t, err)
}
