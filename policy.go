package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

//go:embed defaults/policy.json
var defaultPolicyJSON []byte

// Rule is one policy entry. A rule matches when every condition it sets is
// satisfied; conditions left empty are ignored. A rule with no conditions
// never matches (so an empty rule can't accidentally block everything).
type Rule struct {
	ID       string   `json:"id"`
	Tool     string   `json:"tool,omitempty"`      // regex on tool_name, e.g. "Bash" or "Edit|Write"
	Command  string   `json:"command,omitempty"`   // regex on the Bash command
	Path     string   `json:"path,omitempty"`      // regex on the target file path
	EnvHints []string `json:"env_hints,omitempty"` // at least one substring must appear
	Action   string   `json:"action"`              // allow | ask | deny
	Severity string   `json:"severity,omitempty"`
	Reason   string   `json:"reason,omitempty"`

	toolRe *regexp.Regexp
	cmdRe  *regexp.Regexp
	pathRe *regexp.Regexp
}

// Policy is the full rule pack.
type Policy struct {
	Version  int `json:"version"`
	Defaults struct {
		UnknownRisky string `json:"unknown_risky"` // decision for un-matched-but-risky calls
	} `json:"defaults"`
	Rules []Rule `json:"rules"`
}

// compileRule compiles a rule's regexes in place. Shared by the policy pack
// and per-project config so both behave identically.
func compileRule(r *Rule) error {
	var err error
	if r.Tool != "" {
		if r.toolRe, err = regexp.Compile("(?i)^(?:" + r.Tool + ")$"); err != nil {
			return fmt.Errorf("rule %s: tool: %w", r.ID, err)
		}
	}
	if r.Command != "" {
		if r.cmdRe, err = regexp.Compile("(?i)" + r.Command); err != nil {
			return fmt.Errorf("rule %s: command: %w", r.ID, err)
		}
	}
	if r.Path != "" {
		if r.pathRe, err = regexp.Compile("(?i)" + r.Path); err != nil {
			return fmt.Errorf("rule %s: path: %w", r.ID, err)
		}
	}
	return nil
}

func (p *Policy) compile() error {
	for i := range p.Rules {
		r := &p.Rules[i]
		if err := compileRule(r); err != nil {
			return err
		}
		if r.Action == "" {
			r.Action = "deny" // safest default for a malformed rule
		}
	}
	if p.Defaults.UnknownRisky == "" {
		p.Defaults.UnknownRisky = "ask"
	}
	return nil
}

func (r *Rule) matches(tool, cmd, path string) bool {
	// A rule needs at least one positive condition.
	if r.toolRe == nil && r.cmdRe == nil && r.pathRe == nil {
		return false
	}
	if r.toolRe != nil && !r.toolRe.MatchString(tool) {
		return false
	}
	if r.cmdRe != nil && (cmd == "" || !r.cmdRe.MatchString(cmd)) {
		return false
	}
	if r.pathRe != nil && (path == "" || !r.pathRe.MatchString(path)) {
		return false
	}
	if len(r.EnvHints) > 0 {
		haystack := strings.ToLower(cmd + " " + path)
		hit := false
		for _, h := range r.EnvHints {
			if strings.Contains(haystack, strings.ToLower(h)) {
				hit = true
				break
			}
		}
		if !hit {
			return false
		}
	}
	return true
}

// Decision is the outcome of evaluating one tool call.
type Decision struct {
	Action string // allow | ask | deny
	Rule   *Rule  // the rule that decided, or nil for a default
}

var precedence = map[string]int{"allow": 1, "ask": 2, "deny": 3}

// Evaluate is EvaluateWith against the policy pack alone.
func (p *Policy) Evaluate(in HookInput) Decision {
	return p.EvaluateWith(in, nil)
}

// EvaluateWith decides a tool call against the policy pack plus an optional
// per-project config. Order:
//
//  1. Project allowlist wins outright — an explicit, committed, reviewable
//     human decision to permit something a rule would otherwise stop.
//  2. Otherwise deny-wins precedence across policy rules + project rules:
//     a single deny beats any number of allows.
//  3. Unmatched-but-risky calls fall to the configured default (ask);
//     everything else is allowed.
func (p *Policy) EvaluateWith(in HookInput, proj *Project) Decision {
	cmd, path := in.Command(), in.Path()

	if proj != nil {
		for i := range proj.Allow {
			if proj.Allow[i].matches(in.ToolName, cmd, path) {
				return Decision{Action: "allow", Rule: &proj.Allow[i]}
			}
		}
	}

	var chosen *Rule
	consider := func(rules []Rule) {
		for i := range rules {
			r := &rules[i]
			if !r.matches(in.ToolName, cmd, path) {
				continue
			}
			if chosen == nil || precedence[r.Action] > precedence[chosen.Action] {
				chosen = r
			}
		}
	}
	consider(p.Rules)
	if proj != nil {
		consider(proj.Rules)
	}

	if chosen != nil {
		return Decision{Action: chosen.Action, Rule: chosen}
	}
	if looksRisky(cmd) {
		return Decision{Action: p.Defaults.UnknownRisky}
	}
	return Decision{Action: "allow"}
}

// riskyHints catches broadly-destructive shapes not named by an explicit
// rule, so novel-but-scary commands escalate to a human instead of running
// silently. Deliberately conservative to limit false positives.
var riskyHints = []string{
	"sudo ", "chmod 777", "mkfs", "dd if=", "> /dev/sd",
	"kubectl delete", "terraform destroy", "shutdown", "reboot",
	"drop table", "truncate ", ":(){",
	"rm -rf", "rm -fr", // any other recursive force-delete escalates to ask
}

func looksRisky(cmd string) bool {
	lc := strings.ToLower(cmd)
	for _, h := range riskyHints {
		if strings.Contains(lc, h) {
			return true
		}
	}
	return false
}

func loadPolicy() (*Policy, error) {
	data := defaultPolicyJSON
	if b, err := os.ReadFile(policyPath()); err == nil {
		data = b
	}
	var p Policy
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("parse policy: %w", err)
	}
	if err := p.compile(); err != nil {
		return nil, err
	}
	return &p, nil
}

func interlockHome() string {
	if h := os.Getenv("INTERLOCK_HOME"); h != "" {
		return h
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".interlock")
}

func policyPath() string {
	if p := os.Getenv("INTERLOCK_POLICY"); p != "" {
		return p
	}
	return filepath.Join(interlockHome(), "policy.json")
}
