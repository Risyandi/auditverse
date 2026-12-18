// Package cli gathers audit options interactively.
package cli

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"charm.land/huh/v2"

	"github.com/Risyandi/auditverse/internal/audit"
	"github.com/Risyandi/auditverse/internal/dotenv"
	"github.com/Risyandi/auditverse/internal/subq"
)

// Banner is the ASCII wordmark printed before the wizard.
const Banner = ` 
 █████╗ ██╗   ██╗██████╗ ██╗████████╗██╗   ██╗███████╗██████╗ ███████╗███████╗
██╔══██╗██║   ██║██╔══██╗██║╚══██╔══╝██║   ██║██╔════╝██╔══██╗██╔════╝██╔════╝
███████║██║   ██║██║  ██║██║   ██║   ██║   ██║█████╗  ██████╔╝███████╗█████╗
██╔══██║██║   ██║██║  ██║██║   ██║   ╚██╗ ██╔╝██╔══╝  ██╔══██╗╚════██║██╔══╝
██║  ██║╚██████╔╝██████╔╝██║   ██║    ╚████╔╝ ███████╗██║  ██║███████║███████╗
╚═╝  ╚═╝ ╚═════╝ ╚═════╝ ╚═╝   ╚═╝     ╚═══╝  ╚══════╝╚═╝  ╚═╝╚══════╝╚══════╝`

// otherModel is the select value that reveals the free-form model ID input.
const otherModel = "__other__"

// RepoDirs lists the immediate subdirectories of dir for the repo prompt hint.
// It returns nil on any error (missing path, not a directory): the hint is optional.
func RepoDirs(dir string) []string {
	if dir == "" {
		dir = "."
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var dirs []string
	for _, e := range entries {
		if e.IsDir() {
			dirs = append(dirs, e.Name())
			if len(dirs) == 10 {
				break
			}
		}
	}
	return dirs
}

// Limits for the repo prompt's "@" autocomplete.
const (
	maxSuggestDepth = 3
	maxSuggestions  = 200
)

// repoSuggestions lists "@"-prefixed directory paths under root for the repo
// prompt's autocomplete. Errors are ignored: the hint is optional.
func repoSuggestions(root string) []string {
	var out []string
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if d != nil && d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if !d.IsDir() || path == root {
			return nil
		}
		if skipSuggestionDir(d.Name()) {
			return fs.SkipDir
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return nil
		}
		rel = filepath.ToSlash(rel)
		if strings.Count(rel, "/") >= maxSuggestDepth {
			return fs.SkipDir
		}
		out = append(out, "@"+rel)
		if len(out) == maxSuggestions {
			return fs.SkipAll
		}
		return nil
	})
	return out
}

func skipSuggestionDir(name string) bool {
	return strings.HasPrefix(name, ".") || name == "node_modules" || name == "vendor"
}

// resolveRepo turns an "@" autocomplete answer into a path.
func resolveRepo(p string) string {
	if p == "" {
		return "."
	}
	rest, ok := strings.CutPrefix(p, "@")
	if !ok {
		return p
	}
	if rest == "" {
		return "."
	}
	return rest
}

// saveAPIKey sets SUBQ_API_KEY for this process and writes it to dir/.env,
// keeping every other line of the file.
func saveAPIKey(dir, key string) error {
	if err := os.Setenv("SUBQ_API_KEY", key); err != nil {
		return err
	}
	path := filepath.Join(dir, ".env")
	var kept []string
	data, err := os.ReadFile(path)
	switch {
	case err == nil:
		for _, line := range strings.Split(string(data), "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), "SUBQ_API_KEY=") {
				continue
			}
			kept = append(kept, line)
		}
	case !errors.Is(err, os.ErrNotExist):
		return err
	}
	// Drop trailing blank lines so a repeated save does not grow the file.
	for len(kept) > 0 && strings.TrimSpace(kept[len(kept)-1]) == "" {
		kept = kept[:len(kept)-1]
	}
	kept = append(kept, "SUBQ_API_KEY="+key)
	if err := os.WriteFile(path, []byte(strings.Join(kept, "\n")+"\n"), 0o600); err != nil {
		return fmt.Errorf("save .env: %w", err)
	}
	return nil
}

// Wizard fills opts interactively and returns it.
// Fields already set (flags) are not asked; tty reports whether stdin is a terminal.
func Wizard(opts audit.Options, tty bool) (audit.Options, error) {
	fmt.Println(Banner)
	fmt.Println()

	repo := opts.Repo
	askRepo := repo == ""
	if askRepo {
		repo = "."
	}
	dirs := RepoDirs(repo)
	repoHint := "Type @ to pick a folder (ctrl+e completes, up/down cycles). "
	if len(dirs) > 0 {
		repoHint += "Subdirectories: " + strings.Join(dirs, ", ")
	} else {
		repoHint += "Press enter to audit the current directory."
	}

	out := opts.Out
	pdf := opts.PDF
	model := opts.Model
	effort := opts.ReasoningEffort
	dry := opts.DryRun
	var key, choice, other string

	_, _ = dotenv.Load(".env")
	askKey := os.Getenv("SUBQ_API_KEY") == ""
	askModel := model == ""

	var groups []*huh.Group
	if askRepo {
		groups = append(groups, huh.NewGroup(
			huh.NewInput().Title("Repository to audit").Description(repoHint).Placeholder(".").Value(&repo).
				Suggestions(repoSuggestions(".")).
				Validate(func(p string) error {
					_, err := os.Stat(resolveRepo(p))
					return err
				}),
		))
	}
	if out == "" {
		groups = append(groups, huh.NewGroup(
			huh.NewInput().Title("Report path").Description("Press enter for report.html").Value(&out),
		))
	}
	if pdf == "" {
		groups = append(groups, huh.NewGroup(
			huh.NewInput().Title("PDF path").Description("Optional: press enter to skip the PDF export").Value(&pdf),
		))
	}
	if askKey || askModel {
		keyGroup := huh.NewGroup(
			huh.NewInput().Title("SubQ API key").Description("Get one at https://console.subq.ai/; saved to .env").
				EchoMode(huh.EchoModePassword).Value(&key).
				Validate(func(s string) error {
					if strings.TrimSpace(s) == "" {
						return errors.New("an API key is required")
					}
					return nil
				}),
		).WithHideFunc(func() bool { return !askKey })
		modelOptions := make([]huh.Option[string], 0, len(subq.KnownModels)+1)
		for _, m := range subq.KnownModels {
			modelOptions = append(modelOptions, huh.NewOption(m, m))
		}
		modelOptions = append(modelOptions, huh.NewOption("Other (type a model ID)", otherModel))
		if len(subq.KnownModels) > 0 {
			choice = subq.KnownModels[0]
		}
		modelGroup := huh.NewGroup(
			huh.NewSelect[string]().Title("Model").Options(modelOptions...).Value(&choice),
		).WithHideFunc(func() bool { return !askModel })
		otherGroup := huh.NewGroup(
			huh.NewInput().Title("Model ID").Description("Press enter for " + subq.DefaultModel).Value(&other),
		).WithHideFunc(func() bool { return !askModel || choice != otherModel })
		groups = append(groups, keyGroup, modelGroup, otherGroup)
	}
	if effort == "" {
		groups = append(groups, huh.NewGroup(
			huh.NewSelect[string]().Title("Reasoning effort").
				Options(huh.NewOption("low", "low"), huh.NewOption("high", "high"), huh.NewOption("max", "max")).
				Value(&effort),
		))
	}
	// Go cannot tell -dry-run=false from an unset flag, so a wizard run always asks.
	groups = append(groups, huh.NewGroup(
		huh.NewConfirm().Title("Dry run (show what would be sent, no API call)?").Value(&dry),
	))

	form := huh.NewForm(groups...).WithTheme(huh.ThemeFunc(huh.ThemeCharm))
	if !tty {
		form = form.WithAccessible(true)
	}
	if err := form.Run(); err != nil {
		if errors.Is(err, huh.ErrUserAborted) {
			return opts, errors.New("wizard cancelled")
		}
		return opts, err
	}

	if askRepo {
		opts.Repo = resolveRepo(repo)
	}
	if opts.Out == "" {
		opts.Out = out
		if opts.Out == "" {
			opts.Out = "report.html"
		}
	}
	if opts.PDF == "" {
		opts.PDF = pdf
	}
	// Accessible mode cannot read a password (no tty), so key may still be empty;
	// audit.Run then reports the missing key instead of .env getting a blank line.
	if askKey && strings.TrimSpace(key) != "" {
		if err := saveAPIKey(".", key); err != nil {
			return opts, err
		}
	}
	if askModel {
		if choice == otherModel {
			choice = other
		}
		if choice == "" {
			choice = subq.DefaultModel
		}
		opts.Model = choice
	}
	if opts.ReasoningEffort == "" {
		opts.ReasoningEffort = effort
	}
	opts.DryRun = dry
	return opts, nil
}
