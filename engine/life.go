package engine

import "mtg-engine/model"

// mayPayLife has the player pay n life if they choose to, "you may pay [n] life", the choice being about the object, and reports whether they do (118.12):
// they can't choose to if they have left the game (800.4f), if they have less life (119.4), or if they can't lose life (119.8). Every optional payment of life
// a spell, an ability or a replacement effect asks for goes through it; a cost's goes through the payment of costs.
func (g *Game) mayPayLife(p PlayerID, n int, about ObjectID) bool {
	if n < 0 || !g.players.inGame(p) || g.players.payableLife((*playersPort)(g), p) < n {
		return false
	}
	c := Choice{Player: p, Object: about, Purpose: model.Purpose{Action: model.ActionPayLife}, Options: []Option{{Kind: OptionKindDo}}, Most: 1}
	if len(g.chosen(c)) == 0 {
		return false
	}
	g.players.loseLife((*playersPort)(g), p, n) // 119.4
	return true
}
