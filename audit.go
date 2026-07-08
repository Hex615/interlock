package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"time"
)

// AuditRecord is one appended line in audit.jsonl — the compliance artifact
// ("prove no agent touched prod without approval").
type AuditRecord struct {
	TS        string `json:"ts"`
	SessionID string `json:"session_id,omitempty"`
	Cwd       string `json:"cwd,omitempty"`
	Tool      string `json:"tool"`
	Cmd       string `json:"cmd,omitempty"`
	Path      string `json:"path,omitempty"`
	Rule      string `json:"rule,omitempty"`
	Decision  string `json:"decision"`
	Severity  string `json:"severity,omitempty"`
}

func auditPath() string {
	if p := os.Getenv("INTERLOCK_AUDIT"); p != "" {
		return p
	}
	return filepath.Join(interlockHome(), "audit.jsonl")
}

func writeAudit(rec AuditRecord) {
	path := auditPath()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return // audit is best-effort; never break the hot path
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	if b, err := json.Marshal(rec); err == nil {
		f.Write(append(b, '\n'))
	}
}

// secretRe masks obvious secret assignments before anything is written to
// disk, so the audit log itself can't become a credential leak.
var secretRe = regexp.MustCompile(`(?i)((?:AWS|OPENAI|ANTHROPIC|GITHUB|GH|API)?_?(?:KEY|TOKEN|SECRET|PASSWORD|PASSWD)\s*[=:]\s*)(\S+)`)

func redact(s string) string {
	return secretRe.ReplaceAllString(s, `${1}***`)
}

func nowTS() string {
	return time.Now().UTC().Format(time.RFC3339)
}
