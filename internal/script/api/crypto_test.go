package api

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBase64RoundTrip(t *testing.T) {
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
