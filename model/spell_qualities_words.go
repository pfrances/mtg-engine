package model

// SpellQualities is the qualities of a spell that a rule about whether it may be cast reads (601.3a), a field being added when a card needs it.
// It has no mana cost, mana value nor X, which a rule says as a [ManaValues] the engine solves for X, and no ID, which would lead it to the object that has them.
type SpellQualities struct {
	Name       string
	Types      TypeSet
	Subtypes   List[string]
	Supertypes SupertypeSet
	Colors     Colors
	Keywords   KeywordSet
	Power      int
	Owner      PlayerID
	Commander  bool
	// DiscardedTurn is [Object].DiscardedTurn: mayhem casts a card discarded this turn (702.187b).
	DiscardedTurn int
	Form          Form // the set of characteristics it is cast with (601.3e)
	// HasX reports whether the mana cost of the form cast has {X}, whether or not that is the cost being paid (107.3b, 118.9c).
	// A spell cast face down has no mana cost (708.4), nor has a back face cast transformed, and a split card's half has only its own (709.3a).
	HasX bool
}

// SpellQualities returns the qualities of the object, the card as it would be on the stack (601.3a).
func (o Object) SpellQualities() SpellQualities {
	return SpellQualities{
		Name:          o.Name,
		Types:         o.Types,
		Subtypes:      o.Subtypes,
		Supertypes:    o.Supertypes,
		Colors:        o.Colors,
		Keywords:      o.Keywords,
		Power:         o.Power,
		Owner:         o.Owner,
		Commander:     o.Commander,
		DiscardedTurn: o.DiscardedTurn,
		Form:          o.Form,
		HasX:          o.ManaCost.X > 0,
	}
}

// AnnouncedCasting is a casting whose choices have been announced, as what determines its total cost sees it (601.2b, 601.2f).
type AnnouncedCasting struct {
	Casting

	// Spell is the whole spell, in place of the [SpellQualities]: the card as it would be on the stack, its X chosen, which counts in its mana value (202.3e).
	Spell Object
}
