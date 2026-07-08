package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
)

// projectFile is the committable, team-inherited per-repo config.
const projectFile = ".interlock.json"

// Project is a repo's local overrides: an allowlist (unblock false positives)
// and extra project-specific rules. Committed to the repo so a whole team
// inherits the same guardrails.
type Project struct {
	Allow []Rule `json:"allow,omitempty"` // matches here force "allow"
	Rules []Rule `json:"rules,omitempty"` // extra rules, deny-wins with the pack

	dir string // directory the config was loaded from
}

// findProjectFile walks up from startDir looking for .interlock.json.
func findProjectFile(startDir string) string {
	dir := startDir
	if dir == "" {
		dir, _ = os.Getwd()
	}
	dir, _ = filepath.Abs(dir)
	for {
		candidate := filepath.Join(dir, projectFile)
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "" // reached filesystem root
		}
		dir = parent
	}
}

// LoadProject loads and compiles the nearest .interlock.json at or above
// startDir. Returns (nil, nil) when there isn't one.
func LoadProject(startDir string) (*Project, error) {
	path := findProjectFile(startDir)
	if path == "" {
		return nil, nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var proj Project
	if err := json.Unmarshal(b, &proj); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	proj.dir = filepath.Dir(path)
	for i := range proj.Allow {
		if proj.Allow[i].ID == "" {
			proj.Allow[i].ID = "allow.custom"
		}
		if err := compileRule(&proj.Allow[i]); err != nil {
			return nil, err
		}
	}
	for i := range proj.Rules {
		if err := compileRule(&proj.Rules[i]); err != nil {
			return nil, err
		}
		if proj.Rules[i].Action == "" {
			proj.Rules[i].Action = "deny"
		}
	}
	return &proj, nil
}

// AddAllow appends an exact-command allow entry to ./.interlock.json (creating
// it if needed) and returns the file path. The pattern is anchored so it
// permits only that exact command — not any command that contains it.
func AddAllow(command, reason string) (string, error) {
	path := filepath.Join(".", projectFile)

	var proj Project
	if b, err := os.ReadFile(path); err == nil {
		if err := json.Unmarshal(b, &proj); err != nil {
			return "", fmt.Errorf("existing %s is not valid JSON: %w", path, err)
		}
	}
	if reason == "" {
		reason = "allowlisted via `interlock allow`"
	}
	proj.Allow = append(proj.Allow, Rule{
		ID:      "allow.custom",
		Tool:    "Bash",
		Command: "^" + regexp.QuoteMeta(command) + "$",
		Action:  "allow",
		Reason:  reason,
	})

	b, err := json.MarshalIndent(&proj, "", "  ")
	if err != nil {
		return "", err
	}
	return path, os.WriteFile(path, append(b, '\n'), 0o644)
}
