# Usage

How to run `auditverse` and get the most out of the report.

## Requirements

- Go 1.26 or newer (`go.mod` declares `go 1.26`).
- A SubQ API key from https://console.subq.ai/ (only needed for real runs, not for `-dry-run`).

## Build

```sh
go build -o bin/auditverse ./cmd/auditverse
```

`bin/` is already gitignored. You can also skip the build and use `go run ./cmd/auditverse ...` with the same flags.

## API key

The CLI reads `SUBQ_API_KEY` from the process environment. It also reads `.env` from the audited repo directory (`-repo`) when the variable is not already set; a value in the environment always wins. You can also set it in your shell:

PowerShell:

```powershell
$env:SUBQ_API_KEY="sk-..."
```

bash / zsh:

```sh
export SUBQ_API_KEY=sk-...
```

`.env` is gitignored and `.env.example` holds the placeholder.

## Quick run

```sh
./bin/auditverse -repo /path/to/repo -out report.html
```

Then open `report.html` in a browser.

## Interactive mode

Running `auditverse` with no flags at all opens a wizard (branding banner, arrow-key menus) that asks for the repository, the report path, the model (or the SubQ API key, saved to `.env` if none is configured), the reasoning effort and whether to dry run. Flags skip the matching questions, and `-interactive` forces the wizard even when other flags are passed:

```sh
./bin/auditverse                          # wizard
./bin/auditverse -interactive -repo .     # wizard, but never asks for the repo
```

At the repository prompt you can type or paste any path (`C:\folder\repo`, `/home/me/repo`): Tab completes directory names (case-insensitive prefix, up/down cycles) and enter with an empty answer audits the current directory. On a terminal the wizard also offers to browse for the folder interactively with arrow keys; on a piped (non-tty) run only the typed path is used. A path that does not exist or is not a directory is rejected in the prompt with the error, before anything is packed.

Ctrl+C cancels the wizard with `wizard cancelled` and no report is written.

The output is one self-contained HTML file (inline CSS/JS, no external assets), so it is easy to share. It can still contain snippets from the audited repo, so do not share a report of a repo that contains real secrets.

## Flags

| Flag | Default | What it does |
|---|---|---|
| `-repo` | `.` | Repository to audit |
| `-out` | `report.html` | HTML report path |
| `-pdf` | empty | Also write a PDF of the report to this path (needs Chrome or Edge) |
| `-model` | `subq-savant-1.4` | SubQ model ID |
| `-api-url` | `https://api.subq.ai/v1` | SubQ API base URL |
| `-max-tokens` | `32000` | Completion token budget |
| `-reasoning` | `high` | Reasoning effort: `low`, `high` or `max`; anything else is rejected |
| `-max-file-bytes` | `200000` | Skip files larger than this |
| `-max-total-bytes` | `8000000` | Cap on total packed bytes |
| `-dry-run` | `false` | Print what would be sent, without calling the API |
| `-prompt-out` | empty | Write the assembled prompt to this file (with `-dry-run`) |
| `-interactive` | `false` | Ask for options interactively, even when other flags are given |

## PDF export

Add `-pdf` to also print the report to PDF:

```sh
./bin/auditverse -repo /path/to/repo -out report.html -pdf report.pdf
```

The PDF is produced by the headless Chrome or Edge already installed on the machine (no extra Go dependency): the HTML report is written first, then the browser prints it. The dashboard with its chart numbers comes first, then every finding card, kept whole across page breaks.

Chrome and Edge are searched in their usual install locations (`ProgramFiles`, `ProgramFiles(x86)`, `LocalAppData` on Windows; `/Applications` on macOS; `google-chrome`, `chromium`, `microsoft-edge` on `PATH` elsewhere). To use another browser binary:

```sh
export AUDITVERSE_BROWSER=/path/to/chrome   # PowerShell: $env:AUDITVERSE_BROWSER="C:\path\chrome.exe"
```

The wizard asks for a PDF path too; press enter to skip it. `-dry-run` never renders a report, so it never writes a PDF.

## Dry run before spending tokens

```sh
./bin/auditverse -repo . -dry-run
```

This prints the repo root, the packed file count and bytes, and every skipped file with its reason. Add `-prompt-out prompt.txt` to write the exact system + user prompt that would be sent.

Skip reasons come from the packer:

| Reason | Meaning |
|---|---|
| `excluded dir` | Directory is noise: `.git`, `node_modules`, `vendor`, `dist`, `build`, `out`, `target`, `.venv`, `venv`, `__pycache__`, `.next`, `.cache`, `coverage`, `.idea`, `.vscode` |
| `lockfile` | e.g. `package-lock.json`, `yarn.lock`, `go.sum`, `Cargo.lock` |
| `binary` | Binary extension, or NUL bytes in the first 8000 bytes |
| `empty file` | Zero bytes |
| `file too large` | Over `-max-file-bytes` |
| `total size cap` | Over `-max-total-bytes` |
| `unreadable: ...` | Could not stat or read the file |

## What the report contains

- **Header meta**: repo, generated time, model, files packed and bytes, prompt/completion tokens.
- **Summary**: overview and services.
- **Severity counts** and the analytics panels: severity mix, by category, by service, files by findings. Click a bar to filter, click again to clear.
- **Filters**: severity/category chips plus search over title, file and evidence.
- **One card per finding**: id, title, severity/category/service badges, files, evidence, explanation, remediation.
- **Language toggle** English / Bahasa Indonesia and **light/dark theme**.

## Exit behavior and errors

On success the CLI prints one summary line and exits 0:

```
wrote report.html: N findings (critical ..., high ..., medium ..., low ...), M files packed, tokens in X / out Y
```

Failures exit non-zero with one of:

| Message | Cause |
|---|---|
| `SUBQ_API_KEY is not set (checked the environment and .env; get one at https://console.subq.ai/)` | Key missing from the environment and `.env` |
| `invalid reasoning effort "x" (want low, high, or max)` | Bad `-reasoning` value |
| `pack <path>: ...` | Repo path missing or unreadable |
| `findings: invalid model output: ...` | Model output was not valid JSON or failed validation (empty/duplicate id, invalid severity/category, empty title) |
| `pdf: no Chrome or Edge found (set AUDITVERSE_BROWSER to a browser executable)` | `-pdf` was given but no Chrome/Edge was found; the HTML report is still written |
| `pdf: <browser>: ...` | The browser failed to print the PDF (its output is included); a partial PDF is removed |

The report file is only created after the model response parses, so a failure never leaves a half-written report.
