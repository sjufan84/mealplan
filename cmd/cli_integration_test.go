package cmd

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"mealplan/internal/model"
)

var cliRunMu sync.Mutex

func TestCLIRecipePlanShopFlow(t *testing.T) {
	tempDir := t.TempDir()
	configFile := filepath.Join(tempDir, "config.yaml")
	dataFile := filepath.Join(tempDir, "data.json")
	recipeFile := filepath.Join(tempDir, "recipes.json")

	recipes := []model.Recipe{
		{
			ID:       "chicken-tacos",
			Title:    "Chicken Tacos",
			Servings: 4,
			Tags:     []string{"dinner", "quick"},
			Ingredients: []model.Ingredient{
				{Name: "chicken breast", Quantity: 1.5, Unit: "lb"},
				{Name: "taco shells", Quantity: 8, Unit: "piece"},
				{Name: "salt", Quantity: 1, Unit: "tsp", Pantry: true},
			},
		},
		{
			ID:       "veggie-omelet",
			Title:    "Veggie Omelet",
			Servings: 2,
			Tags:     []string{"breakfast"},
			Ingredients: []model.Ingredient{
				{Name: "eggs", Quantity: 4, Unit: "piece"},
			},
		},
	}
	b, err := json.Marshal(recipes)
	if err != nil {
		t.Fatalf("marshal recipes: %v", err)
	}
	if err := os.WriteFile(recipeFile, b, 0o644); err != nil {
		t.Fatalf("write recipe file: %v", err)
	}

	out, err := runCLI(t, "",
		"--config", configFile,
		"--data", dataFile,
		"recipe", "add",
		"--file", recipeFile,
	)
	if err != nil {
		t.Fatalf("recipe add failed: %v\n%s", err, out)
	}
	if !strings.Contains(out, `Imported 2 recipes`) {
		t.Fatalf("expected import message, got:\n%s", out)
	}

	out, err = runCLI(t, "",
		"--config", configFile,
		"--data", dataFile,
		"recipe", "list",
		"--tag", "dinner",
	)
	if err != nil {
		t.Fatalf("recipe list failed: %v\n%s", err, out)
	}
	if !strings.Contains(out, "Chicken Tacos") {
		t.Fatalf("expected Chicken Tacos in list output, got:\n%s", out)
	}
	if strings.Contains(out, "Veggie Omelet") {
		t.Fatalf("did not expect Veggie Omelet in dinner filter output, got:\n%s", out)
	}

	out, err = runCLI(t, "",
		"--config", configFile,
		"--data", dataFile,
		"plan", "set",
		"monday", "dinner", "chicken-tacos",
		"--week", "2026-02-17",
	)
	if err != nil {
		t.Fatalf("plan set failed: %v\n%s", err, out)
	}
	if !strings.Contains(out, "week 2026-02-16") {
		t.Fatalf("expected normalized week start in output, got:\n%s", out)
	}

	out, err = runCLI(t, "",
		"--config", configFile,
		"--data", dataFile,
		"shop", "generate",
		"--week", "2026-02-17",
	)
	if err != nil {
		t.Fatalf("shop generate failed: %v\n%s", err, out)
	}
	if !strings.Contains(out, "Shopping List - Week of Feb 16, 2026") {
		t.Fatalf("expected shopping list header, got:\n%s", out)
	}
	if !strings.Contains(out, "chicken breast") {
		t.Fatalf("expected aggregated ingredient in output, got:\n%s", out)
	}
	if !strings.Contains(out, "Skipped (pantry): salt") {
		t.Fatalf("expected pantry skip output, got:\n%s", out)
	}

	out, err = runCLI(t, "",
		"--config", configFile,
		"--data", dataFile,
		"shop", "show",
	)
	if err != nil {
		t.Fatalf("shop show failed: %v\n%s", err, out)
	}
	if !strings.Contains(out, "chicken breast") {
		t.Fatalf("expected persisted shopping list output, got:\n%s", out)
	}
}

func TestCLIPlanClearSlot(t *testing.T) {
	tempDir := t.TempDir()
	configFile := filepath.Join(tempDir, "config.yaml")
	dataFile := filepath.Join(tempDir, "data.json")
	recipeFile := filepath.Join(tempDir, "recipes.json")

	recipes := []model.Recipe{
		{
			ID:       "chicken-tacos",
			Title:    "Chicken Tacos",
			Servings: 4,
			Ingredients: []model.Ingredient{
				{Name: "chicken breast", Quantity: 1.5, Unit: "lb"},
			},
		},
	}
	b, err := json.Marshal(recipes)
	if err != nil {
		t.Fatalf("marshal recipes: %v", err)
	}
	if err := os.WriteFile(recipeFile, b, 0o644); err != nil {
		t.Fatalf("write recipe file: %v", err)
	}

	_, err = runCLI(t, "",
		"--config", configFile, "--data", dataFile,
		"recipe", "add", "--file", recipeFile,
	)
	if err != nil {
		t.Fatalf("recipe add failed: %v", err)
	}

	_, err = runCLI(t, "",
		"--config", configFile, "--data", dataFile,
		"plan", "set", "monday", "dinner", "chicken-tacos", "--week", "2026-02-17",
	)
	if err != nil {
		t.Fatalf("plan set failed: %v", err)
	}

	out, err := runCLI(t, "",
		"--config", configFile, "--data", dataFile,
		"plan", "clear", "monday", "dinner", "--week", "2026-02-17",
	)
	if err != nil {
		t.Fatalf("plan clear failed: %v\n%s", err, out)
	}
	if !strings.Contains(out, "Cleared Monday dinner for week 2026-02-16") {
		t.Fatalf("expected clear confirmation, got:\n%s", out)
	}

	out, err = runCLI(t, "",
		"--config", configFile, "--data", dataFile,
		"plan", "show", "--week", "2026-02-17",
	)
	if err != nil {
		t.Fatalf("plan show failed: %v\n%s", err, out)
	}
	if !strings.Contains(out, "Dinner    : (empty)") {
		t.Fatalf("expected cleared slot to be empty, got:\n%s", out)
	}
}

func TestCLIOrderCreateWithoutList(t *testing.T) {
	tempDir := t.TempDir()
	configFile := filepath.Join(tempDir, "config.yaml")
	dataFile := filepath.Join(tempDir, "data.json")

	out, err := runCLI(t, "",
		"--config", configFile, "--data", dataFile,
		"order", "create",
	)
	if err == nil {
		t.Fatalf("expected error, got output:\n%s", out)
	}
	if !strings.Contains(err.Error(), "no shopping list generated yet") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCLIShopExportCreatesFiles(t *testing.T) {
	tempDir := t.TempDir()
	configFile := filepath.Join(tempDir, "config.yaml")
	dataFile := filepath.Join(tempDir, "data.json")
	recipeFile := filepath.Join(tempDir, "recipes.json")

	recipes := []model.Recipe{
		{
			ID:       "chicken-tacos",
			Title:    "Chicken Tacos",
			Servings: 4,
			Ingredients: []model.Ingredient{
				{Name: "chicken breast", Quantity: 1.5, Unit: "lb"},
				{Name: "taco shells", Quantity: 8, Unit: "piece"},
			},
		},
	}
	b, err := json.Marshal(recipes)
	if err != nil {
		t.Fatalf("marshal recipes: %v", err)
	}
	if err := os.WriteFile(recipeFile, b, 0o644); err != nil {
		t.Fatalf("write recipe file: %v", err)
	}

	_, err = runCLI(t, "",
		"--config", configFile, "--data", dataFile,
		"recipe", "add", "--file", recipeFile,
	)
	if err != nil {
		t.Fatalf("recipe add failed: %v", err)
	}
	_, err = runCLI(t, "",
		"--config", configFile, "--data", dataFile,
		"plan", "set", "monday", "dinner", "chicken-tacos", "--week", "2026-02-17",
	)
	if err != nil {
		t.Fatalf("plan set failed: %v", err)
	}
	_, err = runCLI(t, "",
		"--config", configFile, "--data", dataFile,
		"shop", "generate", "--week", "2026-02-17",
	)
	if err != nil {
		t.Fatalf("shop generate failed: %v", err)
	}

	out, err := runCLI(t, "",
		"--config", configFile, "--data", dataFile,
		"shop", "export", "--format", "md",
	)
	if err != nil {
		t.Fatalf("shop export md failed: %v\n%s", err, out)
	}
	mdPath := extractExportedPath(out)
	if mdPath == "" {
		t.Fatalf("expected exported md path in output, got:\n%s", out)
	}
	mdInfo, err := os.Stat(mdPath)
	if err != nil {
		t.Fatalf("expected md export file to exist: %v", err)
	}
	if mdInfo.Size() == 0 {
		t.Fatalf("expected md export file to be non-empty")
	}

	out, err = runCLI(t, "",
		"--config", configFile, "--data", dataFile,
		"shop", "export", "--format", "json",
	)
	if err != nil {
		t.Fatalf("shop export json failed: %v\n%s", err, out)
	}
	jsonPath := extractExportedPath(out)
	if jsonPath == "" {
		t.Fatalf("expected exported json path in output, got:\n%s", out)
	}
	jsonInfo, err := os.Stat(jsonPath)
	if err != nil {
		t.Fatalf("expected json export file to exist: %v", err)
	}
	if jsonInfo.Size() == 0 {
		t.Fatalf("expected json export file to be non-empty")
	}

	var decoded map[string]any
	content, err := os.ReadFile(jsonPath)
	if err != nil {
		t.Fatalf("read json export file: %v", err)
	}
	if err := json.Unmarshal(content, &decoded); err != nil {
		t.Fatalf("json export is invalid json: %v", err)
	}
	if _, ok := decoded["items"]; !ok {
		t.Fatalf("expected json export to include items, got: %#v", decoded)
	}
}

func runCLI(t *testing.T, stdin string, args ...string) (string, error) {
	t.Helper()

	cliRunMu.Lock()
	defer cliRunMu.Unlock()

	// Reset global app state between invocations so each call re-reads config/store.
	appConfig = nil
	appStore = nil
	configPath = ""
	dataPath = ""

	oldStdout := os.Stdout
	oldStderr := os.Stderr
	oldStdin := os.Stdin
	defer func() {
		os.Stdout = oldStdout
		os.Stderr = oldStderr
		os.Stdin = oldStdin
	}()

	stdoutR, stdoutW, err := os.Pipe()
	if err != nil {
		t.Fatalf("stdout pipe: %v", err)
	}
	stderrR, stderrW, err := os.Pipe()
	if err != nil {
		t.Fatalf("stderr pipe: %v", err)
	}

	os.Stdout = stdoutW
	os.Stderr = stderrW

	if stdin != "" {
		stdinR := io.NopCloser(strings.NewReader(stdin))
		if f, ok := stdinR.(*io.PipeReader); ok {
			_ = f
		}
		tempStdin, err := os.CreateTemp("", "mealplan-stdin-*.txt")
		if err != nil {
			t.Fatalf("create temp stdin: %v", err)
		}
		defer os.Remove(tempStdin.Name())
		if _, err := tempStdin.WriteString(stdin); err != nil {
			t.Fatalf("write temp stdin: %v", err)
		}
		if _, err := tempStdin.Seek(0, 0); err != nil {
			t.Fatalf("seek temp stdin: %v", err)
		}
		os.Stdin = tempStdin
		_ = stdinR.Close()
	}

	var outBuf bytes.Buffer
	var errBuf bytes.Buffer
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		_, _ = io.Copy(&outBuf, stdoutR)
	}()
	go func() {
		defer wg.Done()
		_, _ = io.Copy(&errBuf, stderrR)
	}()

	rootCmd.SetArgs(args)
	runErr := Execute()

	_ = stdoutW.Close()
	_ = stderrW.Close()
	wg.Wait()
	_ = stdoutR.Close()
	_ = stderrR.Close()

	return outBuf.String() + errBuf.String(), runErr
}

func extractExportedPath(output string) string {
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), "Exported ") {
			return strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "Exported "))
		}
	}
	return ""
}
