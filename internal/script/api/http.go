package api

import lua "github.com/yuin/gopher-lua"

// TODO: not implemented
func installHTTP(L *lua.LState, _ Env) {
	t := L.NewTable()
	L.SetField(t, "respond", L.NewFunction(func(L *lua.LState) int {
		L.RaiseError("http.respond: not implemented yet (simulate HTTP over conn:read_line/write)")
		return 0
	}))
	L.SetGlobal("http", t)
}
