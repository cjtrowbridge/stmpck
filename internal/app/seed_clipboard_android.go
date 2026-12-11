package app

func (g *Game) copySeed(s string) bool {
	g.updateMu.Lock()
	defer g.updateMu.Unlock()
	return g.seedCopy != nil && g.seedCopy(s)
}
func (g *Game) pasteSeed() string {
	g.updateMu.Lock()
	defer g.updateMu.Unlock()
	if g.seedPaste != nil {
		return g.seedPaste()
	}
	return ""
}
