// Command auditverse packs a repository, audits it with SubQ and writes an HTML report.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/Risyandi/auditverse/internal/audit"
	"github.com/Risyandi/auditverse/internal/subq"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "auditverse:", err)
		os.Exit(1)
	}
}

func run() error {
	var opts audit.Options
	flag.StringVar(&opts.Repo, "repo", ".", "repository to audit")
	flag.StringVar(&opts.Out, "out", "report.html", "HTML report path")
	flag.StringVar(&opts.Model, "model", subq.DefaultModel, "SubQ model ID")
	flag.StringVar(&opts.APIURL, "api-url", subq.DefaultBaseURL, "SubQ API base URL")
	flag.IntVar(&opts.MaxTokens, "max-tokens", 32000, "completion token budget")
	flag.StringVar(&opts.ReasoningEffort, "reasoning", "high", "reasoning effort: low, high or max")
	flag.Int64Var(&opts.MaxFileBytes, "max-file-bytes", 200000, "skip files larger than this")
	flag.Int64Var(&opts.MaxTotalBytes, "max-total-bytes", 8000000, "cap on total packed bytes")
	flag.BoolVar(&opts.DryRun, "dry-run", false, "print what would be sent, without calling the API")
	flag.StringVar(&opts.PromptOut, "prompt-out", "", "write the assembled prompt to this file (with -dry-run)")

	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), "usage: auditverse -repo . -out report.html")
		fmt.Fprintln(flag.CommandLine.Output(), "\nflags:")
		flag.PrintDefaults()
	}
	flag.Parse()

	return audit.Run(context.Background(), opts)
}
