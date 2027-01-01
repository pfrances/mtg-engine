package model

// ManaUse is what a cost paid with mana is the cost of, which restrictions on spending mana read (106.6). Its zero value is neither of them: a cost paid as something resolves, to declare attackers, to suspend a card, or to turn a permanent face up.
type ManaUse struct {
	Spell  *Object  // the spell being cast, as it would be on the stack (601.3e)
	Source ObjectID // the source of the ability being activated
}
