package main

import (
	"strings"
	"testing"
)

func TestParseRules(t *testing.T) {
	cases := []struct {
		name    string
		input   string
		want    int
		wantErr bool
	}{
		{"simple pair", "code = echo\nchat = upper\n", 2, false},
		{"comments and blanks", "# note\n\n; other note\nchat = upper\n", 1, false},
		{"missing separator", "code echo\n", 0, true},
		{"empty handler", "code =\n", 0, true},
		{"empty prefix", " = echo\n", 0, true},
		{"no rules", "\n# only comments\n", 0, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rules, err := ParseRules(strings.NewReader(tc.input))
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got %d rules", len(rules))
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(rules) != tc.want {
				t.Fatalf("got %d rules, want %d", len(rules), tc.want)
			}
		})
	}
}

func TestRouteLongestPrefix(t *testing.T) {
	router := NewRouter([]Rule{
		{Prefix: "code", Handler: "echo"},
		{Prefix: "code/review", Handler: "upper"},
		{Prefix: "chat", Handler: "upper"},
	})
	cases := []struct {
		name    string
		prompt  string
		prefix  string
		handler string
		matched bool
	}{
		{"longest wins", "code/review nil check", "code/review", "upper", true},
		{"shorter prefix", "code sample", "code", "echo", true},
		{"second rule", "chat hello", "chat", "upper", true},
		{"no match", "translate hello", "", "fallback", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := router.Route(tc.prompt)
			if d.Prefix != tc.prefix || d.Handler != tc.handler || d.Matched != tc.matched {
				t.Fatalf("got %+v", d)
			}
		})
	}
}

func TestDispatchUsesFallback(t *testing.T) {
	router := NewRouter([]Rule{{Prefix: "code", Handler: "missing"}})
	router.Register("fallback", func(string) string { return "fallback reply" })
	reply, decision := router.Dispatch("code x")
	if reply != "fallback reply" {
		t.Fatalf("got reply %q", reply)
	}
	if !decision.Matched || decision.Handler != "missing" {
		t.Fatalf("got decision %+v", decision)
	}
}

func TestDispatchWithoutHandlers(t *testing.T) {
	router := NewRouter([]Rule{{Prefix: "code", Handler: "echo"}})
	reply, decision := router.Dispatch("code sample")
	if reply != "" {
		t.Fatalf("expected empty reply, got %q", reply)
	}
	if !decision.Matched || decision.Handler != "echo" {
		t.Fatalf("got decision %+v", decision)
	}
	if got := len(router.Decisions()); got != 1 {
		t.Fatalf("got %d decisions", got)
	}
}

func TestDecisionsIsCopy(t *testing.T) {
	router := NewRouter([]Rule{{Prefix: "chat", Handler: "upper"}})
	router.Route("chat one")
	router.Route("other")
	log := router.Decisions()
	if len(log) != 2 {
		t.Fatalf("got %d decisions", len(log))
	}
	log[0].Handler = "changed"
	if router.Decisions()[0].Handler != "upper" {
		t.Fatal("decision log was mutated")
	}
}

func TestFormatDecision(t *testing.T) {
	match := FormatDecision(Decision{Prompt: "code x", Prefix: "code", Handler: "echo", Matched: true})
	if !strings.HasPrefix(match, "match prefix=\"code\" handler=echo") {
		t.Fatalf("got %q", match)
	}
	miss := FormatDecision(Decision{Prompt: "zzz", Handler: "fallback"})
	if !strings.HasPrefix(miss, "fallback prefix=\"\" handler=fallback") {
		t.Fatalf("got %q", miss)
	}
	long := FormatDecision(Decision{Prompt: strings.Repeat("a", 60), Handler: "fallback"})
	if !strings.Contains(long, "...") {
		t.Fatalf("expected truncation, got %q", long)
	}
}
