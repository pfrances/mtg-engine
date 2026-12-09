package model

// ActivationCostEffect is "Activated abilities of [the Scope] cost {N} more (or less) to activate" (602.2b, 601.2f). It changes no mana ability's cost:
// none has mana in its cost until #158, which adds the filter of the activations it covers ("unless they're mana abilities").
// A static ability's Scope says whose abilities, as the text indicates the permanents (611.3a); nil is every permanent's.
type ActivationCostEffect struct {
	CostChange
}

func (ActivationCostEffect) isRulesMod() {} // 602.2b, 601.2f, 613.11
