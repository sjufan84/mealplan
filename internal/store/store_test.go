package store

import (
	"path/filepath"
	"testing"
	"time"

	"mealplan/internal/model"
)

func TestNew_RequiresPath(t *testing.T) {
	if _, err := New(""); err == nil {
		t.Fatalf("expected error for empty path")
	}
}

func TestStore_CRUDAndPersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.json")

	s, err := New(path)
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}

	r1 := model.Recipe{ID: "r1", Title: "Banana Bread", Servings: 4, CreatedAt: time.Now().UTC()}
	r2 := model.Recipe{ID: "r2", Title: "Apple Pie", Servings: 6, CreatedAt: time.Now().UTC()}
	if err := s.AddOrUpdateRecipe(r1); err != nil {
		t.Fatalf("AddOrUpdateRecipe r1 failed: %v", err)
	}
	if err := s.AddOrUpdateRecipe(r2); err != nil {
		t.Fatalf("AddOrUpdateRecipe r2 failed: %v", err)
	}

	list := s.ListRecipes()
	if len(list) != 2 {
		t.Fatalf("expected 2 recipes, got %d", len(list))
	}
	if list[0].Title != "Apple Pie" || list[1].Title != "Banana Bread" {
		t.Fatalf("expected recipes sorted by title, got %#v", list)
	}

	got, ok := s.GetRecipe("r1")
	if !ok || got.Title != "Banana Bread" {
		t.Fatalf("expected to fetch r1, got %#v, ok=%v", got, ok)
	}

	removed, err := s.RemoveRecipe("missing")
	if err != nil {
		t.Fatalf("RemoveRecipe missing failed: %v", err)
	}
	if removed {
		t.Fatalf("expected missing recipe remove=false")
	}

	removed, err = s.RemoveRecipe("r2")
	if err != nil {
		t.Fatalf("RemoveRecipe r2 failed: %v", err)
	}
	if !removed {
		t.Fatalf("expected r2 to be removed")
	}

	plan := model.MealPlan{
		WeekStart: "2026-02-16",
		Slots: map[string]model.Slot{
			"monday-dinner": {RecipeID: "r1"},
		},
	}
	if err := s.UpsertPlan(plan); err != nil {
		t.Fatalf("UpsertPlan failed: %v", err)
	}
	planOut, ok := s.GetPlan("2026-02-16")
	if !ok || planOut.Slots["monday-dinner"].RecipeID != "r1" {
		t.Fatalf("expected stored plan, got %#v", planOut)
	}

	shopping := model.ShoppingList{
		Title:       "Week of Feb 16",
		GeneratedAt: time.Now().UTC(),
		Items: []model.ShoppingItem{
			{Name: "milk", Quantity: 1, Unit: "cup"},
		},
	}
	if err := s.AppendShoppingList(shopping); err != nil {
		t.Fatalf("AppendShoppingList failed: %v", err)
	}
	last, ok := s.LastShoppingList()
	if !ok || last.Title != "Week of Feb 16" {
		t.Fatalf("expected last shopping list, got %#v", last)
	}

	if err := s.DeletePlan("2026-02-16"); err != nil {
		t.Fatalf("DeletePlan failed: %v", err)
	}
	if _, ok := s.GetPlan("2026-02-16"); ok {
		t.Fatalf("expected plan deleted")
	}

	// Re-open store to verify persistence.
	s2, err := New(path)
	if err != nil {
		t.Fatalf("reopen New returned error: %v", err)
	}
	if _, ok := s2.GetRecipe("r1"); !ok {
		t.Fatalf("expected r1 persisted after reopen")
	}
	if _, ok := s2.GetRecipe("r2"); ok {
		t.Fatalf("did not expect removed recipe r2 after reopen")
	}
	if _, ok := s2.LastShoppingList(); !ok {
		t.Fatalf("expected shopping list persisted after reopen")
	}
}
