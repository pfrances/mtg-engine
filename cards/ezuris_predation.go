package cards

import "mtg-engine/model"

func ezurisPredation() *model.OracleCard {
	return model.Sorcery(face("Ezuri's Predation", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				theirs := ctx.Permanents(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.AnOpponent()})
				beasts := ctx.CreateTokens(phyrexianBeastToken(), len(theirs))
				// The tokens fight a different creature each, all at once (608.2f); those a replacement effect adds beyond them fight none.
				fighters := make([]model.Fighters, min(len(beasts), len(theirs)))
				for i := range fighters {
					fighters[i] = model.Fighters{One: beasts[i], Other: theirs[i]}
				}
				ctx.FightEach(fighters...)
			})},
		},
	}))
}

func phyrexianBeastToken() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Phyrexian Beast Token", Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(phyrexian, "Beast"), Power: 4, Toughness: 4,
		ColorIndicator: model.NewColors(model.ColorGreen),
	})
}
