package config

import (
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	DefaultFetchInterval time.Duration
	MaxConcurrentFetches int
	UserAgent            string
	DBPath               string
	ReaderMaxWidth       int
	OpenBrowserCmd       string
	PluginDir            string
	ExecAllowlist        []string
	HTTPRateLimit        int
	Keys                 KeyConfig
}

type KeyConfig struct {
	Quit       string
	Refresh    string
	RefreshAll string
	OpenBrowser string
	MarkRead   string
	MarkAllRead string
	Help       string
	Command    string
	Search     string
}

func Load() (*Config, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		configDir = filepath.Join(os.Getenv("HOME"), ".config")
	}
	dataDir := filepath.Join(os.Getenv("HOME"), ".local", "share")

	viper.SetConfigName("config")
	viper.SetConfigType("toml")
	viper.AddConfigPath(filepath.Join(configDir, "feed"))

	viper.SetDefault("default_fetch_interval", "1h")
	viper.SetDefault("max_concurrent_fetches", 5)
	viper.SetDefault("user_agent", "feed/1.0 (+https://github.com/EwanGreer/feed)")
	viper.SetDefault("db_path", filepath.Join(dataDir, "feed", "feed.db"))
	viper.SetDefault("reader_max_width", 80)
	viper.SetDefault("open_browser_cmd", "xdg-open")
	viper.SetDefault("plugin_dir", filepath.Join(configDir, "feed", "plugins"))
	viper.SetDefault("exec_allowlist", []string{"xdg-open", "open", "pbcopy", "xclip"})
	viper.SetDefault("http_rate_limit", 10)

	viper.SetDefault("keys.quit", "q")
	viper.SetDefault("keys.refresh", "r")
	viper.SetDefault("keys.refresh_all", "R")
	viper.SetDefault("keys.open_browser", "o")
	viper.SetDefault("keys.mark_read", "m")
	viper.SetDefault("keys.mark_all_read", "M")
	viper.SetDefault("keys.help", "?")
	viper.SetDefault("keys.command", ":")
	viper.SetDefault("keys.search", "/")

	_ = viper.ReadInConfig()

	interval, err := time.ParseDuration(viper.GetString("default_fetch_interval"))
	if err != nil {
		interval = time.Hour
	}

	return &Config{
		DefaultFetchInterval: interval,
		MaxConcurrentFetches: viper.GetInt("max_concurrent_fetches"),
		UserAgent:            viper.GetString("user_agent"),
		DBPath:               viper.GetString("db_path"),
		ReaderMaxWidth:       viper.GetInt("reader_max_width"),
		OpenBrowserCmd:       viper.GetString("open_browser_cmd"),
		PluginDir:            viper.GetString("plugin_dir"),
		ExecAllowlist:        viper.GetStringSlice("exec_allowlist"),
		HTTPRateLimit:        viper.GetInt("http_rate_limit"),
		Keys: KeyConfig{
			Quit:        viper.GetString("keys.quit"),
			Refresh:     viper.GetString("keys.refresh"),
			RefreshAll:  viper.GetString("keys.refresh_all"),
			OpenBrowser: viper.GetString("keys.open_browser"),
			MarkRead:    viper.GetString("keys.mark_read"),
			MarkAllRead: viper.GetString("keys.mark_all_read"),
			Help:        viper.GetString("keys.help"),
			Command:     viper.GetString("keys.command"),
			Search:      viper.GetString("keys.search"),
		},
	}, nil
}
