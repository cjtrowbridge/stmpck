//go:build js && wasm

package app

import "syscall/js"

func installLifecycle(g *Game) {
	// These callbacks have the lifetime of the running game.
	hidden := js.FuncOf(func(this js.Value, args []js.Value) any {
		if js.Global().Get("document").Get("hidden").Bool() {
			g.Suspend()
		} else {
			g.Resume()
		}
		return nil
	})
	closing := js.FuncOf(func(this js.Value, args []js.Value) any { g.Suspend(); return nil })
	js.Global().Get("document").Call("addEventListener", "visibilitychange", hidden)
	js.Global().Call("addEventListener", "pagehide", closing)

	returning := js.FuncOf(func(this js.Value, args []js.Value) any {
		if !js.Global().Get("document").Get("hidden").Bool() {
			g.Resume()
		}
		return nil
	})
	js.Global().Call("addEventListener", "focus", returning)
	js.Global().Call("addEventListener", "pageshow", hidden)
}

func platformOpenAlbum(url string) {
	a := js.Global().Get("document").Call("createElement", "a")
	a.Set("href", url)
	a.Set("target", "_blank")
	a.Set("rel", "noopener noreferrer")
	a.Call("click")
}
