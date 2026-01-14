package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var version = "0.1.0"

// rootCmd represents the base command
var rootCmd = &cobra.Command{
	Use:   "snapshot-compare",
	Short: "Database snapshot comparison tool",
	Long: `snapshot-compare is a CLI tool for capturing and comparing PostgreSQL database snapshots.

It helps you track what data changed in your database by capturing snapshots
before and after operations, then comparing them to identify new records.`,
	Version: version,
}

// Execute runs the root command
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	// Add subcommands
	rootCmd.AddCommand(captureCmd)
	rootCmd.AddCommand(compareCmd)
}
