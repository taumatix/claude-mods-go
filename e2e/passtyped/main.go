// Passtyped hands the typed tool.call event straight to next, as it received it.
package main

import "github.com/taumatix/claude-mods-go/mods"

func main() {
	app := mods.New("passtyped")
	app.OnToolCall("Bash", func(c *mods.Ctx, e mods.ToolCallEvent) (any, error) {
		return c.Next(e)
	})
	app.Run()
}
