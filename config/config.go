package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

const (
	defaultDirName    = ".mealplan"
	defaultConfigName = "config"
	defaultConfigType = "yaml"
)

type InstacartConfig struct {
	Endpoint string `mapstructure:"endpoint" yaml:"endpoint"`
}

type Config struct {
	DefaultServings int             `mapstructure:"default_servings" yaml:"default_servings"`
	Meals           []string        `mapstructure:"meals" yaml:"meals"`
	Instacart       InstacartConfig `mapstructure:"instacart" yaml:"instacart"`
	Pantry          []string        `mapstructure:"pantry" yaml:"pantry"`

	ConfigPath string `mapstructure:"-" yaml:"-"`
	DataPath   string `mapstructure:"-" yaml:"-"`
	RootDir    string `mapstructure:"-" yaml:"-"`
}

func Load(configPath string) (*Config, error) {
	rootDir, resolvedConfigPath, err := resolvePaths(configPath)
	if err != nil {
		return nil, err
	}

	if err := os.MkdirAll(rootDir, 0o755); err != nil {
		return nil, fmt.Errorf("create config directory: %w", err)
	}

	v := viper.New()
	setDefaults(v)

	v.SetConfigType(defaultConfigType)
	v.SetConfigFile(resolvedConfigPath)

	if _, err := os.Stat(resolvedConfigPath); errors.Is(err, os.ErrNotExist) {
		if err := writeDefaultConfig(resolvedConfigPath); err != nil {
			return nil, err
		}
	}

	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("decode config: %w", err)
	}

	cfg.RootDir = rootDir
	cfg.ConfigPath = resolvedConfigPath
	cfg.DataPath = filepath.Join(rootDir, "data.json")

	if len(cfg.Meals) == 0 {
		cfg.Meals = []string{"breakfast", "lunch", "dinner"}
	}
	if cfg.DefaultServings <= 0 {
		cfg.DefaultServings = 2
	}
	if cfg.Instacart.Endpoint == "" {
		cfg.Instacart.Endpoint = "https://mcp.dev.instacart.tools/mcp"
	}

	return &cfg, nil
}

func resolvePaths(configPath string) (rootDir string, resolvedConfigPath string, err error) {
	if configPath != "" {
		resolvedConfigPath = configPath
		rootDir = filepath.Dir(configPath)
		return rootDir, resolvedConfigPath, nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", "", fmt.Errorf("resolve home dir: %w", err)
	}
	rootDir = filepath.Join(home, defaultDirName)
	resolvedConfigPath = filepath.Join(rootDir, defaultConfigName+"."+defaultConfigType)
	return rootDir, resolvedConfigPath, nil
}

func setDefaults(v *viper.Viper) {
	v.SetDefault("default_servings", 2)
	v.SetDefault("meals", []string{"breakfast", "lunch", "dinner"})
	v.SetDefault("instacart.endpoint", "https://mcp.dev.instacart.tools/mcp")
	v.SetDefault("pantry", []string{"salt", "pepper", "olive oil", "butter", "garlic"})
}

func writeDefaultConfig(path string) error {
	defaultConfig := `default_servings: 2
meals:
  - breakfast
  - lunch
  - dinner
instacart:
  endpoint: https://mcp.dev.instacart.tools/mcp
pantry:
  - salt
  - pepper
  - olive oil
  - butter
  - garlic
`
	if err := os.WriteFile(path, []byte(defaultConfig), 0o644); err != nil {
		return fmt.Errorf("write default config: %w", err)
	}
	return nil
}
