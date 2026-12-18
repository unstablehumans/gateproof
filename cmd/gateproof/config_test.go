package main

import (
	"os"
	"strings"
	"testing"

	"github.com/unstablehumans/gateproof/internal/config"
)

func writeConfig(t *testing.T, name, data string) {
	t.Helper()
	if err := os.WriteFile(name, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestInitAndValidateTemplate(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("PATH", "")
	const original = "version: 9\n"
	writeConfig(t, config.DefaultFile, original)
	template := runCLI(t, 0, "init", "--locale", "ru")
	cfg, err := config.Read(strings.NewReader(template))
	if template != config.Template() || err != nil || len(cfg.Gates) != 0 || len(cfg.Targets) != 0 {
		t.Fatalf("init returned %q, err %v", template, err)
	}
	files, err := os.ReadDir(".")
	if err != nil || len(files) != 1 {
		t.Fatalf("init changed directory (%v, %v)", files, err)
	}
	data, err := os.ReadFile(config.DefaultFile)
	if err != nil || string(data) != original {
		t.Fatalf("init changed configuration (%q, %v)", data, err)
	}
	writeConfig(t, "template.yaml", template)
	requireText(t, runCLI(t, 0, "validate", "--config", "template.yaml"), "Configuration is valid", "readiness")
	requireText(t, runCLI(t, 2, "validate"), "version")
}

const staticGate = "{name: PRIVATE, executable: unavailable, args: ['PRIVATE'], adapter: text, timeout: 1s, findings: stdout, success: {exit_codes: [0]}, blocking: {exit_codes: [1]}}"

func TestValidateStaticAndLocale(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("PATH", "")
	const data = "version: 1\nlocale: ru\ntargets: [{id: app, language: go, path: absent, gates: [" + staticGate + "]}]\n"
	writeConfig(t, config.DefaultFile, data)
	requireText(t, runCLI(t, 0, "validate"), "Конфигурация корректна", "готовность")
	requireText(t, runCLI(t, 0, "--locale=en", "validate"), "Configuration is valid", "readiness")
	requireText(t, runCLI(t, 2, "validate", "--config", "PRIVATE"), "Cannot read configuration")
	requireText(t, runCLI(t, 2, "validate", "--config="), "Invalid")
	got, err := os.ReadFile(config.DefaultFile)
	if err != nil || string(got) != data {
		t.Fatalf("validate changed configuration (%q, %v)", got, err)
	}
}

func TestValidateDiagnostics(t *testing.T) {
	t.Chdir(t.TempDir())
	writeConfig(t, config.DefaultFile, config.Template())
	const header = "version: 1\n"
	badGate := strings.Replace(staticGate, "adapter: text", "adapter: PRIVATE", 1)
	for _, test := range []struct {
		name, input, field, reason string
	}{
		{"syntax", "PRIVATE: [", "$", "YAML"},
		{"unknown key", "PRIVATE: value", "$", "Неизвестное поле"},
		{"duplicate", header, "version", "Повторное"},
		{"oversize", "#" + strings.Repeat("x", 1<<20), "$", "1 МиБ"},
		{"language", "targets: [{id: app, language: synthetic, path: .}]", "targets[0].language", "Неподдерживаемый язык"},
		{"locale", "locale: PRIVATE", "locale", "Недопустимое"},
		{"repository adapter", "gates: [" + badGate + "]", "gates[0].adapter", "Недопустимое"},
		{"target adapter", "targets: [{id: app, language: go, path: ., gates: [" + badGate + "]}]", "targets[0].gates[0].adapter", "Недопустимое"},
		{"unknown ID", "selection: {exclude: {ids: [PRIVATE]}}", "selection", "Неизвестный"},
		{"empty selection", "selection: {include: {ids: [LEAK-002]}}", "selection", "Недопустимое"},
	} {
		t.Run(test.name, func(t *testing.T) {
			writeConfig(t, "PRIVATE.yaml", header+test.input)
			requireText(t, runCLI(t, 2, "validate", "--locale=ru", "--config", "PRIVATE.yaml"), test.field, test.reason)
		})
	}
	writeConfig(t, "boundary.yaml", header+"#"+strings.Repeat("x", (1<<20)-len(header)-1))
	requireText(t, runCLI(t, 0, "validate", "--config", "boundary.yaml"), "Configuration is valid")
}

func TestValidateOutputErrorLocale(t *testing.T) {
	t.Chdir(t.TempDir())
	writeConfig(t, config.DefaultFile, "version: 1\nlocale: ru\n")
	for _, test := range []struct {
		args []string
		want string
	}{
		{[]string{"validate"}, "Не удалось записать"},
		{[]string{"validate", "--locale=en"}, "could not write"},
	} {
		var stderr strings.Builder
		if code := execute(test.args, nil, failedWriter{}, &stderr); code != 4 {
			t.Fatalf("%q exited %d, want 4", test.args, code)
		}
		requireText(t, stderr.String(), test.want)
	}
}

func TestValidateCommonGates(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("PATH", "")
	const header = "version: 1\nallow_custom_targets: false\ntarget_gates: [" + staticGate + "]\n"
	const named = "targets: [{id: api, language: go, path: service1, gates: [" + staticGate + "]}]"
	writeConfig(t, config.DefaultFile, header)
	requireText(t, runCLI(t, 0, "validate"), "Configuration is valid")
	for _, doc := range []string{
		header + named,
		header + "gates: [" + staticGate + "]",
		strings.Replace(header, "adapter: text", "adapter: unknown", 1),
		strings.Replace(header, "exit_codes: [1]", "exit_codes: [256]", 1),
	} {
		writeConfig(t, config.DefaultFile, doc)
		requireText(t, runCLI(t, 2, "validate"), "gates")
	}
}
