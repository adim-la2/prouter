package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

const defaultRulesPath = "rules.ini"

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "prouter:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: prouter serve --rules routes.ini")
	}
	switch args[0] {
	case "serve":
		return serve(args[1:], out)
	case "check":
		return check(args[1:], out)
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func serve(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	fs.SetOutput(out)
	rulesPath := fs.String("rules", defaultRulesPath, "path to the rules file")
	prompt := fs.String("prompt", "", "route one prompt, print the decision, then exit")
	if err := fs.Parse(args); err != nil {
		return err
	}
	rules, err := loadRules(*rulesPath)
	if err != nil {
		return err
	}
	router := NewRouter(rules)
	registerDefaults(router)
	if *prompt != "" {
		reply, decision := router.Dispatch(*prompt)
		fmt.Fprintln(out, FormatDecision(decision))
		if reply != "" {
			fmt.Fprintln(out, reply)
		}
		return nil
	}
	fmt.Fprintf(out, "loaded %d rules from %s\n", len(rules), *rulesPath)
	for _, d := range router.Decisions() {
		fmt.Fprintln(out, FormatDecision(d))
	}
	return nil
}

func check(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	fs.SetOutput(out)
	rulesPath := fs.String("rules", defaultRulesPath, "path to the rules file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	rules, err := loadRules(*rulesPath)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "%d rules ok\n", len(rules))
	return nil
}

func registerDefaults(router *Router) {
	router.Register("echo", func(prompt string) string { return prompt })
	router.Register("upper", strings.ToUpper)
	router.Register("fallback", func(prompt string) string { return "no handler matched" })
}

func loadRules(path string) ([]Rule, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return ParseRules(f)
}
