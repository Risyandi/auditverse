# AuditVerse

Whole-repo auditor: packs a repository into one prompt and generates an interactive single-file HTML report that maps environment & secret leaks and config drift.

It catches what RAG pipelines and linters miss, across service boundaries:

- Env vars referenced in code (`os.Getenv`, `process.env.X`) but missing from `docker-compose.yml` or `.env.example`.
- Port mismatches between Nginx reverse-proxy configs, Docker containers and backend listeners.
- Hardcoded fallback secrets or dangerous default flags buried across services.

![The AuditVerse wizard running in a terminal](docs/auditverse-image.jpeg)

## Features

- **Whole-repo context in one prompt**: Dockerfiles, compose files, Nginx configs, `.env.example`, CI workflows and application source, packed together.
- **Noise filtering**: `node_modules`, `vendor`, VCS dirs, lockfiles and binaries are dropped and reported, with size caps on files and total payload.
- **Structured output**: the model must answer with JSON, which is parsed and validated (severity, category, ids, required fields) before anything is rendered.
- **One self-contained report**: `report.html` with inline CSS/JS, severity analytics, filters, search, per-finding cards and an English/Bahasa Indonesia toggle.
- **PDF export** via the Chrome or Edge already installed on the machine.
- **Dry run**: inspect exactly what would be sent, including the assembled prompt, without spending tokens.
- **Interactive wizard** with path completion and a folder browser when you run it with no flags.

## Quick start

Requirements: Go 1.26+ and a SubQ API key from https://console.subq.ai/.

```sh
go build -o bin/auditverse ./cmd/auditverse

export SUBQ_API_KEY=sk-...                              # PowerShell: $env:SUBQ_API_KEY="sk-..."
./bin/auditverse -repo /path/to/repo -out report.html   # then open report.html
```

Dry run first if you want to see what would be sent:

```sh
./bin/auditverse -repo . -dry-run
```

Or run the wizard and answer the prompts:

```sh
./bin/auditverse
```

## Usage

```sh
./bin/auditverse -repo <dir> -out <report.html> [flags]
```

| Flag | Default | What it does |
|---|---|---|
| `-repo` | `.` | Repository to audit |
| `-out` | `report.html` | HTML report path |
| `-pdf` | empty | Also write a PDF of the report to this path (needs Chrome or Edge) |
| `-model` | `subq-savant-1.4` | SubQ model ID |
| `-api-url` | `https://api.subq.ai/v1` | SubQ API base URL |
| `-max-tokens` | `32000` | Completion token budget |
| `-reasoning` | `high` | Reasoning effort: `low`, `high` or `max` |
| `-max-file-bytes` | `200000` | Skip files larger than this |
| `-max-total-bytes` | `8000000` | Cap on total packed bytes |
| `-dry-run` | `false` | Print what would be sent, without calling the API |
| `-prompt-out` | empty | Write the assembled prompt to this file (with `-dry-run`) |
| `-interactive` | `false` | Ask for options interactively, even when other flags are given |

`SUBQ_API_KEY` is read from the environment, falling back to `.env` in the audited repo directory.

The full guide (requirements, every flag, skip reasons, report contents, error messages) is in [docs/usage.md](docs/usage.md).

## How it works

1. Walk the target repo and pack it, dropping noise (`node_modules`, lockfiles, binaries) and capping size.
2. Assemble one prompt that requires structured JSON output.
3. Send it to the SubQ Savant model.
4. Parse and validate the JSON findings.
5. Render `report.html`: dark-mode, interactive, one self-contained file.

## Project layout

```
cmd/auditverse/   CLI entry point and flags
internal/audit/   run pipeline: pack, call the model, parse, render
internal/cli/     interactive wizard
internal/dotenv/  minimal .env loader
internal/findings/ finding model, JSON schema validation
internal/pack/    repo walker and prompt packer
internal/report/  HTML template and PDF export
internal/subq/    SubQ API client
docs/             usage guide, contest context, screenshot
```

## Development

```sh
go build ./...
go vet ./...
gofmt -l .        # must print nothing
go test ./...
```

Tests sit beside each package (`internal/*/*_test.go`); the packer uses fixtures under `internal/pack/testdata/`.

## Documentation

- [docs/usage.md](docs/usage.md): how to run it, flags, skip reasons, report contents, errors.
- [docs/contest.md](docs/contest.md): contest submission context and the original 72-hour plan.

## Contributing

Issues and pull requests are welcome. Keep the build green: `go build ./...`, `go vet ./...`, `gofmt -l .` empty, `go test ./...`. Add a test beside the package you change when it is not a trivial edit.

## License

No license file is tracked in this repository yet. Add one before distributing or accepting contributions.
