## A hook that fails is skipped unless you ask otherwise

Claude Code treats a failing hook as absent. With Claude Code 2.1.332, a handler that returned an
error, a handler that panicked and a plugin with its binary removed all let the command run.
[`FailClosed`](/guides/#refuse-when-the-hook-fails) refuses in those cases.

It cannot help when Claude Code does not load the plugin, and a handler that hangs holds the call
instead of refusing it, unless the mod sets `GuardDeadline`. `FailClosed` is new in v0.2.0-beta.2. Do not rely on a mod as the
only thing between Claude and an action you must prevent.

## What the binary can reach

Your program is a native process running as you. It can read files, open connections and start
programs without going through Claude Code, and none of that shows in `claude plugin validate`.
Policies that act on mods API calls do not see it either. Claude Code mods
[are not sandboxed](https://code.claude.com/docs/en/plugins/mods/admin) in any language, and here the
code is compiled, so a reviewer needs the Go source and a build they trust.

## Not supported

- Methods that take a function: `$.clock.after`, `$.clock.every`, `$.state`.
- `$.env`.
- Drawing with element trees: `$.ui.open`, `$.ui.resolve`, `$.ui.blit`.
- Streaming events such as `turn.step`.
- `claude plugin test` on a Go mod. `App.Harness` stands in for it in `go test`, with answers you supply.

## What has been tested

The repository's end-to-end tests load built plugins into a real `claude -p` run with
`--plugin-dir`. They cover the three transports, `session.start`, `command.run`, a `tool.call`
rewrite, `tool.check` answers (allow, ask, deny, and a refusal from a failing `FailClosed` hook), a failed `$` call and a daemon that dies mid-session. CI runs them on Linux and Windows, not
on macOS.

`Deny` and the other typed events have unit tests only, as do most mods API methods and
helpers. Installing a mod from a marketplace is not tested.

## Versions

The newest release is `v0.2.0-beta.2`. The API may still change before `v0.2.0`, and the
[changelog](https://github.com/taumatix/claude-mods-go/blob/main/CHANGELOG.md) will say how. Pin the
version in `go install` and `go get`, because `@latest` picks `v0.1.0`. Rebuild your plugin after
upgrading either one, and keep `modgo` and the `mods` package at the same version.

Claude Code's mods API has no version number of its own and changes between releases. The Claude
Code release each pin was tested with is in
[UPSTREAM.md](https://github.com/taumatix/claude-mods-go/blob/main/UPSTREAM.md). What is planned next
is in the [roadmap](https://github.com/taumatix/claude-mods-go/blob/main/ROADMAP.md).
