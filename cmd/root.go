package cmd

import (
	"fmt"
	"os"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "gitpal",
	Short: "Your AI-powered git workflow companion",
	Long: color.CyanString(`
  ██████╗ ██╗████████╗██████╗  █████╗ ██╗
 ██╔════╝ ██║╚══██╔══╝██╔══██╗██╔══██╗██║
 ██║  ███╗██║   ██║   ██████╔╝███████║██║
 ██║   ██║██║   ██║   ██╔═══╝ ██╔══██║██║
 ╚██████╔╝██║   ██║   ██║     ██║  ██║███████╗
  ╚═════╝ ╚═╝   ╚═╝   ╚═╝     ╚═╝  ╚═╝╚══════╝
`) + `
Gitpal helps you keep your git workflow clean and fast.

Commands:
  sweep       Delete merged local branches
  stale       List branches inactive for N days
  summary     Generate a PR description from commit history
  diff-review AI code review of your current diff
  changelog   Generate a changelog between two tags
  config      Manage your gitpal configuration
`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(sweepCmd)
	rootCmd.AddCommand(staleCmd)
	rootCmd.AddCommand(summaryCmd)
	rootCmd.AddCommand(diffReviewCmd)
	rootCmd.AddCommand(changelogCmd)
	rootCmd.AddCommand(configCmd)
}
