package planner

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"mealplan/internal/model"
)

func GenerateShoppingList(
	plan model.MealPlan,
	recipes map[string]model.Recipe,
	includePantry bool,
	pantryItems []string,
	title string,
) (model.ShoppingList, error) {
	if plan.WeekStart == "" {
		return model.ShoppingList{}, fmt.Errorf("plan week_start is required")
	}

	pantrySet := make(map[string]bool, len(pantryItems))
	for _, item := range pantryItems {
		pantrySet[strings.ToLower(strings.TrimSpace(item))] = true
	}

	type key struct {
		name string
		unit string
	}
	agg := map[key]*model.ShoppingItem{}
	skippedSet := map[string]bool{}
	mealCount := 0

	for _, slot := range plan.Slots {
		recipe, ok := recipes[slot.RecipeID]
		if !ok {
			continue
		}
		mealCount++

		slotServings := slot.Servings
		if slotServings <= 0 {
			slotServings = recipe.Servings
		}
		if slotServings <= 0 {
			slotServings = 1
		}
		baseServings := recipe.Servings
		if baseServings <= 0 {
			baseServings = slotServings
		}
		factor := float64(slotServings) / float64(baseServings)

		for _, ing := range recipe.Ingredients {
			name := strings.TrimSpace(ing.Name)
			if name == "" {
				continue
			}
			lname := strings.ToLower(name)
			if !includePantry && (ing.Pantry || pantrySet[lname]) {
				skippedSet[name] = true
				continue
			}

			qty, unit := normalizeQuantityUnit(ing.Quantity*factor, ing.Unit)
			itemKey := key{name: lname, unit: strings.ToLower(unit)}
			if _, ok := agg[itemKey]; !ok {
				agg[itemKey] = &model.ShoppingItem{
					Name:        name,
					Unit:        unit,
					FromRecipes: []string{},
					Category:    CategoryForIngredient(name),
				}
			}

			agg[itemKey].Quantity += qty
			agg[itemKey].FromRecipes = appendUnique(agg[itemKey].FromRecipes, recipe.Title)
		}
	}

	items := make([]model.ShoppingItem, 0, len(agg))
	for _, item := range agg {
		item.Quantity = round2(item.Quantity)
		items = append(items, *item)
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Category == items[j].Category {
			return strings.ToLower(items[i].Name) < strings.ToLower(items[j].Name)
		}
		return items[i].Category < items[j].Category
	})

	skipped := make([]string, 0, len(skippedSet))
	for k := range skippedSet {
		skipped = append(skipped, k)
	}
	sort.Strings(skipped)

	if title == "" {
		title = fmt.Sprintf("Week of %s Meal Plan", plan.WeekStart)
	}

	list := model.ShoppingList{
		Title:       title,
		Items:       items,
		GeneratedAt: time.Now().UTC(),
		WeekStart:   plan.WeekStart,
		MealCount:   mealCount,
		Skipped:     skipped,
	}
	return list, nil
}

func GroupByCategory(items []model.ShoppingItem) map[string][]model.ShoppingItem {
	out := map[string][]model.ShoppingItem{}
	for _, item := range items {
		category := item.Category
		if category == "" {
			category = "Other"
		}
		out[category] = append(out[category], item)
	}

	for category, grouped := range out {
		sort.Slice(grouped, func(i, j int) bool {
			return strings.ToLower(grouped[i].Name) < strings.ToLower(grouped[j].Name)
		})
		out[category] = grouped
	}

	return out
}

func CategoryForIngredient(name string) string {
	n := strings.ToLower(strings.TrimSpace(name))
	if n == "" {
		return "Other"
	}

	produce := []string{"onion", "garlic", "tomato", "lettuce", "avocado", "pepper", "lime", "lemon", "orange", "apple", "banana", "cilantro", "potato", "carrot", "spinach", "broccoli"}
	protein := []string{"chicken", "beef", "pork", "turkey", "salmon", "shrimp", "tofu", "egg", "eggs", "sausage"}
	dairy := []string{"milk", "cheese", "butter", "yogurt", "cream"}
	bakery := []string{"bread", "bun", "tortilla", "shell"}
	frozen := []string{"frozen"}

	if containsAny(n, produce) {
		return "Produce"
	}
	if containsAny(n, protein) {
		return "Protein"
	}
	if containsAny(n, dairy) {
		return "Dairy"
	}
	if containsAny(n, bakery) {
		return "Bakery"
	}
	if containsAny(n, frozen) {
		return "Frozen"
	}
	return "Other"
}

func containsAny(input string, words []string) bool {
	for _, w := range words {
		if strings.Contains(input, w) {
			return true
		}
	}
	return false
}

func appendUnique(values []string, next string) []string {
	for _, v := range values {
		if v == next {
			return values
		}
	}
	return append(values, next)
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

func normalizeQuantityUnit(quantity float64, unit string) (float64, string) {
	normalizedUnit := normalizeUnit(unit)
	switch normalizedUnit {
	case "tsp":
		return quantity / 48, "cup"
	case "tbsp":
		return quantity / 16, "cup"
	case "oz":
		return quantity / 16, "lb"
	case "g":
		return quantity / 1000, "kg"
	case "ml":
		return quantity / 1000, "l"
	default:
		return quantity, normalizedUnit
	}
}

func normalizeUnit(unit string) string {
	trimmed := strings.ToLower(strings.TrimSpace(unit))
	if trimmed == "" {
		return ""
	}

	unitAliases := map[string]string{
		"c":           "cup",
		"cup":         "cup",
		"cups":        "cup",
		"tbsp":        "tbsp",
		"tbs":         "tbsp",
		"tablespoon":  "tbsp",
		"tablespoons": "tbsp",
		"tsp":         "tsp",
		"teaspoon":    "tsp",
		"teaspoons":   "tsp",
		"oz":          "oz",
		"ounce":       "oz",
		"ounces":      "oz",
		"lb":          "lb",
		"lbs":         "lb",
		"pound":       "lb",
		"pounds":      "lb",
		"g":           "g",
		"gram":        "g",
		"grams":       "g",
		"kg":          "kg",
		"kilogram":    "kg",
		"kilograms":   "kg",
		"ml":          "ml",
		"milliliter":  "ml",
		"milliliters": "ml",
		"l":           "l",
		"liter":       "l",
		"liters":      "l",
		"piece":       "piece",
		"pieces":      "piece",
		"pc":          "piece",
		"dash":        "dash",
		"dashes":      "dash",
		"clove":       "clove",
		"cloves":      "clove",
	}
	if canonical, ok := unitAliases[trimmed]; ok {
		return canonical
	}
	return trimmed
}
