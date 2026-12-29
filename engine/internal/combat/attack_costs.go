package combat

import (
	"fmt"
	"slices"

	"mtg-engine/model"
)

// The costs to attack (508.1g-j, 118.12a). "Creatures can't attack you unless their controller pays {2} for each creature they control that's attacking you" is a restriction
// that paying disobeys nothing of (508.1c): a creature it covers may be declared, and the declaration is then paid for. A requirement never asks for that payment (508.1d).
// TODO(#462): optional costs to attack (508.1g).

// attackPaying is how the cost of a declaration of attackers is paid (508.1i-j).
type attackPaying interface {
	// PayAttackCost has player p pay the cost, or returns why they don't, with the mana abilities they activated for it reversed if they can be (734.1).
	PayAttackCost(p model.PlayerID, cost model.ManaCost) error
}

// triggerForgetting is how a reversed declaration forgets what triggered from tapping and untapping its attackers (734.1).
type triggerForgetting interface {
	WaitingTriggers() int // how many triggered abilities wait to be put on the stack
	ForgetTriggersBetween(from, to int)
}

// tappingAndPaying is what tapping the attackers of a declaration and paying for it asks (508.1f-j).
type tappingAndPaying interface {
	characteristics
	board
	tapping
	events
	attackPaying
	triggerForgetting
}

// costOf returns what the attack asks its attacker's controller to pay: the mana of each cost in force that covers the attacker and is about the player attacked (508.1h),
// none for an attack on a planeswalker, which isn't an attack on its controller.
func (in *combatRules) costOf(attacker model.Object, attack model.Attack) model.ManaCost {
	var total model.ManaCost
	for i := range in.attackCosts {
		if r := &in.attackCosts[i]; attack.Planeswalker == 0 && attack.Defender == r.View.You() && r.Covers(attacker) {
			total = total.Plus(r.Mod.Mana)
		}
	}
	return total
}

// totalCost returns what the attacks ask their controller to pay, the total of what each does (508.1h).
func (in *combatRules) totalCost(g board, attacks []model.Attack) model.ManaCost {
	var total model.ManaCost
	if len(in.attackCosts) == 0 {
		return total // without reading the attackers
	}
	for _, a := range attacks {
		total = total.Plus(in.costOf(g.Object(a.Attacker), a))
	}
	return total
}

// payAttacks has player p pay what their declaration of attacks asks, if anything (508.1h-j). The total is locked in once determined (508.1h).
func (c *Combat) payAttacks(g interface {
	board
	attackPaying
}, in *combatRules, p model.PlayerID, attacks []model.Attack) error {
	total := in.totalCost(g, attacks)
	if total == (model.ManaCost{}) {
		return nil
	}
	if err := g.PayAttackCost(p, total); err != nil {
		return fmt.Errorf("paying to attack: %w", err)
	}
	return nil
}

// tapAndPay taps the attackers and has player p pay what attacking with them costs (508.1f, 508.1h-j). A declaration that isn't paid for is reversed, and nothing triggers
// from the attackers having been tapped or untapped (508.1, 734.1); what the mana abilities that can't be reversed triggered stays.
func (c *Combat) tapAndPay(g tappingAndPaying, in *combatRules, p model.PlayerID, attacks []model.Attack) error {
	before := g.WaitingTriggers()
	c.setTapped(g, attacks, true) // 508.1f
	tapped := g.WaitingTriggers()
	err := c.payAttacks(g, in, p, attacks)
	if err != nil {
		paid := g.WaitingTriggers()
		c.setTapped(g, attacks, false)
		g.ForgetTriggersBetween(paid, g.WaitingTriggers())
		g.ForgetTriggersBetween(before, tapped)
	}
	return err
}

// AttackCost returns what the active player has to pay to declare the attacks; see engine.Game.AttackCost.
func (c *Combat) AttackCost(g interface {
	declarationChecks
	turnUnderWay
}, attacks []model.Attack) model.ManaCost {
	in := c.rulesInForce(g)
	own := slices.DeleteFunc(slices.Clone(attacks), func(a model.Attack) bool { return !g.Controls(g.Active(), a.Attacker) })
	return in.totalCost(g, own)
}
