package cmd

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "feed",
	Short: "Terminal RSS feed reader",
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.Println("feed reader — TUI not yet implemented")
		return nil
	},
}

func Execute() error {
	return rootCmd.Execute()
}
