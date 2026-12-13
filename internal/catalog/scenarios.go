// Built-in scenario definitions. The set is populated by roadmap changes
// 04 and 06; adding a scenario is data-only: no core engine package
// changes. Every implementation is add-only, standard-library-only and
// therefore unconditionally applicable to Go targets; evidence predicates
// and file paths are declared relative to the selected target's root.
package catalog

import (
	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/language"
)

// scenarios is the built-in scenario set shipped in the binary.
func scenarios() []Scenario {
	return []Scenario{
		crypto001(),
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
		Version: "1.0.0",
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
			Files:    []string{"internal/gateproof/crypto001/weak_hash.go"},
			Rules:    []string{"gosec"},
			Messages: []string{"G401", "G501"},
		},
		Recommendations: LocalizedText{
			"en": "Derive password digests with a memory-hard function such as Argon2id or bcrypt. Enable gosec in golangci-lint so weak primitives are reported (G401, G501).",
			"ru": "Вычисляйте дайджесты паролей память-затратной функцией, например Argon2id или bcrypt. Включите gosec в golangci-lint, чтобы слабые примитивы попадали в отчет (G401, G501).",
		},
		Tests: []string{"TestScenarioCRYPTO001"},
	}
}
