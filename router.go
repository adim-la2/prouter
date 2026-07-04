package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
)

// Rule maps a prompt prefix to a named handler.
type Rule struct {
	Prefix  string
	Handler string
}

// Decision records how a single prompt was routed.
type Decision struct {
	Prompt  string
	Prefix  string
	Handler string
	Matched bool
}

// ParseRules reads "prefix = handler" lines. Blank lines and lines starting
// with # or ; are ignored.
func ParseRules(r io.Reader) ([]Rule, error) {
	var rules []Rule
	scanner := bufio.NewScanner(r)
	line := 0
	for scanner.Scan() {
		line++
		text := strings.TrimSpace(scanner.Text())
		if text == "" || strings.HasPrefix(text, "#") || strings.HasPrefix(text, ";") {
			continue
		}
		parts := strings.SplitN(text, "=", 2)
		if len(parts) != 2 {
			return nil, fmt.Errorf("line %d: expected prefix = handler", line)
		}
		prefix := strings.TrimSpace(parts[0])
		handler := strings.TrimSpace(parts[1])
		if prefix == "" || handler == "" {
			return nil, fmt.Errorf("line %d: empty prefix or handler", line)
		}
		rules = append(rules, Rule{Prefix: prefix, Handler: handler})
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if len(rules) == 0 {
		return nil, errors.New("no rules defined")
	}
	return rules, nil
}

// Handler turns a prompt into a reply payload.
type Handler func(prompt string) string

// Router resolves prompts to handlers with longest-prefix matching.
type Router struct {
	rules     []Rule
	handlers  map[string]Handler
	decisions []Decision
}

// NewRouter copies the rules and sorts them longest prefix first.
func NewRouter(rules []Rule) *Router {
	sorted := make([]Rule, len(rules))
	copy(sorted, rules)
	sort.SliceStable(sorted, func(i, j int) bool {
		if len(sorted[i].Prefix) != len(sorted[j].Prefix) {
			return len(sorted[i].Prefix) > len(sorted[j].Prefix)
		}
		return sorted[i].Prefix < sorted[j].Prefix
	})
	return &Router{rules: sorted, handlers: map[string]Handler{}}
}

// Register binds a handler name to an implementation.
func (rt *Router) Register(name string, h Handler) {
	rt.handlers[name] = h
}

// Route returns the first matching rule and appends the decision to the log.
func (rt *Router) Route(prompt string) Decision {
	d := Decision{Prompt: prompt, Handler: "fallback"}
	for _, rule := range rt.rules {
		if strings.HasPrefix(prompt, rule.Prefix) {
			d.Prefix = rule.Prefix
			d.Handler = rule.Handler
			d.Matched = true
			break
		}
	}
	rt.decisions = append(rt.decisions, d)
	return d
}

// Dispatch routes the prompt and calls the bound handler. Unbound handlers
// fall back to the handler registered as "fallback".
func (rt *Router) Dispatch(prompt string) (string, Decision) {
	d := rt.Route(prompt)
	h, ok := rt.handlers[d.Handler]
	if !ok {
		h, ok = rt.handlers["fallback"]
	}
	if !ok {
		return "", d
	}
	return h(prompt), d
}

// Decisions returns a copy of the routing log.
func (rt *Router) Decisions() []Decision {
	out := make([]Decision, len(rt.decisions))
	copy(out, rt.decisions)
	return out
}

// FormatDecision renders one log line for a decision.
func FormatDecision(d Decision) string {
	status := "match"
	if !d.Matched {
		status = "fallback"
	}
	return fmt.Sprintf("%s prefix=%q handler=%s prompt=%q", status, d.Prefix, d.Handler, truncate(d.Prompt, 48))
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
