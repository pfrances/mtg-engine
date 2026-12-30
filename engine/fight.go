package engine

import (
	"mtg-engine/engine/internal/damage"
	"mtg-engine/model"
)

// Fight has the two creatures each deal damage equal to their power to the other, at once and not as combat damage (701.14a, 701.14d), and reports whether they fought:
// if either is no longer a creature on the battlefield, neither does (701.14b). One that fights itself deals itself twice its power (701.14c).
func (r *resolution) Fight(one, other model.ObjectID) bool {
	if r.over || !r.canFight(one) || !r.canFight(other) {
		return false
	}
	dealt := []model.ProposedDamage{r.fightDamage(one, other)}
	if one == other {
		dealt[0].Amount *= 2
	} else {
		dealt = append(dealt, r.fightDamage(other, one))
	}
	damage.Deal((*damagePort)(r.g), dealt)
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
