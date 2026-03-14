package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var (
	configPath  string
	jsonOutput  bool
	autoApprove bool
)

var rootCmd = &cobra.Command{
	Use:   "gh-auth-app",
	Short: "GitHub operations with App auth and Telegram confirmation",
	Long: `A CLI tool that lets AI agents propose GitHub operations,
with human confirmation via Telegram before execution.

Uses GitHub App authentication (not OAuth) to scope permissions
to specific repositories.`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&configPath, "config", "config.yaml", "config file path")
	rootCmd.PersistentFlags().BoolVar(&jsonOutput, "json", false, "JSON output mode")
	rootCmd.PersistentFlags().BoolVar(&autoApprove, "auto-approve", false, "skip Telegram confirmation")
}
