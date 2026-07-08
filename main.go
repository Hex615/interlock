// Command interlock is a runtime guardrail for autonomous coding agents.
//
// It installs as a Claude Code PreToolUse hook and returns a permission
// decision (allow / ask / deny) for every tool call, checked against a
// declarative policy pack, with a full audit trail. The seatbelt that stops
// a coding agent from nuking prod.
package main

import (
	"fmt"
	"os"
)

// version is overridable at build time: -ldflags "-X main.version=v1.2.3".
var version = "0.0.1-dev"

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(1)
	}

	var err error
	switch os.Args[1] {
	case "check":
		// The hot path: hook handler. Never fatal — fails open.
		err = cmdCheck()
	case "test":
		err = cmdTest()
	case "eval":
		err = cmdEval(os.Args[2:])
	case "init":
		err = cmdInit(os.Args[2:])
	case "allow":
		err = cmdAllow(os.Args[2:])
	case "exec":
		err = cmdExec(os.Args[2:])
	case "shim":
		err = cmdShim(os.Args[2:])
	case "log":
		err = cmdLog(os.Args[2:])
	case "version", "-v", "--version":
		fmt.Println("interlock", version)
	case "help", "-h", "--help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "interlock: unknown command %q\n\n", os.Args[1])
		usage()
		os.Exit(1)
	}

	if err != nil {
		fmt.Fprintln(os.Stderr, "interlock:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Print(`interlock ` + version + ` — a seatbelt for coding agents

USAGE
  interlock <command>

COMMANDS
  init [--user]   Install the PreToolUse hook + default policy (project, or --user)
  check           Hook handler: read a tool call on stdin, emit a decision (used by Claude Code)
  test            Run the policy against a built-in attack corpus and print verdicts
  eval "<cmd>"    Show the verdict for a command without running it (dry run)
  allow "<cmd>"   Allowlist an exact command in ./.interlock.json (kills a false positive)
  shim [--dir D]  Generate bash/sh wrappers so ANY agent that shells out is guarded
  exec <cmd...>   Evaluate a command, then run it if allowed (CI/scripts; used by the shim)
  log [-n N]      Show the most recent audit records
  version         Print version

FILES
  ~/.interlock/policy.json    policy pack (override with $INTERLOCK_POLICY)
  ~/.interlock/audit.jsonl    audit trail (override with $INTERLOCK_AUDIT)
  ./.interlock.json           per-repo allowlist + project rules (commit this)
`)
}
