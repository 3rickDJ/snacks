package cmd

import (
	"fmt"
	"path/filepath"

	"github.com/gentleman-programming/edo/internal/config"
	edodiff "github.com/gentleman-programming/edo/internal/diff"

	"github.com/spf13/cobra"
)

var showDiff bool

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show status of tracked files",
	Long:  "Compare tracked files in the edo repository against their current state on disk.",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}

		if len(cfg.TrackedFiles) == 0 {
			fmt.Println("No files tracked. Use 'edo add <file>' to start tracking.")
			return nil
		}

		edoDir := config.EdoDir()

		fmt.Println("edo status")
		fmt.Println("==========")
		fmt.Println()

		hasChanges := false

		for _, tf := range cfg.TrackedFiles {
			repoFilePath := filepath.Join(edoDir, tf.RepoPath)
			status := edodiff.FileStatus(tf.SourcePath, repoFilePath)

			templateMark := ""
			if tf.IsTemplate {
				templateMark = " [template]"
			}

			fmt.Printf("  %s %s%s\n", status, tf.SourcePath, templateMark)

			if showDiff {
				diffOutput, changed, err := edodiff.UnifiedDiff(tf.SourcePath, repoFilePath)
				if err != nil {
					fmt.Printf("    (error: %v)\n", err)
				} else if changed {
					hasChanges = true
					fmt.Println(diffOutput)
				}
			} else {
				// Just check if changed for summary
				_, changed, _ := edodiff.UnifiedDiff(tf.SourcePath, repoFilePath)
				if changed {
					hasChanges = true
				}
			}
		}

		fmt.Println()
		fmt.Println("Legend: = in sync, M modified, D deleted from disk, ? not in repo")

		if hasChanges {
			fmt.Println()
			fmt.Println("Files have changed. Run 'edo add <file>' to update tracked copies.")
			if !showDiff {
				fmt.Println("Run 'edo status -d' to see inline diffs.")
			}
		} else {
			fmt.Println()
			fmt.Println("All tracked files are in sync.")
		}

		return nil
	},
}

func init() {
	statusCmd.Flags().BoolVarP(&showDiff, "diff", "d", false, "Show inline diffs for modified files")
	rootCmd.AddCommand(statusCmd)
}
