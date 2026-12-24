# AGENTS.md

<!-- jae-labs:org-standards:begin -->
<!-- Managed by jae-labs/.github — do not edit manually -->

## Org Standards

Shared engineering standards for all `jae-labs` repositories, synced from `jae-labs/.github`. Repository-specific sections below this managed block specialize these defaults for local stacks and commands, except where an org rule is a hard security, secrets, or governance boundary.

### Engineering Principles

- **Priority order**: `Safety > Correctness > Maintainability > Speed`.
- **Reusability**: Centralize shared CI/CD, security, governance, and telemetry in `jae-labs/.github` (`@<sha> # main`, updated by Renovate); keep consumer repos thin and declarative.
- **Predictability**: Pin toolchains, lockfiles, and third-party action commit SHAs; fail closed on missing checks or ambiguous inputs.
- **Consistency**: Follow shared repo layout, naming, testing, release, and validation conventions across all ecosystems.
- **Idempotency**: Scripts, hooks, builds, and CI jobs must be safe to re-run without unintended side effects.
- **Correctness**: Evidence before completion—never report checks as passing without running them after the final edit, and never substitute fake flows, decorative stubs, or weakened assertions/thresholds.
- **Simplicity & surgical scope**: Avoid speculative abstractions, duplicate logic, dead code, inline workflow boilerplate, and comments inside workflow YAML. Keep diffs scoped to the task; do not mix unrelated refactors or formatting churn into feature/fix PRs.
- **Ask before high-blast-radius ambiguity**: Stop and ask when requirements conflict, scope is unclear, or a change is destructive or alters auth, schemas, public APIs, or security posture.

### Code Quality, Reliability & Compatibility

- **Verify external APIs**: Check pinned lockfiles and official documentation before writing or changing external SDK, CLI, API, or IaC syntax—never guess parameters from memory.
- **Validate & secure boundaries**: Validate untrusted inputs (HTTP requests, forms, env config, third-party APIs, LLM output) once at trust boundaries with typed schemas; encode outputs for their destination (prevent XSS/injection); parameterize all database and shell queries; enforce authorization server-side or in the database (never trust client filters); never disable TLS verification.
- **Keep checks and client boundaries intact**: Never weaken compiler, linter, or `shellcheck` rules or bypass integrity checks (`sha256`) without a documented reason; never expose server-only credentials, tokens, or packages to browser or client bundles.
- **Fail closed & bound I/O**: Never swallow errors or report success on partial failure. Bound network, subprocess, and I/O calls with explicit timeouts; retry only idempotent operations with backoff; release temp files, locks, and connections explicitly.
- **Measure before optimizing**: Profile or benchmark before non-trivial performance optimizations; avoid speculative micro-optimizations that trade clarity for unmeasured gain.
- **Preserve compatibility**: Treat applied database migrations as append-only. Design public interfaces intentionally (observable behavior becomes a contract) and preserve public APIs, CLI flags, config formats, and IaC state addresses unless making an intentional breaking change with a migration path.
- **Clean deprecation**: When retiring code, workflows, or interfaces, verify zero active callers (`gh search code`) and remove old code, tests, and docs together.
- **Comments & evergreen docs**: Explain *why* (invariants and non-obvious tradeoffs), not *what*; prefer named constants over magic values. Describe the current system in present tense—omit timelines, personal attribution, editorial dates, and PR/commit narratives. Use Mermaid for diagrams when helpful, prefer long-form CLI flags in scripts and docs, and never embed local paths (`/Users/...`) or emojis in code or docs.
- **Keep docs aligned with changes**: Treat `README.md` (`## Stack`, `## Quick Start`, `## Project Structure`), `AGENTS.md`, `Makefile`, and affected CI workflows like tests—update them in the same PR whenever you add, remove, rename, or move top-level directories, entry points, runtime dependencies, public interfaces/commands, or repo-specific workflows. Keep `## Project Structure` focused on repo-specific source directories and entry points (omit standard org baseline files such as `.github/renovate.json`, `CODEOWNERS`, or boilerplate workflows unless repo-unique) so layout maps stay accurate and low-churn.

### Naming & Language Conventions

Apply these defaults to new code and tests while preserving platform- or API-required identifiers:

| Scope | Code & Files | Constants | Tests |
| :--- | :--- | :--- | :--- |
| **Python** ([PEP 8](https://peps.python.org/pep-0008/#naming-conventions)) | Short lowercase packages, `snake_case` modules/functions/vars, `PascalCase` classes | `UPPER_SNAKE_CASE` | `test_<subject>.py`, `test_<behavior>`, `Test<Subject>` |
| **Go** ([Effective Go](https://go.dev/doc/effective_go#names)) | Short lowercase packages matching dirs, `MixedCaps` / `mixedCaps`, lowercase files | `MixedCaps` / `mixedCaps` | `<subject>_test.go`, `Test<Behavior>`, `Benchmark<Behavior>`, `Fuzz<Invariant>` |
| **TS / JS** | `camelCase` symbols, `PascalCase` types/components, `kebab-case` files (`PascalCase` for UI components) | `UPPER_SNAKE_CASE` | `<subject>.test.<ext>` (or required runner suffix) |
| **Shell** | `kebab-case.sh`, `snake_case` functions/locals (never shadow commands) | `UPPER_SNAKE_CASE` | `<subject>-test.sh` |
| **Ruby** | `snake_case.rb` files/methods/vars, `PascalCase` classes/modules | `UPPER_SNAKE_CASE` | `test_<subject>.rb`, `test_<behavior>` |
| **Terraform & SQL** | Descriptive `snake_case`, standard TF filenames (`main.tf`, `variables.tf`, `outputs.tf`) | Descriptive `snake_case` | Platform-required migration names & test suites |

### Testing & Verification

- **Keep tests aligned & minimal**: Add or update tests with every behavior change, keep regression tests for bug fixes, and use the smallest test that proves the behavior (unit tests for logic, focused integration tests at real boundaries, E2E for critical user journeys).
- **Determinism & isolation**: Use synthetic fixtures, control time explicitly, avoid fixed sleeps, and stub external I/O when it is not the boundary under test.
- **Property-based tests**: Use [Hypothesis](https://hypothesis.readthedocs.io/en/latest/) (Python), [fast-check](https://fast-check.dev/docs/configuration/) (TS), or [`testing.F`](https://pkg.go.dev/testing#F) (Go) when invariants (round trips, idempotency, ordering) matter. Keep PR suites bounded and deterministic with checked-in seeds for minimized failures.
- **Meaningful coverage**: Aim for thorough line and branch coverage on critical paths, security boundaries, and data integrity. Explain unreachable paths rather than gaming coverage or weakening assertions.
- **Honest reporting**: When a check fails or cannot run, report the exact failure, what did and did not run, and the next fix path—never extrapolate green status from prior runs or partial checks.

### Dependencies, SemVer & Releases

- **Semantic versioning**: Tag releases as `vMAJOR.MINOR.PATCH` (`v0.0.1` initial default). Treat `0.x` minor bumps as potentially breaking; `>= 1.0` follows strict SemVer.
- **Toolchains & lockfiles**: Use each repository's pinned runtime files (`.nvmrc`, `.python-version`, `go.mod`, `.terraform-version`, `packageManager`) and locked installs (`uv sync --locked` / `uv run --locked`, `pnpm install --frozen-lockfile`, `npm ci`); commit lockfile updates (`uv.lock`, `pnpm-lock.yaml`, `package-lock.json`, `.terraform.lock.hcl`) whenever dependencies change.
- **Stable dependencies**: Keep direct dependencies stable, including dev and optional dependencies. The required `stable-releases` check reports but does not block new betas proven to be transitive by a supported dependency format. It still blocks other new prereleases and betas whose directness cannot be established.
- **Renovate policy**: Standardize on `.github/renovate.json` extending the org preset (`jae-labs/.github/default.json`) with unscheduled updates, grouped `minor-and-patch` PRs (`prConcurrentLimit: 5`), and SHA-pinned GitHub Actions. Native platform squash auto-merge applies to `>= 1.0` minor/patch updates, `0.x` patch updates, and `shared-workflows` digest updates (`jae-labs/.github` `@<sha> # main`) once consumer CI passes; majors, `0.x` minors, and security PRs require manual review. Native GitHub Dependabot Alerts remain enabled while Renovate opens security PRs (`dependabot_security_updates = false`). Agents must not manually merge or enable auto-merge on Renovate PRs without approval.
- **Releases**: Cut releases exclusively through repository release workflows (never ad-hoc local tags or manual uploads).

### Security, CI & Observability

- **Secrets hygiene**: Never commit credentials, private emails, or internal operational details to public repos; use CI secrets or Doppler (`doppler run -- ...`) for local runtime secrets, and keep server-only secrets out of client bundles.
- **Least-privilege CI**: Workflows use top-level `permissions: {}`, scoped per-job permissions, `timeout-minutes` on every runnable job, SHA-pinned third-party actions, and `concurrency.cancel-in-progress` restricted to `pull_request`. Keep repo-unique build, lint, and test logic in `Makefile` (`ci` target) rather than duplicating steps inline in `ci.yml`, and never add inline `gha-buildevents` steps (telemetry is centralized via `ci-telemetry.yml`). PR CI runs on `opened`, `synchronize`, and `reopened` and gates merges with fail-closed `CI Gate` (which rolls up `reusable-ci-security.yml`).
- **Observability**: Use structured logging with correlation IDs where runtime operations justify it; keep metric labels low-cardinality (never put user IDs, raw URLs, or error text in labels); never log secrets, tokens, or unredacted PII; keep telemetry non-blocking so observability outages never break core flows.

### Repo Baseline & Pull Requests

- **Consumer repo baseline**: `README.md`, `AGENTS.md` (synced org standards block plus repo-specific guidance), `Makefile` (`make ci`), `lefthook.yml`, `.gitignore`, `CODEOWNERS` (`* @jae-labs/maintainers`), `.markdownlint-cli2.yaml`, `.github/renovate.json`, `LICENSE`, and thin baseline workflows (`ci.yml`, `ci-telemetry.yml`, `advisories.yml`), unless a repository documents an intentional local exception.
- **Make targets**: Use `make ci` for the project's non-destructive local checks. Expose `make lint` for read-only checks, `make test` for non-interactive tests, `make fmt` for formatting and `make build` for artifacts where applicable. Use `make help` for larger command sets. Declare command targets `.PHONY`, propagate failures and omit placeholder targets. Keep project recipes local and provision system packages outside Make.
- **Local validation**: Run `lefthook install` once, then `make ci` (or the repo's documented verification command) and `lefthook run pre-commit` before opening a PR. Lint Markdown changes against `.markdownlint-cli2.yaml` (`npx --yes --package markdownlint-cli2@0.25.0 -- markdownlint-cli2 "**/*.md"`) and verify local documentation links.
- **Git hooks (`lefthook.yml`)**: Use `glob_matcher: doublestar` and scope code, build, and test hooks by path `glob` so docs-only edits stay fast while root Markdown files (`AGENTS.md`, `README.md`) remain linted.
- **Pull requests & GitHub**: Never commit directly to `main`; use `gh` CLI as the primary GitHub interface. Keep PRs focused, require passing `CI Gate`, squash-merge without bypassing branch protections, and let branches auto-delete on merge.

<!-- jae-labs:org-standards:end -->

---

## Overview

Flashcards is a Go CLI that generates and reviews local flashcards with Ollama, Cobra, Bubble Tea, and SQLite.

## Repo Shape

- `cmd/flashcards`: CLI entrypoint
- `internal/commands`: Cobra commands and app wiring
- `internal/tui`: Bubble Tea models, layout, theme, components
- `internal/store`: SQLite persistence
- `internal/config`: env-driven config
- `internal/ollama`: Ollama integration and response parsing
- `internal/security`: path and input validation

## Commands

```bash
make fmt
make lint
make ci
```

## Constraints

- Keep imports on module path `github.com/jae-labs/flashcards/...`.

## Testing

- Run `make test` for race-enabled Go tests and coverage.
