package script

import (
	"regexp"
	"sort"
	"strings"

	lua "github.com/yuin/gopher-lua"
)

// credentialPattern refuses keys that merely look credential shaped, even
// when the operator whitelists them. It should never fire on the curated
// keys a view is built from; it exists so a future flag or config entry
// cannot leak through the allowlist by mistake.
var credentialPattern = regexp.MustCompile(`(?i)password|secret|token|credential|key`)

// ConfigView is the read-only configuration a script sees, scoped to the
// listener it runs under. NewConfigView is default-deny: a key survives only
// when the operator listed it and it does not look credential shaped.
type ConfigView map[string]string

func NewConfigView(raw map[string]string, allow []string) ConfigView {
	allowed := make(map[string]bool, len(allow))
	for _, k := range allow {
		if k = strings.TrimSpace(k); k != "" {
			allowed[k] = true
		}
	}
	view := ConfigView{}
	for k, v := range raw {
		if allowed[k] && !credentialPattern.MatchString(k) {
			view[k] = v
		}
	}
	return view
}

// installConfig registers the config table (config:get/keys). A nil view
// exposes nothing: get returns nil and keys an empty table.
func installConfig(L *lua.LState, view ConfigView) {
	t := L.NewTable()

	L.SetField(t, "get", L.NewFunction(func(L *lua.LState) int {
		v, ok := view[L.CheckString(2)]
		if !ok {
			L.Push(lua.LNil)
			return 1
		}
		L.Push(lua.LString(v))
		return 1
	}))

	L.SetField(t, "keys", L.NewFunction(func(L *lua.LState) int {
		names := make([]string, 0, len(view))
		for k := range view {
			names = append(names, k)
		}
		sort.Strings(names)
		out := L.NewTable()
		for _, k := range names {
			out.Append(lua.LString(k))
		}
		L.Push(out)
		return 1
	}))

	L.SetGlobal("config", t)
}
