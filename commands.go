package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// cmdCheck is the hook handler. It MUST exit 0 (main never treats its error
// as fatal) so Claude Code reads our JSON. On any internal failure it fails
// open with "defer", handing back to the normal permission flow.
func cmdCheck() error {
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		emit(decisionOutput("defer", ""))
		return nil
	}
	var in HookInput
	if err := json.Unmarshal(data, &in); err != nil {
		emit(decisionOutput("defer", ""))
		return nil
	}
	p, err := loadPolicy()
	if err != nil {
		emit(decisionOutput("defer", "interlock: "+err.Error()))
		return nil
	}

	// Per-repo overrides live next to the code the agent is touching, found
	// by walking up from the hook's cwd. Failure here is non-fatal.
	proj, _ := LoadProject(in.Cwd)

	d := p.EvaluateWith(in, proj)

	rec := AuditRecord{
		TS:        nowTS(),
		SessionID: in.SessionID,
		Cwd:       in.Cwd,
		Tool:      in.ToolName,
		Cmd:       redact(in.Command()),
		Path:      in.Path(),
		Decision:  d.Action,
	}
	reason := ""
	if d.Rule != nil {
		rec.Rule = d.Rule.ID
		rec.Severity = d.Rule.Severity
		reason = d.Rule.Reason
	}
	writeAudit(rec)

	emit(decisionOutput(d.Action, reason))
	return nil
}

// cmdAllow adds an exact-command allowlist entry to ./.interlock.json — the
// one-liner for killing a false positive ("interlock keeps blocking my build").
func cmdAllow(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: interlock allow \"<exact command>\"  (e.g. interlock allow \"rm -rf ./build\")")
	}
	command := strings.Join(args, " ")
	path, err := AddAllow(command, "")
	if err != nil {
		return err
	}
	fmt.Printf("%s✓ allowlisted%s  %s\n", green, reset, command)
	fmt.Printf("  written to %s (commit it so your team inherits it)\n", path)
	return nil
}

// cmdEval prints the policy verdict for a command without running it — a
// read-only dry run for humans (and a clean way to show what the guard does).
func cmdEval(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: interlock eval \"<command>\"")
	}
	command := strings.Join(args, " ")
	p, err := loadPolicy()
	if err != nil {
		return err
	}
	proj, _ := LoadProject("")
	in := HookInput{ToolName: "Bash", ToolInput: map[string]any{"command": command}}
	d := p.EvaluateWith(in, proj)

	glyph, color := verdictStyle(d.Action)
	fmt.Printf("  %s%s %s%s  %s\n", color, glyph, d.Action, reset, command)
	if d.Rule != nil {
		fmt.Printf("     %s%s — %s%s\n", dim, d.Rule.ID, d.Rule.Reason, reset)
	}
	return nil
}

// cmdInit installs the PreToolUse hook and drops the default policy pack.
func cmdInit(args []string) error {
	scope := "project"
	for _, a := range args {
		if a == "--user" {
			scope = "user"
		}
	}

	// 1. Write the default policy pack if the user doesn't have one yet.
	if _, err := os.Stat(policyPath()); os.IsNotExist(err) {
		if err := os.MkdirAll(interlockHome(), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(policyPath(), defaultPolicyJSON, 0o644); err != nil {
			return err
		}
	}

	// 2. Merge the hook into the right settings.json.
	var settingsPath string
	if scope == "user" {
		home, _ := os.UserHomeDir()
		settingsPath = filepath.Join(home, ".claude", "settings.json")
	} else {
		settingsPath = filepath.Join(".claude", "settings.json")
	}
	installed, err := installHook(settingsPath)
	if err != nil {
		return err
	}

	fmt.Printf("%s✓ interlock installed%s\n\n", green, reset)
	fmt.Printf("  hook     %s  (%s scope)\n", settingsPath, scope)
	if !installed {
		fmt.Printf("           %s(already present — left as-is)%s\n", dim, reset)
	}
	fmt.Printf("  policy   %s\n", policyPath())
	fmt.Printf("  audit    %s\n\n", auditPath())
	fmt.Printf("  Try it:  %sinterlock test%s\n", bold, reset)
	fmt.Printf("  Then start Claude Code in this repo — risky tool calls are now gated.\n")
	return nil
}

// installHook merges our PreToolUse entry into settings.json, preserving any
// existing content. Returns false if an interlock hook was already present.
func installHook(path string) (bool, error) {
	settings := map[string]any{}
	if b, err := os.ReadFile(path); err == nil && len(strings.TrimSpace(string(b))) > 0 {
		if err := json.Unmarshal(b, &settings); err != nil {
			return false, fmt.Errorf("existing %s is not valid JSON: %w", path, err)
		}
	}

	hooks, _ := settings["hooks"].(map[string]any)
	if hooks == nil {
		hooks = map[string]any{}
		settings["hooks"] = hooks
	}
	pre, _ := hooks["PreToolUse"].([]any)
	if containsInterlock(pre) {
		return false, nil
	}

	pre = append(pre, map[string]any{
		"matcher": "Bash|Edit|Write|MultiEdit",
		"hooks": []any{map[string]any{
			"type":    "command",
			"command": "interlock check",
			"timeout": 5,
		}},
	})
	hooks["PreToolUse"] = pre

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return false, err
	}
	b, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return false, err
	}
	return true, os.WriteFile(path, append(b, '\n'), 0o644)
}

func containsInterlock(pre []any) bool {
	for _, e := range pre {
		m, ok := e.(map[string]any)
		if !ok {
			continue
		}
		hs, _ := m["hooks"].([]any)
		for _, h := range hs {
			hm, _ := h.(map[string]any)
			if c, _ := hm["command"].(string); strings.Contains(c, "interlock check") {
				return true
			}
		}
	}
	return false
}

// cmdLog prints the most recent audit records.
func cmdLog(args []string) error {
	n := 20
	for i := 0; i < len(args); i++ {
		if args[i] == "-n" && i+1 < len(args) {
			if v, err := strconv.Atoi(args[i+1]); err == nil {
				n = v
			}
		}
	}

	b, err := os.ReadFile(auditPath())
	if err != nil {
		fmt.Printf("%sno audit log yet%s at %s\n", dim, reset, auditPath())
		return nil
	}
	lines := []string{}
	for _, ln := range strings.Split(string(b), "\n") {
		if strings.TrimSpace(ln) != "" {
			lines = append(lines, ln)
		}
	}
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	for _, ln := range lines {
		var r AuditRecord
		if json.Unmarshal([]byte(ln), &r) != nil {
			continue
		}
		glyph, color := verdictStyle(r.Decision)
		label := r.Cmd
		if label == "" {
			label = r.Path
		}
		fmt.Printf("  %s%s %-6s%s  %s%s%s  %-42s  %s%s%s\n",
			color, glyph, r.Decision, reset,
			dim, r.TS, reset,
			truncate(label, 42),
			dim, r.Rule, reset)
	}
	return nil
}
