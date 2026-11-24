package model

// Characteristics are the characteristics of an object other than its abilities (109.3).
type Characteristics struct {
	Name         string
	ManaCost     ManaCost
	Supertypes   SupertypeSet
	Types        TypeSet
	Subtypes     []string
	Keywords     KeywordSet
	Toxic        int // the total toxic value (702.164b)
	Restrictions RestrictionSet
	Power        int
	Toughness    int
}

// CopiableValues are what is printed on a face of a card (707.2), or what defines a token (111.3). Nothing changes them once built.
type CopiableValues struct {
	Characteristics

	// Triggered are its triggered abilities (113.3c), in the order printed.
	Triggered []TriggeredAbility

	spell SpellAbility
}

// Spell returns the spell ability (113.3a); nil for what isn't an instant or sorcery.
func (v *CopiableValues) Spell() SpellAbility { return v.spell }

// OracleCard is a card as the Oracle card reference has it (108.1), the same for every copy: the copiable values of each of its faces, the front one first.
// A constructor builds it, so that an instant or sorcery can't lack its spell ability, and nothing changes it afterward.
type OracleCard struct {
	faces []CopiableValues
}

// Permanent returns the card that becomes a permanent as it resolves (608.3a), which is the engine's to do: it has no spell ability (113.3a).
// Its types are among the permanent types (110.4).
func Permanent(v CopiableValues) *OracleCard { return &OracleCard{faces: []CopiableValues{v}} }

// Instant returns the instant with the spell ability.
func Instant(c Characteristics, spell SpellAbility) *OracleCard {
	return newSpell(c, CardTypeInstant, spell)
}

// Sorcery returns the sorcery with the spell ability.
func Sorcery(c Characteristics, spell SpellAbility) *OracleCard {
	return newSpell(c, CardTypeSorcery, spell)
}

func newSpell(c Characteristics, t CardType, spell SpellAbility) *OracleCard {
	c.Types |= NewTypeSet(t)
	return &OracleCard{faces: []CopiableValues{{Characteristics: c, spell: spell}}}
}

// Front returns the copiable values of the front face, the only ones a single-faced card has.
func (c *OracleCard) Front() *CopiableValues { return &c.faces[0] }
