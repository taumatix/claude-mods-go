// Brokenguard is a fail-closed guard that always fails: it panics on a command
// naming "panic" and returns an error otherwise.
package main

import (
	"errors"
	"strings"

	"github.com/taumatix/claude-mods-go/mods"
)

func main() {
	app := mods.New("brokenguard").FailClosed()

	app.OnToolCall("Bash", func(c *mods.Ctx, e mods.ToolCallEvent) (any, error) {
		if strings.Contains(string(c.Raw()), "panic") {
			panic("guard bug")
		}
		return nil, errors.New("guard bug")
	})
	app.Run()
}
