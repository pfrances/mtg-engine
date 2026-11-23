package engine

// exiledCard is a card in exile, a zone all players share (406.1).
type exiledCard struct {
	name  string
	owner PlayerID
}

// Exile returns the names of the cards in exile, in the order they were exiled.
func (g *Game) Exile() []string {
	names := make([]string, 0, len(g.exile))
	for _, c := range g.exile {
		names = append(names, c.name)
	}
	return names
}
