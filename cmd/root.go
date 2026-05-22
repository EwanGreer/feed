package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"github.com/EwanGreer/feed/internal/config"
	"github.com/EwanGreer/feed/internal/debug"
	"github.com/EwanGreer/feed/internal/fetcher"
	"github.com/EwanGreer/feed/internal/plugin"
	"github.com/EwanGreer/feed/internal/render"
	"github.com/EwanGreer/feed/internal/store"
	"github.com/EwanGreer/feed/internal/tui"
)

var debugLog string

var rootCmd = &cobra.Command{
	Use:   "feed",
	Short: "Terminal RSS feed reader",
	RunE:  runTUI,
}

func init() {
	rootCmd.PersistentFlags().String("db", "", "path to SQLite database")
	rootCmd.PersistentFlags().Duration("interval", 0, "default fetch interval (e.g. 30m, 1h)")
	rootCmd.Flags().StringVar(&debugLog, "debug", "", "write debug log to file (e.g. --debug=debug.log)")

	_ = viper.BindPFlag("db_path", rootCmd.PersistentFlags().Lookup("db"))
	_ = viper.BindPFlag("default_fetch_interval", rootCmd.PersistentFlags().Lookup("interval"))
}

func Execute() error {
	return rootCmd.Execute()
}

func runTUI(cmd *cobra.Command, args []string) error {
	if debugLog != "" {
		if err := debug.Init(debugLog); err != nil {
			return fmt.Errorf("init debug log: %w", err)
		}
		debug.Log("feed starting with --debug=%s", debugLog)
	}

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	debug.Log("config loaded: db=%s", cfg.DBPath)

	render.Init()

	if err := os.MkdirAll(filepath.Dir(cfg.DBPath), 0o755); err != nil {
		return fmt.Errorf("create data directory: %w", err)
	}

	s, err := store.NewSQLite(cfg.DBPath)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer s.Close()

	f := fetcher.New(cfg.UserAgent)

	pluginMgr, err := plugin.NewManager(plugin.ManagerDeps{
		PluginDir:     cfg.PluginDir,
		ExecAllowlist: cfg.ExecAllowlist,
		HTTPRateLimit: cfg.HTTPRateLimit,
		GetConfig:     func(p, k string) string { v, _ := s.GetPluginConfig(p, k); return v },
		SetConfig:     func(p, k, v string) { _ = s.SetPluginConfig(p, k, v) },
	})
	if err != nil {
		return fmt.Errorf("init plugins: %w", err)
	}
	defer pluginMgr.Close()

	app := tui.NewApp(tui.AppDeps{
		Config:  cfg,
		Store:   s,
		Fetcher: f,
		OnPluginCommand: func(name string, args []string) {
			pluginMgr.DispatchCommand(name, args)
		},
	})

	p := tea.NewProgram(app, tea.WithAltScreen())
	_, err = p.Run()
	return err
}
