# Roadmap

Ordered by how much each entry limits a real deployment.

1. **A hung guard holds the call for ever.** `FailClosed` covers a handler that fails, not one that
   never returns: time in the Go program is inside `$.http.fetch` or `$.process.run`, which Claude
   Code does not count against the hook's limit (docs, not tried). Give a closed hook a deadline of
   its own and refuse when it passes.
2. **`c.Next(typedEvent)` loses fields.** `ToolCallEvent.Input` is not serialised, so passing the
   event on sends a Bash call with no `command` and the tool fails with `InputValidationError`
   (reproduced). Other typed events drop fields their struct does not declare (read in
   `mods/events.go`). Rewrite from `c.Raw()` until this is fixed.
3. **A live `tool.check`.** A `tool.call` rewrite and refusal and a dropped prompt are tested against
   real Claude Code. `tool.check` answers, `FailClosed` ones included, have unit tests only.
4. **`claude plugin test` support.** It stubs `$.process.*`, so a Go mod cannot use it; ship a
   test double for the bridge or a `modgo test` that runs the live path.
5. **`modgo build` hides why a mod is invalid.** A mod with no hooks, or one that `Uses` an
   unbridgeable method, prints only `modgo: reading the manifest: exit status 1` (reproduced).
   `go run . manifest` shows the real message.
6. **Bridge more of `$`.** Callback methods (`$.clock.every`, `$.state`), `$.env` and the drawing
   calls (`$.ui.open`) are not bridged. Streaming events cannot be hooked either: `On("turn.step")`
   builds, then fails validation because the shim's hook is not an async generator (reproduced).
7. **Track upstream.** Re-check `UPSTREAM.md` each maintenance pass and turn new mods API surface
   into entries here.
