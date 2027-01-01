package cards

import "mtg-engine/model"

func lokisScepter() *model.OracleCard {
	return model.Permanent(face("Loki's Scepter", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{
					model.GainControl{}, model.AddSubtypes{Subtypes: model.ListOf("Villain")}, model.AddKeywords{Keywords: keywords(model.KeywordHaste)},
				}})
				ctx.Untap(targets...)
			})).Paragraph(1),
			model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindAnyColor},
		},
	}))
}
