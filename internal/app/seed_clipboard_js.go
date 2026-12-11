package app

import "syscall/js"

// Use a real selected text control so the player can still copy on browsers
// which reserve automatic clipboard access for trusted DOM input handlers.
func (g *Game) copySeed(s string) bool {
	d := js.Global().Get("document")
	el := d.Call("createElement", "textarea")
	el.Set("value", s)
	d.Get("body").Call("appendChild", el)
	el.Call("select")
	ok := d.Call("execCommand", "copy").Bool()
	el.Call("remove")
	if !ok {
		js.Global().Call("prompt", "Copy island seed", s)
	}
	return ok
}
func (g *Game) pasteSeed() string {
	v := js.Global().Call("prompt", "Paste or type an island seed", "")
	if v.Type() == js.TypeString {
		return v.String()
	}
	return ""
}
