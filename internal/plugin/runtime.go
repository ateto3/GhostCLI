package plugin

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/ghostcli/ghostcli/internal/proxy"
	lua "github.com/yuin/gopher-lua"
)

// HookType define lso tipos de hooks disponibles
type HookType string

const (
	HookOnRequest  HookType = "on_request"
	HookOnResponse HookType = "on_response"
	HookOnFuzz     HookType = "on_fuzz"
	HookOnStartup  HookType = "on_startup"
	HookOnShutdown HookType = "on_shutdown"
)

// Plugin representa el plugin cargado
type Plugin struct {
	Name        string
	Version     string
	Author      string
	Description string
	Hooks       map[HookType]*lua.LFunction
}

// Runtime gestiona el sandbox de Lua y los plugins cargados
type Runtime struct {
	mu      sync.RWMutex
	state   *lua.LState
	plugins []*Plugin
}

// Crea un nuevo runtime de plugins
func NewRuntime() *Runtime {
	L := lua.NewState(lua.Options{SkipOpenLibs: true})
	//Solo abrir librerías que son seguras
	lua.OpenBase(L)
	L.SetGlobal("dofile", lua.LNil)
	L.SetGlobal("loadfile", lua.LNil)
	L.SetGlobal("load", lua.LNil)
	lua.OpenString(L)
	lua.OpenTable(L)
	lua.OpenMath(L)
	return &Runtime{
		state: L,
	}
}

// LoadPlugin carga un script Lua y registra sus hooks.
func (r *Runtime) LoadPlugin(script string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if err := r.state.DoString(script); err != nil {
		return fmt.Errorf("Error ejecuntando script: %w", err)
	}

	// El script debe devolver una tabla
	tbl := r.state.Get(-1)
	r.state.Pop(1)

	if tbl.Type() != lua.LTTable {
		return fmt.Errorf("el script no devolvió una tabla")
	}

	pluginTbl := tbl.(*lua.LTable)
	plugin := &Plugin{
		Hooks: make(map[HookType]*lua.LFunction),
	}
	//Extraer metadatos
	if v := pluginTbl.RawGetString("name"); v.Type() == lua.LTString {
		plugin.Name = v.String()
	}
	if v := pluginTbl.RawGetString("version"); v.Type() == lua.LTString {
		plugin.Version = v.String()
	}
	if v := pluginTbl.RawGetString("author"); v.Type() == lua.LTString {
		plugin.Author = v.String()
	}
	if v := pluginTbl.RawGetString("description"); v.Type() == lua.LTString {
		plugin.Description = v.String()
	}

	//Registrar hooks
	hooks := []HookType{HookOnRequest, HookOnResponse, HookOnFuzz, HookOnStartup, HookOnShutdown}
	for _, h := range hooks {
		if fn := pluginTbl.RawGetString(string(h)); fn.Type() == lua.LTFunction {
			plugin.Hooks[h] = fn.(*lua.LFunction)
		}
	}
	r.plugins = append(r.plugins, plugin)
	return nil
}

// LoadPluginsFromDir carga todos los archivos .lua de un directorio como plugins.
func (r *Runtime) LoadPluginsFromDir(dir string) error {
	files, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("error reading plugins directory %s: %w", dir, err)
	}

	for _, f := range files {
		if f.IsDir() || !strings.HasSuffix(f.Name(), ".lua") {
			continue
		}
		path := filepath.Join(dir, f.Name())
		script, err := os.ReadFile(path)
		if err != nil {
			log.Printf("Warning: could not read plugin %s: %v", path, err)
			continue
		}
		if err := r.LoadPlugin(string(script)); err != nil {
			log.Printf("Warning: error loading plugin %s: %v", path, err)
			continue
		}
		log.Printf("Plugin loaded: %s", f.Name())
	}
	return nil
}

// RunHooks ejecuta todos los hooks de un tipo dado
func (r *Runtime) RunHooks(hookType HookType, req *proxy.Request, resp *proxy.Response) (*proxy.Request, *proxy.Response, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, p := range r.plugins {
		fn, exists := p.Hooks[hookType]
		if !exists {
			continue
		}

		tbl := r.state.NewTable()
		if req != nil {
			tbl.RawSetString("method", lua.LString(req.Method))
			tbl.RawSetString("url", lua.LString(req.URL))
			headers := r.state.NewTable()
			for k, v := range req.Headers {
				headers.RawSetString(k, lua.LString(v))
			}
			tbl.RawSetString("headers", headers)
			tbl.RawSetString("body", lua.LString(string(req.Body)))
		}
		if resp != nil {
			tbl.RawSetString("status_code", lua.LNumber(resp.StatusCode))
			headers := r.state.NewTable()
			for k, v := range resp.Headers {
				headers.RawSetString(k, lua.LString(v))
			}
			tbl.RawSetString("headers", headers)
			tbl.RawSetString("body", lua.LString(string(resp.Body)))
		}

		r.state.Push(fn)
		r.state.Push(tbl)
		if err := r.state.PCall(1, 1, nil); err != nil {
			return req, resp, fmt.Errorf("error en plugin %s: %w", p.Name, err)
		}

		ret := r.state.Get(-1)
		r.state.Pop(1)

		if ret.Type() == lua.LTTable {
			retTbl := ret.(*lua.LTable)
			if req != nil {
				if v := retTbl.RawGetString("method"); v.Type() == lua.LTString {
					req.Method = v.String()
				}
				if v := retTbl.RawGetString("url"); v.Type() == lua.LTString {
					req.URL = v.String()
				}
				if h := retTbl.RawGetString("headers"); h.Type() == lua.LTTable {
					req.Headers = make(map[string]string)
					h.(*lua.LTable).ForEach(func(key, value lua.LValue) {
						req.Headers[key.String()] = value.String()
					})
				}
				if v := retTbl.RawGetString("body"); v.Type() == lua.LTString {
					req.Body = []byte(v.String())
				}
			}
			if resp != nil {
				if v := retTbl.RawGetString("status_code"); v.Type() == lua.LTNumber {
					resp.StatusCode = int(lua.LVAsNumber(v))
				}
				if h := retTbl.RawGetString("headers"); h.Type() == lua.LTTable {
					resp.Headers = make(map[string]string)
					h.(*lua.LTable).ForEach(func(key, value lua.LValue) {
						resp.Headers[key.String()] = value.String()
					})
				}
				if v := retTbl.RawGetString("body"); v.Type() == lua.LTString {
					resp.Body = []byte(v.String())
				}
			}
		}
	}
	return req, resp, nil
}

// ListPlugins devuelve una copia de los plugins cargados.
func (r *Runtime) ListPlugins() []*Plugin {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]*Plugin, len(r.plugins))
	copy(out, r.plugins)
	return out
}
