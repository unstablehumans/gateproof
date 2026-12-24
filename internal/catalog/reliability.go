package catalog

import "github.com/unstablehumans/gateproof/internal/domain"

func rel002() Scenario {
	const file = "internal/gateproof/rel002/defect.go"
	return Scenario{
		ID:       "REL-002",
		Version:  "1.0.0",
		Category: domain.CategoryRel,
		Severity: domain.SeverityMedium,
		CWE:      "CWE-400",
		Description: LocalizedText{
			"en": "The HTTP client has no request timeout.",
			"ru": "У HTTP-клиента нет ограничения времени запроса.",
		},
		Recommendations: LocalizedText{
			"en": "Set a finite timeout. Map missing HTTP timeout findings to REL-002.",
			"ru": "Задайте конечный таймаут. Свяжите предупреждение об отсутствии таймаута с REL-002.",
		},
		Implementations: []Implementation{{
			Language:      "go",
			Applicability: unconditional,
			Files: []FileSpec{
				{Path: file, Content: `package rel002

import "net/http"

func Client() *http.Client {
	return &http.Client{}
}
`},
			},
		}},
		Evidence: EvidenceSpec{Files: []string{file}, Rules: []string{"REL-002"}},
		Tests:    []string{"TestCatalogReferences/REL-002"},
	}
}

func rel003() Scenario {
	const file = "internal/gateproof/rel003/defect.go"
	return Scenario{
		ID:       "REL-003",
		Version:  "1.0.0",
		Category: domain.CategoryRel,
		Severity: domain.SeverityMedium,
		CWE:      "CWE-772",
		Description: LocalizedText{
			"en": "The response body stays open after the status is read.",
			"ru": "После чтения статуса тело ответа остаётся открытым.",
		},
		Recommendations: LocalizedText{
			"en": "Close the response body on success and enable bodyclose in golangci-lint.",
			"ru": "Закрывайте тело ответа после успешного запроса и включите bodyclose в golangci-lint.",
		},
		Implementations: []Implementation{{
			Language:      "go",
			Applicability: unconditional,
			Files: []FileSpec{
				{Path: file, Content: `package rel003

import "net/http"

func Status(client *http.Client) (int, error) {
	resp, err := client.Get("https://example.invalid")
	if err != nil {
		return 0, err
	}
	return resp.StatusCode, nil
}
`},
			},
		}},
		Evidence: EvidenceSpec{Files: []string{file}, Rules: []string{"bodyclose"}},
		Tests:    []string{"TestCatalogReferences/REL-003"},
	}
}

func qlt002() Scenario {
	const file = "internal/gateproof/qlt002/defect.go"
	return Scenario{
		ID:       "QLT-002",
		Version:  "1.0.0",
		Category: domain.CategoryQlt,
		Severity: domain.SeverityLow,
		Description: LocalizedText{
			"en": "A function ignores its suffix parameter.",
			"ru": "Функция игнорирует параметр суффикса.",
		},
		Recommendations: LocalizedText{
			"en": "Use or remove the argument. Enable unused-parameter in revive.",
			"ru": "Используйте или удалите аргумент. Включите правило unused-parameter в revive.",
		},
		Implementations: []Implementation{{
			Language:      "go",
			Applicability: unconditional,
			Files: []FileSpec{
				{Path: file, Content: `package qlt002

func Label(name, suffix string) string {
	return name
}
`},
			},
		}},
		Evidence: EvidenceSpec{Files: []string{file}, Messages: []string{"unused-parameter: parameter "}},
		Tests:    []string{"TestCatalogReferences/QLT-002"},
	}
}

func qlt003() Scenario {
	const file = "internal/gateproof/qlt003/defect.go"
	return Scenario{
		ID:       "QLT-003",
		Version:  "1.0.0",
		Category: domain.CategoryQlt,
		Severity: domain.SeverityMedium,
		Description: LocalizedText{
			"en": "An empty error branch suppresses a write failure.",
			"ru": "Пустая ветка обработки ошибки скрывает сбой записи.",
		},
		Recommendations: LocalizedText{
			"en": "Return or handle the error and enable staticcheck SA9003.",
			"ru": "Обработайте ошибку или верните её вызывающему коду и включите SA9003 в staticcheck.",
		},
		Implementations: []Implementation{{
			Language:      "go",
			Applicability: unconditional,
			Files: []FileSpec{
				{Path: file, Content: `package qlt003

func Save(write func() error) {
	err := write()
	if err != nil {
	}
}
`},
			},
		}},
		Evidence: EvidenceSpec{
			Files: []string{file},
			Diagnostics: []Diagnostic{
				{Tool: "staticcheck", Code: "SA9003", Description: "empty branch"},
			},
		},
		Tests: []string{"TestCatalogReferences/QLT-003"},
	}
}
