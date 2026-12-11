// Nohooks registers nothing, so it cannot describe itself.
package main

import "github.com/taumatix/claude-mods-go/mods"

func main() {
	mods.New("nohooks").Run()
}
