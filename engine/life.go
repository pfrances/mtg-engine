package engine

import "mtg-engine/model"

// gainLife has the player gain n life (119.3), and returns the life they gained: none if a rule in force says they can't gain life (119.7), which no replacement effect sees (614.17c). Every gain of life goes through it.
func (g *Game) gainLife(p PlayerID, n int) int {
	if n <= 0 || isRuledFor[model.CantGainLife](g, p) {
		return 0
	}
	g.players[p].life += n
	return n
}

// loseLife has the player lose n life (119.3), and returns the life they lost: none if a rule in force says they can't lose life (119.8). Every loss of life goes through it.
func (g *Game) loseLife(p PlayerID, n int) int {
	if n <= 0 || isRuledFor[model.CantLoseLife](g, p) {
		return 0
	}
	g.players[p].life -= n
	return n
}

// payableLife returns the most life the player can pay (119.4): their life total, or none if they can't lose life, as paying life is losing it (119.8);
// 0 life can always be paid (118.3b).
func (g *Game) payableLife(p PlayerID) int {
	if isRuledFor[model.CantLoseLife](g, p) {
		return 0
	}
	return g.players[p].life
}

// mayPayLife has the player pay n life if they choose to, "you may pay [n] life", the choice being about the object, and reports whether they do (118.12):
// they can't choose to if they have left the game (800.4f), if they have less life (119.4), or if they can't lose life (119.8). Every optional payment of life
// a spell, an ability or a replacement effect asks for goes through it; a cost's goes through the payment of costs.
func (g *Game) mayPayLife(p PlayerID, n int, about ObjectID) bool {
	if n < 0 || !g.inGame(p) || g.payableLife(p) < n {
		return false
	}
	c := Choice{Player: p, Object: about, Purpose: model.Purpose{Action: model.ActionPayLife}, Options: []Option{{Kind: OptionKindDo}}, Most: 1}
	if len(g.chosen(c)) == 0 {
		return false
	}
	g.loseLife(p, n) // 119.4
	return true
}
