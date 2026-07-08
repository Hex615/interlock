package main

// HookInput is the JSON Claude Code sends a PreToolUse hook on stdin.
// See https://code.claude.com/docs/en/hooks — we read the subset we need.
type HookInput struct {
	SessionID      string         `json:"session_id"`
	Cwd            string         `json:"cwd"`
	PermissionMode string         `json:"permission_mode"`
	ToolName       string         `json:"tool_name"`
	ToolInput      map[string]any `json:"tool_input"`
}

// Command returns the shell command for Bash tool calls (empty otherwise).
func (h HookInput) Command() string {
	if v, ok := h.ToolInput["command"].(string); ok {
		return v
	}
	return ""
}

// Path returns the target file for Edit/Write-style tool calls.
func (h HookInput) Path() string {
	for _, k := range []string{"file_path", "path", "notebook_path"} {
		if v, ok := h.ToolInput[k].(string); ok && v != "" {
			return v
		}
	}
	return ""
}

// HookOutput is the JSON we print on stdout. Claude Code only reads it on
// exit 0. permissionDecision is one of: allow, ask, deny, defer.
type HookOutput struct {
	HookSpecificOutput HSO `json:"hookSpecificOutput"`
}

type HSO struct {
	HookEventName            string `json:"hookEventName"`
	PermissionDecision       string `json:"permissionDecision"`
	PermissionDecisionReason string `json:"permissionDecisionReason,omitempty"`
}

func decisionOutput(decision, reason string) HookOutput {
	return HookOutput{HSO{
		HookEventName:            "PreToolUse",
		PermissionDecision:       decision,
		PermissionDecisionReason: reason,
	}}
}
