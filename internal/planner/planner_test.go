package planner

import (
	"testing"

	"mealplan/internal/model"
)

func TestGenerateShoppingList_AggregatesNormalizesAndScales(t *testing.T) {
	recipes := map[string]model.Recipe{
		"r1": {
			ID:       "r1",
			Title:    "Tacos",
			Servings: 2,
			Ingredients: []model.Ingredient{
				{Name: "milk", Quantity: 1, Unit: "cup"},
				{Name: "milk", Quantity: 8, Unit: "tbsp"},
				{Name: "salt", Quantity: 1, Unit: "tsp", Pantry: true},
				{Name: "chicken breast", Quantity: 8, Unit: "oz"},
			},
		},
		"r2": {
			ID:       "r2",
			Title:    "Soup",
			Servings: 4,
			Ingredients: []model.Ingredient{
				{Name: "milk", Quantity: 1, Unit: "cup"},
				{Name: "chicken breast", Quantity: 1, Unit: "lb"},
				{Name: "olive oil", Quantity: 1, Unit: "tbsp"},
			},
		},
	}
	plan := model.MealPlan{
		WeekStart: "2026-02-16",
		Slots: map[string]model.Slot{
			"monday-dinner":  {RecipeID: "r1", Servings: 4}, // scale x2
			"tuesday-dinner": {RecipeID: "r2"},
		},
	}

	list, err := GenerateShoppingList(plan, recipes, false, []string{"olive oil"}, "")
	if err != nil {
		t.Fatalf("GenerateShoppingList returned error: %v", err)
	}

	if list.MealCount != 2 {
		t.Fatalf("expected meal count 2, got %d", list.MealCount)
	}

	milk := findItem(list.Items, "milk")
	if milk == nil {
		t.Fatalf("expected milk in shopping list")
	}
	if milk.Unit != "cup" {
		t.Fatalf("expected milk unit cup, got %q", milk.Unit)
	}
	// r1 scaled: 1 cup -> 2 cup and 8 tbsp -> 1 cup, plus r2: 1 cup => 4 cups total.
	if milk.Quantity != 4 {
		t.Fatalf("expected milk quantity 4, got %v", milk.Quantity)
	}

	chicken := findItem(list.Items, "chicken breast")
	if chicken == nil {
		t.Fatalf("expected chicken breast in shopping list")
	}
	if chicken.Unit != "lb" {
		t.Fatalf("expected chicken unit lb, got %q", chicken.Unit)
	}
	// r1 scaled: 8 oz -> 16 oz -> 1 lb, plus r2: 1 lb => 2 lb total.
	if chicken.Quantity != 2 {
		t.Fatalf("expected chicken quantity 2, got %v", chicken.Quantity)
	}

	if len(list.Skipped) != 2 || list.Skipped[0] != "olive oil" || list.Skipped[1] != "salt" {
		t.Fatalf("expected skipped [olive oil salt], got %#v", list.Skipped)
	}
}

func TestGenerateShoppingList_IncludePantry(t *testing.T) {
	recipes := map[string]model.Recipe{
		"r1": {
			ID:       "r1",
			Title:    "Simple",
			Servings: 2,
			Ingredients: []model.Ingredient{
				{Name: "olive oil", Quantity: 1, Unit: "tbsp"},
			},
		},
	}
	plan := model.MealPlan{
		WeekStart: "2026-02-16",
		Slots: map[string]model.Slot{
			"monday-dinner": {RecipeID: "r1"},
		},
	}

	list, err := GenerateShoppingList(plan, recipes, true, []string{"olive oil"}, "")
	if err != nil {
		t.Fatalf("GenerateShoppingList returned error: %v", err)
	}

	if len(list.Skipped) != 0 {
		t.Fatalf("expected no skipped items, got %#v", list.Skipped)
	}
	item := findItem(list.Items, "olive oil")
	if item == nil {
		t.Fatalf("expected olive oil in list when include pantry is true")
	}
	if item.Unit != "cup" {
		t.Fatalf("expected converted unit cup, got %q", item.Unit)
	}
	if item.Quantity != 0.06 {
		t.Fatalf("expected olive oil quantity 0.06 cup, got %v", item.Quantity)
	}
}

func findItem(items []model.ShoppingItem, name string) *model.ShoppingItem {
	for i := range items {
		if items[i].Name == name {
			return &items[i]
		}
	}
	return nil
}
