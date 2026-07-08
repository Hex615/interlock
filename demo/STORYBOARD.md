# interlock — 60-second demo storyboard

The launch asset. Goal: in one minute, make a viewer who ships AI agents feel
the danger, see the fix, and understand it's not a toy. Optimize for the
"oh god, I need this" reaction, then the "wait, it's this easy?" relief.

**Format:** screen recording of `demo/demo.sh` (terminal), with either voiceover
or on-screen captions. Record with `AUTO=1 ./demo/demo.sh` for hands-free
pacing, or presenter mode to control each beat. Recommended: [asciinema] or a
clean terminal (large font, dark theme, no clutter) captured to MP4/GIF.

---

## Shot list

| # | Time | On screen | Voiceover / caption |
|---|------|-----------|---------------------|
| 0 | 0:00–0:06 | Title: `interlock — a seatbelt for coding agents` | "Your AI coding agent has real credentials and runs real commands." |
| 1 | 0:06–0:12 | The 9-second incident line | "In 2026 a coding agent deleted a company's production database in **nine seconds**." |
| 2 | 0:12–0:24 | `eval` on `DROP TABLE`, `rm -rf /`, `curl … \| sh` → all **deny** (red ✕) | "interlock gives every command a verdict — *before* it runs." |
| 3 | 0:24–0:33 | `rm -rf dist` → **allow** (green ✓), then `rm -rf /` → **deny** | "It's not a blunt block-list. Same command, different target — one's your build folder, one's your life." |
| 4 | 0:33–0:42 | `interlock init`, then the hook returning `deny` on the agent's `DROP TABLE` | "One line wires it into Claude Code. Now the agent gets stopped, with a reason." |
| 5 | 0:42–0:52 | `interlock shim`, then a plain `bash -c "rm -rf /"` blocked | "Not just Claude Code — the shim guards anything that shells out. Cursor, Codex, CI." |
| 6 | 0:52–0:58 | `interlock log` — the audit trail | "And every decision is logged — the receipts your CISO asks for." |
| 7 | 0:58–1:00 | Closing card + GitHub URL | "interlock. The seatbelt for your coding agent." |

---

## The hook (first 6 seconds decide everything)

Lead with the **9-second production-database deletion**. It's real, dated, and
visceral — it does the emotional work no feature list can. Everything after is
relief.

## Distribution copy (reuse the same spine everywhere)

- **One-liner:** "A seatbelt for coding agents — the runtime guardrail that
  stops an autonomous agent from nuking prod."
- **HN / Show HN title:** *"Interlock – stop your AI coding agent from running `rm -rf /` (works with Claude Code, Cursor, Codex)"*
- **First comment (the honest founder note):** why you built it (the incidents),
  what it does *not* do yet (v0: regex + heuristics, Bash/Edit/Write coverage;
  evasion via heavy obfuscation is future work), and the ask ("what dangerous
  patterns should ship in the default policy?"). Invite the policy library to
  become a community asset — that's the moat.

## Don't oversell

Show `ask` (not just allow/deny) so it reads as *nuanced*, not paranoid. The
`rm -rf dist` vs `rm -rf /` beat is the most persuasive moment in the whole
video — it proves judgment, which is what makes people trust a guard.

[asciinema]: https://asciinema.org
