package cmd

import (
	"fmt"

	"github.com/gentleman-programming/edo/internal/config"

	"github.com/spf13/cobra"
)

var setCmd = &cobra.Command{
	Use:   "set <key> <value>",
	Short: "Set a template variable",
	Long:  "Set a key-value pair used for template hydration. These values replace {{{ .key }}} in template files.",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		key := args[0]
		value := args[1]

		cfg, err := config.Load()
		if err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}

		if cfg.TemplateValues == nil {
			cfg.TemplateValues = config.TemplateValues{}
		}

		cfg.TemplateValues[key] = value

		if err := config.Save(cfg); err != nil {
			return fmt.Errorf("failed to save config: %w", err)
		}

		fmt.Printf("Set %s = %s\n", key, value)
		return nil
	},
}

var getCmd = &cobra.Command{
	Use:   "get [key]",
	Short: "Get template variable(s)",
	Long:  "Show one or all template variables.",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}

		if len(args) == 1 {
			key := args[0]
			val, ok := cfg.TemplateValues[key]
			if !ok {
				return fmt.Errorf("key '%s' not found", key)
			}
			fmt.Printf("%s = %s\n", key, val)
		} else {
			if len(cfg.TemplateValues) == 0 {
				fmt.Println("No template values set.")
				return nil
			}
			for k, v := range cfg.TemplateValues {
				fmt.Printf("%s = %s\n", k, v)
			}
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(setCmd)
	rootCmd.AddCommand(getCmd)
}
