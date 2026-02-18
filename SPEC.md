# MealPlan CLI — Go Project Spec

## Overview
A Go CLI for weekly meal planning that generates shopping lists and pushes them to Instacart. Designed as a standalone tool that can later integrate with BakeBot's recipe database.

## Tech Stack
- **Language:** Go 1.22+
- **CLI Framework:** [Cobra](https://github.com/spf13/cobra) + [Viper](https://github.com/spf13/viper) (config)
- **Storage:** Local JSON file (`~/.mealplan/data.json`) to start — no database needed
- **Instacart:** HTTP calls to Instacart's MCP endpoint (`https://mcp.dev.instacart.tools/mcp`)
- **Build:** Standard `go build`, single binary output

## Project Structure
```
mealplan/
├── main.go                  # Entry point
├── go.mod
├── go.sum
├── cmd/                     # Cobra commands
│   ├── root.go              # Root command + global flags
│   ├── recipe.go            # Recipe management commands
│   ├── plan.go              # Meal plan commands
│   ├── shop.go              # Shopping list generation
│   └── order.go             # Instacart integration
├── internal/
│   ├── store/               # Data persistence
│   │   └── store.go         # JSON file read/write, CRUD ops
│   ├── model/               # Data types
│   │   └── model.go         # Recipe, MealPlan, ShoppingList, Ingredient
│   ├── planner/             # Planning logic
│   │   └── planner.go       # Aggregate ingredients, resolve conflicts
│   └── instacart/           # Instacart MCP client
│       └── client.go        # HTTP client for MCP create-recipe / create-shopping-list
├── config/
│   └── config.go            # Viper config loading (~/.mealplan/config.yaml)
└── testdata/                # Sample recipes for testing
    └── sample-recipes.json
```

## Data Models

### Recipe
```go
type Recipe struct {
    ID           string        `json:"id"`           // slug, e.g. "classic-old-fashioned"
    Title        string        `json:"title"`
    Author       string        `json:"author,omitempty"`
    Servings     int           `json:"servings"`
    CookingTime  int           `json:"cooking_time,omitempty"` // minutes
    Tags         []string      `json:"tags,omitempty"`         // e.g. ["dinner","quick","vegetarian"]
    Ingredients  []Ingredient  `json:"ingredients"`
    Instructions []string      `json:"instructions,omitempty"`
    Source       string        `json:"source,omitempty"`       // URL or "manual"
    CreatedAt    time.Time     `json:"created_at"`
}

type Ingredient struct {
    Name        string  `json:"name"`
    Quantity    float64 `json:"quantity,omitempty"`
    Unit        string  `json:"unit,omitempty"`        // cup, tbsp, oz, lb, piece, etc.
    DisplayText string  `json:"display_text,omitempty"`
    Pantry      bool    `json:"pantry,omitempty"`      // salt, pepper, oil — skip in shopping list
}
```

### MealPlan
```go
type MealPlan struct {
    WeekStart string          `json:"week_start"` // ISO date, Monday
    Slots     map[string]Slot `json:"slots"`      // key: "monday-dinner", "tuesday-lunch", etc.
}

type Slot struct {
    RecipeID string `json:"recipe_id"`
    Servings int    `json:"servings,omitempty"` // override recipe default
    Notes    string `json:"notes,omitempty"`
}
```

### ShoppingList
```go
type ShoppingList struct {
    Title      string              `json:"title"`
    Items      []ShoppingItem      `json:"items"`
    GeneratedAt time.Time          `json:"generated_at"`
}

type ShoppingItem struct {
    Name        string  `json:"name"`
    Quantity    float64 `json:"quantity"`
    Unit        string  `json:"unit"`
    FromRecipes []string `json:"from_recipes"` // which recipes need this
}
```

## Commands

### `mealplan recipe`
Manage your recipe collection.

| Subcommand | Description | Example |
|---|---|---|
| `recipe add` | Add recipe interactively or from JSON | `mealplan recipe add --file taco.json` |
| `recipe list` | List all recipes (filterable by tag) | `mealplan recipe list --tag dinner` |
| `recipe show <id>` | Show recipe details | `mealplan recipe show classic-old-fashioned` |
| `recipe remove <id>` | Remove a recipe | `mealplan recipe remove bad-soup` |
| `recipe import <url>` | Import from URL (future: recipe-scrapers) | `mealplan recipe import https://...` |

**`recipe add` interactive flow:**
```
$ mealplan recipe add
Title: Chicken Tacos
Servings: 4
Cooking time (min): 25
Tags (comma-separated): dinner, quick, mexican

Ingredient 1 (empty to finish):
  Name: chicken breast
  Quantity: 1.5
  Unit: lb

Ingredient 2:
  Name: taco shells
  Quantity: 8
  Unit: piece
...

Instructions (one per line, empty to finish):
1. Season and grill chicken...
2. Warm taco shells...

✅ Saved "chicken-tacos"
```

### `mealplan plan`
Plan meals for the week.

| Subcommand | Description | Example |
|---|---|---|
| `plan set <day> <meal> <recipe-id>` | Assign recipe to slot | `mealplan plan set monday dinner chicken-tacos` |
| `plan show` | Show current week's plan | `mealplan plan show` |
| `plan show --week 2026-02-23` | Show specific week | |
| `plan clear [day] [meal]` | Clear slot(s) | `mealplan plan clear monday dinner` |
| `plan suggest --tag <tag>` | Suggest recipes for empty slots | `mealplan plan suggest --tag quick` |

**`plan show` output:**
```
📅 Week of Feb 17, 2026

  Monday
    🍳 Breakfast: (empty)
    🥗 Lunch:     (empty)
    🍽  Dinner:    Chicken Tacos (4 servings)

  Tuesday
    🍳 Breakfast: (empty)
    🥗 Lunch:     (empty)
    🍽  Dinner:    Classic Old Fashioned (1 serving) 🥃
  ...
```

### `mealplan shop`
Generate an aggregated shopping list from the current plan.

| Subcommand | Description | Example |
|---|---|---|
| `shop generate` | Generate list from current week | `mealplan shop generate` |
| `shop generate --week 2026-02-23` | From specific week | |
| `shop show` | Show last generated list | `mealplan shop show` |
| `shop export` | Export as JSON/markdown | `mealplan shop export --format md` |

**Key behavior:**
- Aggregates duplicate ingredients across recipes (e.g. 2 recipes needing onions → combined quantity)
- Skips pantry items (`pantry: true`) by default; `--include-pantry` to override
- Scales quantities if servings are overridden in the plan
- Groups items by rough category if possible (produce, protein, dairy, pantry)

**Output:**
```
🛒 Shopping List — Week of Feb 17, 2026 (3 meals planned)

  Protein
    ☐ chicken breast — 1.5 lb (Chicken Tacos)

  Produce
    ☐ avocado — 2 piece (Chicken Tacos)
    ☐ orange — 1 piece (Classic Old Fashioned)

  Other
    ☐ taco shells — 8 piece (Chicken Tacos)
    ☐ bourbon whiskey — 2 oz (Classic Old Fashioned)
    ☐ Angostura bitters — 3 dashes (Classic Old Fashioned)

  Skipped (pantry): salt, pepper, olive oil
```

### `mealplan order`
Push shopping list to Instacart.

| Subcommand | Description | Example |
|---|---|---|
| `order create` | Send current shopping list to Instacart | `mealplan order create` |
| `order recipe <id>` | Send a single recipe to Instacart | `mealplan order recipe chicken-tacos` |

**Instacart MCP integration:**
- POST to `https://mcp.dev.instacart.tools/mcp` using the MCP protocol (JSON-RPC 2.0)
- Two tool calls: `create-recipe` and `create-shopping-list`
- Returns shareable Instacart URLs

**MCP call format:**
```json
{
  "jsonrpc": "2.0",
  "method": "tools/call",
  "params": {
    "name": "create-shopping-list",
    "arguments": {
      "title": "Week of Feb 17 — Meal Plan",
      "lineItems": [
        {"name": "chicken breast", "quantity": 1.5, "unit": "lb"},
        {"name": "taco shells", "quantity": 8, "unit": "piece"}
      ]
    }
  }
}
```

**Output:**
```
🛒 Pushing shopping list to Instacart...
✅ Order created! View at: https://customers.dev.instacart.tools/store/shopping_lists/12345

Open in browser? [Y/n]
```

## Config File
`~/.mealplan/config.yaml`
```yaml
# Default servings when not specified
default_servings: 2

# Meals to plan (customize slots)
meals:
  - breakfast
  - lunch
  - dinner

# Instacart MCP endpoint
instacart:
  endpoint: https://mcp.dev.instacart.tools/mcp
  # Future: API key, preferred store, etc.

# Pantry items (always skip in shopping lists)
pantry:
  - salt
  - pepper
  - olive oil
  - butter
  - garlic

# Future: BakeBot integration
# bakebot:
#   api_url: https://...
#   api_key: ...
```

## Data Storage
All data lives in `~/.mealplan/`:
```
~/.mealplan/
├── config.yaml          # User config
├── data.json            # All recipes, plans, lists
└── exports/             # Exported shopping lists
```

`data.json` structure:
```json
{
  "recipes": { "chicken-tacos": { ... }, "classic-old-fashioned": { ... } },
  "plans": { "2026-02-17": { ... } },
  "shopping_lists": [ { ... } ]
}
```

## Implementation Phases

### Phase 1 — Core (start here)
- [ ] Project scaffolding (Cobra, Viper, go mod)
- [ ] Data models + JSON store (read/write `data.json`)
- [ ] `recipe add` (interactive + `--file`)
- [ ] `recipe list`, `recipe show`, `recipe remove`
- [ ] `plan set`, `plan show`, `plan clear`
- [ ] `shop generate`, `shop show`
- [ ] Include 3-5 sample recipes in `testdata/`

### Phase 2 — Instacart
- [ ] MCP client (HTTP, JSON-RPC 2.0)
- [ ] `order create` (shopping list → Instacart)
- [ ] `order recipe` (single recipe → Instacart)
- [ ] Open URL in browser after creation

### Phase 3 — Quality of Life
- [ ] `shop export --format md|json`
- [ ] Ingredient aggregation with unit normalization (e.g. 4 tbsp → 0.25 cup)
- [ ] `plan suggest` (random picks from recipes matching tags)
- [ ] Category grouping for shopping lists (produce, protein, dairy, etc.)
- [ ] Color/emoji output with [lipgloss](https://github.com/charmbracelet/lipgloss) or [bubbletea](https://github.com/charmbracelet/bubbletea)

### Phase 4 — BakeBot Bridge (future)
- [ ] `recipe import <url>` using recipe-scrapers (call Python or port logic)
- [ ] BakeBot API integration (pull recipes from user's BakeBot account)
- [ ] Expose as MCP server itself (so BakeBot/agents can call it)
- [ ] Nutritional data (calories, macros per meal/week)
- [ ] Multi-week planning + rollover

## Go Learning Notes for Dave
Key Go concepts you'll hit in this project:
- **Structs + JSON tags** — Go's version of dataclasses/Pydantic models
- **Cobra commands** — each file in `cmd/` registers a command; very intuitive
- **Error handling** — Go uses explicit `if err != nil` (no try/catch). Feels weird, becomes natural.
- **Packages** — the `internal/` directory keeps code private to this module
- **`go run .`** to run, `go build -o mealplan .` to compile a binary

Good resources:
- [Go by Example](https://gobyexample.com) — the best quick reference
- [Cobra User Guide](https://github.com/spf13/cobra/blob/main/site/content/user_guide.md)
- [Charm CLI libraries](https://charm.sh) — make beautiful terminal UIs in Go
