package cards

import "mtg-engine/model"

func nevinyrralsDisk() *model.OracleCard {
	all := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature, model.CardTypeEnchantment)}
	return model.Permanent(face("Nevinyrral's Disk", model.CopiableValues{
		Abilities: []model.Ability{
			model.EntersTapped(),
			model.ActivatedAbility{Cost: model.Cost{Mana: cost(1), Tap: true}, Effect: destroyAll(all)},
		},
	}))
}
