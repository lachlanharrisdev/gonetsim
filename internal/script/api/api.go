package api

import (
	"log/slog"
	"time"

	lua "github.com/yuin/gopher-lua"

	"github.com/lachlanharrisdev/gonetsim/internal/store"
)

type Commenter interface {
	Comment(string)
}

type Env struct {
	Logger         *slog.Logger
	Capture        Commenter
	IdleTimeout    time.Duration
	HandlerTimeout time.Duration
	Global         *store.Store

	HandlerState *store.Store
	Conn         *LuaConn
	ConnStore    *store.Store
}

type Module struct {
	Name    string
	Install func(L *lua.LState, env Env)
}

// listed in install order
var All = []Module{
	{"log", installLog},
	{"capture", installCapture},
	{"http", installHTTP},
	{"dns", installDNS},
	{"random", installRandom},
	{"state", installState},
	{"crypto", installCrypto},
}

func checkStringArg(L *lua.LState, idx int) string {
	if L.Get(idx) == lua.LNil {
		L.ArgError(idx, "string expected, got nil")
	}
	return L.CheckString(idx)
}
