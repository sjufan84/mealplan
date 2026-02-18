package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"mealplan/internal/model"
	"mealplan/internal/planner"

	"github.com/spf13/cobra"
)

func newShopCmd() *cobra.Command {
	shopCmd := &cobra.Command{
		Use:   "shop",
		Short: "Generate and view shopping lists",
	}

	shopCmd.AddCommand(newShopGenerateCmd())
	shopCmd.AddCommand(newShopShowCmd())
	shopCmd.AddCommand(newShopExportCmd())

	return shopCmd
}

func newShopGenerateCmd() *cobra.Command {
	var week string
	var includePantry bool

	cmd := &cobra.Command{
		Use:   "generate",
		Short: "Generate shopping list from a meal plan",
		RunE: func(cmd *cobra.Command, args []string) error {
			st, cfg, err := requireStore()
			if err != nil {
				return err
			}

			weekStart, err := resolveWeekStart(week)
			if err != nil {
				return err
			}
			plan, ok := st.GetPlan(weekStart)
			if !ok || len(plan.Slots) == 0 {
				return fmt.Errorf("no meal plan found for week %s", weekStart)
			}

			weekDate, _ := time.Parse(weekLayout, weekStart)
			title := fmt.Sprintf("Week of %s Meal Plan", weekDate.Format("Jan 2, 2006"))

			list, err := planner.GenerateShoppingList(plan, st.AllRecipesMap(), includePantry, cfg.Pantry, title)
			if err != nil {
				return err
			}

			if err := st.AppendShoppingList(list); err != nil {
				return err
			}
			printShoppingList(list)
			return nil
		},
	}

	cmd.Flags().StringVar(&week, "week", "", "week start date (YYYY-MM-DD)")
	cmd.Flags().BoolVar(&includePantry, "include-pantry", false, "include pantry items")
	return cmd
}

func newShopShowCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "show",
		Short: "Show last generated shopping list",
		RunE: func(cmd *cobra.Command, args []string) error {
			st, _, err := requireStore()
			if err != nil {
				return err
			}

			list, ok := st.LastShoppingList()
			if !ok {
				fmt.Println("No shopping list generated yet.")
				return nil
			}

			printShoppingList(list)
			return nil
		},
	}
}

func newShopExportCmd() *cobra.Command {
	var format string

	cmd := &cobra.Command{
		Use:   "export",
		Short: "Export last shopping list as json or markdown",
		RunE: func(cmd *cobra.Command, args []string) error {
			st, _, err := requireStore()
			if err != nil {
				return err
			}

			list, ok := st.LastShoppingList()
			if !ok {
				return fmt.Errorf("no shopping list generated yet")
			}

			dir, err := exportsDir()
			if err != nil {
				return err
			}

			stamp := time.Now().Format("20060102-150405")
			format = strings.ToLower(strings.TrimSpace(format))
			switch format {
			case "json":
				path := filepath.Join(dir, fmt.Sprintf("shopping-list-%s.json", stamp))
				bytes, err := json.MarshalIndent(list, "", "  ")
				if err != nil {
					return err
				}
				if err := os.WriteFile(path, bytes, 0o644); err != nil {
					return err
				}
				fmt.Printf("Exported %s\n", path)
				return nil
			case "md", "markdown":
				path := filepath.Join(dir, fmt.Sprintf("shopping-list-%s.md", stamp))
				content := shoppingListMarkdown(list)
				if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
					return err
				}
				fmt.Printf("Exported %s\n", path)
				return nil
			default:
				return fmt.Errorf("unsupported format %q (use json|md)", format)
			}
		},
	}

	cmd.Flags().StringVar(&format, "format", "json", "export format: json|md")
	return cmd
}

func printShoppingList(list model.ShoppingList) {
	weekText := list.WeekStart
	if t, err := time.Parse(weekLayout, list.WeekStart); err == nil {
		weekText = t.Format("Jan 2, 2006")
	}
	fmt.Printf("Shopping List - Week of %s (%d meals planned)\n\n", weekText, list.MealCount)

	grouped := planner.GroupByCategory(list.Items)
	for _, category := range sortedCategories(grouped) {
		fmt.Println(category)
		for _, item := range grouped[category] {
			from := strings.Join(item.FromRecipes, ", ")
			qty := fmt.Sprintf("%.2f", item.Quantity)
			if strings.HasSuffix(qty, ".00") {
				qty = strings.TrimSuffix(qty, ".00")
			}
			if strings.TrimSpace(item.Unit) == "" {
				fmt.Printf("  - %s %s (%s)\n", item.Name, qty, from)
			} else {
				fmt.Printf("  - %s %s %s (%s)\n", item.Name, qty, item.Unit, from)
			}
		}
		fmt.Println()
	}

	if len(list.Skipped) > 0 {
		fmt.Printf("Skipped (pantry): %s\n", strings.Join(list.Skipped, ", "))
	}
}

func shoppingListMarkdown(list model.ShoppingList) string {
	var b strings.Builder

	weekText := list.WeekStart
	if t, err := time.Parse(weekLayout, list.WeekStart); err == nil {
		weekText = t.Format("Jan 2, 2006")
	}
	b.WriteString(fmt.Sprintf("# Shopping List - Week of %s\n\n", weekText))
	b.WriteString(fmt.Sprintf("Generated: %s\n\n", list.GeneratedAt.Format(time.RFC3339)))

	grouped := planner.GroupByCategory(list.Items)
	for _, category := range sortedCategories(grouped) {
		b.WriteString(fmt.Sprintf("## %s\n", category))
		for _, item := range grouped[category] {
			qty := fmt.Sprintf("%.2f", item.Quantity)
			if strings.HasSuffix(qty, ".00") {
				qty = strings.TrimSuffix(qty, ".00")
			}
			if strings.TrimSpace(item.Unit) == "" {
				b.WriteString(fmt.Sprintf("- %s %s (%s)\n", item.Name, qty, strings.Join(item.FromRecipes, ", ")))
			} else {
				b.WriteString(fmt.Sprintf("- %s %s %s (%s)\n", item.Name, qty, item.Unit, strings.Join(item.FromRecipes, ", ")))
			}
		}
		b.WriteString("\n")
	}

	if len(list.Skipped) > 0 {
		b.WriteString(fmt.Sprintf("Skipped pantry: %s\n", strings.Join(list.Skipped, ", ")))
	}

	return b.String()
}
