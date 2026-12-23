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

func TestHashes(t *testing.T) {
	L := newTestState(t)
	installCrypto(L, Env{})

	err := L.DoString(`
		assert(crypto:md5("") == "d41d8cd98f00b204e9800998ecf8427e", "md5 empty")
		assert(crypto:md5("abc") == "900150983cd24fb0d6963f7d28e17f72", "md5")
		assert(crypto:sha1("abc") == "a9993e364706816aba3e25717850c26c9cd0d89d", "sha1")
		assert(crypto:sha256("abc") == "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad", "sha256")
		assert(crypto:sha512("abc") == "ddaf35a193617abacc417349ae20413112e6fa4e89a97ea20a9eeee64b55d39a2192992a274fc1a836ba3c23a3feebbd454d4423643ce80e2a9ac94fa54ca49f", "sha512")

		-- binary safety: NUL and high bytes hash correctly
		assert(crypto:md5(string.char(0, 255)) == "d07d34efac6328007ad67c7e0a985e00", "md5 binary")

		-- the binary digest is recoverable through hex
		assert(#crypto.hex:decode(crypto:sha1("abc")) == 20, "sha1 digest is 20 raw bytes")
		assert(#crypto.hex:decode(crypto:sha256("abc")) == 32, "sha256 digest is 32 raw bytes")
	`)
	assert.NoError(t, err)
}

func TestAllHashesExist(t *testing.T) {
	L := newTestState(t)
	installCrypto(L, Env{})

	err := L.DoString(`
		for _, name in ipairs({"md5", "sha1", "sha224", "sha256", "sha384", "sha512", "sha512_224", "sha512_256"}) do
			assert(type(crypto[name]) == "function", name)
		end
	`)
	assert.NoError(t, err)
}

func TestHMAC(t *testing.T) {
	L := newTestState(t)
	installCrypto(L, Env{})

	err := L.DoString(`
		assert(crypto:hmac("sha256", "Jefe", "what do ya want for nothing?") ==
			"5bdcc146bf60754e6a042426089575c75a003f089d2739839dec58b964ec3843", "RFC 4231 case 2")
		assert(#crypto:hmac("md5", "key", "msg") == 32, "hmac-md5 hex length")
		assert(crypto:hmac("sha512", "", "") ~= nil, "empty key and message")
	`)
	assert.NoError(t, err)
}

func TestHashUsageErrors(t *testing.T) {
	L := newTestState(t)
	installCrypto(L, Env{})

	err := L.DoString(`
		assert(not pcall(function() crypto:hmac("sha3", "k", "m") end), "unknown hash must raise")
		assert(not pcall(function() crypto:hmac("sha256", nil, "m") end), "hmac(nil key) must raise")
		assert(not pcall(function() crypto:md5(nil) end), "md5(nil) must raise")
		assert(#crypto:md5(5) == 32, "numbers coerce to strings")
	`)
	assert.NoError(t, err)
}
