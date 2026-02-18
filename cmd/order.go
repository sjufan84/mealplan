package cmd

import (
	"bufio"
	"context"
	"fmt"
	"os"

	"mealplan/internal/instacart"

	"github.com/spf13/cobra"
)

func newOrderCmd() *cobra.Command {
	orderCmd := &cobra.Command{
		Use:   "order",
		Short: "Push recipes or shopping lists to Instacart",
	}

	orderCmd.AddCommand(newOrderCreateCmd())
	orderCmd.AddCommand(newOrderRecipeCmd())

	return orderCmd
}

func newOrderCreateCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "create",
		Short: "Send current shopping list to Instacart",
		RunE: func(cmd *cobra.Command, args []string) error {
			st, cfg, err := requireStore()
			if err != nil {
				return err
			}

			list, ok := st.LastShoppingList()
			if !ok {
				return fmt.Errorf("no shopping list generated yet")
			}

			fmt.Println("Pushing shopping list to Instacart...")
			client := instacart.New(cfg.Instacart.Endpoint)
			url, err := client.CreateShoppingList(context.Background(), list.Title, list.Items)
			if err != nil {
				return err
			}
			if url == "" {
				fmt.Println("Order created, but no URL was returned by Instacart.")
				return nil
			}

			fmt.Printf("Order created! View at: %s\n", url)
			return maybeOpenBrowser(url)
		},
	}
}

func newOrderRecipeCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "recipe <id>",
		Short: "Send single recipe to Instacart",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			st, cfg, err := requireStore()
			if err != nil {
				return err
			}

			recipe, ok := st.GetRecipe(args[0])
			if !ok {
				return fmt.Errorf("recipe %q not found", args[0])
			}

			client := instacart.New(cfg.Instacart.Endpoint)
			fmt.Println("Pushing recipe to Instacart...")
			url, err := client.CreateRecipe(context.Background(), recipe)
			if err != nil {
				return err
			}

			if url == "" {
				fmt.Println("Recipe pushed, but no URL was returned by Instacart.")
				return nil
			}

			fmt.Printf("Recipe created! View at: %s\n", url)
			return maybeOpenBrowser(url)
		},
	}
}

func maybeOpenBrowser(url string) error {
	reader := bufio.NewReader(os.Stdin)
	answer, err := promptString(reader, "Open in browser? [Y/n]: ")
	if err != nil {
		return err
	}
	if !yes(answer, true) {
		return nil
	}
	if err := openInBrowser(url); err != nil {
		return fmt.Errorf("open browser: %w", err)
	}
	return nil
}
