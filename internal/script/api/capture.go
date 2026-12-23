package api

import lua "github.com/yuin/gopher-lua"

func installCapture(L *lua.LState, env Env) {
	t := L.NewTable()
	L.SetField(t, "comment", L.NewFunction(func(L *lua.LState) int {
		if env.Capture != nil {
			env.Capture.Comment(L.CheckString(2))
		}
		return 0
	}))
	L.SetGlobal("capture", t)
}
