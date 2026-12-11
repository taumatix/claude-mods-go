// Brokenprompt is a fail-closed prompt guard that always fails.
package main

import (
	"errors"

	"github.com/taumatix/claude-mods-go/mods"
)

func main() {
	app := mods.New("brokenprompt").FailClosed()

	app.OnPromptSubmit(func(c *mods.Ctx, e mods.PromptSubmitEvent) (any, error) {
		return nil, errors.New("guard bug")
	})
	app.Run()
}
