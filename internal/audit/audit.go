// Package audit wires the packer, the SubQ client and the report renderer into
// one run.
package audit

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/Risyandi/auditverse/internal/dotenv"
	"github.com/Risyandi/auditverse/internal/findings"
	"github.com/Risyandi/auditverse/internal/pack"
	"github.com/Risyandi/auditverse/internal/report"
	"github.com/Risyandi/auditverse/internal/subq"
)

type Options struct {
	Repo            string
	Out             string
	Model           string
	APIURL          string
	MaxTokens       int
	ReasoningEffort string
	MaxFileBytes    int64
	MaxTotalBytes   int64
	DryRun          bool
	PromptOut       string
	PDF             string
}

// Run packs the repo, asks the model for findings and writes the HTML report.
// With DryRun it only prints what would be sent and never touches the network.
func Run(ctx context.Context, opts Options) error {
	effort := opts.ReasoningEffort
	if effort == "" {
		effort = "high"
	}
	switch effort {
	case "low", "high", "max":
	default:
		return fmt.Errorf("invalid reasoning effort %q (want low, high, or max)", effort)
	}

	packed, err := pack.Repo(opts.Repo, pack.Options{MaxFileBytes: opts.MaxFileBytes, MaxTotalBytes: opts.MaxTotalBytes})
	if err != nil {
		return fmt.Errorf("pack %s: %w", opts.Repo, err)
	}
	userPrompt := buildUserPrompt(packed.Root, packed)

	if opts.DryRun {
		fmt.Printf("repo: %s\n", packed.Root)
		fmt.Printf("packed: %d files, %d bytes\n", len(packed.Files), packed.Bytes)
		fmt.Printf("skipped: %d\n", len(packed.Skipped))
		for _, s := range packed.Skipped {
			fmt.Printf("  %s: %s\n", s.Path, s.Reason)
		}
		if opts.PromptOut != "" {
			if err := os.WriteFile(opts.PromptOut, []byte(systemPrompt+"\n\n"+userPrompt), 0o644); err != nil {
				return fmt.Errorf("write prompt %s: %w", opts.PromptOut, err)
			}
		}
		return nil
	}

	if _, err := dotenv.Load(filepath.Join(opts.Repo, ".env")); err != nil {
		return fmt.Errorf(".env: %w", err)
	}
	apiKey := os.Getenv("SUBQ_API_KEY")
	if apiKey == "" {
		return fmt.Errorf("SUBQ_API_KEY is not set (checked the environment and .env; get one at https://console.subq.ai/)")
	}

	client := &subq.Client{
		BaseURL:         opts.APIURL,
		APIKey:          apiKey,
		Model:           opts.Model,
		MaxTokens:       opts.MaxTokens,
		ReasoningEffort: effort,
	}
	content, usage, err := client.CompleteJSON(ctx, systemPrompt, userPrompt, findings.Schema)
	if err != nil {
		return err
	}

	rep, err := findings.Parse(content)
	if err != nil {
		return err
	}

	out, err := os.Create(opts.Out)
	if err != nil {
		return fmt.Errorf("create %s: %w", opts.Out, err)
	}
	page := report.Page{
		Report: rep,
		Meta: report.Meta{
			Repo:             packed.Root,
			GeneratedAt:      time.Now().Format(time.RFC3339),
			Model:            opts.Model,
			FilesPacked:      len(packed.Files),
			BytesPacked:      packed.Bytes,
			PromptTokens:     usage.PromptTokens,
			CompletionTokens: usage.CompletionTokens,
		},
	}
	if err := report.Render(out, page); err != nil {
		out.Close()
		return fmt.Errorf("render %s: %w", opts.Out, err)
	}
	// Close before the browser reads the HTML: on Windows an open handle blocks it.
	if err := out.Close(); err != nil {
		return fmt.Errorf("close %s: %w", opts.Out, err)
	}
	if opts.PDF != "" {
		if err := report.PDF(ctx, opts.Out, opts.PDF); err != nil {
			return err
		}
	}

	counts := rep.CountBySeverity()
	extra := ""
	if opts.PDF != "" {
		extra = ", pdf " + opts.PDF
	}
	fmt.Printf("wrote %s: %d findings (critical %d, high %d, medium %d, low %d), %d files packed, tokens in %d / out %d%s\n",
		opts.Out, len(rep.Findings), counts[findings.SeverityCritical], counts[findings.SeverityHigh],
		counts[findings.SeverityMedium], counts[findings.SeverityLow], len(packed.Files),
		usage.PromptTokens, usage.CompletionTokens, extra)
	return nil
}
