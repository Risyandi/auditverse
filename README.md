# auditverse

Whole-repo auditor: packs a repository into one prompt and generates an interactive single-file HTML report that maps environment & secret leaks and config drift.

## Quick start

```sh
export SUBQ_API_KEY=sk-...        # PowerShell: $env:SUBQ_API_KEY="sk-..."
go build -o bin/auditverse ./cmd/auditverse
./bin/auditverse -repo /path/to/repo -out report.html   # then open report.html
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

## Contest submission (SubQ ContextMax)

### Whole-Repo Auditor (CLI + Static HTML Report)

Identification of environment & secret leaks + Config Drift

* **Build time:** ~12–16 hours
* **Prize track:** Best Coding Application ($5,000) or Grand Prize ($20,000)
* **What it does:** A lightweight Go or TypeScript CLI that packs an entire repo (Dockerfiles, `docker-compose.yml`, Nginx configs, `.env.example`, CI workflows, and application source) into one prompt and generates an interactive single-file HTML visual report.

**What it catches that RAG/linters miss:**

* Env vars referenced in code (`process.env.X` / `os.Getenv`) that are missing from `docker-compose.yml` or `.env.example`.
* Port mismatches between Nginx reverse proxy configs, Docker containers, and backend listeners.
* Hardcoded fallback secrets or dangerous default flags buried across different services.

**Why it's fast to ship:** No database, no auth, no cloud hosting needed—just a CLI binary/npx package that outputs `report.html` (like the `repo-xray` visual map shown in the contest example).

### Suggested 72-Hour Execution Time Plan

Original submission plan, kept for context.

1. **Tonight – Sunday Night (Dec 12–13): Core Engine & Free Savant Testing**
    * Grab your [SubQ API](https://console.subq.ai/) key while Savant is free through Dec 13.
    * Build the repo/doc packer (stripping `node_modules`, lockfiles, and binaries to maximize signal density) and lock in a structured JSON output prompt.

2. **Monday (Dec 14): Visual UI & Pre-Loaded Showcase**
    * Build a clean, dark-mode visual output (a node/flow graph or interactive diff cards—visuals perform far better on X than walls of text).
    * Pre-run 2–3 impressive real-world examples so anyone clicking your link sees results immediately.

3. **Tuesday (Dec 15): Polish, Demo Video & Submission**
    * Record a crisp **30–45 second screen recording** showing the token count (`e.g., 1.8M tokens, 1 request`) and the exact bug/insight a chunked RAG model missed.
    * Push to a public GitHub repo with a clear `README` explaining how Savant was used, post on X tagging **@subquadratic** with **#BuiltWithSavant #contest**, and submit the [entry form](https://subq.ai/contextmax?utm_medium=email&_hsenc=p2ANqtz-_3WneV_f7q2WXKiS4NHLDkaTAt-fs-Ljk65q923cGeS9gwsk7FkB623Kcqnq3d2sD9JInkQatnJGUxPUcQhLqxWUnPDA&_hsmi=43484463&utm_content=43484463&utm_source=hs_email#entry-form) well before Wednesday 2:59 PM WIB.
