package cards

import (
	"slices"

	"mtg-engine/model"
)

func worldAtWar() *model.OracleCard {
	return model.Sorcery(face("World at War", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordRebound),
		Abilities: []model.Ability{
			model.SpellAbility{
				Effect: model.Do(func(ctx model.Ctx) {
					combat := ctx.AddPhasesAfterMain(2, model.PhaseCombat, model.PhasePostcombatMain)
					ctx.CreateDelayedTrigger(model.Whenever(model.BeginningOfCombatPhase(combat), model.Do(untapThoseThatAttacked)))
				}),
			},
		},
	}))
}

// untapThoseThatAttacked untaps all creatures that attacked this turn.
func untapThoseThatAttacked(ctx model.Ctx) {
	ctx.Untap(slices.DeleteFunc(ctx.Permanents(creature()), func(id model.ObjectID) bool { return !ctx.AttackedThisTurn(id) })...)
}
