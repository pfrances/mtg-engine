package cards

import "mtg-engine/model"

func openTheVaults() *model.OracleCard {
	artifactOrEnchantment := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeEnchantment)}
	return model.Sorcery(face("Open the Vaults", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				var cards []model.ObjectID
				for _, p := range ctx.Players() {
					cards = append(cards, ctx.Graveyard(p, artifactOrEnchantment)...)
				}
				ctx.PutOntoBattlefield(model.Entering{Under: model.OwnersControl{}}, cards...) // an Aura with nothing to enchant stays in its graveyard (303.4g)
			})},
		},
	}))
}
