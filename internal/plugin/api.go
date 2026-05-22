package plugin

import (
	lua "github.com/yuin/gopher-lua"
)

func (p *loadedPlugin) registerAPI(L *lua.LState, mgr *Manager) {
	feedMod := L.NewTable()

	L.SetField(feedMod, "register", L.NewFunction(func(L *lua.LState) int {
		opts := L.CheckTable(1)

		if name := opts.RawGetString("name"); name != lua.LNil {
			p.name = name.String()
		}
		if cmds := opts.RawGetString("commands"); cmds != lua.LNil {
			if tbl, ok := cmds.(*lua.LTable); ok {
				tbl.ForEach(func(_, val lua.LValue) {
					p.commands = append(p.commands, val.String())
				})
			}
		}
		return 0
	}))

	L.SetField(feedMod, "on", L.NewFunction(func(L *lua.LState) int {
		hookName := L.CheckString(1)
		fn := L.CheckFunction(2)
		p.hooks[hookName] = append(p.hooks[hookName], fn)
		return 0
	}))

	L.SetField(feedMod, "notify", L.NewFunction(func(L *lua.LState) int {
		msg := L.CheckString(1)
		if mgr.deps.OnNotify != nil {
			mgr.deps.OnNotify(msg)
		}
		return 0
	}))

	L.SetField(feedMod, "current_entry", L.NewFunction(func(L *lua.LState) int {
		if mgr.deps.GetCurrentEntry != nil {
			entry := mgr.deps.GetCurrentEntry()
			if entry != nil {
				tbl := L.NewTable()
				L.SetField(tbl, "title", lua.LString(entry["title"]))
				L.SetField(tbl, "url", lua.LString(entry["url"]))
				L.SetField(tbl, "author", lua.LString(entry["author"]))
				L.Push(tbl)
				return 1
			}
		}
		L.Push(lua.LNil)
		return 1
	}))

	L.SetField(feedMod, "current_feed", L.NewFunction(func(L *lua.LState) int {
		if mgr.deps.GetCurrentFeed != nil {
			feed := mgr.deps.GetCurrentFeed()
			if feed != nil {
				tbl := L.NewTable()
				L.SetField(tbl, "title", lua.LString(feed["title"]))
				L.SetField(tbl, "url", lua.LString(feed["url"]))
				L.Push(tbl)
				return 1
			}
		}
		L.Push(lua.LNil)
		return 1
	}))

	configMod := L.NewTable()
	L.SetField(configMod, "get", L.NewFunction(func(L *lua.LState) int {
		key := L.CheckString(1)
		val := mgr.deps.GetConfig(p.name, key)
		L.Push(lua.LString(val))
		return 1
	}))
	L.SetField(configMod, "set", L.NewFunction(func(L *lua.LState) int {
		key := L.CheckString(1)
		val := L.CheckString(2)
		mgr.deps.SetConfig(p.name, key, val)
		return 0
	}))
	L.SetField(feedMod, "config", configMod)

	httpMod := L.NewTable()
	L.SetField(httpMod, "get", L.NewFunction(func(L *lua.LState) int {
		if !p.rateLimiter.Allow() {
			L.ArgError(1, "rate limit exceeded")
			return 0
		}
		url := L.CheckString(1)
		body, err := mgr.httpGet(url)
		if err != nil {
			L.Push(lua.LNil)
			L.Push(lua.LString(err.Error()))
			return 2
		}
		L.Push(lua.LString(body))
		L.Push(lua.LNil)
		return 2
	}))
	L.SetField(httpMod, "post", L.NewFunction(func(L *lua.LState) int {
		if !p.rateLimiter.Allow() {
			L.ArgError(1, "rate limit exceeded")
			return 0
		}
		url := L.CheckString(1)
		payload := L.CheckString(2)
		body, err := mgr.httpPost(url, payload)
		if err != nil {
			L.Push(lua.LNil)
			L.Push(lua.LString(err.Error()))
			return 2
		}
		L.Push(lua.LString(body))
		L.Push(lua.LNil)
		return 2
	}))
	L.SetField(feedMod, "http", httpMod)

	L.SetField(feedMod, "exec", L.NewFunction(func(L *lua.LState) int {
		cmdName := L.CheckString(1)
		allowed := false
		for _, a := range mgr.deps.ExecAllowlist {
			if a == cmdName {
				allowed = true
				break
			}
		}
		if !allowed {
			L.ArgError(1, "command not in exec_allowlist: "+cmdName)
			return 0
		}
		var args []string
		if tbl := L.OptTable(2, nil); tbl != nil {
			tbl.ForEach(func(_, val lua.LValue) {
				args = append(args, val.String())
			})
		}
		output, err := mgr.execCommand(cmdName, args)
		if err != nil {
			L.Push(lua.LNil)
			L.Push(lua.LString(err.Error()))
			return 2
		}
		L.Push(lua.LString(output))
		L.Push(lua.LNil)
		return 2
	}))

	L.SetGlobal("feed", feedMod)
}
