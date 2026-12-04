# AGENTS.md

## Purpose

Flashcards is a Go CLI that generates and reviews local flashcards with Ollama, Cobra, Bubble Tea, and SQLite.

## Repo shape

- `cmd/flashcards`: CLI entrypoint
- `internal/commands`: Cobra commands and app wiring
- `internal/tui`: Bubble Tea models, layout, theme, components
- `internal/store`: SQLite persistence
- `internal/config`: env-driven config
- `internal/ollama`: Ollama integration and response parsing
- `internal/security`: path and input validation

## Make changes safely

- prefer small diffs
- preserve package boundaries
- keep imports on module path `github.com/jae-labs/flashcards/...`
- add tests for logic changes
- every time code changes, scan and update affected docs, tests, and CI workflows in the same change
- do not mix unrelated cleanup into feature work
- all code changes must go through a pull request with passing CI checks; merge only after CI passes

## Validate before done

```bash
make fmt
make test
make lint
```

## Git hooks

This repo uses Lefthook via `lefthook.yml` (formatting, `golangci-lint`, `actionlint`, `gitleaks` on `pre-commit`, and race-enabled `go test` on `pre-push`):

```bash
lefthook install
lefthook run pre-commit
```

## Notes for agents

- read `Makefile` before adding new dev commands
- prefer updating existing patterns over adding parallel abstractions
- flag lint/test debt you did not introduce
- if a command fails, report exact failure and next fix path
