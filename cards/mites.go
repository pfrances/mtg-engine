package cards

import "mtg-engine/model"

// phyrexianMiteToken is a "1/1 colorless Phyrexian Mite artifact creature token with toxic 1 and "This token can't block."".
func phyrexianMiteToken() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Phyrexian Mite Token", Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature), Subtypes: model.ListOf(phyrexian, "Mite"),
		Power: 1, Toughness: 1,
		Abilities: []model.Ability{model.Toxic(1), cantBlock()},
	})
}
