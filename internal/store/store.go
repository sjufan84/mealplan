package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"

	"mealplan/internal/model"
)

type Store struct {
	path string
	mu   sync.Mutex
	data model.DataFile
}

func New(path string) (*Store, error) {
	if path == "" {
		return nil, fmt.Errorf("store path is required")
	}

	s := &Store{path: path}
	if err := s.load(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Store) load() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return fmt.Errorf("create store directory: %w", err)
	}

	_, err := os.Stat(s.path)
	if errors.Is(err, os.ErrNotExist) {
		s.data = model.DataFile{
			Recipes:       map[string]model.Recipe{},
			Plans:         map[string]model.MealPlan{},
			ShoppingLists: []model.ShoppingList{},
		}
		return s.persistLocked()
	}
	if err != nil {
		return fmt.Errorf("stat store file: %w", err)
	}

	bytes, err := os.ReadFile(s.path)
	if err != nil {
		return fmt.Errorf("read store file: %w", err)
	}
	if len(bytes) == 0 {
		bytes = []byte("{}")
	}

	if err := json.Unmarshal(bytes, &s.data); err != nil {
		return fmt.Errorf("parse store file: %w", err)
	}
	if s.data.Recipes == nil {
		s.data.Recipes = map[string]model.Recipe{}
	}
	if s.data.Plans == nil {
		s.data.Plans = map[string]model.MealPlan{}
	}
	if s.data.ShoppingLists == nil {
		s.data.ShoppingLists = []model.ShoppingList{}
	}
	return nil
}

func (s *Store) persistLocked() error {
	bytes, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal store data: %w", err)
	}
	if err := os.WriteFile(s.path, bytes, 0o644); err != nil {
		return fmt.Errorf("write store file: %w", err)
	}
	return nil
}

func (s *Store) AddOrUpdateRecipe(recipe model.Recipe) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.data.Recipes[recipe.ID] = recipe
	return s.persistLocked()
}

func (s *Store) RemoveRecipe(id string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.data.Recipes[id]; !ok {
		return false, nil
	}
	delete(s.data.Recipes, id)
	if err := s.persistLocked(); err != nil {
		return false, err
	}
	return true, nil
}

func (s *Store) GetRecipe(id string) (model.Recipe, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	recipe, ok := s.data.Recipes[id]
	return recipe, ok
}

func (s *Store) ListRecipes() []model.Recipe {
	s.mu.Lock()
	defer s.mu.Unlock()

	recipes := make([]model.Recipe, 0, len(s.data.Recipes))
	for _, recipe := range s.data.Recipes {
		recipes = append(recipes, recipe)
	}
	sort.Slice(recipes, func(i, j int) bool {
		return recipes[i].Title < recipes[j].Title
	})
	return recipes
}

func (s *Store) AllRecipesMap() map[string]model.Recipe {
	s.mu.Lock()
	defer s.mu.Unlock()

	out := make(map[string]model.Recipe, len(s.data.Recipes))
	for k, v := range s.data.Recipes {
		out[k] = v
	}
	return out
}

func (s *Store) UpsertPlan(plan model.MealPlan) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if plan.Slots == nil {
		plan.Slots = map[string]model.Slot{}
	}
	s.data.Plans[plan.WeekStart] = plan
	return s.persistLocked()
}

func (s *Store) GetPlan(weekStart string) (model.MealPlan, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	plan, ok := s.data.Plans[weekStart]
	if !ok {
		return model.MealPlan{}, false
	}
	if plan.Slots == nil {
		plan.Slots = map[string]model.Slot{}
	}
	return plan, true
}

func (s *Store) DeletePlan(weekStart string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.data.Plans, weekStart)
	return s.persistLocked()
}

func (s *Store) AppendShoppingList(list model.ShoppingList) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.data.ShoppingLists = append(s.data.ShoppingLists, list)
	return s.persistLocked()
}

func (s *Store) LastShoppingList() (model.ShoppingList, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if len(s.data.ShoppingLists) == 0 {
		return model.ShoppingList{}, false
	}
	return s.data.ShoppingLists[len(s.data.ShoppingLists)-1], true
}

func (s *Store) StorePath() string {
	return s.path
}
