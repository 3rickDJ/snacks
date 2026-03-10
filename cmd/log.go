package cmd

import (
	"fmt"

	"github.com/gentleman-programming/edo/internal/repo"

	git "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/spf13/cobra"
)

var logCount int

// ANSI color codes
const (
	colorReset  = "\033[0m"
	colorYellow = "\033[33m"
	colorCyan   = "\033[36m"
	colorGray   = "\033[90m"
)

var logCmd = &cobra.Command{
	Use:   "log",
	Short: "Show commit history",
	Long:  "Display the git log of the edo repository.",
	RunE: func(cmd *cobra.Command, args []string) error {
		r, err := repo.Open()
		if err != nil {
			return fmt.Errorf("edo not initialized. Run 'edo init' first")
		}

		ref, err := r.Head()
		if err != nil {
			return fmt.Errorf("no commits yet")
		}

		iter, err := r.Log(&git.LogOptions{From: ref.Hash()})
		if err != nil {
			return fmt.Errorf("failed to get log: %w", err)
		}

		count := 0
		err = iter.ForEach(func(c *object.Commit) error {
			if logCount > 0 && count >= logCount {
				return fmt.Errorf("stop")
			}
			count++

			hash := c.Hash.String()[:8]
			fmt.Printf("%s%s%s %s\n", colorYellow, hash, colorReset, c.Message)
			fmt.Printf("  %s%s%s %s<%s>%s\n",
				colorGray, c.Author.When.Format("2006-01-02 15:04:05"), colorReset,
				colorCyan, c.Author.Email, colorReset)

			return nil
		})

		if err != nil && err.Error() != "stop" {
			return err
		}

		return nil
	},
}

func init() {
	logCmd.Flags().IntVarP(&logCount, "count", "n", 0, "Limit number of commits shown")
	rootCmd.AddCommand(logCmd)
}
