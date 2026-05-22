package cmd

import (
	"fmt"

	"github.com/EwanGreer/feed/internal/config"
	"github.com/EwanGreer/feed/internal/fetcher"
	"github.com/EwanGreer/feed/internal/store"
	"github.com/spf13/cobra"
)

var refreshCmd = &cobra.Command{
	Use:   "refresh",
	Short: "Fetch all feeds (one-shot, no TUI)",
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

		feeds, err := s.ListFeeds()
		if err != nil {
			return err
		}

		f := fetcher.New(cfg.UserAgent)

		for _, feed := range feeds {
			result, err := f.Fetch(feed.URL, feed.ETag, feed.LastModified)
			if err != nil {
				fmt.Fprintf(cmd.ErrOrStderr(), "Error fetching %s: %v\n", feed.Title, err)
				continue
			}
			if result.NotModified {
				fmt.Fprintf(cmd.OutOrStdout(), "%s: not modified\n", feed.Title)
				continue
			}

			var newCount int
			for _, e := range result.Entries {
				entry, _ := s.CreateEntry(feed.ID, e.GUID, e.URL, e.Title, e.Author, e.Summary, e.Content, e.PublishedAt)
				if entry != nil {
					newCount++
				}
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%s: %d new entries\n", feed.Title, newCount)
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(refreshCmd)
}
