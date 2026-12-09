package model

// Activation is an activated ability a player proposes to activate (602.2), as the rules about activating see it; its source is the object the rule's scope is about (611.2c).
// Whether it is a mana ability isn't a field yet: no rule in force can observe it until a mana ability has a mana cost (TODO(#158)).
type Activation struct {
	Player PlayerID // who activates it
	Active PlayerID // whose turn it is
}

// ActivationFilter says which activations a rule covers, seen from the rule's source, whose controller its "you" is; nil is every one.
type ActivationFilter func(v View, a Activation) bool

// ActivationProhibition is "[players] can't activate abilities of [the objects of the Scope]", or "Activated abilities of [the Scope] can't be activated" (602.5),
// mana abilities too (605.3). Activations says who can't and when: Grand Abolisher's "During your turn, your opponents". Text is the rule as the card words it.
type ActivationProhibition struct {
	Activations ActivationFilter
	Text        string
}

func (ActivationProhibition) isRulesMod() {} // 602.5, 605.3, 613.11

// ActivationCostEffect is "Activated abilities of [the Scope] cost {N} more (or less) to activate" (602.2b, 601.2f). It changes no mana ability's cost:
// none has mana in its cost until #158, which adds the filter of the activations it covers ("unless they're mana abilities").
// A static ability's Scope says whose abilities, as the text indicates the permanents (611.3a); nil is every permanent's.
type ActivationCostEffect struct {
	CostChange
}

func (ActivationCostEffect) isRulesMod() {} // 602.2b, 601.2f, 613.11
