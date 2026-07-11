# prouter

Prompt traffic rarely needs a model call just to decide where it goes. prouter reads a small rules file, matches each prompt against its prefixes, and prints the decision next to the handler reply.

## Quick start

```
go run . serve --rules rules.ini --prompt "code/review check the nil branch"
```

```
match prefix="code/review" handler=upper prompt="code/review check the nil branch"
CODE/REVIEW CHECK THE NIL BRANCH
```

Without `--prompt` the process loads the rules, prints a summary line, and exits, which is handy when you only want to validate a config.

## How it works

1. `ParseRules` reads `prefix = handler` lines, skipping blanks, `#` and `;` comments.
2. `NewRouter` copies the rules and sorts them longest prefix first, so `code/review` wins over `code`.
3. `Route` walks the sorted list, records a `Decision`, and appends it to the in-memory log.
4. `Dispatch` looks up the handler by name and calls it; unbound names fall back to the handler registered as `fallback`.

Routing is plain string prefix matching. There is no tokenizer, no regex, and no network call in this package.

## Rules file

```
# prefix = handler
code = echo
code/review = upper
code/review/security = upper
chat = upper
summarize = echo
```

Malformed lines abort loading with the line number, so a bad deploy fails fast instead of silently routing everything to the fallback.

## Options

| Flag | Command | Default | Meaning |
| --- | --- | --- | --- |
| `--rules` | `serve`, `check` | `rules.ini` | Rules file to load |
| `--prompt` | `serve` | empty | Route one prompt, then exit |

Exit codes: `0` on success, `1` on a rules or flag error.

## Decision log

Each decision renders as one line:

```
match prefix="chat" handler=upper prompt="chat rewrite this paragraph"
fallback prefix="" handler=fallback prompt="translate this page"
```

Prompts longer than 48 bytes are truncated in the log only; the handler still receives the full text.

## Project layout

- `main.go` — CLI entry point, `serve` and `check` subcommands
- `router.go` — rules parsing, prefix matching, decision log
- `router_test.go` — table tests for parsing, routing and formatting
- `rules.ini` — sample rules used by the examples above

## Development and tests

```
go vet ./...
go test ./...
```

Tests are table driven and cover the parser error paths, longest-prefix ordering, fallback dispatch and log copying.

## Limitations

Handlers are registered in code, so this build ships `echo`, `upper` and `fallback` only. Decisions are kept in memory and lost on exit. The router matches raw bytes, so prefixes are case sensitive.

Source: https://github.com/adim-la2/prouter — MIT licensed.
