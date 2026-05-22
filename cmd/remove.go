package cmd

import (
	"fmt"

	"github.com/EwanGreer/feed/internal/config"
	"github.com/EwanGreer/feed/internal/store"
	"github.com/spf13/cobra"
)

var removeCmd = &cobra.Command{
	Use:   "remove <url>",
	Short: "Remove a feed subscription",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		s, err := store.NewSQLite(cfg.DBPath)
		if err != nil {
			return err
		}
		defer s.Close()

		feed, err := s.GetFeedByURL(args[0])
		if err != nil {
			return fmt.Errorf("feed not found: %s", args[0])
		}

		if err := s.DeleteFeed(feed.ID); err != nil {
			return fmt.Errorf("failed to remove: %w", err)
		}

		fmt.Fprintf(cmd.OutOrStdout(), "Removed: %s\n", feed.Title)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(removeCmd)
}
