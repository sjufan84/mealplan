# mealplan 🍽️

A Go CLI for weekly meal planning with Instacart integration.

## Features

- **Recipe management** — add, list, search, and organize recipes
- **Weekly meal planning** — assign recipes to breakfast/lunch/dinner slots
- **Smart shopping lists** — aggregate ingredients across your plan, skip pantry items
- **Instacart integration** — push your shopping list to Instacart with one command
- **OpenClaw skill** — works as an AI agent skill via [ClawHub](https://clawhub.com)

## Install

```bash
go install github.com/sjufan84/mealplan@latest
```

## Quick Start

```bash
# Add a recipe
mealplan recipe add

# Plan your week
mealplan plan set monday dinner chicken-tacos
mealplan plan show

# Generate shopping list
mealplan shop generate

# Order on Instacart
mealplan order create
```

## Documentation

See [SPEC.md](SPEC.md) for the full project specification.

## License

MIT
