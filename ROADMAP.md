# Roadmap

Ordered by how much each entry limits a real deployment.

1. **A hung guard holds the call for ever.** `FailClosed` covers a handler that fails, not one that
   never returns: time in the Go program is inside `$.http.fetch` or `$.process.run`, which Claude
   Code does not count against the hook's limit (docs, not tried). Give a closed hook a deadline of
   its own and refuse when it passes.
2. **`modgo test`.** `claude plugin test` stubs `$.process.*`, so a Go mod cannot use it. `App.Harness` (2026-12-13)
   runs handlers in `go test` against supplied answers. What it does not do is run the generated shim or Claude Code's
   own hook matching; a `modgo test` that runs the live path would, and none exists.
3. **Bridge more of `$`.** Callback methods (`$.clock.every`, `$.state`), `$.env` and the drawing
   calls (`$.ui.open`) are not bridged. Streaming events cannot be hooked either: `On("turn.step")`
   builds, then fails validation because the shim's hook is not an async generator (reproduced).
4. **Track upstream.** Re-check `UPSTREAM.md` each maintenance pass and turn new mods API surface
   into entries here.
