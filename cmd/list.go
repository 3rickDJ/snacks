package cmd

import (
	"fmt"

	"github.com/gentleman-programming/edo/internal/config"

	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:     "list",
	Aliases: []string{"ls"},
	Short:   "List all tracked files",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}

		if len(cfg.TrackedFiles) == 0 {
			fmt.Println("No files tracked. Use 'edo add <file>' to start tracking.")
			return nil
		}

		fmt.Printf("Tracked files (%d):\n", len(cfg.TrackedFiles))
		for _, tf := range cfg.TrackedFiles {
			templateMark := ""
			if tf.IsTemplate {
				templateMark = " [template]"
			}
			fmt.Printf("  %s%s\n", tf.SourcePath, templateMark)
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}
