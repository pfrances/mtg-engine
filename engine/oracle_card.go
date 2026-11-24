package engine

import (
	"slices"

	"mtg-engine/model"
)

// CopiableValues are what is printed on a face of a card (707.2), or what defines a token (111.3). Nothing changes them once built.
type CopiableValues struct {
	model.Characteristics

	// Triggered are its triggered abilities (113.3c), in the order printed.
	Triggered []TriggeredAbility

	spell   SpellAbility
	isSpell bool // it is built as an instant or sorcery
}

// OracleCard is a card as the Oracle card reference has it (108.1), the same for every copy: the copiable values of each of its faces, the front one first.
// A constructor builds it, [OracleCard.Check] says whether it is one the rules know, and nothing changes it afterward.
type OracleCard struct {
	faces []CopiableValues
}

// Permanent returns the card that becomes a permanent as it resolves (608.3a), which is the engine's to do: it has no spell ability (113.3a).
// Its types are among the permanent types (110.4).
func Permanent(v CopiableValues) *OracleCard {
	v.spell, v.isSpell = SpellAbility{}, false
	return newCard(v)
}

// Instant returns the instant with the spell ability.
func Instant(v CopiableValues, spell SpellAbility) *OracleCard {
	return newSpell(v, CardTypeInstant, spell)
}

// Sorcery returns the sorcery with the spell ability.
func Sorcery(v CopiableValues, spell SpellAbility) *OracleCard {
	return newSpell(v, CardTypeSorcery, spell)
}

func newSpell(v CopiableValues, t CardType, spell SpellAbility) *OracleCard {
	v.Types |= NewTypeSet(t)
	v.spell, v.isSpell = spell, true
	return newCard(v)
}

func newCard(v CopiableValues) *OracleCard {
	v.Triggered = slices.Clone(v.Triggered)
	return &OracleCard{faces: []CopiableValues{v}}
}

// Front returns the copiable values of the front face, the only ones a single-faced card has.
func (c *OracleCard) Front() CopiableValues {
	v := c.faces[0]
	v.Triggered = slices.Clone(v.Triggered)
	return v
}
