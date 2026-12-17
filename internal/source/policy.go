// Package source captures bounded project snapshots without executing project code.
package source

import (
	"context"
	"errors"
	"path"
	"regexp"
	"strings"
	"time"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/storage"
)

var (
	ErrLimit  = errors.New("source: capture limit exceeded")
	ErrUnsafe = errors.New("source: unsafe entry or content")
	ErrRead   = errors.New("source: read failed")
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
	ctx           context.Context
	seen          map[string]bool
	stage         *stage
	scratchCharge *storage.Charge
	selection     *selection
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
	return &capture{Policy: p, ctx: ctx, seen: map[string]bool{}}, cancel
}

// Prune hidden stores at every level. Bare names such as env and credentials
// are common package directories, so file rules must not prune their trees.
var sensitiveName = regexp.MustCompile(`(?i)^\.(git|svn|hg|ssh|aws|azure|gnupg|kube|docker|config|netrc|npmrc|pypirc|git-credentials|gitconfig|vault-token|(env|credentials?|secrets?)(\..*)?)$`)

var sensitiveFile = regexp.MustCompile(`(?i)^(` +
	`(credentials?|secrets?|id_(rsa|dsa|ecdsa|ed25519))(` +
	`\.(.*\.)?(json|ya?ml|toml|ini|conf|config|env|properties|xml|txt|bak|old))?|` +
	`.*\.(pem|key|pfx|p12|jks|kdbx))$`)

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
	if !c.selection.allows(name, dir) || sensitiveName.MatchString(base) || !dir && sensitiveFile.MatchString(base) {
		return false, nil
	}
	return dir || name == ".gateproof.yaml" || c.Include != nil && c.Include(name), nil
}

func (c *capture) failure(err error) error {
	if errors.Is(err, storage.ErrLimit) {
		return err
	}
	if cause := c.ctx.Err(); cause != nil {
		if errors.Is(err, ErrCleanup) {
			return errors.Join(cause, ErrCleanup)
		}
		return cause
	}
	if c.MaxTransfer < 0 {
		return ErrLimit
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) ||
		errors.Is(err, ErrRef) || errors.Is(err, ErrCleanup) || errors.Is(err, ErrLimit) || errors.Is(err, ErrUnsafe) {
		return err
	}
	return ErrRead
}
