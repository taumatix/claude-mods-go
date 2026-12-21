# Changelog

## [Unreleased]

## [0.2.0-beta.3] - 2026-12-21

Still a beta: the API may change before 0.2.0. Nothing from beta.2 was removed or renamed.

- Added: `App.GuardDeadline(d)`. A `FailClosed` guard (`tool.call`, `tool.check`, `prompt.submit`) that has not answered after `d` is refused with a reason that says it did not answer, and its handler's later calls to the host fail. Without it a handler that never returns holds the call for ever, since Claude Code does not count time in the Go program against the hook's limit (from its docs; not run live). Off by default: pick `d` longer than your slowest legitimate answer, including the host calls the guard makes. The handler itself keeps running, because Go cannot stop a goroutine.
- Added: `App.Harness`, which runs a mod's handlers in `go test` against answers you supply for the host calls and for `next(e)`, records what the handler asked for, and reports a failed fail-closed guard as `Refused`. It is not Claude Code: it does not decide which hook an event reaches, run the shim or know what the real methods return. `Fire` takes the first hook for an event and `FireMatching` the one registered with a given `Where`. New `Harness`, `Call`, `Result`, `HandlerError` and `ErrNoHook`.
- Tested against Claude Code 2.1.346, up from 2.1.332: the end-to-end tests pass on it and CI now runs them there.
- Fixed: `modgo build` said only `exit status 1` for an invalid mod. It now prints the reason, such as
  `mods: name registers no hooks`.
- Fixed: passing a typed event to `Ctx.Next` lost fields. `c.Next(toolCallEvent)` sent a Bash call
  with no `command`, which failed with `InputValidationError`; other typed events lost whatever
  their struct did not name. `ToolCallEvent` now marshals its arguments flat, as Claude Code sends
  them.

## [0.2.0-beta.2] - 2026-12-11

- **Security: a guard can now refuse when it fails.** Claude Code skips a hook that errors, panics or
  cannot start, so the tool call it was guarding ran. `App.FailClosed()` makes the mod's `tool.call`,
  `tool.check` and `prompt.submit` hooks refuse instead. It is off by default: add it to any mod that
  guards, and rebuild the plugin with the `modgo` of the same version.
- The `guard` example uses it.

## [0.2.0-beta.1] - 2026-11-27

First beta. The API may still change before 0.2.0.

- Tests: a live end-to-end test of `tool.call` + `next(e)`. A command raises a Bash call with
  `$.tool.call` (no model needed) and a `tool.call` hook rewrites it; the rewritten command runs.
- `mods`: typed events and `OnX` methods for the remaining hooks: `session.end`, `session.stop`,
  `session.compact`, `turn.start`, `prompt.fill`, `prompt.suggest`, `tool.describe`, `tool.offer`,
  `command.describe`, `config.set`, `agent.spawn`, `agent.offer`. The ones with a natural filter
  (`OnToolDescribe`, `OnToolOffer`, `OnCommandDescribe`, `OnConfigSet`, `OnAgentSpawn`,
  `OnAgentOffer`) take it as their first argument; `""` hooks all. Shared `Origin` and `Source` types.
- `mods`: the daemon exits after 30 minutes idle (`App.IdleTimeout`, `DefaultIdleTimeout`), so a
  daemon left behind by a dead session no longer lingers. The shim starts a new one on the next
  event.
- Windows support: `modgo build -targets windows/amd64` (or `arm64`) writes `<name>.exe`; the shim
  turns `file:///C:/...` into a usable path, picks the architecture without `uname`, and runs the
  `.exe`. New `modgen.ExeName`. The end-to-end suite runs on `windows-latest` in CI.

## [0.1.0] - 2026-10-13

- `mods`: write a Claude Code mod in Go. Typed handlers for six events, helpers for the common
  `$` calls, `Ctx.Call` for the rest, `Ctx.Next` for `next(e)`.
- `modgen` and `modgo build`: generate the plugin (manifest, hooks.json, JavaScript shim, binaries).
- Two transports behind one shim: a long-lived loopback daemon and a per-step one-shot with journal
  replay; `auto` tries the daemon and falls back.
