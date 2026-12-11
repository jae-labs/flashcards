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
- Keep tests aligned with behavior changes. Add tests for new behavior, update tests when behavior changes, and remove tests for deleted behavior while keeping coverage for behavior that remains. Use synthetic fixtures, assert observable outcomes, and run the relevant tests before submitting changes.
- every time code changes, scan and update affected docs and CI workflows in the same change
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

## Engineering Principles & Org Standards

This repository follows the shared `jae-labs` engineering principles and baseline standards:

- **Principles**:
  - **Reusability**: Centralize shared CI/CD, security, auditing, and telemetry in `jae-labs/.github` (`@main`); keep consumer workflows thin and declarative.
  - **Predictability**: Pin toolchains, lockfiles, and third-party action commit SHAs; fail closed on missing checks or ambiguous inputs.
  - **Consistency**: Keep `README.md` structure (title, badges, overview, quick start, contributing, agent notes, license), `Makefile` (`make ci`), `lefthook.yml`, `.gitignore`, `CODEOWNERS` (`* @jae-labs/maintainers`), `.markdownlint-cli2.yaml`, and daily grouped `.github/dependabot.yml` aligned across `jae-labs`.
  - **Idempotency**: Scripts, hooks, builds, and CI steps must produce the same result on re-run without side effects.
  - **Correctness**: All changes go through pull requests with passing `CI Gate` (`ci-gate-results@main`) and strict branch protection; never bypass checks.
  - **Simplicity**: Avoid unnecessary abstractions, dead code, comments in workflow YAML files, and standalone `docs/` folders outside complex multi-service projects (`jobpulse`).
- **Central `.github` CI/CD**: `jae-labs/.github` hosts org-wide community health files (`profile/`, `CODEOWNERS`, `CONTRIBUTING.md`, `SECURITY.md`, `CODE_OF_CONDUCT.md`) and shared `reusable-{ci,cd,ops}-*.yml` / `repo-*.yml` workflows. Consumer repos keep the 5 canonical callers (`ci.yml`, `ci-telemetry.yml`, `dependabot-auto-merge.yml`, `license-report.yml`, `security-advisory.yml`) with `permissions: {}`, `pull_request.types: [opened, synchronize, reopened, ready_for_review]` (no `edited`), `concurrency.cancel-in-progress: ${{ github.event_name == 'pull_request' }}`, path-filtered change detection, and zero comments in workflow YAML files.
- **Repo Basics**:
  - Run `lefthook install` to enable local pre-commit checks (`markdownlint-cli2`, `actionlint`, `gitleaks`, plus ecosystem linters).
  - Keep `.gitignore` tailored to the repo's stack (build artifacts, caches, OS/IDE files, `.env*` with `!.env.example`, AI tooling state).
  - Never commit secrets; use Doppler or GitHub Secrets for runtime credentials.
  - Squash-merge PRs (branches auto-delete on merge) and keep `AGENTS.md`, `README.md`, and `Makefile` in sync when structure or commands change.
