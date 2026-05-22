package cmd

import (
	"encoding/json"
	"fmt"

	"github.com/EwanGreer/feed/internal/config"
	"github.com/EwanGreer/feed/internal/store"
	"github.com/spf13/cobra"
)

var listJSON bool

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all feed subscriptions",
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

		if listJSON {
			enc := json.NewEncoder(cmd.OutOrStdout())
			enc.SetIndent("", "  ")
			return enc.Encode(feeds)
		}

		if len(feeds) == 0 {
			fmt.Fprintln(cmd.OutOrStdout(), "No feeds. Use 'feed add <url>' to subscribe.")
			return nil
		}

		for _, f := range feeds {
			unread, _ := s.UnreadCount(f.ID)
			fmt.Fprintf(cmd.OutOrStdout(), "%-40s %s (%d unread)\n", f.Title, f.URL, unread)
		}
		return nil
	},
}

func init() {
	listCmd.Flags().BoolVar(&listJSON, "json", false, "output as JSON")
	rootCmd.AddCommand(listCmd)
}
