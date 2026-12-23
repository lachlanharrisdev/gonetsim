package api

import (
	"context"
	"log/slog"
	"strings"

	lua "github.com/yuin/gopher-lua"
)

func installLog(L *lua.LState, env Env) {
	logger := env.Logger
	log := L.NewTable()
	for _, e := range []struct {
		name  string
		level slog.Level
	}{
		{"debug", slog.LevelDebug},
		{"info", slog.LevelInfo},
		{"warn", slog.LevelWarn},
		{"error", slog.LevelError},
	} {
		fn := L.NewFunction(func(L *lua.LState) int {
			logger.Log(context.Background(), e.level, splitLuaArgStrings(L))
			return 0
		})
		L.SetField(log, e.name, fn)
	}
	L.SetGlobal("log", log)

	L.SetGlobal("print", L.NewFunction(func(L *lua.LState) int {
		logger.Info(splitLuaArgStrings(L))
		return 0
	}))
}

func splitLuaArgStrings(L *lua.LState) string {
	start := 1
	if L.Get(1).Type() == lua.LTTable {
		start = 2
	}
	parts := make([]string, 0, L.GetTop()-start+1)
	for i := start; i <= L.GetTop(); i++ {
		parts = append(parts, L.ToString(i))
	}
	return strings.Join(parts, " ")
}
