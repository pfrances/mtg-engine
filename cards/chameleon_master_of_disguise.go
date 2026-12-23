package cards

import "mtg-engine/model"

func chameleonMasterOfDisguise() *model.OracleCard {
	const name = "Chameleon, Master of Disguise"
	return model.Permanent(face(name, model.CopiableValues{
		Abilities: []model.Ability{model.MayEnterAsCopy(
			"You may have Chameleon enter as a copy of a creature you control, except his name is Chameleon, Master of Disguise.",
			creatureYouControl(), func(v *model.CopiableValues) { v.Name = name }, // 707.9b
		)},
		Own: model.CastRules{Permissions: []model.CastPermission{model.Mayhem(model.Cost{Mana: cost(2, model.ColorBlue)})}},
	}))
}
