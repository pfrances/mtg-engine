package casting

import (
	"mtg-engine/engine/internal/rules"
	"mtg-engine/model"
)

// Casting is the casting of spells (601.2), with the rules about casting and playing lands; it keeps the spells cast this turn (601.2i).
type Casting struct {
	// castThisTurn lists the spells cast this turn, in the order they became cast (601.2i).
	castThisTurn turnSpells
}

// CopyInto returns a copy of the casting, in the memory into holds when it is large enough.
func (c *Casting) CopyInto(into Casting) Casting {
	return Casting{castThisTurn: refill(into.castThisTurn, c.castThisTurn)}
}

func refill[T any](into, from []T) []T { return append(into[:0], from...) }

// writer is what writing the spells cast this turn in the fingerprint asks.
type writer interface {
	LineOf(part string, index int)
	// SpellCast writes the spell as it was as it became cast, who cast it and the rule it was cast through.
	SpellCast(p model.PlayerID, spell *model.Object, via rules.Ref)
}

// Fingerprint writes the spells cast this turn.
func (c *Casting) Fingerprint(w writer) {
	for i := range c.castThisTurn {
		w.LineOf("castThisTurn", i)
		s := &c.castThisTurn[i]
		w.SpellCast(s.player, &s.spell, s.via)
	}
}

// SpellsCast returns how many of the spells player p cast this turn match, each as it became cast (601.2i).
func (c *Casting) SpellsCast(v model.View, p model.PlayerID, spells model.ObjectFilter) int {
	n := 0
	for _, s := range c.castThisTurn {
		if s.player == p && spells.Matches(v, s.spell) {
			n++
		}
	}
	return n
}

// ResetSpellsCast forgets the spells cast, as a turn begins.
func (c *Casting) ResetSpellsCast() { c.castThisTurn.reset() }
