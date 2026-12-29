package model

// Activation is an activated ability a player proposes to activate (602.2), as the rules about activating see it; its source is the object the rule's scope is about (611.2c).
// Whether it is a mana ability isn't a field yet: no rule in force asks it of the catalog's cards (TODO(#158), see [ActivationCostEffect]).
type Activation struct {
	Player PlayerID // who activates it
	Active PlayerID // whose turn it is
}

// ActivationFilter says which activations a rule covers, seen from the rule's source, whose controller its "you" is; nil is every one.
type ActivationFilter func(v View, a Activation) bool

// ActivationProhibition is "[players] can't activate abilities of [the objects of the Scope]", or "Activated abilities of [the Scope] can't be activated" (602.5),
// mana abilities too (605.3) unless LoyaltyAbilities. Activations says who can't and when: Grand Abolisher's "During your turn, your opponents". Text is the rule as the card words it.
type ActivationProhibition struct {
	Activations ActivationFilter
	// LoyaltyAbilities has it cover loyalty abilities alone (606.2), as The Immortal Sun's does.
	LoyaltyAbilities bool
	Text             string
}

func (ActivationProhibition) isRulesMod() {} // 602.5, 605.3, 613.11

// DoesntUntap is "[the permanents of the Scope] don't untap during their controller's untap step" (502.3); "your untap step" for a permanent's own (Grim Monolith) is the same.
// It says nothing of another player's untap step, in which an effect may untap them (Seedborn Muse's ruling of 2004-10-04), nor of an effect that untaps them (701.26b).
// With InYourUntapStep it is "[they] don't untap during your untap step" (701.43a), the untap step of the player whose "you" the rule has, whoever controls them then,
// and so says nothing of any other.
type DoesntUntap struct{ InYourUntapStep bool }

func (DoesntUntap) isRulesMod() {}

// UntapsInOtherUntapSteps is "Untap [the permanents of the Scope] during each other player's untap step" (502.3), "other" than the controller of the rule's source.
type UntapsInOtherUntapSteps struct{}

func (UntapsInOtherUntapSteps) isRulesMod() {}

// ActivationCostEffect is "Activated abilities of [the Scope] cost {N} more (or less) to activate" (602.2b, 601.2f). It changes no mana ability's cost, which no card
// of the catalog can tell: Suppression Field's excludes them, and Training Grounds' reduces no cost below the one mana that is all a mana ability asks.
// TODO(#158): apply it to mana abilities, with the filter of the activations it covers ("unless they're mana abilities").
// A static ability's Scope says whose abilities, as the text indicates the permanents (611.3a); nil is every permanent's.
type ActivationCostEffect struct {
	CostChange
}

func (ActivationCostEffect) isRulesMod() {} // 602.2b, 601.2f, 613.11
