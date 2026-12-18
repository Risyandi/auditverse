// Package cli gathers audit options interactively.
package cli

import (
	"errors"
	"fmt"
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

// maxSuggestions caps how many entries a completion lists.
const maxSuggestions = 200

// dirsIn lists the immediate subdirectories of dir, skipping hidden,
// node_modules and vendor entries, sorted by name, capped at 200.
// It returns nil on any error.
func dirsIn(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		name := e.Name()
		if !e.IsDir() || strings.HasPrefix(name, ".") || name == "node_modules" || name == "vendor" {
			continue
		}
		out = append(out, name)
		if len(out) == maxSuggestions {
			break
		}
	}
	return out
}

// pathSuggestions completes a typed path: for `C:\bla` it lists the
// directories under `C:\` whose name starts with `bla` (prefix kept, case
// insensitive, matching the textinput's own suggestion rule), each ending in
// a separator so the next keystroke lists its children.
func pathSuggestions(input string) []string {
	if input == "" {
		return nil
	}
	input = filepath.FromSlash(input)
	sep := string(os.PathSeparator)
	idx := strings.LastIndex(input, sep)
	var base, partial string
	if idx >= 0 {
		base, partial = input[:idx+1], input[idx+1:]
	} else {
		partial = input
	}
	dir := base
	if dir == "" {
		dir = "."
	}
	names := dirsIn(dir)
	if names == nil {
		return nil
	}
	lower := strings.ToLower(partial)
	var out []string
	for _, name := range names {
		if strings.HasPrefix(strings.ToLower(name), lower) {
			out = append(out, base+name+sep)
		}
	}
	return out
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
	repoHint := "Type or paste any path (C:\\folder\\repo, /home/me/repo). Tab completes, up/down cycles. Press enter to audit the current directory."

	out := opts.Out
	pdf := opts.PDF
	model := opts.Model
	effort := opts.ReasoningEffort
	dry := opts.DryRun
	var key, choice, other, picked string
	var browse bool

	repoPath := repo
	if askRepo {
		repoPath = resolveRepo(repo)
	}
	_, _ = dotenv.Load(filepath.Join(repoPath, ".env"))
	askKey := os.Getenv("SUBQ_API_KEY") == ""
	askModel := model == ""

	var groups []*huh.Group
	if askRepo {
		if tty {
			groups = append(groups, huh.NewGroup(
				huh.NewConfirm().Title("Browse for the repository folder interactively?").Value(&browse),
			))
		}
		groups = append(groups, huh.NewGroup(
			huh.NewInput().Title("Repository to audit").Description(repoHint).Placeholder(".").Value(&repo).
				SuggestionsFunc(func() []string { return pathSuggestions(repo) }, &repo).
				Validate(func(p string) error {
					path := resolveRepo(p)
					info, err := os.Stat(path)
					if err != nil {
						return err
					}
					if !info.IsDir() {
						return fmt.Errorf("%s is not a directory", path)
					}
					return nil
				}),
		))
		if tty {
			groups = append(groups, huh.NewGroup(
				huh.NewFilePicker().Title("Repository to audit").
					CurrentDirectory(repo).FileAllowed(false).DirAllowed(true).ShowHidden(false).
					Value(&picked),
			).WithHideFunc(func() bool { return !browse }))
		}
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
		if browse && picked != "" {
			repo = picked
		}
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
		if err := saveAPIKey(opts.Repo, key); err != nil {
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
