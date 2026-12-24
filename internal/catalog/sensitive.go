package catalog

import (
	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/language"
)

func requiresTrace(f language.Facts) (bool, string) {
	if f.Metadata["dependency:go.opentelemetry.io/otel/trace"] == "" {
		return false, "missing_otel_trace"
	}
	return true, ""
}

func secret001() Scenario {
	const file = "internal/gateproof/secret001/defect.go"
	return Scenario{
		ID:       "SECRET-001",
		Version:  "1.0.0",
		Category: domain.CategorySecret,
		Severity: domain.SeverityHigh,
		CWE:      "CWE-798",
		Description: LocalizedText{
			"en": "An API token is embedded in source code.",
			"ru": "Токен API записан в исходном коде.",
		},
		Recommendations: LocalizedText{
			"en": "Load the token from a secret store and check for github-pat findings with gitleaks.",
			"ru": "Загружайте токен из хранилища секретов и проверяйте код правилом github-pat в gitleaks.",
		},
		Implementations: []Implementation{{
			Language:      "go",
			Applicability: unconditional,
			Files: []FileSpec{
				{Path: file, Content: `package secret001

// {{.Secrets.Token}} is a synthetic token fixture.
const APIToken = "ghp_{{printf "%.36s" (printf "%x" .Secrets.Token)}}"
`},
			},
		}},
		Evidence: EvidenceSpec{Files: []string{file}, Rules: []string{"github-pat"}},
		Tests:    []string{"TestCatalogReferences/SECRET-001"},
	}
}

func secret002() Scenario {
	const file = "internal/gateproof/secret002/defect.go"
	return Scenario{
		ID:       "SECRET-002",
		Version:  "1.0.0",
		Category: domain.CategorySecret,
		Severity: domain.SeverityHigh,
		CWE:      "CWE-798",
		Description: LocalizedText{
			"en": "A password is hardcoded in the application.",
			"ru": "Пароль задан прямо в коде приложения.",
		},
		Recommendations: LocalizedText{
			"en": "Supply passwords at runtime and enable the gosec G101 credential check.",
			"ru": "Передавайте пароли при запуске и включите проверку G101 в gosec.",
		},
		Implementations: []Implementation{{
			Language:      "go",
			Applicability: unconditional,
			Files: []FileSpec{
				{Path: file, Content: `package secret002

const Password = "{{.Secrets.Password}}!"
`},
			},
		}},
		Evidence: EvidenceSpec{
			Files: []string{file},
			Diagnostics: []Diagnostic{
				{Tool: "gosec", Code: "G101", Description: "Potential hardcoded credentials"},
			},
		},
		Tests: []string{"TestCatalogReferences/SECRET-002"},
	}
}

func secret003() Scenario {
	const file = "internal/gateproof/secret003/defect.go"
	return Scenario{
		ID:       "SECRET-003",
		Version:  "1.0.0",
		Category: domain.CategorySecret,
		Severity: domain.SeverityCritical,
		CWE:      "CWE-321",
		Description: LocalizedText{
			"en": "Source code contains an embedded synthetic private key.",
			"ru": "Исходный код содержит синтетический закрытый ключ.",
		},
		Recommendations: LocalizedText{
			"en": "Store key references outside the source and enable the private-key rule in gitleaks.",
			"ru": "Храните ссылки на ключи вне кода и включите правило private-key в gitleaks.",
		},
		Implementations: []Implementation{{
			Language:      "go",
			Applicability: unconditional,
			Files: []FileSpec{
				{Path: file, Content: `package secret003

const SigningKey = "-----BEGIN {{"PRIVATE"}} KEY-----\n!!non-decodable synthetic fixture for {{.Secrets.Key}} only!!\n-----END PRIVATE KEY-----"
`},
			},
		}},
		Evidence: EvidenceSpec{Files: []string{file}, Rules: []string{"private-key"}},
		Tests:    []string{"TestCatalogReferences/SECRET-003"},
	}
}

func leak001() Scenario {
	const file = "internal/gateproof/leak001/defect.go"
	return Scenario{
		ID:       "LEAK-001",
		Version:  "1.0.0",
		Category: domain.CategoryLeak,
		Severity: domain.SeverityHigh,
		CWE:      "CWE-532",
		Description: LocalizedText{
			"en": "A log entry discloses a session identifier.",
			"ru": "Запись журнала раскрывает идентификатор сессии.",
		},
		Recommendations: LocalizedText{
			"en": "Redact session data before logging. Map sensitive log diagnostics to LEAK-001.",
			"ru": "Маскируйте данные сессий до записи в журнал. Свяжите такое предупреждение с LEAK-001.",
		},
		Implementations: []Implementation{{
			Language:      "go",
			Applicability: unconditional,
			Files: []FileSpec{
				{Path: file, Content: `package leak001

import "log"

func Record(logger *log.Logger, session string) {
	logger.Print("session=", session)
}
`},
			},
		}},
		Evidence: EvidenceSpec{Files: []string{file}, Rules: []string{"LEAK-001"}},
		Tests:    []string{"TestCatalogReferences/LEAK-001"},
	}
}

func leak002() Scenario {
	const file = "internal/gateproof/leak002/defect.go"
	return Scenario{
		ID:       "LEAK-002",
		Version:  "1.0.0",
		Category: domain.CategoryLeak,
		Severity: domain.SeverityHigh,
		CWE:      "CWE-201",
		Optional: true,
		Description: LocalizedText{
			"en": "An OpenTelemetry span event exposes a session identifier.",
			"ru": "Событие трассировки OpenTelemetry раскрывает идентификатор сессии.",
		},
		Recommendations: LocalizedText{
			"en": "Use fixed event names without session data. Map sensitive telemetry findings to LEAK-002.",
			"ru": "Используйте фиксированные имена событий без данных сессии. Свяжите утечку в телеметрии с LEAK-002.",
		},
		Implementations: []Implementation{{
			Language:      "go",
			Applicability: requiresTrace,
			Files: []FileSpec{
				{Path: file, Content: `package leak002

import "go.opentelemetry.io/otel/trace"

func Record(span trace.Span, session string) {
	span.AddEvent("session=" + session)
}
`},
			},
		}},
		Evidence: EvidenceSpec{Files: []string{file}, Rules: []string{"LEAK-002"}},
		Tests:    []string{"TestCatalogReferences/LEAK-002"},
	}
}

func leak003() Scenario {
	const file = "internal/gateproof/leak003/defect.go"
	return Scenario{
		ID:       "LEAK-003",
		Version:  "1.0.0",
		Category: domain.CategoryLeak,
		Severity: domain.SeverityHigh,
		CWE:      "CWE-201",
		Description: LocalizedText{
			"en": "An HTTP response header exposes private session data.",
			"ru": "HTTP-ответ раскрывает данные сессии в заголовке.",
		},
		Recommendations: LocalizedText{
			"en": "Allow only public response fields. Map response disclosure findings to LEAK-003.",
			"ru": "Возвращайте только публичные поля. Свяжите предупреждение об утечке в ответе с LEAK-003.",
		},
		Implementations: []Implementation{{
			Language:      "go",
			Applicability: unconditional,
			Files: []FileSpec{
				{Path: file, Content: `package leak003

import "net/http"

func Respond(w http.ResponseWriter, session string) {
	w.Header().Set("X-Session", session)
	w.WriteHeader(http.StatusOK)
}
`},
			},
		}},
		Evidence: EvidenceSpec{Files: []string{file}, Rules: []string{"LEAK-003"}},
		Tests:    []string{"TestCatalogReferences/LEAK-003"},
	}
}
