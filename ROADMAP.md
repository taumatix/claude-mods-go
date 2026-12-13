# Roadmap

Ordered by how much each entry limits a real deployment.

1. **A hung guard holds the call for ever, unless the mod asks for a deadline.** `App.GuardDeadline(d)` (2026-12-13)
   refuses a `FailClosed` guard that has not answered after `d`, and fails its later host calls; it is opt-in, with no
   default, because a guard that waits on a model can legitimately take a long time. Not tried against a real Claude Code:
   that Claude Code does not count time in the Go program against the hook's limit is from its docs, and a hung hook
   was not run live. A live test needs a plugin whose guard sleeps, and a way to see the call wait.
2. **`modgo test`.** `claude plugin test` stubs `$.process.*`, so a Go mod cannot use it. `App.Harness` (2026-12-13)
   runs handlers in `go test` against supplied answers. What it does not do is run the generated shim or Claude Code's
   own hook matching; a `modgo test` that runs the live path would, and none exists.
3. **Bridge more of `$`.** Callback methods (`$.clock.every`, `$.state`), `$.env` and the drawing
   calls (`$.ui.open`) are not bridged. Streaming events cannot be hooked either: `On("turn.step")`
   builds, then fails validation because the shim's hook is not an async generator (reproduced).
4. **Track upstream.** Re-check `UPSTREAM.md` each maintenance pass and turn new mods API surface
   into entries here.
