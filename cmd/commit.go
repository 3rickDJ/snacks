package cmd

import (
	"fmt"
	"strings"
	"time"

	"github.com/gentleman-programming/edo/internal/config"
	"github.com/gentleman-programming/edo/internal/repo"

	"github.com/spf13/cobra"
)

var commitMessage string

var commitCmd = &cobra.Command{
	Use:   "commit",
	Short: "Commit staged changes",
	Long:  "Save the current state of all staged files in the edo repository.",
	RunE: func(cmd *cobra.Command, args []string) error {
		r, err := repo.Open()
		if err != nil {
			return fmt.Errorf("edo not initialized. Run 'edo init' first")
		}

		// If no message provided, generate one
		if commitMessage == "" {
			commitMessage = fmt.Sprintf("edo: update tracked files (%s)", time.Now().Format("2006-01-02 15:04:05"))
		}

		// Also stage config.yaml
		repo.StageFile(r, config.ConfigFile)

		// Check if there are staged changes
		status, err := repo.GetWorktreeStatus(r)
		if err != nil {
			return fmt.Errorf("failed to get status: %w", err)
		}

		hasStaged := false
		for _, s := range status {
			if s.Staging != ' ' && s.Staging != '?' {
				hasStaged = true
				break
			}
		}

		if !hasStaged {
			fmt.Println("Nothing to commit. Use 'edo add <file>' first.")
			return nil
		}

		if err := repo.Commit(r, commitMessage); err != nil {
			return fmt.Errorf("failed to commit: %w", err)
		}

		// Show what was committed
		var files []string
		for path, s := range status {
			if s.Staging != ' ' && s.Staging != '?' {
				files = append(files, path)
			}
		}

		fmt.Printf("Committed: %s\n", commitMessage)
		fmt.Printf("Files: %s\n", strings.Join(files, ", "))

		return nil
	},
}

func init() {
	commitCmd.Flags().StringVarP(&commitMessage, "message", "m", "", "Commit message")
	rootCmd.AddCommand(commitCmd)
}
