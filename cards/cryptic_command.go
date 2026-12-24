package cards

import "mtg-engine/model"

func crypticCommand() *model.OracleCard {
	return model.Instant(face("Cryptic Command", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Choose(2, 2,
				model.NewMode("Counter target spell.",
					model.On(model.TargetSpell(model.ObjectFilter{}), func(ctx model.Ctx, targets []model.ObjectID) { ctx.Counter(targets...) })),
				model.NewMode("Return target permanent to its owner's hand.",
					model.On(model.TargetPermanent(model.ObjectFilter{}), func(ctx model.Ctx, targets []model.ObjectID) { ctx.PutIntoHand(targets...) })),
				model.NewMode("Tap all creatures your opponents control.",
					model.Do(func(ctx model.Ctx) { ctx.Tap(ctx.Permanents(anOpponentControls(creature()))...) })),
				model.NewMode("Draw a card.", model.Do(func(ctx model.Ctx) { ctx.Draw(1, ctx.You()) })),
			)},
		},
	}))
}
