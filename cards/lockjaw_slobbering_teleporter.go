package cards

import "mtg-engine/model"

func lockjawSlobberingTeleporter() *model.OracleCard {
	teleport := model.On(model.UpTo(1, model.TargetPermanent(another(creatureYouControl()))), func(ctx model.Ctx, targets []model.ObjectID) {
		ids := append([]model.ObjectID{ctx.Source()}, targets...)
		ctx.Create(model.UntilEndOfTurn, model.Continuous{Rules: []model.ScopedRulesMod{{Scope: model.TheseObjects(ids), Mod: model.CantBeBlocked{}}}})
	})
	return creatureCard(face("Lockjaw, Slobbering Teleporter", model.CopiableValues{
		Keywords: keywords(model.KeywordVigilance),
		Abilities: []model.Ability{
			model.Whenever(model.BeginningOf(model.You(), model.StepBeginningOfCombat).If(youveCastANoncreatureSpell[model.StepBegan]),
				model.Reflexive(func(trigger func(model.Ctx)) model.Effect {
					return model.Do(func(ctx model.Ctx) {
						if len(ctx.Permanents(this())) > 0 { // one that left can't be given the counter
							ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, ctx.Source())
							trigger(ctx)
						}
					})
				}, "when you do", teleport)).Paragraph(2),
		},
	}))
}
