package cmd

import (
	"fmt"

	"github.com/gentleman-programming/edo/internal/config"
	"github.com/gentleman-programming/edo/internal/defaults"
	"github.com/gentleman-programming/edo/internal/repo"

	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize edo repository at ~/.edo",
	Long:  "Creates the edo directory structure and git repository, then scans for common config files to track.",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("Initializing edo...")

		// Init the git repo
		r, err := repo.Init()
		if err != nil {
			return fmt.Errorf("failed to initialize: %w", err)
		}

		// Create default config
		cfg := &config.Config{
			TrackedFiles:   []config.TrackedFile{},
			TemplateValues: config.TemplateValues{},
		}

		// Scan for existing default files
		existing := defaults.ScanExisting()

		if len(existing) > 0 {
			fmt.Println("\nFound config files on your system:")
			for _, f := range existing {
				fmt.Printf("  %s - %s\n", f.Path, f.Description)
			}

			fmt.Println("\nTracking found files...")
			for _, f := range existing {
				repoPath, err := repo.CopyFileToRepo(f.Path)
				if err != nil {
					fmt.Printf("  Warning: could not copy %s: %v\n", f.Path, err)
					continue
				}
				cfg.AddTrackedFile(f.Path, repoPath, false)
				fmt.Printf("  + %s\n", f.Path)
			}
		} else {
			fmt.Println("\nNo common config files found. Use 'edo add <file>' to start tracking files.")
		}

		// Save config
		if err := config.Save(cfg); err != nil {
			return fmt.Errorf("failed to save config: %w", err)
		}

		// Stage everything and make initial commit
		if err := repo.StageAll(r); err != nil {
			return fmt.Errorf("failed to stage files: %w", err)
		}

		if err := repo.InitialCommit(r); err != nil {
			return fmt.Errorf("failed to create initial commit: %w", err)
		}

		fmt.Printf("\nedo initialized at %s\n", config.EdoDir())
		fmt.Printf("Tracking %d files.\n", len(cfg.TrackedFiles))
		fmt.Println("\nNext steps:")
		fmt.Println("  edo add <file>    - Track additional files")
		fmt.Println("  edo status        - See what changed")
		fmt.Println("  edo commit -m ''  - Save current state")

		return nil
	},
}

func init() {
	rootCmd.AddCommand(initCmd)
}
