package cards

import "mtg-engine/model"

func villainousHideout() *model.OracleCard {
	return model.Permanent(face("Villainous Hideout", model.CopiableValues{
		Abilities: []model.Ability{
			model.AddsMana(one(model.ColorColorless)),
			model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindAnyColor, Terms: model.ManaTerms{Only: villainSpellsAndSources}},
			model.ActivatedAbility{
				Cost:         model.Cost{Mana: cost(3), Tap: true},
				SorcerySpeed: true,
				Effect:       model.On(model.TargetPermanent(youControl(villain())), func(ctx model.Ctx, targets []model.ObjectID) { ctx.Connive(1, targets...) }),
			},
		},
	}))
}

// villainSpellsAndSources is "Spend this mana only to cast a Villain spell or to activate an ability of a Villain source.".
func villainSpellsAndSources(v model.View, use model.ManaUse) bool {
	if use.Spell != nil {
		return use.Spell.Subtypes.Has(subtypeVillain)
	}
	return use.Source != 0 && v.Object(use.Source).Subtypes.Has(subtypeVillain)
}
