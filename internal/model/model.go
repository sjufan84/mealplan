package model

import "time"

type Recipe struct {
	ID           string       `json:"id"`
	Title        string       `json:"title"`
	Author       string       `json:"author,omitempty"`
	Servings     int          `json:"servings"`
	CookingTime  int          `json:"cooking_time,omitempty"`
	Tags         []string     `json:"tags,omitempty"`
	Ingredients  []Ingredient `json:"ingredients"`
	Instructions []string     `json:"instructions,omitempty"`
	Source       string       `json:"source,omitempty"`
	CreatedAt    time.Time    `json:"created_at"`
}

type Ingredient struct {
	Name        string  `json:"name"`
	Quantity    float64 `json:"quantity,omitempty"`
	Unit        string  `json:"unit,omitempty"`
	DisplayText string  `json:"display_text,omitempty"`
	Pantry      bool    `json:"pantry,omitempty"`
}

type MealPlan struct {
	WeekStart string          `json:"week_start"`
	Slots     map[string]Slot `json:"slots"`
}

type Slot struct {
	RecipeID string `json:"recipe_id"`
	Servings int    `json:"servings,omitempty"`
	Notes    string `json:"notes,omitempty"`
}

type ShoppingList struct {
	Title       string         `json:"title"`
	Items       []ShoppingItem `json:"items"`
	GeneratedAt time.Time      `json:"generated_at"`
	WeekStart   string         `json:"week_start,omitempty"`
	MealCount   int            `json:"meal_count,omitempty"`
	Skipped     []string       `json:"skipped,omitempty"`
}

type ShoppingItem struct {
	Name        string   `json:"name"`
	Quantity    float64  `json:"quantity"`
	Unit        string   `json:"unit"`
	FromRecipes []string `json:"from_recipes"`
	Category    string   `json:"category,omitempty"`
}

type DataFile struct {
	Recipes       map[string]Recipe   `json:"recipes"`
	Plans         map[string]MealPlan `json:"plans"`
	ShoppingLists []ShoppingList      `json:"shopping_lists"`
}
