package cmd

import (
	"fmt"

	"github.com/EwanGreer/feed/internal/config"
	"github.com/EwanGreer/feed/internal/fetcher"
	"github.com/EwanGreer/feed/internal/store"
	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:   "add <url>",
	Short: "Add a feed subscription",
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

		f := fetcher.New(cfg.UserAgent)
		result, err := f.Fetch(args[0], "", "")
		if err != nil {
			return fmt.Errorf("failed to fetch feed: %w", err)
		}

		feed, err := s.CreateFeed(
			args[0], result.Title, result.SiteURL, result.Description,
			int(cfg.DefaultFetchInterval.Seconds()),
		)
		if err != nil {
			return fmt.Errorf("failed to add feed: %w", err)
		}

		for _, e := range result.Entries {
			_, _ = s.CreateEntry(feed.ID, e.GUID, e.URL, e.Title, e.Author, e.Summary, e.Content, e.PublishedAt)
		}

		fmt.Fprintf(cmd.OutOrStdout(), "Added: %s (%d entries)\n", feed.Title, len(result.Entries))
		return nil
	},
}

func init() {
	rootCmd.AddCommand(addCmd)
}
