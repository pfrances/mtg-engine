package cards

import "mtg-engine/model"

// vibraniumToken is the Vibranium token: a colorless Vibranium artifact token with indestructible and "{T}: Add {C}. This mana can't be spent to cast a nonartifact spell.".
// A card creates one with createTappedVibranium.
func vibraniumToken() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Vibranium Token", Types: model.NewTypeSet(model.CardTypeArtifact), Subtypes: model.ListOf("Vibranium"),
		Keywords: keywords(model.KeywordIndestructible),
		Abilities: []model.Ability{
			model.ManaAbility{
				Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindFixed, Mana: model.Mana{model.ColorColorless: 1},
				Terms: model.ManaTerms{Only: anythingButNonartifactSpells},
			},
		},
	})
}

// createTappedVibranium is "create a tapped Vibranium token".
func createTappedVibranium(ctx model.Ctx) {
	ctx.CreateTokensAs(model.Entering{Tapped: true}, vibraniumToken(), 1)
}

// anythingButNonartifactSpells is "This mana can't be spent to cast a nonartifact spell.".
func anythingButNonartifactSpells(_ model.View, use model.ManaUse) bool {
	return use.Spell == nil || use.Spell.Types.Has(model.CardTypeArtifact)
}
