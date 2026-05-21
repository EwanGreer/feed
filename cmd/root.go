package cmd

import (
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var rootCmd = &cobra.Command{
	Use:   "feed",
	Short: "Terminal RSS feed reader",
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.Println("feed reader — TUI not yet implemented")
		return nil
	},
}

func init() {
	rootCmd.PersistentFlags().String("db", "", "path to SQLite database")
	rootCmd.PersistentFlags().Duration("interval", 0, "default fetch interval (e.g. 30m, 1h)")

	_ = viper.BindPFlag("db_path", rootCmd.PersistentFlags().Lookup("db"))
	_ = viper.BindPFlag("default_fetch_interval", rootCmd.PersistentFlags().Lookup("interval"))
}

func Execute() error {
	return rootCmd.Execute()
}
