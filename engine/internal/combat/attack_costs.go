package combat

import (
	"fmt"
	"slices"

	"mtg-engine/engine/internal/world"
	"mtg-engine/model"
)

// The costs to attack (508.1g-j, 118.12a). "Creatures can't attack you unless their controller pays {2} for each creature they control that's attacking you" is a restriction
// that paying disobeys nothing of (508.1c): a creature it covers may be declared, and the declaration is then paid for. A requirement never asks for that payment (508.1d).
// TODO(#462): optional costs to attack (508.1g).

// costOf returns what the attack asks its attacker's controller to pay: the mana of each cost in force that covers the attacker and is about what is attacked (508.1h),
// the controller of the cost's source or, unless it is about the player alone ([model.CantAttackYouUnlessPaid.OnlyPlayer]), one of their planeswalkers.
func (in *combatRules) costOf(attacker model.Object, attack model.Attack) model.ManaCost {
	var total model.ManaCost
	for i := range in.attackCosts {
		if r := &in.attackCosts[i]; (model.CantAttackYou{OnlyPlayer: r.Mod.OnlyPlayer}).Forbids(r.View, attack) && r.Covers(attacker) {
			total = total.Plus(r.Mod.Mana)
		}
	}
	return total
}

// totalCost returns what the attacks ask their controller to pay, the total of what each does (508.1h).
func (in *combatRules) totalCost(w *world.State, attacks []model.Attack) model.ManaCost {
	var total model.ManaCost
	if len(in.attackCosts) == 0 {
		return total // without reading the attackers
	}
	for _, a := range attacks {
		total = total.Plus(in.costOf(w.Object(a.Attacker), a))
	}
	return total
}

// payAttacks has player p pay what their declaration of attacks asks, if anything (508.1h-j). The total is locked in once determined (508.1h),
// with the rules in force then, the attackers tapped (508.1f): a static ability's condition may read that (611.3a).
func (c *Combat) payAttacks(w *world.State, g Asks, p model.PlayerID, attacks []model.Attack) error {
	in := rulesInForce(w)
	total := in.totalCost(w, attacks)
	if total == (model.ManaCost{}) {
		return nil
	}
	if err := g.PayDeclarationCost(p, total); err != nil {
		return fmt.Errorf("paying to attack: %w", err)
	}
	return nil
}

// tapAndPay taps the attackers and has player p pay what attacking with them costs (508.1f, 508.1h-j). A declaration that isn't paid for is reversed, and nothing triggers
// from the attackers having been tapped or untapped, which the game's observer isn't told of either (508.1, 734.1);
// what the mana abilities that can't be reversed triggered stays, as what happened of them.
func (c *Combat) tapAndPay(w *world.State, g Asks, p model.PlayerID, attacks []model.Attack) error {
	before, held := g.WaitingTriggers(), g.HeldEvents()
	c.setTapped(w, g, attacks, true) // 508.1f
	tapped, heldTapped := g.WaitingTriggers(), g.HeldEvents()
	err := c.payAttacks(w, g, p, attacks)
	if err != nil {
		paid, heldPaid := g.WaitingTriggers(), g.HeldEvents()
		c.setTapped(w, g, attacks, false)
		g.ForgetTriggersBetween(paid, g.WaitingTriggers())
		g.ForgetTriggersBetween(before, tapped)
		g.ForgetHeldEvents(heldPaid, g.HeldEvents()) // the later ones first, as forgetting moves them
		g.ForgetHeldEvents(held, heldTapped)
	}
	return err
}

// AttackCost returns what the active player has to pay to declare the attacks; see engine.Game.AttackCost.
func (c *Combat) AttackCost(w *world.State, g Asks, attacks []model.Attack) model.ManaCost {
	in := rulesInForce(w)
	own := slices.DeleteFunc(slices.Clone(attacks), func(a model.Attack) bool { return !g.Controls(w.Turn.Active(), a.Attacker) })
	return in.totalCost(w, own)
}
