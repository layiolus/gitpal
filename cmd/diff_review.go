package cmd

import (
	"fmt"

	"github.com/fatih/color"
	"github.com/layi/gitpal/internal/ai"
	"github.com/layi/gitpal/internal/git"
	"github.com/spf13/cobra"
)

var diffReviewCmd = &cobra.Command{
	Use:   "diff-review",
	Short: "Get an AI code review of your current git diff",
	RunE: func(cmd *cobra.Command, args []string) error {
		diff, err := git.Diff()
		if err != nil {
			return err
		}

		// Truncate very large diffs to avoid token limits
		if len(diff) > 8000 {
			diff = diff[:8000] + "\n... (diff truncated)"
		}

		color.Cyan("Reviewing your changes...\n")

		system := `You are a senior software engineer doing a code review. 
Given a git diff, provide concise, actionable feedback.
Focus on:
- Bugs or logic errors
- Security issues
- Performance concerns
- Code clarity and naming
Format your response with clear sections. Be direct and specific.
If the code looks good, say so briefly and highlight what was done well.`

		result, err := ai.Complete(system, fmt.Sprintf("Please review this diff:\n\n%s", diff))
		if err != nil {
			return err
		}

		fmt.Println()
		fmt.Println(result)
		return nil
	},
}
