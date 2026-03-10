package cmd

import (
	"fmt"
	"strings"

	"github.com/gentleman-programming/edo/internal/config"
	edotemplate "github.com/gentleman-programming/edo/internal/template"
	"github.com/gentleman-programming/edo/internal/repo"

	"github.com/spf13/cobra"
)

var templateCmd = &cobra.Command{
	Use:   "template <file> <value=VarName> [value=VarName...]",
	Short: "Create a template from a tracked file",
	Long: `Convert a tracked file into a template by replacing literal values with variables.

Example:
  edo template /etc/nginx/nginx.conf "192.168.1.100=InternalIP" "mydb.local=DBHost"

This creates a template where '192.168.1.100' is replaced with '{{{ .InternalIP }}}'
and 'mydb.local' is replaced with '{{{ .DBHost }}}'.

Then use 'edo set InternalIP 10.0.0.50' and 'edo apply' to hydrate.`,
	Args: cobra.MinimumNArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		filePath := args[0]
		replacements := make(map[string]string)

		for _, arg := range args[1:] {
			parts := strings.SplitN(arg, "=", 2)
			if len(parts) != 2 {
				return fmt.Errorf("invalid replacement format '%s', use 'value=VarName'", arg)
			}
			replacements[parts[0]] = parts[1]
		}

		// Resolve absolute path
		cfg, err := config.Load()
		if err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}

		// Find the tracked file
		found := false
		for i, tf := range cfg.TrackedFiles {
			if tf.SourcePath == filePath || strings.HasSuffix(tf.SourcePath, filePath) {
				// Save template
				if err := edotemplate.SaveTemplate(tf.SourcePath, replacements); err != nil {
					return fmt.Errorf("failed to create template: %w", err)
				}

				// Mark as template
				cfg.TrackedFiles[i].IsTemplate = true
				found = true

				fmt.Printf("Template created for: %s\n", tf.SourcePath)
				fmt.Println("Replacements:")
				for val, varName := range replacements {
					fmt.Printf("  '%s' -> {{{ .%s }}}\n", val, varName)
				}
				break
			}
		}

		if !found {
			return fmt.Errorf("file '%s' is not tracked. Run 'edo add %s' first", filePath, filePath)
		}

		// Save config
		if err := config.Save(cfg); err != nil {
			return fmt.Errorf("failed to save config: %w", err)
		}

		// Stage the template
		r, err := repo.Open()
		if err == nil {
			repo.StageFile(r, "templates")
			repo.StageFile(r, config.ConfigFile)
		}

		fmt.Println("\nUse 'edo set <VarName> <value>' to configure values.")
		fmt.Println("Use 'edo apply' to hydrate and write to disk.")

		return nil
	},
}

func init() {
	rootCmd.AddCommand(templateCmd)
}
