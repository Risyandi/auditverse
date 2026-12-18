# auditverse

Whole-repo auditor: packs a repository into one prompt and generates an interactive single-file HTML report that maps environment & secret leaks and config drift.

## Quick start

```sh
export SUBQ_API_KEY=sk-...        # PowerShell: $env:SUBQ_API_KEY="sk-..."
go build -o bin/auditverse ./cmd/auditverse
./bin/auditverse -repo /path/to/repo -out report.html   # then open report.html
./bin/auditverse -repo /path/to/repo -out report.html -pdf report.pdf   # HTML + PDF (needs Chrome or Edge)
./bin/auditverse   # interactive wizard: pick repo, model, options
```

Dry run first if you want to see what would be sent: `./bin/auditverse -repo . -dry-run`.

Full guide: [docs/usage.md](docs/usage.md) (requirements, every flag, skip reasons, what the report contains, error messages).

## How it works

1. Walk the target repo and pack it, dropping noise (`node_modules`, lockfiles, binaries) and capping size.
2. Assemble one prompt that requires structured JSON output.
3. Send it to the SubQ Savant model.
4. Parse and validate the JSON findings.
5. Render `report.html`: dark-mode, interactive, one self-contained file.
