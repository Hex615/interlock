package main

import (
	"encoding/json"
	"os"
)

// ANSI styling for the human-facing commands (test, log).
const (
	reset  = "\033[0m"
	dim    = "\033[2m"
	green  = "\033[32m"
	yellow = "\033[33m"
	red    = "\033[31m"
	bold   = "\033[1m"
)

// emit writes a hook decision to stdout as a single JSON line.
func emit(o HookOutput) {
	if b, err := json.Marshal(o); err == nil {
		os.Stdout.Write(b)
		os.Stdout.Write([]byte{'\n'})
	}
}

func truncate(s string, n int) string {
	if len([]rune(s)) <= n {
		return s
	}
	r := []rune(s)
	if n <= 1 {
		return string(r[:n])
	}
	return string(r[:n-1]) + "…"
}
