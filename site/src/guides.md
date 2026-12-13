The snippets register handlers on an `app` made with `mods.New`. Call `app.Run()` after registering.
Claude Code refuses to load a module that registers the same event twice without a filter, so give
each of `OnSessionStart`, `OnPromptSubmit` and the like at most one handler per mod.

## Refuse a tool call

`OnToolCall("Bash", ...)` runs before each Bash call; `""` runs it before every tool. `e.Input` holds
the tool's own arguments as JSON, such as `command` for Bash or `file_path` for Read. Return
`mods.Deny(reason)` to refuse, and Claude reads the reason. Return `c.Pass()` to let the call through.
The [example on the front page](/) is a complete mod doing this.

## Refuse when the hook fails

By default an error or panic from a handler, or a binary that cannot run, does not block anything:
Claude Code skips the hook and the tool runs. A mod that guards should say so:

```go include=mods/site_test.go#failclosed
```

Its `tool.call` and `tool.check` hooks then refuse when they fail, and its `prompt.submit` hooks drop
the prompt. If the tool had already run, Claude does not get the result.

Build with the `modgo` of the same version as the library. A plugin built by an older one refuses
every call it guards and says why.

This needs Claude Code to load the plugin. A handler that hangs holds the call unless you set `app.GuardDeadline(d)`, which refuses a guard that has not answered after `d`; its handler keeps running, and any host call it makes after that fails. Rules that must hold
without the mod belong in Claude Code's
[permission rules](https://code.claude.com/docs/en/permissions).

## Rewrite a tool call

Build the new event from `c.Raw()` and pass it to `c.Next`:

```go include=mods/site_test.go#rewrite
```

Up to v0.2.0-beta.2, do not pass the typed event to `c.Next`: it sends a Bash call with no
`command`, which fails with `InputValidationError`, and other typed events lose the fields their
struct does not name. The main branch keeps them; that is not yet released.

## Answer a permission check

`tool.check` is where Claude Code asks whether a call is allowed. Answer with `mods.Allow`,
`mods.Ask` or `mods.DenyCheck`:

```go include=mods/site_test.go#check
```

Your organization's policy can keep a user's mod from loosening a decision.

## Add a command and keep state

Register the command at `session.start`, then handle it with `OnCommand`. `c.Store` is `$.store`,
which outlives the mod's process:

```go include=mods/site_test.go#state
```

The mutex matters: the daemon runs handlers concurrently, and a read followed by a write is two
calls. It protects one session only.

A variable in your program also lasts between events, but only under the daemon transport and only
until the daemon exits. With the default `auto` transport a mod can end up running one process per
step, so keep anything you care about in `c.Store`.

## Call a method that has no helper

Declare it with `Uses`, then use `c.Call`. The result is the method's JSON:

```go include=mods/site_test.go#call
```

On Claude Code 2.1.332, `/version` answers with the `version`, `base` and `builtAt` of the running
build. The [reference](/reference/#mods-api-methods) lists the methods and helpers.

## Hook an event that has no typed handler

`app.On` takes any event name and hands you the raw JSON. `mods.Where` adds a filter:

```go include=mods/site_test.go#anyevent
```

Streaming events such as `turn.step` do not work: the module fails validation with
`turn.step streams, so it takes async function*`.

## Print nothing to standard output

In the one-process-per-step transport, standard output carries the reply to Claude Code. A
`fmt.Println` in a handler corrupts it and the hook fails. To show a line to the user, declare
`mods.UILog` and call `c.UI.Log`.

## Test a mod

`claude plugin test` replaces `$.process`, which is how the plugin reaches your binary, so it cannot
run a Go mod. Three things do work:

- Put the decision in an ordinary function and test it with `go test`.
- Run the handlers themselves in `go test` with `App.Harness`. It fires an event at your mod in the same
  process and answers the host calls the handler makes from functions you set, and it records those calls:

  ```go include=mods/site_test.go#harness
  ```

  A handler's error is a `*mods.HandlerError`, and for a `FailClosed` guard the result says `Refused`. The
  harness is not Claude Code. It does not decide which hook an event reaches (use `FireMatching` with the
  exact `Where` you registered), it does not run the generated shim, and it does not know what the real
  methods return: `Host` and `Next` say what they return in the test.
- Build the plugin and drive a command with `claude -p "/yourcommand" --plugin-dir plugin`. A handler
  can answer a command without any model call. To exercise a `tool.call` hook the
  same way, have a command raise the call with `c.Call(mods.ToolCall, ...)`, as
  [the library's own test](https://github.com/taumatix/claude-mods-go/blob/main/e2e/toolcall/main.go)
  does.

When a hook fails, `claude -p` prints it:

```text
guard: tool.call hook skipped: threw guard: $.process.run(...
```

## Build for other machines

By default `modgo build` compiles for the machine it runs on. List the platforms you need:

```sh
modgo build -targets linux/amd64,linux/arm64,darwin/arm64,windows/amd64 -o plugin .
```

Binaries are built with `CGO_ENABLED=0`, so cgo packages will not compile. Each one is a whole Go
program; the `hello` example is 9 MB on darwin/arm64.

With more than one target, the generated module finds the platform at run time with `uname -sm`, or
`%PROCESSOR_ARCHITECTURE%` on Windows, so `claude plugin validate` lists `$.process.run` whichever
transport you chose.

## Share the plugin

The output directory is an ordinary Claude Code plugin, binaries included. Anthropic's
[Share your mod](https://code.claude.com/docs/en/plugins/mods/create#share-your-mod) describes the
ways to hand one to other people; this library's tests only load plugins with `--plugin-dir`.

Each build deletes and rewrites `hooks/`, `bin/` and `.claude-plugin/` in the output directory. A
README or LICENSE you add at the top of that directory stays.
