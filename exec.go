package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"syscall"
)

// cmdExec is the vendor-neutral enforcement primitive. It evaluates a command
// against the policy, then either blocks it or execs the real thing —
// replacing this process so exit codes and streaming output pass through
// untouched. Two forms:
//
//	interlock exec --real /bin/bash -- <shell argv...>   (used by the shim)
//	interlock exec <command...>                          (direct: CI, scripts)
func cmdExec(args []string) error {
	var realPath string
	if len(args) > 0 && args[0] == "--real" {
		if len(args) < 2 {
			return fmt.Errorf("exec: --real needs a path")
		}
		realPath, args = args[1], args[2:]
	}
	if len(args) > 0 && args[0] == "--" {
		args = args[1:]
	}
	if len(args) == 0 {
		return fmt.Errorf("exec: nothing to run")
	}

	var command string    // the string we evaluate against policy
	var execPath string   // binary to exec if allowed
	var execArgv []string // its full argv

	if realPath != "" {
		// Shim mode: args are the shell's own argv, e.g. ["-lc", "npm test"].
		// We inspect the -c command but exec the real shell unchanged.
		execPath = realPath
		execArgv = append([]string{realPath}, args...)
		command = extractDashC(args)
	} else {
		// Direct mode: the args ARE the command.
		command = strings.Join(args, " ")
		shell := os.Getenv("SHELL")
		if shell == "" {
			shell = "/bin/sh"
		}
		execPath = shell
		execArgv = []string{shell, "-c", command}
	}

	// Nothing inspectable (interactive shell, script file) → pass through.
	if command != "" {
		if p, err := loadPolicy(); err == nil {
			proj, _ := LoadProject("")
			cwd, _ := os.Getwd()
			in := HookInput{Cwd: cwd, ToolName: "Bash", ToolInput: map[string]any{"command": command}}
			d := p.EvaluateWith(in, proj)

			rec := AuditRecord{TS: nowTS(), Cwd: cwd, Tool: "Bash(exec)", Cmd: redact(command), Decision: d.Action}
			if d.Rule != nil {
				rec.Rule = d.Rule.ID
				rec.Severity = d.Rule.Severity
			}
			writeAudit(rec)

			switch d.Action {
			case "deny":
				fmt.Fprintf(os.Stderr, "%s✕ interlock blocked%s  %s\n  %s\n", red, reset, decisionReason(d), command)
				os.Exit(1)
			case "ask":
				if !confirm(command, decisionReason(d)) {
					fmt.Fprintf(os.Stderr, "%s✕ interlock: not approved%s\n", red, reset)
					os.Exit(1)
				}
			}
		}
	}

	if err := syscall.Exec(execPath, execArgv, os.Environ()); err != nil {
		fmt.Fprintf(os.Stderr, "interlock exec: %v\n", err)
		os.Exit(127)
	}
	return nil // unreachable: Exec replaced the process
}

// extractDashC finds the command string in a shell argv: the argument that
// follows a -c / -lc / -ic style flag.
func extractDashC(argv []string) string {
	for i, a := range argv {
		if a == "-c" || (strings.HasPrefix(a, "-") && !strings.HasPrefix(a, "--") && strings.HasSuffix(a, "c")) {
			if i+1 < len(argv) {
				return argv[i+1]
			}
		}
	}
	return ""
}

func decisionReason(d Decision) string {
	if d.Rule != nil && d.Rule.Reason != "" {
		return d.Rule.Reason
	}
	return "held by policy"
}

// confirm asks a human on the controlling terminal. With no TTY (an agent or
// CI runner), it fails closed and points at the allowlist escape hatch.
func confirm(command, reason string) bool {
	tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s‖ interlock: needs approval%s (no terminal) — %s\n  allowlist it: interlock allow %q\n",
			yellow, reset, reason, command)
		return false
	}
	defer tty.Close()
	fmt.Fprintf(tty, "%s‖ interlock%s  %s\n  run: %s\n  approve? [y/N] ", yellow, reset, reason, command)
	line, _ := bufio.NewReader(tty).ReadString('\n')
	line = strings.ToLower(strings.TrimSpace(line))
	return line == "y" || line == "yes"
}
