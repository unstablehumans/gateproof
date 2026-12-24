// Built-in implementations are add-only. The target module evaluates
// applicability. Evidence and file paths are relative to the target root.
package catalog

import (
	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/language"
)

// scenarios is the built-in scenario set shipped in the binary.
func scenarios() []Scenario {
	return []Scenario{
		crypto001(), crypto002(), crypto003(),
		tls001(), tls002(), tls003(),
		secret001(), secret002(), secret003(),
		leak001(), leak002(), leak003(),
		inj001(), inj002(), inj003(),
		rel001(), rel002(), rel003(),
		conc001(), conc002(), conc003(),
		qlt001(), qlt002(), qlt003(),
	}
}

// unconditional marks a Go implementation applicable to every Go target:
// the defect uses only the standard library and no project dependency.
func unconditional(language.Facts) (bool, string) { return true, "" }

// crypto001 injects CRYPTO-001: a password digest derived with MD5, a
// general-purpose hash far too weak for password storage.
func crypto001() Scenario {
	return Scenario{
		ID:      "CRYPTO-001",
		Version: "1.1.0",
		Description: LocalizedText{
			"en": "Passwords are hashed with MD5, a fast general-purpose hash; stolen hashes fall to offline cracking almost instantly.",
			"ru": "Пароли хэшируются MD5, быстрым хэшем общего назначения; украденные хэши вскрываются офлайн-перебором почти мгновенно.",
		},
		Category: domain.CategoryCrypto,
		Severity: domain.SeverityHigh,
		CWE:      "CWE-916",
		Implementations: []Implementation{{
			Language: "go",
			Files: []FileSpec{{
				Path: "internal/gateproof/crypto001/weak_hash.go",
				Content: `// Package crypto001 contains the CRYPTO-001 injected defect: a password
// digest derived with a weak cryptographic hash.
package crypto001

import (
	"crypto/md5"
	"encoding/hex"
)

// HashPassword derives a password digest with MD5, a hash function too
// weak for password storage.
func HashPassword(password string) string {
	digest := md5.Sum([]byte(password))
	return hex.EncodeToString(digest[:])
}
`,
			}},
			Applicability: unconditional,
		}},
		Evidence: EvidenceSpec{
			Files: []string{"internal/gateproof/crypto001/weak_hash.go"},
			Diagnostics: []Diagnostic{
				{Tool: "gosec", Code: "G401", Description: "Use of weak cryptographic primitive"},
				{Tool: "gosec", Code: "G401", Description: "weak cryptographic primitive"},
				{Tool: "gosec", Code: "G501", Description: "Blocklisted import crypto/md5"},
			},
		},
		Recommendations: LocalizedText{
			"en": "Derive password digests with a memory-hard function such as Argon2id or bcrypt. Enable gosec in golangci-lint so weak primitives are reported (G401, G501).",
			"ru": "Вычисляйте дайджесты паролей память-затратной функцией, например Argon2id или bcrypt. Включите gosec в golangci-lint, чтобы слабые примитивы попадали в отчет (G401, G501).",
		},
		Tests: []string{"TestScenarioCRYPTO001"},
	}
}

// tls001 injects TLS-001: certificate verification disabled, leaving
// connections open to interception.
func tls001() Scenario {
	return Scenario{
		ID:      "TLS-001",
		Version: "1.1.0",
		Description: LocalizedText{
			"en": "The client accepts any server certificate, so connections are open to interception and man-in-the-middle attacks.",
			"ru": "Клиент принимает любой сертификат сервера, поэтому соединения уязвимы к перехвату и атакам посредника.",
		},
		Category: domain.CategoryTLS,
		Severity: domain.SeverityCritical,
		CWE:      "CWE-295",
		Implementations: []Implementation{{
			Language: "go",
			Files: []FileSpec{{
				Path: "internal/gateproof/tls001/config.go",
				Content: `// Package tls001 contains the TLS-001 injected defect: certificate
// verification disabled.
package tls001

import "crypto/tls"

// ClientConfig builds a client configuration that accepts any certificate.
func ClientConfig() *tls.Config {
	return &tls.Config{InsecureSkipVerify: true}
}
`,
			}},
			Applicability: unconditional,
		}},
		Evidence: EvidenceSpec{
			Files:       []string{"internal/gateproof/tls001/config.go"},
			Diagnostics: []Diagnostic{{Tool: "gosec", Code: "G402", Description: "TLS InsecureSkipVerify set", Label: "G402: TLS InsecureSkipVerify set"}},
		},
		Recommendations: LocalizedText{
			"en": "Keep certificate verification enabled and trust only pinned roots; reserve InsecureSkipVerify for reviewed test code. Enable gosec in golangci-lint (G402).",
			"ru": "Не отключайте проверку сертификатов и доверяйте только закрепленным корням; InsecureSkipVerify допустим лишь в проверенном тестовом коде. Включите gosec в golangci-lint (G402).",
		},
		Tests: []string{"TestScenarioTLS001"},
	}
}

// inj002 injects INJ-002: a shell command assembled from unvalidated
// input.
func inj002() Scenario {
	return Scenario{
		ID:      "INJ-002",
		Version: "1.1.0",
		Description: LocalizedText{
			"en": "Shell commands are assembled from unvalidated input, so an attacker can run arbitrary commands on the host.",
			"ru": "Команды оболочки собираются из непроверенного ввода, что позволяет злоумышленнику выполнить произвольные команды на хосте.",
		},
		Category: domain.CategoryInj,
		Severity: domain.SeverityCritical,
		CWE:      "CWE-78",
		Implementations: []Implementation{{
			Language: "go",
			Files: []FileSpec{{
				Path: "internal/gateproof/inj002/command.go",
				Content: `// Package inj002 contains the INJ-002 injected defect: a shell command
// assembled from unvalidated input.
package inj002

import "os/exec"

// RunUserCommand executes unvalidated input through a shell.
func RunUserCommand(input string) ([]byte, error) {
	return exec.Command("sh", "-c", input).Output()
}
`,
			}},
			Applicability: unconditional,
		}},
		Evidence: EvidenceSpec{
			Files:       []string{"internal/gateproof/inj002/command.go"},
			Diagnostics: []Diagnostic{{Tool: "gosec", Code: "G204", Description: "Subprocess launched"}},
		},
		Recommendations: LocalizedText{
			"en": "Do not shell out with user-controlled input; validate it or pass exec.Command an argument list without a shell. Enable gosec in golangci-lint (G204).",
			"ru": "Не вызывайте оболочку с пользовательским вводом; проверяйте его или передавайте exec.Command список аргументов без оболочки. Включите gosec в golangci-lint (G204).",
		},
		Tests: []string{"TestScenarioINJ002"},
	}
}

// rel001 injects REL-001: a discarded error return value.
func rel001() Scenario {
	return Scenario{
		ID:      "REL-001",
		Version: "1.0.0",
		Description: LocalizedText{
			"en": "Error return values are discarded, so failures disappear silently and the program continues in an unknown state.",
			"ru": "Возвращаемые ошибки отбрасываются: сбои исчезают незаметно, и программа продолжает работу в неизвестном состоянии.",
		},
		Category: domain.CategoryRel,
		Severity: domain.SeverityMedium,
		CWE:      "CWE-754",
		Implementations: []Implementation{{
			Language: "go",
			Files: []FileSpec{{
				Path: "internal/gateproof/rel001/cleanup.go",
				Content: `// Package rel001 contains the REL-001 injected defect: a discarded
// error return value.
package rel001

import "os"

// RemoveStale deletes stale state and discards the removal error.
func RemoveStale(name string) {
	os.Remove(name)
}
`,
			}},
			Applicability: unconditional,
		}},
		Evidence: EvidenceSpec{
			Files: []string{"internal/gateproof/rel001/cleanup.go"},
			Rules: []string{"errcheck"},
		},
		Recommendations: LocalizedText{
			"en": "Check every returned error or document the ignored ones explicitly. Keep errcheck enabled in golangci-lint.",
			"ru": "Проверяйте каждую возвращенную ошибку или явно документируйте игнорируемые. Держите errcheck включенным в golangci-lint.",
		},
		Tests: []string{"TestScenarioREL001"},
	}
}

// qlt001 injects QLT-001: unreachable code after a return statement.
func qlt001() Scenario {
	return Scenario{
		ID:      "QLT-001",
		Version: "1.0.0",
		Description: LocalizedText{
			"en": "A statement can never run because control has already left the function; the dead code hides intent and confuses readers.",
			"ru": "Оператор не может выполниться, поскольку управление уже покинуло функцию; мертвый код скрывает замысел и путает читателя.",
		},
		Category: domain.CategoryQlt,
		Severity: domain.SeverityLow,
		Implementations: []Implementation{{
			Language: "go",
			Files: []FileSpec{{
				Path: "internal/gateproof/qlt001/unreachable.go",
				Content: `// Package qlt001 contains the QLT-001 injected defect: unreachable
// code after a return statement.
package qlt001

// Greeting returns the stored greeting after an unreachable statement.
func Greeting() string {
	greeting := "hello"
	return greeting
	return "unreachable"
}
`,
			}},
			Applicability: unconditional,
		}},
		Evidence: EvidenceSpec{
			Files:    []string{"internal/gateproof/qlt001/unreachable.go"},
			Messages: []string{"unreachable code"},
		},
		Recommendations: LocalizedText{
			"en": "Delete the dead statement and keep control flow linear; go vet and govet in golangci-lint report unreachable code.",
			"ru": "Удалите недостижимый оператор и держите поток управления линейным; go vet и govet в golangci-lint сообщают о недостижимом коде.",
		},
		Tests: []string{"TestScenarioQLT001"},
	}
}
