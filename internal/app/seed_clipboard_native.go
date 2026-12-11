//go:build !js && !android

package app

import "golang.design/x/clipboard"

func (g *Game) copySeed(s string) bool {
	return clipboard.Init() == nil && clipboard.Write(clipboard.FmtText, []byte(s)) != nil
}
func (g *Game) pasteSeed() string {
	if clipboard.Init() != nil {
		return ""
	}
	return string(clipboard.Read(clipboard.FmtText))
}
