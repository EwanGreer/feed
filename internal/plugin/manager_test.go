package plugin_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/EwanGreer/feed/internal/plugin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadAndDispatchHook(t *testing.T) {
	dir := t.TempDir()
	pluginDir := filepath.Join(dir, "test-plugin")
	require.NoError(t, os.MkdirAll(pluginDir, 0o755))

	luaCode := `
feed.register({
  name = "test-plugin",
  version = "1.0",
  commands = {}
})

feed.on("on_feed_added", function(f)
  feed.notify("added: " .. f.title)
end)
`
	require.NoError(t, os.WriteFile(filepath.Join(pluginDir, "plugin.lua"), []byte(luaCode), 0o644))

	var notified string
	deps := plugin.ManagerDeps{
		PluginDir:     dir,
		ExecAllowlist: []string{},
		HTTPRateLimit: 10,
		OnNotify:      func(msg string) { notified = msg },
		GetConfig:     func(p, k string) string { return "" },
		SetConfig:     func(p, k, v string) {},
	}

	mgr, err := plugin.NewManager(deps)
	require.NoError(t, err)
	defer mgr.Close()

	mgr.Dispatch("on_feed_added", map[string]any{"title": "Go Blog"})
	assert.Equal(t, "added: Go Blog", notified)
}

func TestPluginCommandRegistration(t *testing.T) {
	dir := t.TempDir()
	pluginDir := filepath.Join(dir, "cmd-plugin")
	require.NoError(t, os.MkdirAll(pluginDir, 0o755))

	luaCode := `
feed.register({
  name = "cmd-plugin",
  version = "1.0",
  commands = { "greet" }
})

feed.on("on_command", function(name, args)
  if name == "greet" then
    feed.notify("hello " .. args[1])
  end
end)
`
	require.NoError(t, os.WriteFile(filepath.Join(pluginDir, "plugin.lua"), []byte(luaCode), 0o644))

	var notified string
	deps := plugin.ManagerDeps{
		PluginDir:     dir,
		ExecAllowlist: []string{},
		HTTPRateLimit: 10,
		OnNotify:      func(msg string) { notified = msg },
		GetConfig:     func(p, k string) string { return "" },
		SetConfig:     func(p, k, v string) {},
	}

	mgr, err := plugin.NewManager(deps)
	require.NoError(t, err)
	defer mgr.Close()

	mgr.DispatchCommand("greet", []string{"world"})
	assert.Equal(t, "hello world", notified)
}
