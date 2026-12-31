package paying

import "math"

// allowance is what activating mana abilities for a cost may still use up.
type allowance struct {
	life int // the life their costs may pay (119.4)
	// spare is what their damage and the life their costs pay may take, together, for the life the cost has the player pay to stay payable (119.4, 601.2h);
	// math.MaxInt if it has them pay none.
	spare    int
	shielded int // how much of the shields around the player the damage of the ways taken uses up (615.7)
}

// dealt returns how much of the damage of the way of activating would be dealt, and how much the shields left would prevent (615.6, 615.7).
func (a allowance) dealt(o manaOption) (dealt, prevented int) {
	prevented = max(min(o.damage, o.shield-a.shielded), 0)
	return o.damage - prevented, prevented
}

// allowing returns the allowance of a player who can pay that much life (119.4), for a cost that has them pay none.
func allowing(life int) allowance {
	return allowance{life: life, spare: math.MaxInt}
}

// keeping returns the allowance with the life the cost has the player pay kept for it.
func (a allowance) keeping(due int) allowance {
	if due > 0 && a.life != math.MaxInt {
		a.life -= due
		a.spare = a.life
	}
	return a
}

// take returns the allowance left by the way of activating a mana ability, and whether the way is within it.
// Damage is no cost: a way that deals more than the life left is within an allowance that keeps none.
func (a allowance) take(o manaOption) (allowance, bool) {
	dealt, prevented := a.dealt(o)
	taken := o.life + dealt
	if o.life > 0 && o.life > a.life || taken > 0 && taken > a.spare {
		return a, false
	}
	a.life -= o.life
	a.shielded += prevented
	if a.spare != math.MaxInt {
		a.spare -= taken
	}
	return a, true
}

// activate is [allowance.take] for the way activated before any other still to come: with no life kept, its damage leaves them less life to pay (119.4).
func (a allowance) activate(o manaOption) (allowance, bool) {
	dealt, _ := a.dealt(o)
	left, within := a.take(o)
	if left.spare == math.MaxInt && left.life != math.MaxInt {
		left.life = max(left.life-dealt, 0)
	}
	return left, within
}

// bounds reports whether the way of activating takes of the allowance what it has a limited amount of, besides the life its cost asks.
func (a allowance) bounds(o manaOption) bool { return o.damage > 0 && a.spare != math.MaxInt }
