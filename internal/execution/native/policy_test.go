package native

import (
	"errors"
	"strings"
	"testing"

	"github.com/unstablehumans/gateproof/internal/execution"
	"github.com/unstablehumans/gateproof/internal/i18n"
)

func TestAuthorizationAndWarning(t *testing.T) {
	tr, err := i18n.NewEmbedded()
	if err != nil {
		t.Fatal(err)
	}
	for _, locale := range []string{"en", "ru"} {
		var messages []string
		cmd := Command{Program: "tool", Path: "/trusted/tool", Arguments: []string{"x y"}}
		req := execution.Request{Program: "tool", Arguments: []string{"x y"}}
		e := &Executor{Policy: Policy{Commands: []Command{cmd}, Warn: func(message string) error { messages = append(messages, message); return nil }}, Translator: tr, Locale: locale}
		if _, err := e.authorize(req); !errors.Is(err, execution.ErrDenied) {
			t.Fatal("missing host trust")
		}
		e.Policy.Trusted = true
		bad := req
		bad.Arguments = []string{"x", "y"}
		if _, err := e.authorize(bad); err == nil {
			t.Fatal("unauthorized vector")
		}
		bad = req
		bad.Internal = true
		if _, err := e.authorize(bad); err == nil {
			t.Fatal("gate cannot authorize module")
		}
		if len(messages) != 0 {
			t.Fatal("unexpected warning")
		}
		for range 2 {
			if got, err := e.authorize(req); err != nil || got.Path != cmd.Path {
				t.Fatalf("authorize: %v", err)
			}
		}
		phrase := "trusted"
		if locale == "ru" {
			phrase = "доверенн"
		}
		if len(messages) != 1 || !strings.Contains(messages[0], phrase) {
			t.Fatalf("warnings %v", messages)
		}
	}
}

func TestUnavailableSink(t *testing.T) {
	tr, err := i18n.NewEmbedded()
	if err != nil {
		t.Fatal(err)
	}
	for _, sink := range []func(string) error{nil, func(string) error { return errors.New("private") }} {
		e := &Executor{Policy: Policy{Trusted: true, Commands: []Command{{Program: "tool", Path: "/tool"}}, Warn: sink}, Translator: tr}
		if _, err := e.authorize(execution.Request{Program: "tool"}); err != execution.ErrDenied {
			t.Fatalf("sink failure: %v", err)
		}
	}
}
