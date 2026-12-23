package script

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"

	lua "github.com/yuin/gopher-lua"
	"github.com/yuin/gopher-lua/parse"

	"github.com/lachlanharrisdev/gonetsim/internal/script/api"
	"github.com/lachlanharrisdev/gonetsim/internal/store"
)

const (
	tcpEntry = "handle"        // handle(conn)
	udpEntry = "handle_packet" // handle_packet(data, peer) -> string | nil
)

type LuaHandler struct {
	path         string
	proto        *lua.FunctionProto
	budget       *store.Budget
	handlerState *store.Store
}

func NewLua(path string, budget *store.Budget) (*LuaHandler, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read lua script: %w", err)
	}
	proto, err := compile(src, filepath.Base(path))
	if err != nil {
		return nil, fmt.Errorf("compile lua script %q: %w", path, err)
	}

	L := sandboxState()
	defer L.Close()
	if err := runChunk(L, proto); err != nil {
		return nil, fmt.Errorf("load lua script %q: %w", path, err)
	}
	if len(definedEntrypoints(L)) == 0 {
		return nil, fmt.Errorf("lua script %q defines neither %s(conn) nor %s(data)", path, tcpEntry, udpEntry)
	}

	return &LuaHandler{
		path:         path,
		proto:        proto,
		budget:       budget,
		handlerState: store.NewStore(budget),
	}, nil
}

func CheckFile(path string) ([]string, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	proto, err := compile(src, path)
	if err != nil {
		return nil, err
	}
	L := sandboxState()
	defer L.Close()
	if err := runChunk(L, proto); err != nil {
		return nil, err
	}
	entrypoints := definedEntrypoints(L)
	if len(entrypoints) == 0 {
		return nil, fmt.Errorf("%s defines neither %s(conn) nor %s(data)", path, tcpEntry, udpEntry)
	}
	return entrypoints, nil
}

func sandboxState() *lua.LState {
	L := lua.NewState(lua.Options{SkipOpenLibs: true})
	openLibs(L)
	return L
}

func definedEntrypoints(L *lua.LState) []string {
	var out []string
	for _, name := range []string{tcpEntry, udpEntry} {
		if L.GetGlobal(name) != lua.LNil {
			out = append(out, name)
		}
	}
	return out
}

func handlerCtx(ctx context.Context, env Env) (context.Context, context.CancelFunc, bool) {
	if env.HandlerTimeout <= 0 {
		return ctx, nil, false
	}
	runCtx, cancel := context.WithTimeout(ctx, env.HandlerTimeout)
	return runCtx, cancel, true
}

func handlerCancelled(err error, runCtx context.Context) bool {
	if runCtx.Err() != nil {
		return true
	}
	return errors.Is(err, context.Canceled)
}

func (h *LuaHandler) ServeTCP(ctx context.Context, conn net.Conn, env Env) error {
	runCtx, cancel, capped := handlerCtx(ctx, env)
	if cancel != nil {
		defer cancel()
	}
	lc := api.NewLuaConn(conn, env.Logger)
	env.Conn, env.ConnStore = lc, store.NewStore(h.budget)

	L := h.newState(env)
	defer L.Close()
	L.SetContext(runCtx) // the VM aborts a runaway script when runCtx ends

	if _, err := h.run(L, tcpEntry, 0, api.InstallConn(L, runCtx, env)); err != nil {
		if handlerCancelled(err, runCtx) {
			if capped && ctx.Err() == nil && env.Logger != nil {
				env.Logger.Warn("handler exceeded the --handler-timeout cap: " + h.path)
			}
			return context.Canceled // a clean close, tcp.go logs it at debug
		}
		return fmt.Errorf("lua %s: %w", h.path, err)
	}
	return nil
}

func (h *LuaHandler) ServeUDP(ctx context.Context, data []byte, remote net.Addr, env Env) ([]byte, error) {
	runCtx, cancel, capped := handlerCtx(ctx, env)
	if cancel != nil {
		defer cancel()
	}

	L := h.newState(env)
	defer L.Close()
	L.SetContext(runCtx)

	peer := L.NewTable()
	L.SetField(peer, "addr", lua.LString(remote.String()))
	if udp, ok := remote.(*net.UDPAddr); ok {
		L.SetField(peer, "ip", lua.LString(udp.IP.String()))
		L.SetField(peer, "port", lua.LNumber(udp.Port))
	}

	ret, err := h.run(L, udpEntry, 1, lua.LString(data), peer)
	if err != nil {
		if handlerCancelled(err, runCtx) {
			if capped && ctx.Err() == nil && env.Logger != nil {
				env.Logger.Warn("handler exceeded the --handler-timeout cap: " + h.path)
			}
			return nil, context.Canceled
		}
		return nil, fmt.Errorf("lua %s: %w", h.path, err)
	}
	if ret[0] == lua.LNil {
		return nil, nil
	}
	s, ok := ret[0].(lua.LString)
	if !ok {
		return nil, fmt.Errorf("%s(data) must return a string or nil, got %s", udpEntry, ret[0].Type().String())
	}
	return []byte(s), nil
}

func (h *LuaHandler) run(L *lua.LState, entry string, nret int, args ...lua.LValue) ([]lua.LValue, error) {
	if err := runChunk(L, h.proto); err != nil {
		return nil, err
	}
	fn := L.GetGlobal(entry)
	if fn == lua.LNil {
		return nil, fmt.Errorf("script does not define %s", entry)
	}
	if err := L.CallByParam(lua.P{Fn: fn, NRet: nret, Protect: true}, args...); err != nil {
		return nil, err
	}
	if nret == 0 {
		return nil, nil
	}
	vals := make([]lua.LValue, nret)
	for i := range vals {
		vals[i] = L.Get(-nret + i)
	}
	L.Pop(nret)
	return vals, nil
}

func runChunk(L *lua.LState, proto *lua.FunctionProto) error {
	return L.CallByParam(lua.P{Fn: L.NewFunctionFromProto(proto), NRet: 0, Protect: true})
}

func compile(src []byte, name string) (*lua.FunctionProto, error) {
	chunk, err := parse.Parse(bytes.NewReader(src), name)
	if err != nil {
		return nil, err
	}
	return lua.Compile(chunk, name)
}

func (h *LuaHandler) newState(env Env) *lua.LState {
	L := lua.NewState(lua.Options{SkipOpenLibs: true})
	openLibs(L)
	if env.Global == nil {
		env.Global = store.NewStore(h.budget)
	}
	env.HandlerState = h.handlerState
	for _, m := range api.All {
		m.Install(L, env)
	}
	return L
}
