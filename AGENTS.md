# Repository Guidelines

## Project Overview
`auditverse` is a whole-repo auditor: a CLI that packs an entire repository into one prompt and generates an interactive single-file HTML visual report. It targets **environment & secret leaks** and **config drift** that RAG/linters miss:

- Env vars referenced in code (`process.env.X`, `os.Getenv`) but missing from `docker-compose.yml` or `.env.example`.
- Port mismatches between Nginx reverse-proxy configs, Docker containers, and backend listeners.
- Hardcoded fallback secrets or dangerous default flags buried across services.

Inputs it packs: Dockerfiles, `docker-compose.yml`, Nginx configs, `.env.example`, CI workflows, and application source. Output is `report.html`, a single self-contained file. By design there is no database, auth, or cloud hosting.

**Status:** pre-implementation. Only `README.md` is tracked; there is no source, manifest, lockfile, CI, or test yet. Treat sections marked TBD as unestablished, not as missing work you should invent.

## Architecture & Data Flow
Intended pipeline (from the README; none of it is implemented yet):

1. **Repo walker/packer** walks the target repository and strips low-signal files (`node_modules`, lockfiles, binaries) to maximize signal density.
2. **Prompt assembly** builds one prompt that requires **structured JSON output** from the model.
3. **SubQ API call** sends the packed repo to the Savant model (API key from `https://console.subq.ai/`).
4. **JSON parse** of the model response.
5. **HTML renderer** writes `report.html`: dark-mode, interactive (node/flow graph or diff cards), single file with no external assets.

## Key Directories
No source directories exist yet. The repo is currently just the root with `README.md`. Planned components (packer, API client, report renderer, CLI entry) will live under whatever source layout is created when the project is scaffolded; do not assume directory names that are not on disk.

## Development Commands
**TBD.** The language and toolchain are not chosen, so no build, run, lint, or test commands exist. Once a manifest is added, record the exact commands here from `package.json` scripts or `go.mod`/`Makefile` targets rather than guessing.

## Code Conventions & Common Patterns
No code exists yet, so there are no observed conventions. Constraints that come from the README and must hold once code is written:

- **Packer:** exclude `node_modules`, lockfiles, and binaries from packed context.
- **Model I/O:** request and validate structured JSON; never parse free-form prose.
- **Report:** emit one self-contained HTML file (`report.html`) with inline CSS/JS; no external assets.
- **Secrets:** never embed API keys or target-repo secrets in the report or logs.

When the first implementation lands, derive naming, error handling, and async patterns from it instead of inventing them.

## Important Files
- `README.md`: the only tracked file; product definition, differentiators, and the 72-hour plan.
- `report.html` (planned output artifact): the sole deliverable format; no template or renderer exists yet.
- `.env.example` (to be created): will hold the SubQ API key placeholder.
- `docker-compose.yml`, Nginx configs (not present): these are audit *inputs* and future test fixtures, not this project's own config.

## Runtime/Tooling Preferences
- **Language:** undecided in-repo. The README says "A lightweight Go or TypeScript CLI"; choose one explicitly before scaffolding.
- **LLM provider:** SubQ API (Savant model), key via `console.subq.ai`.
- **Package manager:** none established (no lockfile, `engines`, `.nvmrc`, or `.tool-versions`).
- **Infrastructure:** none by design: no database, auth, or hosting.

## Testing & QA
No test framework, runner, fixtures, or coverage config exists. When the stack is chosen, mirror the language's default:

- Go: `go test ./...` with `_test.go` files beside packages.
- TypeScript: a runner such as Vitest (`npx vitest run`) with `*.test.ts` beside modules.

The highest-value tests are packer filtering (node_modules/lockfiles/binaries excluded), JSON schema validation of model output, and end-to-end generation of a valid single-file `report.html`.

## Project Memory
Agents in this repository keep durable memory in the omp `mnemopi` backend, enabled by `.omp/config.yml` and scoped to this project. The sticky rule in `.omp/RULES.md` is authoritative; this section explains it.

- **Recall first:** before planning or editing, `recall` the task area (for example `recall("packer size caps")`). Memory is heuristic context: verify it against the current repo before acting.
- **One entry per change or plan:** after a completed change or an approved plan, call `retain` once with
  `[<change|plan>] <area>: <what changed or was decided> | files: <paths> | why: <reason or constraint>`.
  Do not write one entry per file, and do not record routine tool output.
- **Update, don't duplicate:** `recall` returns ids; `read memory://<id>` the full row, then `memory_edit update` when an older entry is now stale. Use `invalidate` for superseded history, `forget` only for junk.
- **Never store secrets:** no API keys, tokens, or `.env` values, even though the backend redacts recognizable secrets.
- **Scope:** entries are project-scoped to `auditverse`; nothing is shared with other projects.
