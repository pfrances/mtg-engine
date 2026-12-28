package cards

import "mtg-engine/model"

func bloodSportChampion() *model.OracleCard {
	return creatureCard(face("Blood-Sport Champion", model.CopiableValues{
		Keywords:      keywords(model.KeywordDeathtouch),
		OptionalCosts: []model.OptionalCost{model.Kicker(cost(2))},
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()).If(func(v model.View, _ model.List[model.EnteredZone]) bool {
				return v.Object(v.Source()).OptionalPaid.Kicked > 0
			}), model.Do(func(ctx model.Ctx) {
				others := ctx.Permanents(another(creatureYouControl()))
				ctx.Create(model.UntilEndOfTurn, model.Continuous{
					Objects: model.TheseObjects(others),
					Mods:    []model.Mod{model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordDeathtouch)}},
				})
			})).Paragraph(3),
		},
	}))
}
