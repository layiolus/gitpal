package cmd

import (
	"fmt"
	"time"

	"github.com/fatih/color"
	"github.com/layi/gitpal/internal/git"
	"github.com/spf13/cobra"
)

var staleDays int

var staleCmd = &cobra.Command{
	Use:   "stale",
	Short: "List branches that haven't had a commit in N days",
	RunE: func(cmd *cobra.Command, args []string) error {
		branches, err := git.AllLocalBranches()
		if err != nil {
			return fmt.Errorf("could not list branches: %w", err)
		}

		cutoff := time.Now().AddDate(0, 0, -staleDays)
		found := false

		fmt.Printf("Branches with no commits in the last %d days:\n\n", staleDays)

		for _, b := range branches {
			t, err := git.BranchLastCommitTime(b)
			if err != nil {
				continue
			}
			if t.Before(cutoff) {
				age := int(time.Since(t).Hours() / 24)
				color.Yellow("  • %-30s last commit %d days ago (%s)", b, age, t.Format("Jan 2, 2006"))
				found = true
			}
		}

		if !found {
			color.Green("✓ No stale branches found (threshold: %d days).", staleDays)
		}

		return nil
	},
}

func init() {
	staleCmd.Flags().IntVarP(&staleDays, "days", "d", 30, "Number of days of inactivity to consider a branch stale")
}
