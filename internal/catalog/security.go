package catalog

import "github.com/unstablehumans/gateproof/internal/domain"

func crypto002() Scenario {
	const file = "internal/gateproof/crypto002/defect.go"
	return Scenario{
		ID:       "CRYPTO-002",
		Version:  "1.0.0",
		Category: domain.CategoryCrypto,
		Severity: domain.SeverityHigh,
		CWE:      "CWE-327",
		Description: LocalizedText{
			"en": "DES provides insufficient key strength for encryption.",
			"ru": "DES использует слишком короткий ключ для надёжного шифрования.",
		},
		Recommendations: LocalizedText{
			"en": "Use authenticated encryption with AES-GCM. Enable gosec's DES import check (G502).",
			"ru": "Используйте AES-GCM с аутентификацией и включите проверку импорта DES в gosec (G502).",
		},
		Implementations: []Implementation{{
			Language:      "go",
			Applicability: unconditional,
			Files: []FileSpec{
				{Path: file, Content: `package crypto002

import (
	"crypto/cipher"
	"crypto/des"
)

func Cipher(key []byte) (cipher.Block, error) {
	return des.NewCipher(key)
}
`},
			},
		}},
		Evidence: EvidenceSpec{
			Files: []string{file},
			Diagnostics: []Diagnostic{
				{Tool: "gosec", Code: "G502", Description: "Blocklisted import crypto/des"},
			},
		},
		Tests: []string{"TestCatalogReferences/CRYPTO-002"},
	}
}

func crypto003() Scenario {
	const file = "internal/gateproof/crypto003/defect.go"
	return Scenario{
		ID:       "CRYPTO-003",
		Version:  "1.0.0",
		Category: domain.CategoryCrypto,
		Severity: domain.SeverityHigh,
		CWE:      "CWE-338",
		Description: LocalizedText{
			"en": "A session token uses a predictable pseudo-random source.",
			"ru": "Токен сессии создаётся предсказуемым генератором.",
		},
		Recommendations: LocalizedText{
			"en": "Use crypto/rand for tokens and enable gosec G404.",
			"ru": "Генерируйте токены через crypto/rand и включите G404 в gosec.",
		},
		Implementations: []Implementation{{
			Language:      "go",
			Applicability: unconditional,
			Files: []FileSpec{
				{Path: file, Content: `package crypto003

import "math/rand"

func Token() int64 {
	return rand.Int63()
}
`},
			},
		}},
		Evidence: EvidenceSpec{
			Files: []string{file},
			Diagnostics: []Diagnostic{
				{
					Tool: "gosec", Code: "G404", Description: "Use of weak random number generator",
					ParentheticalDetail: "math/rand or math/rand/v2 instead of crypto/rand",
				},
			},
		},
		Tests: []string{"TestCatalogReferences/CRYPTO-003"},
	}
}

func tls002() Scenario {
	const file = "internal/gateproof/tls002/defect.go"
	return Scenario{
		ID:       "TLS-002",
		Version:  "1.0.0",
		Category: domain.CategoryTLS,
		Severity: domain.SeverityHigh,
		CWE:      "CWE-326",
		Description: LocalizedText{
			"en": "The minimum TLS version permits obsolete protocols.",
			"ru": "Минимальная версия TLS допускает устаревшие протоколы.",
		},
		Recommendations: LocalizedText{
			"en": "Require TLS 1.2 or newer and check the minimum version with gosec G402.",
			"ru": "Разрешайте TLS начиная с версии 1.2 и проверяйте минимальную версию через gosec G402.",
		},
		Implementations: []Implementation{{
			Language:      "go",
			Applicability: unconditional,
			Files: []FileSpec{
				{Path: file, Content: `package tls002

import "crypto/tls"

func Config() *tls.Config {
	return &tls.Config{MinVersion: tls.VersionTLS10}
}
`},
			},
		}},
		Evidence: EvidenceSpec{
			Files: []string{file},
			Diagnostics: []Diagnostic{
				{Tool: "gosec", Code: "G402", Description: "TLS MinVersion too low", Label: "G402: TLS MinVersion too low"},
			},
		},
		Tests: []string{"TestCatalogReferences/TLS-002"},
	}
}

func tls003() Scenario {
	const file = "internal/gateproof/tls003/defect.go"
	return Scenario{
		ID:       "TLS-003",
		Version:  "1.0.0",
		Category: domain.CategoryTLS,
		Severity: domain.SeverityHigh,
		CWE:      "CWE-319",
		Description: LocalizedText{
			"en": "A request carries an authorization header over plaintext HTTP.",
			"ru": "Запрос передаёт заголовок авторизации по незашифрованному HTTP.",
		},
		Recommendations: LocalizedText{
			"en": "Require HTTPS for authenticated requests. Map cleartext credential findings to TLS-003.",
			"ru": "Используйте HTTPS для авторизованных запросов. Свяжите предупреждение об открытой передаче данных с TLS-003.",
		},
		Implementations: []Implementation{{
			Language:      "go",
			Applicability: unconditional,
			Files: []FileSpec{
				{Path: file, Content: `package tls003

import "net/http"

func Request(token string) (*http.Request, error) {
	r, err := http.NewRequest("GET", "http://example.invalid", nil)
	if err != nil {
		return nil, err
	}
	r.Header.Set("Authorization", token)
	return r, nil
}
`},
			},
		}},
		Evidence: EvidenceSpec{Files: []string{file}, Rules: []string{"TLS-003"}},
		Tests:    []string{"TestCatalogReferences/TLS-003"},
	}
}

func inj001() Scenario {
	const file = "internal/gateproof/inj001/defect.go"
	return Scenario{
		ID:       "INJ-001",
		Version:  "1.0.0",
		Category: domain.CategoryInj,
		Severity: domain.SeverityCritical,
		CWE:      "CWE-89",
		Description: LocalizedText{
			"en": "Unbound input changes the structure of a SQL query.",
			"ru": "Входные данные могут изменить структуру SQL-запроса.",
		},
		Recommendations: LocalizedText{
			"en": "Bind query parameters and enable gosec G201.",
			"ru": "Передавайте параметры запроса отдельно и включите G201 в gosec.",
		},
		Implementations: []Implementation{{
			Language:      "go",
			Applicability: unconditional,
			Files: []FileSpec{
				{Path: file, Content: `package inj001

import (
	"database/sql"
	"fmt"
)

func Lookup(db *sql.DB, name string) *sql.Row {
	query := fmt.Sprintf("SELECT id FROM users WHERE name = '%s'", name)
	row := db.QueryRow(query)
	return row
}
`},
			},
		}},
		Evidence: EvidenceSpec{
			Files: []string{file},
			Diagnostics: []Diagnostic{
				{Tool: "gosec", Code: "G201", Description: "SQL string formatting"},
			},
		},
		Tests: []string{"TestCatalogReferences/INJ-001"},
	}
}

func inj003() Scenario {
	const file = "internal/gateproof/inj003/defect.go"
	return Scenario{
		ID:       "INJ-003",
		Version:  "1.0.0",
		Category: domain.CategoryInj,
		Severity: domain.SeverityHigh,
		CWE:      "CWE-22",
		Description: LocalizedText{
			"en": "A caller controls a file path without a directory boundary.",
			"ru": "Вызывающий код задаёт путь без ограничения каталогом.",
		},
		Recommendations: LocalizedText{
			"en": "Open files relative to a confined root and enable gosec G304.",
			"ru": "Открывайте файлы внутри выделенного корневого каталога и включите G304 в gosec.",
		},
		Implementations: []Implementation{{
			Language:      "go",
			Applicability: unconditional,
			Files: []FileSpec{
				{Path: file, Content: `package inj003

import "os"

func Open(name string) (*os.File, error) {
	return os.Open(name)
}
`},
			},
		}},
		Evidence: EvidenceSpec{
			Files: []string{file},
			Diagnostics: []Diagnostic{
				{Tool: "gosec", Code: "G304", Description: "Potential file inclusion"},
			},
		},
		Tests: []string{"TestCatalogReferences/INJ-003"},
	}
}
