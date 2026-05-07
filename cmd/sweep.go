package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/fatih/color"
	"github.com/layi/gitpal/internal/config"
	"github.com/layi/gitpal/internal/git"
	"github.com/spf13/cobra"
)

var sweepForce bool

var sweepCmd = &cobra.Command{
	Use:   "sweep",
	Short: "Delete local branches that have already been merged",
	RunE: func(cmd *cobra.Command, args []string) error {
		base := config.DefaultBase()
		branches, err := git.MergedBranches(base)
		if err != nil {
			return fmt.Errorf("could not get merged branches: %w", err)
		}

		if len(branches) == 0 {
			color.Green("✓ No merged branches to clean up.")
			return nil
		}

		color.Yellow("The following branches have been merged into %s:", base)
		for _, b := range branches {
			fmt.Printf("  • %s\n", b)
		}

		if !sweepForce {
			fmt.Print("\nDelete all of the above? [y/N] ")
			reader := bufio.NewReader(os.Stdin)
			answer, _ := reader.ReadString('\n')
			answer = strings.TrimSpace(strings.ToLower(answer))
			if answer != "y" && answer != "yes" {
				color.Yellow("Aborted.")
				return nil
			}
		}

		deleted := 0
		for _, b := range branches {
			if err := git.DeleteBranch(b); err != nil {
				color.Red("  ✗ Could not delete %s: %v", b, err)
			} else {
				color.Green("  ✓ Deleted %s", b)
				deleted++
			}
		}

		fmt.Printf("\nDeleted %d branch(es).\n", deleted)
		return nil
	},
}

func init() {
	sweepCmd.Flags().BoolVarP(&sweepForce, "force", "f", false, "Skip confirmation prompt")
}
