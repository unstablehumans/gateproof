package source

import (
	"errors"
	"testing"
)

func TestEntryCollision(t *testing.T) {
	c, cancel := (Policy{}).start(t.Context())
	defer cancel()
	if _, err := c.entry("Main", true); err != nil {
		t.Fatal(err)
	}
	if _, err := c.entry("main", false); !errors.Is(err, ErrUnsafe) || errors.Is(err, ErrSensitiveContent) {
		t.Fatal(err)
	}
}
