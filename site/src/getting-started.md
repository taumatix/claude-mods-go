## What you need

- Go 1.23 or later, with `$(go env GOPATH)/bin` (or `GOBIN`) on your `PATH`.
- Claude Code 2.1.290 or later on your `PATH`. Check with `claude --version`. The release the library
  was last tested against is in [UPSTREAM.md](https://github.com/taumatix/claude-mods-go/blob/main/UPSTREAM.md).

## Install modgo

```sh
go install github.com/taumatix/claude-mods-go/cmd/modgo@v0.2.0-beta.2
```

Name the version. `@latest` skips pre-releases and installs `v0.1.0`, which has fewer events and no
Windows support.

## Write the mod

```sh
mkdir hello && cd hello
go mod init hello
```

Save this as `main.go`:

```go include=examples/hello/main.go
```

Then add the library:

```sh
go get github.com/taumatix/claude-mods-go/mods@v0.2.0-beta.2
```

The name given to `mods.New` becomes the plugin name. `Uses` lists every mods API method the
handlers call; `c.Command.Register` is `command.register`.

## Build it

```sh
modgo build -o plugin .
```

```text
modgo: wrote plugin hello to plugin
```

On an Apple silicon Mac the plugin holds these four files. The directory under `bin/` is named for
the platform you built for.

```text
plugin/.claude-plugin/plugin.json
plugin/bin/darwin-arm64/hello
plugin/hooks/hooks.json
plugin/hooks/register.js
```

`modgo validate plugin` runs `claude plugin validate`. Among its output:

```text
❯ ./register.js hooks: session.start, command.run{command=hello}
❯ ./register.js gating hook without .catch: command.run{command=hello}
❯ ./register.js calls: $.command.register, $.http.fetch, $.process.run, $.process.spawn
✔ Validation passed
```

`$.http.fetch` and the two `$.process` calls are how the generated module reaches your binary. The
`gating hook without .catch` line means that [a hook that fails is
skipped](/limits/#a-hook-that-fails-is-skipped-unless-you-ask-otherwise). The command also lists what Anthropic's plugin
directory would want before a submission, such as a README and a license.

## Run it

```sh
claude --plugin-dir plugin
```

Type `/hello`. You can also run it without opening a session:

```sh
claude -p "/hello" --plugin-dir plugin
```

```text
hello: hello from Go
```

## If /hello does nothing

- Claude Code prints `hooks module did not load:` with the reason. Without the module there is no
  `/hello` command, so `claude -p "/hello"` sends the text to the model as an ordinary prompt.
- Write a debug log with `claude --debug-file ./mod.log --plugin-dir plugin`. It records each module
  loaded or refused and each hook that failed.
- Your organization can turn mods off. Anthropic's
  [troubleshooting page](https://code.claude.com/docs/en/plugins/mods/troubleshoot) lists the
  messages.

Next, the [guides](/guides/) cover guarding tool calls and keeping state.
