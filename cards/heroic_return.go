package cards

import (
	"slices"

	"mtg-engine/model"
)

func heroicReturn() *model.OracleCard {
	return model.Instant(face("Heroic Return", model.CopiableValues{
		Cast: model.CostsLessIf(2, func(v model.View, _ model.AnnouncedCasting) bool { return attackingYou(v) }),
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetCardIn(model.ZoneGraveyard, youOwn(creature())), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.PutOntoBattlefield(model.Entering{AlsoIf: heroCounters(2)}, targets...)
			})},
		},
	}))
}

// attackingYou reports whether a creature is attacking you.
func attackingYou(v model.View) bool {
	return slices.ContainsFunc(v.Permanents(creature()), func(id model.ObjectID) bool {
		p, ok := v.PlayerAttackedBy(id)
		return ok && p == v.You()
	})
}

// heroCounters is "If a Hero enters this way, it enters with [n] additional +1/+1 counters on it.".
func heroCounters(n int) model.CountersIf {
	return model.CountersIf{Is: model.ObjectFilter{Subtypes: model.ListOf("Hero")}, Counters: model.CountersOf(model.CounterKindPlusOnePlusOne, n)}
}
