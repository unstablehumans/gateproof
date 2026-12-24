package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/unstablehumans/gateproof/internal/catalog"
	"github.com/unstablehumans/gateproof/internal/domain"
)

func TestScenariosList(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("PATH", "")
	cat, err := catalog.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	for _, locale := range []string{"en", "ru"} {
		args := []string{"scenarios", "list", "--locale", locale}
		output := runCLI(t, 0, args...)
		if repeat := runCLI(t, 0, args...); repeat != output {
			t.Fatal("catalog output changed between identical requests")
		}
		lines := strings.Split(strings.TrimSpace(output), "\n")
		if len(lines) != 26 || len(cat.All()) != 24 {
			t.Fatalf("want catalog version, header and 24 lines, got %s", output)
		}
		requireText(t, lines[0], domain.CatalogVersion)
		for index, scenario := range cat.All() {
			line := lines[index+2]
			if !strings.HasPrefix(line, scenario.ID+" ") || strings.Count(output, scenario.ID) != 1 {
				t.Errorf("want one %s at row %d, got %q", scenario.ID, index, line)
			}
			optional := slices.Contains([]string{"CONC-001", "CONC-002", "CONC-003", "LEAK-002"}, scenario.ID)
			option := map[bool]string{true: "yes", false: "no"}[optional]
			if locale == "ru" {
				option = map[bool]string{true: "да", false: "нет"}[optional]
			}
			requireText(t, line, scenario.Version, scenario.Category.String(), scenario.Severity.String(), " "+option+" ", scenario.Description[locale])
		}
	}
}

func TestScenariosShow(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("PATH", "")
	detail := runCLI(t, 0, "--locale=ru", "scenarios", "show", "LEAK-002")
	requireText(t, detail, "LEAK-002", "1.0.0", "LEAK", "high", "да", "CWE-201", "Событие трассировки",
		"Реализация", "go", "Применимость", "зависимость", "go.opentelemetry.io/otel/trace", "Подтверждение",
		"internal/gateproof/leak002/defect.go", "Правило", "Рекомендации", "Используйте фиксированные имена")
	requireText(t, runCLI(t, 0, "scenarios", "show", "CRYPTO-001"), "CWE-916", "Applicability", "Evidence", "G401:", "G501:", "Argon2id")
	if output := runCLI(t, 0, "scenarios", "show", "QLT-001"); strings.Contains(output, "CWE") {
		t.Errorf("unexpected CWE in %s", output)
	}
	if output := runCLI(t, 0, "scenarios", "show", "SECRET-003"); strings.Contains(output, ".Secrets") || strings.Contains(output, "SigningKey") {
		t.Errorf("scenario mutation in %s", output)
	}
	requireText(t, runCLI(t, 2, "scenarios", "show", "PRIVATE", "--locale=ru"), "Неизвестный идентификатор сценария")
	requireText(t, runCLI(t, 2, "scenarios", "show"), "Invalid")
	requireText(t, runCLI(t, 2, "scenarios", "PRIVATE"), "Invalid")
	requireText(t, runCLI(t, 0, "help", "scenarios", "show", "--locale", "ru"), "gateproof scenarios show ID", "Использование")
}

func TestDiagnosticDetails(t *testing.T) {
	for locale, label := range map[string]string{"en": "Diagnostic prefix", "ru": "Начало диагностики"} {
		requireText(t, runCLI(t, 0, "scenarios", "show", "CRYPTO-002", "--locale", locale), label+`: "G502: Blocklisted import crypto/des"`)
	}
}
