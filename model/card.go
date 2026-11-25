package model

// Characteristics are the characteristics of an object (109.3).
type Characteristics struct {
	Name       string
	ManaCost   ManaCost
	Supertypes SupertypeSet
	Types      TypeSet
	Subtypes   List[string]
	Abilities  Abilities // keyword abilities among them (702.1)
	Power      int
	Toughness  int
}

// CopiableValues are what is printed on a face of a card (707.2), or what defines a token (111.3); [View] has those of an object. Nothing changes them once built.
type CopiableValues struct {
	Characteristics
}

// Spell returns the spell ability (113.3a), the first one if there are several, which a check rejects; ok is false for what isn't an instant or sorcery.
func (v *CopiableValues) Spell() (spell SpellAbility, ok bool) {
	for _, a := range v.Abilities.All() {
		if spell, ok := a.(SpellAbility); ok {
			return spell, true
		}
	}
	return SpellAbility{}, false
}

// OracleCard is a card as the Oracle card reference has it (108.1), the same for every copy: the copiable values of each of its faces, the front one first.
// A constructor builds it, [OracleCard.Check] says whether it is one the rules know, and nothing changes it afterward.
type OracleCard struct {
	faces []CopiableValues
}

// Permanent returns the card that becomes a permanent as it resolves (608.3a), which is the engine's to do: it has no spell ability (113.3a).
// Its types are among the permanent types (110.4).
func Permanent(v CopiableValues) *OracleCard {
	v.Abilities = v.Abilities.withoutSpell()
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
	v.Abilities = v.Abilities.Plus(spell)
	return newCard(v)
}

func newCard(v CopiableValues) *OracleCard { return &OracleCard{faces: []CopiableValues{v}} }

// Front returns the copiable values of the front face, the only ones a single-faced card has.
func (c *OracleCard) Front() CopiableValues { return c.faces[0] }
