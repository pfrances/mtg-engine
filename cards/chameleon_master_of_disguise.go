package cards

import "mtg-engine/model"

// You may have Chameleon enter as a copy of a creature you control, except his name is Chameleon, Master of Disguise.
// Mayhem {2}{U} (You may cast this card from your graveyard for {2}{U} if you discarded it this turn. Timing rules still apply.)
func chameleonMasterOfDisguise() *model.OracleCard {
	const name = "Chameleon, Master of Disguise"
	return model.PartlyWired(model.Permanent(face(name, model.CopiableValues{
		Abilities: []model.Ability{model.MayEnterAsCopy(
			"You may have Chameleon enter as a copy of a creature you control, except his name is Chameleon, Master of Disguise.",
			creatureYouControl(), func(v *model.CopiableValues) { v.Name = name }, // 707.9b
		)},
	})), "mayhem (702.188): the engine has no discarding, nor a permission for the turn a card was discarded")
}
