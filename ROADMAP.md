# Roadmap

Ordered by how much each entry limits a real deployment.

1. **A hung guard holds the call for ever.** `FailClosed` covers a handler that fails, not one that
   never returns: time in the Go program is inside `$.http.fetch` or `$.process.run`, which Claude
   Code does not count against the hook's limit (docs, not tried). Give a closed hook a deadline of
   its own and refuse when it passes.
2. **A live `tool.check`.** A `tool.call` rewrite and refusal and a dropped prompt are tested against
   real Claude Code. `tool.check` answers, `FailClosed` ones included, have unit tests only.
3. **`claude plugin test` support.** It stubs `$.process.*`, so a Go mod cannot use it; ship a
   test double for the bridge or a `modgo test` that runs the live path.
4. **`modgo build` hides why a mod is invalid.** A mod with no hooks, or one that `Uses` an
   unbridgeable method, prints only `modgo: reading the manifest: exit status 1` (reproduced).
   `go run . manifest` shows the real message.
5. **Bridge more of `$`.** Callback methods (`$.clock.every`, `$.state`), `$.env` and the drawing
   calls (`$.ui.open`) are not bridged. Streaming events cannot be hooked either: `On("turn.step")`
   builds, then fails validation because the shim's hook is not an async generator (reproduced).
6. **Track upstream.** Re-check `UPSTREAM.md` each maintenance pass and turn new mods API surface
   into entries here.
