// Hello adds a /hello command.
package main

import "github.com/taumatix/claude-mods-go/mods"

func main() {
	app := mods.New("hello").Uses(mods.CommandRegister)

	app.OnSessionStart(func(c *mods.Ctx, e mods.SessionStartEvent) (any, error) {
		err := c.Command.Register(mods.CommandSpec{Name: "hello", Description: "Say hello"})
		if err != nil {
			return nil, err
		}
		return c.Pass() // next(e)
	})
	app.OnCommand("hello", func(c *mods.Ctx, e mods.CommandRunEvent) (any, error) {
		return mods.Text("hello from Go"), nil
	})
	app.Run()
}
