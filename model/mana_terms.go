package model

// ManaTerms are what mana carries besides its type (106.6). Its zero value is none: the mana empties from its pool as a step or phase ends (500.5).
type ManaTerms struct {
	// UntilEndOfTurn is "until end of turn, you don't lose this mana as steps and phases end": it stays until the cleanup step ends it (514.2).
	UntilEndOfTurn bool
	// Only is "spend this mana only to ...": it reports whether the mana may be spent on the use, the view being that of the player whose pool holds it; nil lets it be spent on anything.
	Only func(v View, use ManaUse) bool
}

// Allows reports whether the mana may be spent on the use, the view being that of the player whose pool holds it (106.6).
func (t ManaTerms) Allows(v View, use ManaUse) bool { return t.Only == nil || t.Only(v, use) }

// IsZero reports whether there are none.
func (t ManaTerms) IsZero() bool { return !t.UntilEndOfTurn && t.Only == nil }

// ManaUse is what a cost paid with mana is the cost of, which restrictions on spending mana read (106.6). Its zero value is neither of them: a cost paid as something resolves, or to declare attackers.
type ManaUse struct {
	Spell  *Object  // the spell being cast, as it would be on the stack (601.3e)
	Source ObjectID // the source of the ability being activated
}
