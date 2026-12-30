package cards

import "mtg-engine/model"

func soulGuideLantern() *model.OracleCard {
	return model.Permanent(face("Soul-Guide Lantern", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.On(model.TargetCardIn(model.ZoneGraveyard, model.ObjectFilter{}),
				func(ctx model.Ctx, cards []model.ObjectID) { ctx.Exile(cards...) })).Paragraph(1),
			model.ActivatedAbility{
				Cost: model.Cost{Tap: true, SacrificeSelf: true},
				Effect: model.Do(func(ctx model.Ctx) {
					var cards []model.ObjectID
					for _, p := range ctx.Opponents() {
						cards = append(cards, ctx.Graveyard(p, model.ObjectFilter{})...)
					}
					ctx.Exile(cards...)
				}),
			},
			model.ActivatedAbility{Cost: model.Cost{Mana: cost(1), Tap: true, SacrificeSelf: true}, Effect: model.Do(drawACard)},
		},
	}))
}
