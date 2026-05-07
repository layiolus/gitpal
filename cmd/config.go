package cmd

import (
	"fmt"

	"github.com/fatih/color"
	"github.com/layi/gitpal/internal/config"
	"github.com/spf13/cobra"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage gitpal configuration",
	Long: `Manage your gitpal settings stored in ~/.gitpal.yaml

Available keys:
  openai_api_key   Your OpenAI API key
  model            OpenAI model to use (default: gpt-4o)
  default_base     Default base branch (default: main)
  github_owner     Your GitHub username or org
  github_repo      Your GitHub repository name

Example:
  gitpal config set openai_api_key sk-...
  gitpal config set default_base develop
  gitpal config get model`,
}

var configSetCmd = &cobra.Command{
	Use:   "set [key] [value]",
	Short: "Set a configuration value",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		key, value := args[0], args[1]
		if err := config.Set(key, value); err != nil {
			return fmt.Errorf("could not save config: %w", err)
		}
		color.Green("✓ Set %s", key)
		return nil
	},
}

var configGetCmd = &cobra.Command{
	Use:   "get [key]",
	Short: "Get a configuration value",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		key := args[0]
		val := config.Get(key)
		if val == "" {
			color.Yellow("  %s is not set", key)
		} else {
			// Mask API keys
			if key == "openai_api_key" && len(val) > 8 {
				val = val[:8] + "••••••••"
			}
			fmt.Printf("  %s = %s\n", key, val)
		}
		return nil
	},
}

var configListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all configuration values",
	RunE: func(cmd *cobra.Command, args []string) error {
		keys := []string{"openai_api_key", "model", "default_base", "github_owner", "github_repo"}
		fmt.Println("Current gitpal configuration (~/.gitpal.yaml):\n")
		for _, k := range keys {
			val := config.Get(k)
			if val == "" {
				color.Yellow("  %-20s (not set)", k)
			} else {
				if k == "openai_api_key" && len(val) > 8 {
					val = val[:8] + "••••••••"
				}
				color.Green("  %-20s %s", k, val)
			}
		}
		return nil
	},
}

func init() {
	configCmd.AddCommand(configSetCmd)
	configCmd.AddCommand(configGetCmd)
	configCmd.AddCommand(configListCmd)
}
