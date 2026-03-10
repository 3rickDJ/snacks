package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/gentleman-programming/edo/internal/config"
	"github.com/gentleman-programming/edo/internal/repo"

	"github.com/spf13/cobra"
)

var removeCmd = &cobra.Command{
	Use:     "remove <file> [file...]",
	Aliases: []string{"rm"},
	Short:   "Stop tracking files",
	Long:    "Remove files from edo tracking. This does NOT delete the files from disk.",
	Args:    cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}

		edoDir := config.EdoDir()

		for _, filePath := range args {
			absPath, err := filepath.Abs(filePath)
			if err != nil {
				absPath = filePath
			}

			if !cfg.IsTracked(absPath) {
				fmt.Printf("Not tracked: %s\n", absPath)
				continue
			}

			// Remove from repo
			repoPath := config.SourceToRepoPath(absPath)
			repoFilePath := filepath.Join(edoDir, repoPath)
			os.Remove(repoFilePath)

			// Remove from config
			cfg.RemoveTrackedFile(absPath)
			fmt.Printf("- %s\n", absPath)
		}

		if err := config.Save(cfg); err != nil {
			return fmt.Errorf("failed to save config: %w", err)
		}

		// Stage the changes
		r, err := repo.Open()
		if err == nil {
			repo.StageFile(r, config.ConfigFile)
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(removeCmd)
}
