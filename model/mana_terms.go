package model

// ManaTerms are what mana carries besides its type (106.6). Its zero value is none: the mana empties from its pool as a step or phase ends (500.5).
type ManaTerms struct {
	// UntilEndOfTurn is "until end of turn, you don't lose this mana as steps and phases end": it stays until the cleanup step ends it (514.2).
	UntilEndOfTurn bool
	// Only is "spend this mana only to ...": it reports whether the mana may be spent on the use, the view being that of the player whose pool holds it and of the mana's source, whose choices it may read (607.2d); nil lets it be spent on anything.
	Only func(v View, use ManaUse) bool
	// Spent is "when that mana is spent to ...": nil for none.
	Spent *ManaRider
	// Grant is "if that mana is spent on ..., it gains ... until ...": nil for none.
	Grant *ManaGrant
}

// Allows reports whether the mana may be spent on the use (106.6), the view being the one [ManaTerms.Only] asks for.
func (t ManaTerms) Allows(v View, use ManaUse) bool { return t.Only == nil || t.Only(v, use) }

// IsZero reports whether there are none.
func (t ManaTerms) IsZero() bool {
	return !t.UntilEndOfTurn && t.Only == nil && t.Spent == nil && t.Grant == nil
}

// ManaRider is a delayed triggered ability of the source of some mana (603.7), controlled by the player whose pool holds the mana, which triggers once,
// as the mana is spent on a use it accepts: "When that mana is spent to cast a creature spell that shares a creature type with your commander, scry 1.".
type ManaRider struct {
	On     func(v View, use ManaUse) bool // whether spending the mana on the use triggers it, the view being that of its controller and its source
	When   string                         // a short description of its trigger condition
	Effect Effect
}

// Triggering returns the rider having triggered.
func (r *ManaRider) Triggering() ReflexiveTriggering {
	return ReflexiveTriggering{r.When, &Triggering{effect: &r.Effect, sample: &r.Effect}}
}

// ManaGrant is a continuous effect on the spell some mana is spent on (106.6), once for each mana spent on a spell it accepts (106.6a):
// "If that mana is spent on a Dragon creature spell, it gains haste until end of turn.". The permanent the spell becomes keeps it (400.7a).
type ManaGrant struct {
	On    func(v View, use ManaUse) bool // whether spending the mana on the spell grants it, the view being that of the player whose pool holds it and the mana's source
	Until Duration
	Mods  []Mod
}

// ManaUse is what a cost paid with mana is the cost of, which restrictions on spending mana read (106.6). Its zero value is neither of them: a cost paid as something resolves, to declare attackers, to suspend a card, or to turn a permanent face up.
type ManaUse struct {
	Spell  *Object  // the spell being cast, as it would be on the stack (601.3e)
	Source ObjectID // the source of the ability being activated
}
