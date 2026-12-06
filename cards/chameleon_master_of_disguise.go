package cards

import "mtg-engine/model"

// Chameleon, Master of Disguise {3}{U} (Legendary Creature — Human Shapeshifter Villain, 2/3):
// You may have Chameleon enter as a copy of a creature you control, except his name is Chameleon, Master of Disguise.
// Mayhem {2}{U} (You may cast this card from your graveyard for {2}{U} if you discarded it this turn. Timing rules still apply.)
// TODO: mayhem, which the engine can't cast (no discarding, no permission for the turn a card was discarded).
func chameleonMasterOfDisguise() *model.OracleCard {
	const name = "Chameleon, Master of Disguise"
	return model.Permanent(model.CopiableValues{
		Name: name, ManaCost: mana(3, model.ColorBlue), Supertypes: model.NewSupertypeSet(model.SupertypeLegendary),
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(human, "Shapeshifter", "Villain"), Power: 2, Toughness: 3,
		Replacements: []model.Replacement{model.MayEnterAsCopy(
			"You may have Chameleon enter as a copy of a creature you control, except his name is Chameleon, Master of Disguise.",
			creatureYouControl(), func(v *model.CopiableValues) { v.Name = name }, // 707.9b
		)},
	})
}
