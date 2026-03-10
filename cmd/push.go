package cmd

import (
	"fmt"

	"github.com/gentleman-programming/edo/internal/repo"

	git "github.com/go-git/go-git/v5"
	gitconfig "github.com/go-git/go-git/v5/config"
	"github.com/spf13/cobra"
)

var pushCmd = &cobra.Command{
	Use:   "push",
	Short: "Push to remote repository",
	Long:  "Push the edo repository to the configured remote origin.",
	RunE: func(cmd *cobra.Command, args []string) error {
		r, err := repo.Open()
		if err != nil {
			return fmt.Errorf("edo not initialized. Run 'edo init' first")
		}

		fmt.Println("Pushing to remote...")
		err = r.Push(&git.PushOptions{
			RemoteName: "origin",
			RefSpecs:   []gitconfig.RefSpec{"refs/heads/*:refs/heads/*"},
		})
		if err != nil {
			if err == git.NoErrAlreadyUpToDate {
				fmt.Println("Already up to date.")
				return nil
			}
			return fmt.Errorf("failed to push: %w", err)
		}

		fmt.Println("Push complete.")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(pushCmd)
}
