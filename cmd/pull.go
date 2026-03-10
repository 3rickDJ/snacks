package cmd

import (
	"fmt"

	"github.com/gentleman-programming/edo/internal/repo"

	git "github.com/go-git/go-git/v5"
	"github.com/spf13/cobra"
)

var pullCmd = &cobra.Command{
	Use:   "pull",
	Short: "Pull from remote repository",
	Long:  "Pull changes from the configured remote origin into the edo repository.",
	RunE: func(cmd *cobra.Command, args []string) error {
		r, err := repo.Open()
		if err != nil {
			return fmt.Errorf("edo not initialized. Run 'edo init' first")
		}

		wt, err := r.Worktree()
		if err != nil {
			return fmt.Errorf("failed to get worktree: %w", err)
		}

		fmt.Println("Pulling from remote...")
		err = wt.Pull(&git.PullOptions{
			RemoteName: "origin",
		})
		if err != nil {
			if err == git.NoErrAlreadyUpToDate {
				fmt.Println("Already up to date.")
				return nil
			}
			return fmt.Errorf("failed to pull: %w", err)
		}

		fmt.Println("Pull complete. Run 'edo restore --all' to apply pulled configs to disk.")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(pullCmd)
}
