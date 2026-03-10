package cmd

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/gentleman-programming/edo/internal/config"
	edodiff "github.com/gentleman-programming/edo/internal/diff"

	"github.com/spf13/cobra"
)

var diffCmd = &cobra.Command{
	Use:   "diff [file...]",
	Short: "Show inline diff for tracked files",
	Long:  "Show what changed between the tracked version in edo and the current file on disk.",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}

		edoDir := config.EdoDir()
		shown := 0

		for _, tf := range cfg.TrackedFiles {
			// Filter by args if provided
			if len(args) > 0 {
				match := false
				for _, arg := range args {
					abs, _ := filepath.Abs(arg)
					if tf.SourcePath == abs || strings.HasSuffix(tf.SourcePath, arg) {
						match = true
						break
					}
				}
				if !match {
					continue
				}
			}

			repoFilePath := filepath.Join(edoDir, tf.RepoPath)
			diffOutput, changed, err := edodiff.UnifiedDiff(tf.SourcePath, repoFilePath)
			if err != nil {
				fmt.Printf("Error reading %s: %v\n", tf.SourcePath, err)
				continue
			}

			if changed {
				fmt.Printf("\033[1m%s\033[0m\n", tf.SourcePath)
				fmt.Println(diffOutput)
				shown++
			}
		}

		if shown == 0 {
			fmt.Println("No differences found.")
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(diffCmd)
}
