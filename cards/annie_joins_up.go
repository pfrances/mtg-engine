package cards

import "mtg-engine/model"

func annieJoinsUp() *model.OracleCard {
	legendaryCreature := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Supertypes: model.NewSupertypeSet(model.SupertypeLegendary)}
	return model.Permanent(face("Annie Joins Up", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.On(model.TargetPermanent(anOpponentControls(creatureOrPlaneswalker())),
				func(ctx model.Ctx, targets []model.ObjectID) {
					for _, id := range targets {
						ctx.Damage(ctx.Source(), 5, model.RecipientObject(id))
					}
				})).Paragraph(1),
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{
				{Scope: model.Matching{Filter: youControl(legendaryCreature)}, Mod: model.AdditionalTriggerOfAny{}},
			}}},
		},
	}))
}
