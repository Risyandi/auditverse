package findings

import (
	"encoding/json"
	"strings"
	"testing"
)

const valid = `{"summary":{"overview":"one issue","services":["web"]},"findings":[{"id":"AV-001","category":"env_leak","severity":"high","title":"Missing STRIPE_SECRET","service":"web","files":["main.go"],"evidence":"os.Getenv(\"STRIPE_SECRET\")","explanation":"referenced but not declared","remediation":"add to .env.example"}]}`

func TestParseValid(t *testing.T) {
	r, err := Parse(valid)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if got := r.CountBySeverity()["high"]; got != 1 {
		t.Errorf("high count = %d, want 1", got)
	}
	if r.Summary.Services[0] != "web" {
		t.Errorf("services = %v", r.Summary.Services)
	}
}

func TestParseInvalidSeverity(t *testing.T) {
	_, err := Parse(strings.Replace(valid, `"severity":"high"`, `"severity":"urgent"`, 1))
	if err == nil || !strings.Contains(err.Error(), "urgent") {
		t.Fatalf("err = %v, want mention of urgent", err)
	}
}

func TestParseDuplicateID(t *testing.T) {
	dup := strings.Replace(valid,
		`"findings":[{`,
		`"findings":[{"id":"AV-001","category":"other","severity":"low","title":"dup","service":"repo","files":[],"evidence":"","explanation":"","remediation":""},{`, 1)
	_, err := Parse(dup)
	if err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("err = %v, want duplicate id error", err)
	}
}

func TestSchemaIsStrict(t *testing.T) {
	var root any
	if err := json.Unmarshal(Schema, &root); err != nil {
		t.Fatalf("schema is not valid JSON: %v", err)
	}
	walkObjects(t, "root", root)
}

func walkObjects(t *testing.T, path string, node any) {
	t.Helper()
	switch n := node.(type) {
	case map[string]any:
		if props, ok := n["properties"].(map[string]any); ok {
			if ap, ok := n["additionalProperties"].(bool); !ok || ap {
				t.Errorf("%s: additionalProperties must be false", path)
			}
			req, _ := n["required"].([]any)
			required := make(map[string]bool, len(req))
			for _, r := range req {
				required[r.(string)] = true
			}
			for key := range props {
				if !required[key] {
					t.Errorf("%s: property %q missing from required", path, key)
				}
			}
		}
		for key, child := range n {
			walkObjects(t, path+"/"+key, child)
		}
	case []any:
		for i, child := range n {
			walkObjects(t, path+"/"+string(rune('0'+i)), child)
		}
	}
}
