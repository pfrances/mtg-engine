package cards

import "mtg-engine/model"

func cleansingNova() *model.OracleCard {
	return model.Sorcery(face("Cleansing Nova", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.ChooseOne(
				model.NewMode("Destroy all creatures.", destroyAll(creature())),
				model.NewMode("Destroy all artifacts and enchantments.", destroyAll(artifactOrEnchantment())),
			)},
		},
	}))
}
