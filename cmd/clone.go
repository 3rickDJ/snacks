package cmd

import (
	"fmt"

	"github.com/gentleman-programming/edo/internal/config"

	git "github.com/go-git/go-git/v5"
	"github.com/spf13/cobra"
)

var cloneCmd = &cobra.Command{
	Use:   "clone <url>",
	Short: "Clone an existing edo repository",
	Long:  "Clone a remote edo repository into ~/.edo. Use 'edo restore --all' after to apply configs.",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		url := args[0]
		edoDir := config.EdoDir()

		fmt.Printf("Cloning %s into %s...\n", url, edoDir)

		_, err := git.PlainClone(edoDir, false, &git.CloneOptions{
			URL:      url,
			Progress: cmd.OutOrStdout(),
		})
		if err != nil {
			return fmt.Errorf("failed to clone: %w", err)
		}

		fmt.Println("\nClone complete.")
		fmt.Println("Run 'edo restore --all' to apply tracked configs to this machine.")
		fmt.Println("Run 'edo apply' to hydrate templates with your values.")

		return nil
	},
}

func init() {
	rootCmd.AddCommand(cloneCmd)
}
