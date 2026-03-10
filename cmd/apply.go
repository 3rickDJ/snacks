package cmd

import (
	"fmt"

	"github.com/gentleman-programming/edo/internal/config"
	edotemplate "github.com/gentleman-programming/edo/internal/template"

	"github.com/spf13/cobra"
)

var applyCmd = &cobra.Command{
	Use:   "apply",
	Short: "Apply templates to disk",
	Long: `Hydrate all template files with configured values and write them to their
target locations on disk. Use 'edo set <key> <value>' to configure template values.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}

		if len(cfg.TemplateValues) == 0 {
			fmt.Println("No template values configured. Use 'edo set <key> <value>' to add values.")
			return nil
		}

		applied := 0
		for _, tf := range cfg.TrackedFiles {
			if !tf.IsTemplate {
				continue
			}

			fmt.Printf("Applying template: %s\n", tf.SourcePath)
			if err := edotemplate.ApplyTemplate(tf, cfg.TemplateValues); err != nil {
				fmt.Printf("  Error: %v\n", err)
				continue
			}
			fmt.Printf("  -> Written to %s\n", tf.SourcePath)
			applied++
		}

		if applied == 0 {
			fmt.Println("No template files to apply. Mark files with 'edo add -t <file>'.")
		} else {
			fmt.Printf("\nApplied %d template(s).\n", applied)
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(applyCmd)
}
