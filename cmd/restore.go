package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/gentleman-programming/edo/internal/config"

	"github.com/spf13/cobra"
)

var restoreAll bool

var restoreCmd = &cobra.Command{
	Use:   "restore [file...]",
	Short: "Restore tracked files from edo to disk",
	Long:  "Overwrite files on disk with the version stored in the edo repository.",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}

		if !restoreAll && len(args) == 0 {
			return fmt.Errorf("specify files to restore or use --all")
		}

		edoDir := config.EdoDir()
		restored := 0

		for _, tf := range cfg.TrackedFiles {
			if !restoreAll {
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
			data, err := os.ReadFile(repoFilePath)
			if err != nil {
				fmt.Printf("  ! %s: %v\n", tf.SourcePath, err)
				continue
			}

			if err := os.MkdirAll(filepath.Dir(tf.SourcePath), 0755); err != nil {
				fmt.Printf("  ! %s: %v\n", tf.SourcePath, err)
				continue
			}

			if err := os.WriteFile(tf.SourcePath, data, 0644); err != nil {
				fmt.Printf("  ! %s: %v\n", tf.SourcePath, err)
				continue
			}

			fmt.Printf("  <- %s\n", tf.SourcePath)
			restored++
		}

		fmt.Printf("\nRestored %d file(s).\n", restored)
		return nil
	},
}

func init() {
	restoreCmd.Flags().BoolVarP(&restoreAll, "all", "a", false, "Restore all tracked files")
	rootCmd.AddCommand(restoreCmd)
}
