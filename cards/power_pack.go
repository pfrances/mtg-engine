package cards

import "mtg-engine/model"

func powerPack() *model.OracleCard {
	instantOrSorcery := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeInstant, model.CardTypeSorcery)}
	return creatureCard(face("Power Pack", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying, model.KeywordVigilance, model.KeywordTrample, model.KeywordHaste),
		Abilities: []model.Ability{
			model.Whenever(model.DealCombatDamage(model.This(), model.APlayer()),
				model.On(model.AtRandom(model.TargetCardIn(model.ZoneGraveyard, youOwn(instantOrSorcery))), func(ctx model.Ctx, targets []model.ObjectID) {
					for _, exiled := range model.Became(ctx.Exile(targets...)) {
						ctx.CreateDelayedTrigger(model.Whenever(model.BeginningOf(model.You(), model.StepUpkeep), model.Do(func(ctx model.Ctx) {
							ctx.MayCastWithoutPayingExilingInstead(exiled)
						})))
					}
				})).Paragraph(2),
		},
	}))
}
