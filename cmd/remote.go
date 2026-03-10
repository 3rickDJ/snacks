package cmd

import (
	"fmt"

	"github.com/gentleman-programming/edo/internal/repo"

	"github.com/spf13/cobra"
)

var remoteCmd = &cobra.Command{
	Use:   "remote <url>",
	Short: "Set the remote origin URL",
	Long:  "Configure a git remote for pushing/pulling your edo repository.",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		r, err := repo.Open()
		if err != nil {
			return fmt.Errorf("edo not initialized. Run 'edo init' first")
		}

		url := args[0]
		if err := repo.SetRemote(r, "origin", url); err != nil {
			return fmt.Errorf("failed to set remote: %w", err)
		}

		fmt.Printf("Remote origin set to: %s\n", url)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(remoteCmd)
}
