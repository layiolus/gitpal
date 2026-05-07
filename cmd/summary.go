package cmd

import (
	"fmt"

	"github.com/fatih/color"
	"github.com/layi/gitpal/internal/ai"
	"github.com/layi/gitpal/internal/config"
	"github.com/layi/gitpal/internal/git"
	"github.com/spf13/cobra"
)

var summaryBase string

var summaryCmd = &cobra.Command{
	Use:   "summary",
	Short: "Generate a PR description from your commit history",
	RunE: func(cmd *cobra.Command, args []string) error {
		base := summaryBase
		if base == "" {
			base = config.DefaultBase()
		}

		branch, err := git.CurrentBranch()
		if err != nil {
			return fmt.Errorf("could not get current branch: %w", err)
		}

		commits, err := git.CommitsSince(base)
		if err != nil {
			return fmt.Errorf("could not get commits: %w", err)
		}

		if commits == "" {
			return fmt.Errorf("no commits found between %s and %s", base, branch)
		}

		color.Cyan("Generating PR description for %s → %s...\n", branch, base)

		system := `You are a helpful engineering assistant. Given a list of git commit messages, 
write a clear and concise pull request description. 
Format it with:
- A one-line summary title
- A "What changed" section with 2-4 bullet points
- A "Why" section explaining the motivation (infer from the commits)
Keep it professional and brief.`

		prompt := fmt.Sprintf("Branch: %s\nBase: %s\n\nCommits:\n%s", branch, base, commits)

		result, err := ai.Complete(system, prompt)
		if err != nil {
			return err
		}

		fmt.Println()
		fmt.Println(result)
		return nil
	},
}

func init() {
	summaryCmd.Flags().StringVarP(&summaryBase, "base", "b", "", "Base branch to compare against (default: from config)")
}
