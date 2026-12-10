# Roadmap

Ordered by how much each entry limits a real deployment.

1. **A failing guard lets the call run.** A `tool.call` or `tool.check` hook that fails before
   `next` is skipped by Claude Code, and the generated shim attaches no `.catch`. Triggers: a handler
   error or panic, or a binary that is missing. All three reproduced on Claude Code 2.1.332: the
   command ran. Let a mod ask for fail-closed hooks and have the shim answer from `.catch`.
2. **`c.Next(typedEvent)` loses fields.** `ToolCallEvent.Input` is not serialised, so passing the
   event on sends a Bash call with no `command` and the tool fails with `InputValidationError`
   (reproduced). Other typed events drop fields their struct does not declare (read in
   `mods/events.go`). Rewrite from `c.Raw()` until this is fixed.
3. **A live deny and a live `tool.check`.** A `tool.call` rewrite is now tested through a command's
   `$.tool.call` against real Claude Code. Denying a call and `tool.check` answers have unit tests only.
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
