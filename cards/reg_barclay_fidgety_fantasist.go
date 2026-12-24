package cards

import "mtg-engine/model"

func regBarclayFidgetyFantasist() *model.OracleCard {
	// illusion is "except it isn't legendary, it's an Illusion artifact in addition to its other types, and it has haste" (707.9a, 707.9b).
	illusion := func(v *model.CopiableValues) {
		nonlegendaryArtifact(v, "Illusion")
		v.Keywords |= keywords(model.KeywordHaste)
	}
	return creatureCard(face("Reg Barclay, Fidgety Fantasist", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.DrawsNthCard(model.You(), 2), model.On(model.TargetPermanent(another(creatureYouControl())), func(ctx model.Ctx, targets []model.ObjectID) {
				for _, target := range targets {
					tokens := ctx.CreateTokenCopies(target, illusion)
					ctx.CreateDelayedTrigger(model.Whenever(model.BeginningOf(model.APlayer(), model.StepEnd), model.Do(func(ctx model.Ctx) { ctx.Exile(tokens...) })))
				}
			})).Paragraph(1),
		},
	}))
}
