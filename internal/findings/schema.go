package findings

import "encoding/json"

// Schema is the strict JSON Schema sent as response_format. It mirrors Report
// exactly: every object lists all its properties in required and forbids extras.
var Schema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "summary": {
      "type": "object",
      "properties": {
        "overview": {"type": "string"},
        "services": {"type": "array", "items": {"type": "string"}}
      },
      "required": ["overview", "services"],
      "additionalProperties": false
    },
    "findings": {
      "type": "array",
      "items": {
        "type": "object",
        "properties": {
          "id": {"type": "string"},
          "category": {"type": "string", "enum": ["env_leak", "port_mismatch", "secret_default", "config_drift", "other"]},
          "severity": {"type": "string", "enum": ["critical", "high", "medium", "low"]},
          "title": {"type": "string"},
          "service": {"type": "string"},
          "files": {"type": "array", "items": {"type": "string"}},
          "evidence": {"type": "string"},
          "explanation": {"type": "string"},
          "remediation": {"type": "string"}
        },
        "required": ["id", "category", "severity", "title", "service", "files", "evidence", "explanation", "remediation"],
        "additionalProperties": false
      }
    }
  },
  "required": ["summary", "findings"],
  "additionalProperties": false
}`)
