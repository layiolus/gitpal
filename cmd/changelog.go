package cmd

import (
	"fmt"

	"github.com/fatih/color"
	"github.com/layi/gitpal/internal/ai"
	"github.com/layi/gitpal/internal/git"
	"github.com/spf13/cobra"
)

var changelogCmd = &cobra.Command{
	Use:   "changelog [from-tag] [to-tag]",
	Short: "Generate a changelog between two git tags",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		from, to := args[0], args[1]

		// Validate tags exist
		tags, err := git.Tags()
		if err != nil {
			return fmt.Errorf("could not list tags: %w", err)
		}
		tagSet := make(map[string]bool)
		for _, t := range tags {
			tagSet[t] = true
		}
		if !tagSet[from] {
			return fmt.Errorf("tag %q not found. Available tags: %v", from, tags)
		}
		if !tagSet[to] {
			return fmt.Errorf("tag %q not found. Available tags: %v", to, tags)
		}

		commits, err := git.CommitsBetweenTags(from, to)
		if err != nil {
			return fmt.Errorf("could not get commits: %w", err)
		}

		if commits == "" {
			return fmt.Errorf("no commits found between %s and %s", from, to)
		}

		color.Cyan("Generating changelog from %s → %s...\n", from, to)

		system := `You are a technical writer generating a software changelog.
Given a list of git commits, produce a clean, user-facing changelog.
Group changes into categories: Features, Bug Fixes, Improvements, and Other.
Only include categories that have entries. Use clear, non-technical language where possible.
Format as markdown.`

		prompt := fmt.Sprintf("Generate a changelog from tag %s to %s.\n\nCommits:\n%s", from, to, commits)

		result, err := ai.Complete(system, prompt)
		if err != nil {
			return err
		}

		fmt.Println()
		fmt.Println(result)
		return nil
	},
}
