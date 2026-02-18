package cmd

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

var weekLayout = "2006-01-02"

func currentWeekStart() string {
	now := time.Now()
	return mondayOf(now).Format(weekLayout)
}

func resolveWeekStart(weekFlag string) (string, error) {
	if strings.TrimSpace(weekFlag) == "" {
		return currentWeekStart(), nil
	}
	t, err := time.Parse(weekLayout, weekFlag)
	if err != nil {
		return "", fmt.Errorf("invalid week format (use YYYY-MM-DD): %w", err)
	}
	return mondayOf(t).Format(weekLayout), nil
}

func mondayOf(t time.Time) time.Time {
	wd := int(t.Weekday())
	if wd == 0 {
		wd = 7
	}
	monday := t.AddDate(0, 0, -(wd - 1))
	return time.Date(monday.Year(), monday.Month(), monday.Day(), 0, 0, 0, 0, monday.Location())
}

func dayNames() []string {
	return []string{"monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday"}
}

func normalizeDay(day string) (string, error) {
	d := strings.ToLower(strings.TrimSpace(day))
	for _, candidate := range dayNames() {
		if d == candidate {
			return d, nil
		}
	}
	return "", fmt.Errorf("invalid day %q (use monday-sunday)", day)
}

func normalizeMeal(meal string) string {
	return strings.ToLower(strings.TrimSpace(meal))
}

func titleWord(input string) string {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return ""
	}
	return strings.ToUpper(trimmed[:1]) + strings.ToLower(trimmed[1:])
}

func slotKey(day, meal string) string {
	return fmt.Sprintf("%s-%s", day, meal)
}

func promptString(reader *bufio.Reader, label string) (string, error) {
	fmt.Print(label)
	line, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(line), nil
}

func promptInt(reader *bufio.Reader, label string, defaultValue int) (int, error) {
	value, err := promptString(reader, label)
	if err != nil {
		return 0, err
	}
	if value == "" {
		return defaultValue, nil
	}
	n, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("expected integer: %w", err)
	}
	return n, nil
}

func promptFloat(reader *bufio.Reader, label string, defaultValue float64) (float64, error) {
	value, err := promptString(reader, label)
	if err != nil {
		return 0, err
	}
	if value == "" {
		return defaultValue, nil
	}
	n, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0, fmt.Errorf("expected number: %w", err)
	}
	return n, nil
}

func slugify(input string) string {
	lower := strings.ToLower(strings.TrimSpace(input))
	var b strings.Builder
	lastDash := false
	for _, r := range lower {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			lastDash = false
			continue
		}
		if !lastDash {
			b.WriteRune('-')
			lastDash = true
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "recipe"
	}
	return out
}

func uniqueSlug(base string, exists func(id string) bool) string {
	if !exists(base) {
		return base
	}
	for i := 2; i < 10000; i++ {
		candidate := fmt.Sprintf("%s-%d", base, i)
		if !exists(candidate) {
			return candidate
		}
	}
	return fmt.Sprintf("%s-%d", base, time.Now().Unix())
}

func yes(input string, defaultYes bool) bool {
	trimmed := strings.ToLower(strings.TrimSpace(input))
	if trimmed == "" {
		return defaultYes
	}
	return trimmed == "y" || trimmed == "yes"
}

func openInBrowser(url string) error {
	if strings.TrimSpace(url) == "" {
		return fmt.Errorf("empty url")
	}

	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	return cmd.Start()
}

func exportsDir() (string, error) {
	_, cfg, err := requireStore()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(cfg.RootDir, "exports")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, nil
}
