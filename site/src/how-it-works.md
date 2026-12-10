## One event, step by step

Claude Code loads `hooks/register.js`, which modgo generated from what your program registers. When
an event fires:

1. The module sends the event to your binary.
2. Your handler runs. Each time it calls the mods API or `next(e)`, the binary replies with that
   request instead.
3. The module makes the call on `$`, or calls `next`, and sends the result back.
4. Steps 2 and 3 repeat until the handler returns, and the module returns that value from the hook.

The module contains one `$.noun.method(` call for each method in `Uses`, and no others besides the
ones it needs to reach the binary. Claude Code requires calls on `$` to be written out like that,
which is why you declare them. `claude plugin validate` reports them.

That list covers calls made through Claude Code. It says nothing about what the binary does on its
own with the `os` or `net` packages. See [what the binary can
reach](/limits/#what-the-binary-can-reach).

## Transports

`-transport` chooses how the module talks to the binary.

| | `daemon` | `once` |
|---|---|---|
| Process | One per session, serving HTTP on `127.0.0.1` with a random bearer token | A new one for every step |
| State in memory | Kept until the daemon exits | None |
| Mods API calls it needs | `$.process.spawn`, `$.http.fetch` | `$.process.run` |
| Rule for handlers | Safe for concurrent use | Deterministic |

`auto`, the default, tries the daemon and switches to `once` for the rest of the session if the
daemon cannot be started or reached.

Under `once`, a handler that makes three calls runs four times from the top. Earlier calls are
answered from a journal, so Claude Code sees each once, but anything the handler does outside `$`
happens again on every run: a file written with `os`, a request made with `net/http`. The handler
must make the same calls in the same order each time. Branching on the clock or a random number
breaks that. Only the method names are compared, so changed arguments go unnoticed.

Because `auto` can use either, write handlers that are safe both ways, or choose `-transport daemon`
and let the hook fail when the daemon cannot run.

If the first request for an event gets no HTTP answer, the module starts a new daemon and sends it
once more. A handler can run twice in that case.

## How long the daemon lives

Claude Code normally stops the daemon with the session. If it is left behind, it exits by itself
after 30 minutes with no request and no event in progress. The next event starts a new one, and
whatever the old one held in memory is gone. Change the delay with `app.IdleTimeout`.

## Time and size limits

These are Claude Code's limits, from its
[reference](https://code.claude.com/docs/en/plugins/mods/reference#limits), applied to how the module
works. This library's tests do not exercise them.

- A hook has 10 seconds of its own time before Claude Code 2.1.339 and 40 seconds from 2.1.339. Time
  spent in `next` and in mods API calls does not count.
- Your Go code runs while the module waits on `$.http.fetch` or `$.process.run`, which allow 30
  seconds by default. Keep the work between two calls well under that.
- Under the daemon, each message is an HTTP body, limited to 4 MiB. A large event, such as
  `session.compact` with its messages, or a large `FS.Read`, can exceed it.
