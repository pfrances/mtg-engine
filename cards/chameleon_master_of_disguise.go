package cards

import "mtg-engine/model"

// You may have Chameleon enter as a copy of a creature you control, except his name is Chameleon, Master of Disguise.
// Mayhem {2}{U} (You may cast this card from your graveyard for {2}{U} if you discarded it this turn. Timing rules still apply.)
// TODO: mayhem, which the engine can't cast (no discarding, no permission for the turn a card was discarded).
func chameleonMasterOfDisguise() *model.OracleCard {
	const name = "Chameleon, Master of Disguise"
	return model.Permanent(face(name, model.CopiableValues{
		Abilities: []model.Ability{model.MayEnterAsCopy(
			"You may have Chameleon enter as a copy of a creature you control, except his name is Chameleon, Master of Disguise.",
			creatureYouControl(), func(v *model.CopiableValues) { v.Name = name }, // 707.9b
		)},
	}))
}
