package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

const configFileName = ".gitpal"

func init() {
	home, err := os.UserHomeDir()
	if err != nil {
		return
	}
	viper.SetConfigName(configFileName)
	viper.SetConfigType("yaml")
	viper.AddConfigPath(home)
	viper.ReadInConfig()
}

func Get(key string) string {
	return viper.GetString(key)
}

func Set(key, value string) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("could not find home directory: %w", err)
	}
	viper.Set(key, value)
	return viper.WriteConfigAs(filepath.Join(home, configFileName+".yaml"))
}

func OpenAIKey() string {
	// Check env var first, then config file
	if key := os.Getenv("OPENAI_API_KEY"); key != "" {
		return key
	}
	return Get("openai_api_key")
}

func DefaultBase() string {
	base := Get("default_base")
	if base == "" {
		return "main"
	}
	return base
}

func Model() string {
	model := Get("model")
	if model == "" {
		return "gpt-4o"
	}
	return model
}
