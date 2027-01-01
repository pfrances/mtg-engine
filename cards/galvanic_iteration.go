package cards

import "mtg-engine/model"

func galvanicIteration() *model.OracleCard {
	instantOrSorcery := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeInstant, model.CardTypeSorcery)}
	return model.Instant(face("Galvanic Iteration", model.CopiableValues{
		Own: model.CastRules{Permissions: []model.CastPermission{model.Flashback(model.Cost{Mana: cost(1, blue, red)})}},
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				castSoFar := ctx.SpellsCast(model.ObjectFilter{Controller: model.You(), Types: instantOrSorcery.Types})
				ctx.CreateDelayedTriggerThisTurn(model.WheneverThat(model.CastNth(model.You(), castSoFar+1, instantOrSorcery),
					model.DoThat(func(ctx model.Ctx, casts model.List[model.SpellCast]) {
						cast, _ := casts.First()
						ctx.CopySpellWithNewTargets(cast.Spell)
					})))
			})},
		},
	}))
}
