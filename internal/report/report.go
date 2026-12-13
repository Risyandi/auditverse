// Package report renders the findings into one self-contained HTML file.
package report

import (
	_ "embed"
	"encoding/json"
	"html/template"
	"io"

	"github.com/Risyandi/auditverse/internal/findings"
)

//go:embed template.html
var templateHTML string

var tmpl = template.Must(template.New("report").Parse(templateHTML))

type Meta struct {
	Repo             string `json:"repo"`
	GeneratedAt      string `json:"generated_at"`
	Model            string `json:"model"`
	FilesPacked      int    `json:"files_packed"`
	BytesPacked      int64  `json:"bytes_packed"`
	PromptTokens     int    `json:"prompt_tokens"`
	CompletionTokens int    `json:"completion_tokens"`
}

type Page struct {
	Report findings.Report `json:"report"`
	Meta   Meta            `json:"meta"`
}

// Render writes the page as HTML. The page is embedded as JSON in a script tag:
// json.Marshal escapes <, > and &, so the payload cannot close the tag.
func Render(w io.Writer, page Page) error {
	data, err := json.Marshal(page)
	if err != nil {
		return err
	}
	return tmpl.Execute(w, struct {
		Page       Page
		JSON       template.JS
		Severities []string
		Categories []string
	}{Page: page, JSON: template.JS(data), Severities: findings.Severities, Categories: findings.Categories})
}
