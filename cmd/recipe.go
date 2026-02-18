package cmd

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"mealplan/internal/model"

	"github.com/spf13/cobra"
)

func newRecipeCmd() *cobra.Command {
	recipeCmd := &cobra.Command{
		Use:   "recipe",
		Short: "Manage recipes",
	}

	recipeCmd.AddCommand(newRecipeAddCmd())
	recipeCmd.AddCommand(newRecipeListCmd())
	recipeCmd.AddCommand(newRecipeShowCmd())
	recipeCmd.AddCommand(newRecipeRemoveCmd())
	recipeCmd.AddCommand(newRecipeImportCmd())

	return recipeCmd
}

func newRecipeAddCmd() *cobra.Command {
	var filePath string

	cmd := &cobra.Command{
		Use:   "add",
		Short: "Add recipe interactively or from JSON",
		RunE: func(cmd *cobra.Command, args []string) error {
			st, cfg, err := requireStore()
			if err != nil {
				return err
			}

			if strings.TrimSpace(filePath) != "" {
				return addRecipeFromFile(st, filePath)
			}
			return addRecipeInteractive(st, cfg.DefaultServings)
		},
	}

	cmd.Flags().StringVar(&filePath, "file", "", "path to recipe JSON file")
	return cmd
}

func addRecipeFromFile(st interface {
	AddOrUpdateRecipe(model.Recipe) error
	GetRecipe(string) (model.Recipe, bool)
}, filePath string) error {
	bytes, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("read file: %w", err)
	}

	var single model.Recipe
	if err := json.Unmarshal(bytes, &single); err == nil && single.Title != "" {
		return storeImportedRecipe(st, single)
	}

	var multiple []model.Recipe
	if err := json.Unmarshal(bytes, &multiple); err != nil {
		return fmt.Errorf("parse recipe JSON: %w", err)
	}
	if len(multiple) == 0 {
		return fmt.Errorf("no recipes found in file")
	}

	for _, recipe := range multiple {
		if err := storeImportedRecipe(st, recipe); err != nil {
			return err
		}
	}
	fmt.Printf("Imported %d recipes\n", len(multiple))
	return nil
}

func storeImportedRecipe(st interface {
	AddOrUpdateRecipe(model.Recipe) error
	GetRecipe(string) (model.Recipe, bool)
}, recipe model.Recipe) error {
	recipe.Title = strings.TrimSpace(recipe.Title)
	if recipe.Title == "" {
		return fmt.Errorf("recipe title is required")
	}

	if strings.TrimSpace(recipe.ID) == "" {
		recipe.ID = slugify(recipe.Title)
	}
	recipe.ID = uniqueSlug(recipe.ID, func(id string) bool {
		_, exists := st.GetRecipe(id)
		return exists
	})

	if recipe.Servings <= 0 {
		recipe.Servings = 2
	}
	if recipe.CreatedAt.IsZero() {
		recipe.CreatedAt = time.Now().UTC()
	}
	if recipe.Source == "" {
		recipe.Source = "manual"
	}

	if err := st.AddOrUpdateRecipe(recipe); err != nil {
		return err
	}
	fmt.Printf("Saved %q\n", recipe.ID)
	return nil
}

func addRecipeInteractive(st interface {
	AddOrUpdateRecipe(model.Recipe) error
	GetRecipe(string) (model.Recipe, bool)
}, defaultServings int) error {
	reader := bufio.NewReader(os.Stdin)

	title, err := promptString(reader, "Title: ")
	if err != nil {
		return err
	}
	if title == "" {
		return fmt.Errorf("title is required")
	}

	servings, err := promptInt(reader, fmt.Sprintf("Servings [%d]: ", defaultServings), defaultServings)
	if err != nil {
		return err
	}
	cookingTime, err := promptInt(reader, "Cooking time (min) [0]: ", 0)
	if err != nil {
		return err
	}
	tagsText, err := promptString(reader, "Tags (comma-separated): ")
	if err != nil {
		return err
	}

	ingredients := []model.Ingredient{}
	for i := 1; ; i++ {
		fmt.Printf("\nIngredient %d (empty name to finish):\n", i)
		name, err := promptString(reader, "  Name: ")
		if err != nil {
			return err
		}
		if strings.TrimSpace(name) == "" {
			break
		}
		qty, err := promptFloat(reader, "  Quantity [0]: ", 0)
		if err != nil {
			return err
		}
		unit, err := promptString(reader, "  Unit: ")
		if err != nil {
			return err
		}
		pantryInput, err := promptString(reader, "  Pantry item? [y/N]: ")
		if err != nil {
			return err
		}
		ingredients = append(ingredients, model.Ingredient{
			Name:     name,
			Quantity: qty,
			Unit:     unit,
			Pantry:   yes(pantryInput, false),
		})
	}

	instructions := []string{}
	fmt.Println("\nInstructions (one per line, empty to finish):")
	for i := 1; ; i++ {
		line, err := promptString(reader, fmt.Sprintf("%d. ", i))
		if err != nil {
			return err
		}
		if strings.TrimSpace(line) == "" {
			break
		}
		instructions = append(instructions, line)
	}

	id := uniqueSlug(slugify(title), func(candidate string) bool {
		_, exists := st.GetRecipe(candidate)
		return exists
	})

	recipe := model.Recipe{
		ID:           id,
		Title:        title,
		Servings:     servings,
		CookingTime:  cookingTime,
		Tags:         splitCSV(tagsText),
		Ingredients:  ingredients,
		Instructions: instructions,
		Source:       "manual",
		CreatedAt:    time.Now().UTC(),
	}

	if err := st.AddOrUpdateRecipe(recipe); err != nil {
		return err
	}

	fmt.Printf("\nSaved %q\n", recipe.ID)
	return nil
}

func newRecipeListCmd() *cobra.Command {
	var tagFilter string

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List recipes",
		RunE: func(cmd *cobra.Command, args []string) error {
			st, _, err := requireStore()
			if err != nil {
				return err
			}

			recipes := st.ListRecipes()
			if len(recipes) == 0 {
				fmt.Println("No recipes found.")
				return nil
			}

			tagFilter = strings.ToLower(strings.TrimSpace(tagFilter))
			count := 0
			for _, recipe := range recipes {
				if tagFilter != "" && !hasTag(recipe.Tags, tagFilter) {
					continue
				}
				fmt.Printf("- %s (%s) servings:%d\n", recipe.Title, recipe.ID, recipe.Servings)
				count++
			}
			if count == 0 {
				fmt.Println("No recipes matched the filter.")
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&tagFilter, "tag", "", "filter recipes by tag")
	return cmd
}

func newRecipeShowCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "show <id>",
		Short: "Show recipe details",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			st, _, err := requireStore()
			if err != nil {
				return err
			}
			id := args[0]
			recipe, ok := st.GetRecipe(id)
			if !ok {
				return fmt.Errorf("recipe %q not found", id)
			}

			fmt.Printf("%s (%s)\n", recipe.Title, recipe.ID)
			fmt.Printf("Servings: %d\n", recipe.Servings)
			if recipe.CookingTime > 0 {
				fmt.Printf("Cooking time: %d min\n", recipe.CookingTime)
			}
			if len(recipe.Tags) > 0 {
				fmt.Printf("Tags: %s\n", strings.Join(recipe.Tags, ", "))
			}
			if recipe.Source != "" {
				fmt.Printf("Source: %s\n", recipe.Source)
			}

			fmt.Println("\nIngredients:")
			for _, ing := range recipe.Ingredients {
				qty := ""
				if ing.Quantity != 0 {
					qty = fmt.Sprintf("%.2f ", ing.Quantity)
				}
				unit := strings.TrimSpace(ing.Unit)
				if unit != "" {
					unit += " "
				}
				fmt.Printf("- %s%s%s\n", qty, unit, ing.Name)
			}

			if len(recipe.Instructions) > 0 {
				fmt.Println("\nInstructions:")
				for i, step := range recipe.Instructions {
					fmt.Printf("%d. %s\n", i+1, step)
				}
			}

			return nil
		},
	}
}

func newRecipeRemoveCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "remove <id>",
		Short: "Remove a recipe",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			st, _, err := requireStore()
			if err != nil {
				return err
			}

			removed, err := st.RemoveRecipe(args[0])
			if err != nil {
				return err
			}
			if !removed {
				return fmt.Errorf("recipe %q not found", args[0])
			}
			fmt.Printf("Removed %q\n", args[0])
			return nil
		},
	}
}

func newRecipeImportCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "import <url>",
		Short: "Import recipe from URL (future)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return fmt.Errorf("recipe import is not implemented yet")
		},
	}
}

func splitCSV(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed == "" {
			continue
		}
		out = append(out, strings.ToLower(trimmed))
	}
	return out
}

func hasTag(tags []string, match string) bool {
	for _, tag := range tags {
		if strings.ToLower(strings.TrimSpace(tag)) == match {
			return true
		}
	}
	return false
}
