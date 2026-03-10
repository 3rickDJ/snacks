package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/gentleman-programming/edo/internal/config"
	"github.com/gentleman-programming/edo/internal/repo"

	"github.com/spf13/cobra"
)

var addTemplate bool

var addCmd = &cobra.Command{
	Use:   "add <file> [file...]",
	Short: "Track and stage files",
	Long:  "Copy files into the edo repository and stage them for the next commit.",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		r, err := repo.Open()
		if err != nil {
			return fmt.Errorf("edo not initialized. Run 'edo init' first")
		}

		cfg, err := config.Load()
		if err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}

		for _, filePath := range args {
			absPath, err := filepath.Abs(filePath)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error resolving path %s: %v\n", filePath, err)
				continue
			}

			// Check file exists
			if _, err := os.Stat(absPath); os.IsNotExist(err) {
				fmt.Fprintf(os.Stderr, "File not found: %s\n", absPath)
				continue
			}

			// Copy to repo
			repoPath, err := repo.CopyFileToRepo(absPath)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error copying %s: %v\n", absPath, err)
				continue
			}

			// Stage it
			if err := repo.StageFile(r, repoPath); err != nil {
				fmt.Fprintf(os.Stderr, "Error staging %s: %v\n", absPath, err)
				continue
			}

			// Update config if not already tracked
			if !cfg.IsTracked(absPath) {
				cfg.AddTrackedFile(absPath, repoPath, addTemplate)
			}

			fmt.Printf("+ %s\n", absPath)
		}

		// Save updated config and stage it
		if err := config.Save(cfg); err != nil {
			return fmt.Errorf("failed to save config: %w", err)
		}
		repo.StageFile(r, config.ConfigFile)

		return nil
	},
}

func init() {
	addCmd.Flags().BoolVarP(&addTemplate, "template", "t", false, "Mark this file as a template for hydration")
	rootCmd.AddCommand(addCmd)
}
