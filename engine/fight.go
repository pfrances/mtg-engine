package engine

import (
	"mtg-engine/engine/internal/damage"
	"mtg-engine/model"
)

// Fight has the two creatures each deal damage equal to their power to the other, at once and not as combat damage (701.14a, 701.14d), and reports whether they fought:
// if either is no longer a creature on the battlefield, neither does (701.14b). One that fights itself deals itself twice its power (701.14c).
func (r *resolution) Fight(one, other model.ObjectID) bool {
	return r.fight([]model.Fighters{{One: one, Other: other}})
}

// FightEach has the two creatures of each pair fight, every fight at once (608.2f).
func (r *resolution) FightEach(pairs ...model.Fighters) { r.fight(pairs) }

// fight deals the damage of the pairs that fight in one event, and reports whether any did.
func (r *resolution) fight(pairs []model.Fighters) bool {
	if r.over {
		return false
	}
	var dealt []model.ProposedDamage
	for _, p := range pairs {
		if !r.canFight(p.One) || !r.canFight(p.Other) {
			continue
		}
		if p.One == p.Other {
			twice := r.fightDamage(p.One, p.One)
			twice.Amount *= 2
			dealt = append(dealt, twice)
			continue
		}
		dealt = append(dealt, r.fightDamage(p.One, p.Other), r.fightDamage(p.Other, p.One))
	}
	if len(dealt) == 0 {
		return false
	}
	damage.Deal(&r.g.world, (*asks)(r.g), dealt)
	return true
}

// canFight reports whether the object is a creature on the battlefield (701.14b).
func (r *resolution) canFight(id model.ObjectID) bool {
	return r.g.world.Objects.Permanent(id) != nil && r.g.characteristics(id).Types.Has(model.CardTypeCreature)
}

// fightDamage is the damage the fighting creature deals the one it fights.
func (r *resolution) fightDamage(source, to model.ObjectID) model.ProposedDamage {
	return model.ProposedDamage{Source: source, Amount: r.g.characteristics(source).Power, To: model.RecipientObject(to)}
}
