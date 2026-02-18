package cmd

import (
	"fmt"
	"math/rand"
	"sort"
	"strings"
	"time"

	"mealplan/internal/model"

	"github.com/spf13/cobra"
)

func newPlanCmd() *cobra.Command {
	planCmd := &cobra.Command{
		Use:   "plan",
		Short: "Manage weekly meal plans",
	}

	planCmd.AddCommand(newPlanSetCmd())
	planCmd.AddCommand(newPlanShowCmd())
	planCmd.AddCommand(newPlanClearCmd())
	planCmd.AddCommand(newPlanSuggestCmd())

	return planCmd
}

func newPlanSetCmd() *cobra.Command {
	var week string
	var servings int
	var notes string

	cmd := &cobra.Command{
		Use:   "set <day> <meal> <recipe-id>",
		Short: "Assign recipe to a day/meal slot",
		Args:  cobra.ExactArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			st, _, err := requireStore()
			if err != nil {
				return err
			}

			weekStart, err := resolveWeekStart(week)
			if err != nil {
				return err
			}
			day, err := normalizeDay(args[0])
			if err != nil {
				return err
			}
			meal := normalizeMeal(args[1])
			recipeID := args[2]

			if _, ok := st.GetRecipe(recipeID); !ok {
				return fmt.Errorf("recipe %q not found", recipeID)
			}

			plan, ok := st.GetPlan(weekStart)
			if !ok {
				plan = model.MealPlan{WeekStart: weekStart, Slots: map[string]model.Slot{}}
			}
			if plan.Slots == nil {
				plan.Slots = map[string]model.Slot{}
			}

			plan.Slots[slotKey(day, meal)] = model.Slot{RecipeID: recipeID, Servings: servings, Notes: notes}
			if err := st.UpsertPlan(plan); err != nil {
				return err
			}

			fmt.Printf("Set %s %s -> %s (week %s)\n", titleWord(day), meal, recipeID, weekStart)
			return nil
		},
	}

	cmd.Flags().StringVar(&week, "week", "", "week start date (YYYY-MM-DD)")
	cmd.Flags().IntVar(&servings, "servings", 0, "override servings for this slot")
	cmd.Flags().StringVar(&notes, "notes", "", "slot notes")
	return cmd
}

func newPlanShowCmd() *cobra.Command {
	var week string

	cmd := &cobra.Command{
		Use:   "show",
		Short: "Show week's meal plan",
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
			if !ok {
				plan = model.MealPlan{WeekStart: weekStart, Slots: map[string]model.Slot{}}
			}

			weekTime, _ := time.Parse(weekLayout, weekStart)
			fmt.Printf("Week of %s\n\n", weekTime.Format("Jan 2, 2006"))

			recipes := st.AllRecipesMap()
			meals := cfg.Meals
			if len(meals) == 0 {
				meals = []string{"breakfast", "lunch", "dinner"}
			}

			for _, day := range dayNames() {
				fmt.Printf("%s\n", titleWord(day))
				for _, meal := range meals {
					key := slotKey(day, normalizeMeal(meal))
					slot, exists := plan.Slots[key]
					if !exists {
						fmt.Printf("  %-10s: (empty)\n", titleWord(meal))
						continue
					}
					recipe, ok := recipes[slot.RecipeID]
					if !ok {
						fmt.Printf("  %-10s: %s (missing recipe)\n", titleWord(meal), slot.RecipeID)
						continue
					}
					sv := recipe.Servings
					if slot.Servings > 0 {
						sv = slot.Servings
					}
					fmt.Printf("  %-10s: %s (%d servings)\n", titleWord(meal), recipe.Title, sv)
				}
				fmt.Println()
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&week, "week", "", "week start date (YYYY-MM-DD)")
	return cmd
}

func newPlanClearCmd() *cobra.Command {
	var week string

	cmd := &cobra.Command{
		Use:   "clear [day] [meal]",
		Short: "Clear whole week, a day, or a single slot",
		Args:  cobra.MaximumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			st, _, err := requireStore()
			if err != nil {
				return err
			}
			weekStart, err := resolveWeekStart(week)
			if err != nil {
				return err
			}

			if len(args) == 0 {
				if err := st.DeletePlan(weekStart); err != nil {
					return err
				}
				fmt.Printf("Cleared plan for week %s\n", weekStart)
				return nil
			}

			plan, ok := st.GetPlan(weekStart)
			if !ok {
				fmt.Println("No plan exists for that week.")
				return nil
			}

			day, err := normalizeDay(args[0])
			if err != nil {
				return err
			}

			if len(args) == 1 {
				prefix := day + "-"
				for key := range plan.Slots {
					if strings.HasPrefix(key, prefix) {
						delete(plan.Slots, key)
					}
				}
				if err := st.UpsertPlan(plan); err != nil {
					return err
				}
				fmt.Printf("Cleared %s slots for week %s\n", titleWord(day), weekStart)
				return nil
			}

			meal := normalizeMeal(args[1])
			delete(plan.Slots, slotKey(day, meal))
			if err := st.UpsertPlan(plan); err != nil {
				return err
			}
			fmt.Printf("Cleared %s %s for week %s\n", titleWord(day), meal, weekStart)
			return nil
		},
	}

	cmd.Flags().StringVar(&week, "week", "", "week start date (YYYY-MM-DD)")
	return cmd
}

func newPlanSuggestCmd() *cobra.Command {
	var week string
	var tag string

	cmd := &cobra.Command{
		Use:   "suggest",
		Short: "Suggest recipes for empty slots",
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
			if !ok {
				plan = model.MealPlan{WeekStart: weekStart, Slots: map[string]model.Slot{}}
			}
			recipes := st.ListRecipes()
			if len(recipes) == 0 {
				return fmt.Errorf("no recipes found")
			}

			matches := make([]model.Recipe, 0, len(recipes))
			tag = strings.ToLower(strings.TrimSpace(tag))
			for _, recipe := range recipes {
				if tag == "" || hasTag(recipe.Tags, tag) {
					matches = append(matches, recipe)
				}
			}
			if len(matches) == 0 {
				return fmt.Errorf("no recipes found for tag %q", tag)
			}

			randSrc := rand.New(rand.NewSource(time.Now().UnixNano()))
			meals := cfg.Meals
			if len(meals) == 0 {
				meals = []string{"breakfast", "lunch", "dinner"}
			}

			fmt.Printf("Suggestions for week %s\n\n", weekStart)
			printed := 0
			for _, day := range dayNames() {
				for _, meal := range meals {
					key := slotKey(day, normalizeMeal(meal))
					if _, exists := plan.Slots[key]; exists {
						continue
					}
					recipe := matches[randSrc.Intn(len(matches))]
					fmt.Printf("- %-9s %-10s -> %s (%s)\n", titleWord(day), titleWord(meal), recipe.Title, recipe.ID)
					printed++
				}
			}

			if printed == 0 {
				fmt.Println("No empty slots to suggest.")
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&week, "week", "", "week start date (YYYY-MM-DD)")
	cmd.Flags().StringVar(&tag, "tag", "", "filter suggestions by tag")
	return cmd
}

func sortedCategories(grouped map[string][]model.ShoppingItem) []string {
	keys := make([]string, 0, len(grouped))
	for k := range grouped {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
