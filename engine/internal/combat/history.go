package combat

import (
	"slices"

	"mtg-engine/model"
)

// history is what players have attacked with and whom this turn (508.6), as they declared it, and whom each source has dealt combat damage (510.2): it stays
// as creatures leave combat or the battlefield and as attacked players leave the game (608.2i, 800.4i).
type history struct {
	declarations []declaration // in the order they were made
	combatStart  int           // those of the current combat phase are the ones from here on
	damaged      []combatDamage
}

// combatDamage is that a source dealt a player combat damage.
type combatDamage struct {
	to     model.PlayerID
	source model.ObjectID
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
	return h.timesAttacked(creature) > 0
}

// timesAttacked returns how many times the creature was declared as an attacker this turn.
func (h *history) timesAttacked(creature model.ObjectID) int {
	times := 0
	for _, d := range h.declarations {
		if d.as.ID == creature {
			times++
		}
	}
	return times
}

// attackersThisCombat returns the creatures p declared as attackers in the current combat phase, in order, each as it was then.
func (h *history) attackersThisCombat(p model.PlayerID) []model.Object {
	var attackers []model.Object
	for _, d := range h.declarations[h.combatStart:] {
		if d.by == p {
			attackers = append(attackers, d.as)
		}
	}
	return attackers
}

// noteDamaged notes that the source dealt player p combat damage, once however many times it does.
func (h *history) noteDamaged(p model.PlayerID, source model.ObjectID) {
	if d := (combatDamage{to: p, source: source}); !slices.Contains(h.damaged, d) {
		h.damaged = append(h.damaged, d)
	}
}

// wasDamaged reports whether the source dealt player p combat damage this turn.
func (h *history) wasDamaged(p model.PlayerID, source model.ObjectID) bool {
	return slices.Contains(h.damaged, combatDamage{to: p, source: source})
}

// forget forgets the attacks made and the damage dealt, as a turn begins.
func (h *history) forget() { *h = history{declarations: h.declarations[:0], damaged: h.damaged[:0]} }

func (h *history) declare(by model.PlayerID, as model.Object, attacked model.Recipient) {
	h.declarations = append(h.declarations, declaration{by: by, as: as, attacked: attacked})
}

// endCombat has the next declarations be those of another combat.
func (h *history) endCombat() { h.combatStart = len(h.declarations) }

func (h *history) copyInto(into history) history {
	return history{
		declarations: refill(into.declarations, h.declarations),
		combatStart:  h.combatStart,
		damaged:      refill(into.damaged, h.damaged),
	}
}

func (h *history) fingerprint(w fingerprintWriter) {
	w.Open()
	for _, d := range h.declarations {
		w.Num(int(d.by))
		w.Object(&d.as)
		w.Recipient(d.attacked)
	}
	w.Close()
	w.Num(h.combatStart)
	w.Open()
	for _, d := range h.damaged {
		w.Num(int(d.to))
		w.Num(int(d.source))
	}
	w.Close()
}

// declaration is one creature a player declared as an attacker.
type declaration struct {
	by       model.PlayerID
	as       model.Object    // the attacking creature as it was declared, which what looks back reads (608.2i)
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
