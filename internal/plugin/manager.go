package plugin

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	lua "github.com/yuin/gopher-lua"
)

type ManagerDeps struct {
	PluginDir       string
	ExecAllowlist   []string
	HTTPRateLimit   int
	OnNotify        func(msg string)
	GetConfig       func(pluginName, key string) string
	SetConfig       func(pluginName, key, value string)
	GetCurrentEntry func() map[string]string
	GetCurrentFeed  func() map[string]string
}

type loadedPlugin struct {
	name        string
	dir         string
	state       *lua.LState
	hooks       map[string][]*lua.LFunction
	commands    []string
	rateLimiter *RateLimiter
}

type Manager struct {
	deps    ManagerDeps
	plugins []*loadedPlugin
	client  *http.Client
}

func NewManager(deps ManagerDeps) (*Manager, error) {
	mgr := &Manager{
		deps: deps,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}

	if deps.PluginDir == "" {
		return mgr, nil
	}

	entries, err := os.ReadDir(deps.PluginDir)
	if err != nil {
		if os.IsNotExist(err) {
			return mgr, nil
		}
		return nil, fmt.Errorf("read plugin dir: %w", err)
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		pluginFile := filepath.Join(deps.PluginDir, entry.Name(), "plugin.lua")
		if _, err := os.Stat(pluginFile); err != nil {
			continue
		}

		p, err := mgr.loadPlugin(pluginFile, entry.Name())
		if err != nil {
			fmt.Fprintf(os.Stderr, "warning: failed to load plugin %s: %v\n", entry.Name(), err)
			continue
		}
		mgr.plugins = append(mgr.plugins, p)
	}

	return mgr, nil
}

func (mgr *Manager) loadPlugin(path, dirName string) (*loadedPlugin, error) {
	L := lua.NewState(lua.Options{SkipOpenLibs: false})

	p := &loadedPlugin{
		name:        dirName,
		dir:         filepath.Dir(path),
		state:       L,
		hooks:       make(map[string][]*lua.LFunction),
		rateLimiter: NewRateLimiter(mgr.deps.HTTPRateLimit),
	}

	p.registerAPI(L, mgr)

	if err := L.DoFile(path); err != nil {
		L.Close()
		return nil, fmt.Errorf("execute %s: %w", path, err)
	}

	return p, nil
}

func (mgr *Manager) Close() {
	for _, p := range mgr.plugins {
		p.state.Close()
	}
}

func (mgr *Manager) Dispatch(hookName string, data map[string]any) {
	for _, p := range mgr.plugins {
		fns, ok := p.hooks[hookName]
		if !ok {
			continue
		}
		for _, fn := range fns {
			tbl := p.state.NewTable()
			for k, v := range data {
				p.state.SetField(tbl, k, lua.LString(fmt.Sprint(v)))
			}
			if err := p.state.CallByParam(lua.P{Fn: fn, NRet: 0, Protect: true}, tbl); err != nil {
				fmt.Fprintf(os.Stderr, "plugin %s hook %s error: %v\n", p.name, hookName, err)
			}
		}
	}
}

func (mgr *Manager) DispatchCommand(name string, args []string) {
	for _, p := range mgr.plugins {
		for _, cmd := range p.commands {
			if cmd == name {
				fns, ok := p.hooks["on_command"]
				if !ok {
					continue
				}
				argsTbl := p.state.NewTable()
				for _, a := range args {
					argsTbl.Append(lua.LString(a))
				}
				for _, fn := range fns {
					if err := p.state.CallByParam(lua.P{Fn: fn, NRet: 0, Protect: true}, lua.LString(name), argsTbl); err != nil {
						fmt.Fprintf(os.Stderr, "plugin %s command %s error: %v\n", p.name, name, err)
					}
				}
			}
		}
	}
}

func (mgr *Manager) httpGet(url string) (string, error) {
	if !strings.HasPrefix(url, "https://") {
		return "", fmt.Errorf("only HTTPS URLs allowed")
	}
	resp, err := mgr.client.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	return string(body), err
}

func (mgr *Manager) httpPost(url, payload string) (string, error) {
	if !strings.HasPrefix(url, "https://") {
		return "", fmt.Errorf("only HTTPS URLs allowed")
	}
	resp, err := mgr.client.Post(url, "application/json", strings.NewReader(payload))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	return string(body), err
}

func (mgr *Manager) execCommand(name string, args []string) (string, error) {
	cmd := exec.Command(name, args...)
	output, err := cmd.CombinedOutput()
	return string(output), err
}
