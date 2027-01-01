package model

// Activation is an activated ability a player proposes to activate (602.2), as the rules about activating see it; its source is the object the rule's scope is about (611.2c).
// Whether it is a mana ability isn't a field yet: no rule in force asks it of the catalog's cards (TODO(#158), see [ActivationCostEffect]).
type Activation struct {
	Player PlayerID // who activates it
	Active PlayerID // whose turn it is
}
