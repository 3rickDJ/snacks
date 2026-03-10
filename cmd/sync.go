package cmd

import (
	"fmt"

	"github.com/gentleman-programming/edo/internal/config"
	"github.com/gentleman-programming/edo/internal/repo"

	"github.com/spf13/cobra"
)

var syncCmd = &cobra.Command{
	Use:   "sync",
	Short: "Sync tracked files from disk into the repo",
	Long:  "Re-copy all tracked files from their source locations into the edo repository and stage them.",
	RunE: func(cmd *cobra.Command, args []string) error {
		r, err := repo.Open()
		if err != nil {
			return fmt.Errorf("edo not initialized. Run 'edo init' first")
		}

		cfg, err := config.Load()
		if err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}

		if len(cfg.TrackedFiles) == 0 {
			fmt.Println("No files tracked.")
			return nil
		}

		synced := 0
		for _, tf := range cfg.TrackedFiles {
			repoPath, err := repo.CopyFileToRepo(tf.SourcePath)
			if err != nil {
				fmt.Printf("  ! %s: %v\n", tf.SourcePath, err)
				continue
			}

			if err := repo.StageFile(r, repoPath); err != nil {
				fmt.Printf("  ! %s: %v\n", tf.SourcePath, err)
				continue
			}

			fmt.Printf("  ~ %s\n", tf.SourcePath)
			synced++
		}

		// Stage config too
		repo.StageFile(r, config.ConfigFile)

		fmt.Printf("\nSynced %d file(s). Use 'edo commit' to save.\n", synced)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(syncCmd)
}
