package combat

import (
	"fmt"
	"slices"

	"mtg-engine/model"
)

// The requirements to attack (508.1d). No restriction the engine knows is about the declaration as a whole, so what a creature does changes nothing of what another may:
// the maximum number of requirements that could be obeyed is that of each creature's best attack that asks for no payment, which no requirement makes a player pay,
// and a declaration is checked creature by creature.
// TODO(#462): restrictions on the whole declaration ("can't attack alone"), with which that maximum is one of the declaration.

// attackingChecks is what listing the attacks of the active player and counting what they obey asks.
type attackingChecks interface {
	declarationChecks
	seats
}

// checkRequirements returns why player p's declaration of attacks, each legal alone, obeys fewer requirements than it could without paying a cost, if it does (508.1d).
func (c *Combat) checkRequirements(g attackingChecks, in *combatRules, p model.PlayerID, attacks []model.Attack) error {
	if len(in.requirements) == 0 && len(in.goads) == 0 {
		return nil
	}
	targets := c.attackTargets(g, p)
	for _, id := range g.ControlledBy(p) {
		if !c.canAttack(g, in, id) {
			continue
		}
		creature := g.Object(id)
		obeyed := 0
		if i := slices.IndexFunc(attacks, func(a model.Attack) bool { return a.Attacker == id }); i >= 0 {
			obeyed = in.obeyed(creature, recipientOf(attacks[i]))
		}
		if obeyed < c.mostObeyed(in, creature, targets) {
			return fmt.Errorf("declaring %s otherwise than it is required: %w", g.Name(id), ErrUnobeyedRequirement) // 508.1d
		}
	}
	return nil
}

// AttackOptions returns the attacks player p may declare while the game waits on them to declare attackers (508.1); see engine.Game.AttackOptions.
func (c *Combat) AttackOptions(g interface {
	attackingChecks
	turnUnderWay
	status
}, p model.PlayerID) []model.Attack {
	if q, ok := c.DeclaringPlayer(g); !ok || q != p || g.Step() != model.StepDeclareAttackers {
		return nil
	}
	in := c.rulesInForce(g)
	targets := c.attackTargets(g, p)
	var attacks []model.Attack
	for _, id := range g.ControlledBy(p) {
		if !c.canAttack(g, &in, id) {
			continue
		}
		creature := g.Object(id)
		most := c.mostObeyed(&in, creature, targets)
		for _, t := range targets {
			if in.mayAttackPlayer(creature, t) && in.obeyed(creature, recipientOf(t)) >= most {
				t.Attacker = id
				attacks = append(attacks, t)
			}
		}
	}
	return attacks
}

// MustAttack reports whether a legal declaration of the active player has to declare the permanent as an attacker; see engine.Game.MustAttack.
func (c *Combat) MustAttack(g interface {
	attackingChecks
	turnUnderWay
}, id model.ObjectID) bool {
	p := g.Active()
	if !g.Controls(p, id) {
		return false
	}
	in := c.rulesInForce(g)
	return c.canAttack(g, &in, id) && c.mostObeyed(&in, g.Object(id), c.attackTargets(g, p)) > 0
}

// attackTargets returns the attacks a creature of player p could make, their Attacker unset: on each other player still in the game, in turn order, then on each planeswalker that player controls
// (506.2, 508.1b).
func (c *Combat) attackTargets(g interface {
	board
	seats
}, p model.PlayerID) []model.Attack {
	var targets []model.Attack
	for i := model.PlayerID(1); i < g.Count(); i++ {
		q := (p + i) % g.Count()
		if !g.InGame(q) {
			continue
		}
		targets = append(targets, model.Attack{Defender: q})
		for _, id := range g.ControlledBy(q) {
			if c.isPlaneswalkerOf(g, q, id) {
				targets = append(targets, model.Attack{Defender: q, Planeswalker: id})
			}
		}
	}
	return targets
}

// mostObeyed returns the greatest number of requirements one of the attacks on the targets obeys for the creature, among those no restriction keeps it from making
// and that ask for no payment (508.1d). The creature is able to attack.
func (c *Combat) mostObeyed(in *combatRules, attacker model.Object, targets []model.Attack) int {
	most := 0
	for _, t := range targets {
		if n := in.obeyed(attacker, recipientOf(t)); n > most && in.mayAttackPlayer(attacker, t) && in.costOf(attacker, t) == (model.ManaCost{}) {
			most = n
		}
	}
	return most
}
