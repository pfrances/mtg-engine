package combat

import (
	"slices"

	"mtg-engine/model"
)

// history is what players have attacked with and whom this turn (508.6), as they declared it: it stays as creatures leave combat or the battlefield
// and as attacked players leave the game (608.2i, 800.4i).
type history struct {
	declarations []declaration // in the order they were made
	combatStart  int           // those of the current combat phase are the ones from here on
}

// playersAttackedThisTurn returns how many players p attacked this turn (508.6).
func (h *history) playersAttackedThisTurn(p model.PlayerID) int {
	return playersAttacked(h.declarations, p)
}

// playersAttackedThisCombat returns how many players p has attacked in this combat phase.
func (h *history) playersAttackedThisCombat(p model.PlayerID) int {
	return playersAttacked(h.declarations[h.combatStart:], p)
}

// attackedThisTurn reports whether the creature was declared as an attacker this turn.
func (h *history) attackedThisTurn(creature model.ObjectID) bool {
	return slices.ContainsFunc(h.declarations, func(d declaration) bool { return d.attacker == creature })
}

// forget forgets the attacks made, as a turn begins.
func (h *history) forget() { *h = history{declarations: h.declarations[:0]} }

func (h *history) declare(by model.PlayerID, attacker model.ObjectID, attacked model.Recipient) {
	h.declarations = append(h.declarations, declaration{by: by, attacker: attacker, attacked: attacked})
}

// endCombat has the next declarations be those of another combat.
func (h *history) endCombat() { h.combatStart = len(h.declarations) }

func (h *history) copyInto(into history) history {
	return history{
		declarations: refill(into.declarations, h.declarations),
		combatStart:  h.combatStart,
	}
}

func (h *history) fingerprint(w fingerprintWriter) {
	w.Open()
	for _, d := range h.declarations {
		w.Num(int(d.by))
		w.Num(int(d.attacker))
		w.Recipient(d.attacked)
	}
	w.Close()
	w.Num(h.combatStart)
}

// declaration is one creature a player declared as an attacker.
type declaration struct {
	by       model.PlayerID
	attacker model.ObjectID
	attacked model.Recipient // a player, or a planeswalker, which isn't its controller
}

// playersAttacked returns how many players p attacked among the declarations.
func playersAttacked(declarations []declaration, p model.PlayerID) int {
	var attacked []model.PlayerID
	for _, d := range declarations {
		if q, ok := d.attacked.Player(); ok && d.by == p && !slices.Contains(attacked, q) {
			attacked = append(attacked, q)
		}
	}
	return len(attacked)
}
