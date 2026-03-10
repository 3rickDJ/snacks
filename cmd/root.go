package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "edo",
	Short: "edo - track and version any file on your system",
	Long: `edo is a standalone dotfile and config manager that can track ANY file
on your system, not just files in your home directory. It uses an embedded
git repository at ~/.edo to version your configs across Windows, Linux, and macOS.

Features:
  - Track files anywhere on the filesystem
  - Embedded git (no git installation required)
  - Template hydration for config files with variables
  - Cross-platform with sane defaults
  - Inline diffs to see what changed`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
