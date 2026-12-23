package script

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"path/filepath"
	"strings"

	"github.com/lachlanharrisdev/gonetsim/internal/script/api"
	"github.com/lachlanharrisdev/gonetsim/internal/store"
)

type Env = api.Env

type Handler interface {
	ServeTCP(ctx context.Context, conn net.Conn, env Env) error
	ServeUDP(ctx context.Context, data []byte, remote net.Addr, env Env) ([]byte, error)
}

// builtins maps builtin names to their handler
var builtins = map[string]Handler{
	"echo": EchoHandler{},
	"sink": SinkHandler{},
}

// New resolves a handler spec, e.g.:
//
//	builtin:echo - echo all received data back
//	builtin:sink - consume and discard all received data
//	lua:<path>   - serve with a Lua script (relative paths resolve against baseDir)
//
// nil budget provides the handler its own private state budget
func New(spec, baseDir string, budget *store.Budget) (Handler, error) {
	scheme, value, ok := strings.Cut(spec, ":")
	if !ok {
		return nil, fmt.Errorf("invalid handler %q (expected \"builtin:name\" or \"lua:path\")", spec)
	}

	switch scheme {
	case "builtin":
		h, ok := builtins[value]
		if !ok {
			return nil, fmt.Errorf("unknown builtin handler %q (must be echo or sink)", value)
		}
		return h, nil
	case "lua":
		path := value
		if !filepath.IsAbs(path) {
			path = filepath.Join(baseDir, path)
		}
		return NewLua(path, budget)
	default:
		return nil, fmt.Errorf("unknown handler scheme %q in %q (must be builtin or lua)", scheme, spec)
	}
}

func readError(err error) error {
	if errors.Is(err, io.EOF) {
		return nil
	}
	return err
}
