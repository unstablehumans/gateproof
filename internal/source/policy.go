// Package source captures bounded project snapshots without executing project code.
package source

import (
	"context"
	"errors"
	"fmt"
	"path"
	"regexp"
	"strings"
	"time"

	"github.com/unstablehumans/gateproof/internal/domain"
)

var (
	ErrLimit  = errors.New("source: capture limit exceeded")
	ErrUnsafe = errors.New("source: unsafe entry or content")
	ErrRead   = errors.New("source: read failed")
	// ErrSensitiveContent is a specific rejection within the ErrUnsafe class.
	ErrSensitiveContent = fmt.Errorf("%w: suspected secret", ErrUnsafe)
)

// Policy is supplied by the trusted caller. With no selector only the root
// configuration is eligible. Repository input cannot relax these limits.
type Policy struct {
	Include               func(string) bool
	MaxEntries            int
	MaxBytes, MaxTransfer int64
	Timeout               time.Duration
}

type capture struct {
	Policy
	ctx   context.Context
	seen  map[string]bool
	files map[string][]byte
}

func (p Policy) start(ctx context.Context) (*capture, context.CancelFunc) {
	if p.Timeout <= 0 {
		p.Timeout = time.Minute
	}
	if p.MaxEntries <= 0 {
		p.MaxEntries = 10000
	}
	if p.MaxBytes <= 0 {
		p.MaxBytes = 128 << 20
	}
	if p.MaxTransfer <= 0 {
		p.MaxTransfer = 64 << 20
	}
	ctx, cancel := context.WithTimeout(ctx, p.Timeout)
	return &capture{Policy: p, ctx: ctx, seen: map[string]bool{}, files: map[string][]byte{}}, cancel
}

// Prune hidden stores at every level. Bare names such as env and credentials
// are common package directories, so file rules must not prune their trees.
var sensitiveName = regexp.MustCompile(`(?i)^\.(git|svn|hg|ssh|aws|azure|gnupg|kube|docker|config|netrc|npmrc|pypirc|git-credentials|gitconfig|vault-token|(env|credentials?|secrets?)(\..*)?)$`)

var sensitiveFile = regexp.MustCompile(`(?i)^(` +
	`(credentials?|secrets?|id_(rsa|dsa|ecdsa|ed25519))(` +
	`\.(.*\.)?(json|ya?ml|toml|ini|conf|config|env|properties|xml|txt|bak|old))?|` +
	`.*\.(pem|key|pfx|p12|jks|kdbx))$`)

var sensitiveData = regexp.MustCompile(`(?i)-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----|(?:gh[pousr]_|github_pat_)[a-z0-9_]{20,}|AKIA[A-Z0-9]{16}|(?:api[_-]?key|password|access[_-]?token|client[_-]?secret)\s*[:=]\s*["']?[^\s"']{8,}`)

// entry also tracks directories so case-folding cannot merge unrelated trees.
func (c *capture) entry(name string, dir bool) (bool, error) {
	if err := c.ctx.Err(); err != nil {
		return false, err
	}
	if c.MaxEntries <= 0 {
		return false, ErrLimit
	}
	c.MaxEntries--
	key := strings.ToLower(name)
	if !domain.ValidPath(name) || name == "." || c.seen[key] {
		return false, ErrUnsafe
	}
	c.seen[key] = true
	base := path.Base(name)
	if sensitiveName.MatchString(base) || !dir && sensitiveFile.MatchString(base) {
		return false, nil
	}
	return dir || name == ".gateproof.yaml" || c.Include != nil && c.Include(name), nil
}

func (c *capture) add(name string, data []byte) error {
	if int64(len(data)) > c.MaxBytes {
		return ErrLimit
	}
	c.MaxBytes -= int64(len(data))
	if sensitiveData.Match(data) {
		return fmt.Errorf("%w in %q", ErrSensitiveContent, name)
	}
	c.files[name] = data
	return c.ctx.Err()
}

func (c *capture) failure(err error) error {
	if cause := c.ctx.Err(); cause != nil {
		return cause
	}
	if errors.Is(err, ErrLimit) || errors.Is(err, ErrUnsafe) {
		return err
	}
	return ErrRead
}
