package cmd

import (
	"fmt"
	"strings"

	cfgpkg "mealplan/config"
	"mealplan/internal/store"

	"github.com/spf13/cobra"
)

var (
	configPath string
	dataPath   string

	appConfig *cfgpkg.Config
	appStore  *store.Store
)

var rootCmd = &cobra.Command{
	Use:   "mealplan",
	Short: "Weekly meal planning CLI",
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		if appConfig != nil && appStore != nil {
			return nil
		}

		cfg, err := cfgpkg.Load(configPath)
		if err != nil {
			return err
		}
		appConfig = cfg

		storePath := strings.TrimSpace(dataPath)
		if storePath == "" {
			storePath = appConfig.DataPath
		}

		st, err := store.New(storePath)
		if err != nil {
			return err
		}
		appStore = st
		return nil
	},
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.PersistentFlags().StringVar(&configPath, "config", "", "path to config file (default ~/.mealplan/config.yaml)")
	rootCmd.PersistentFlags().StringVar(&dataPath, "data", "", "path to data file (default ~/.mealplan/data.json)")

	rootCmd.AddCommand(newRecipeCmd())
	rootCmd.AddCommand(newPlanCmd())
	rootCmd.AddCommand(newShopCmd())
	rootCmd.AddCommand(newOrderCmd())
}

func requireStore() (*store.Store, *cfgpkg.Config, error) {
	if appStore == nil || appConfig == nil {
		return nil, nil, fmt.Errorf("application context not initialized")
	}
	return appStore, appConfig, nil
}
