package api

import lua "github.com/yuin/gopher-lua"

// TODO: not implemented
func installDNS(L *lua.LState, _ Env) {
	t := L.NewTable()
	L.SetField(t, "answer", L.NewFunction(func(L *lua.LState) int {
		L.RaiseError("dns.answer: not implemented yet")
		return 0
	}))
	L.SetGlobal("dns", t)
}
