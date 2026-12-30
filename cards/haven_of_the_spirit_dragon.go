package cards

import "mtg-engine/model"

func havenOfTheSpiritDragon() *model.OracleCard {
	anyColor := model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindAnyColor, Terms: model.ManaTerms{Only: dragonCreatureSpells}}
	// "Dragon creature card or Ugin planeswalker card"
	dragonOrUgin := where(model.ObjectFilter{}, func(_ model.View, o model.Object) bool {
		return o.Types.Has(model.CardTypeCreature) && o.Subtypes.Has(subtypeDragon) || o.Types.Has(model.CardTypePlaneswalker) && o.Subtypes.Has("Ugin")
	})
	return model.Permanent(face("Haven of the Spirit Dragon", model.CopiableValues{
		Abilities: []model.Ability{
			model.AddsMana(one(model.ColorColorless)),
			anyColor,
			model.ActivatedAbility{
				Cost: model.Cost{Mana: cost(2), Tap: true, SacrificeSelf: true},
				Effect: model.On(model.TargetCardIn(model.ZoneGraveyard, youOwn(dragonOrUgin)), func(ctx model.Ctx, cards []model.ObjectID) {
					ctx.ReturnToHand(cards...)
				}),
			},
		},
	}))
}

func dragonCreatureSpells(_ model.View, use model.ManaUse) bool {
	return use.Spell != nil && use.Spell.Types.Has(model.CardTypeCreature) && use.Spell.Subtypes.Has(subtypeDragon)
}
