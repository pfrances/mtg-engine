package cards

import "mtg-engine/model"

// Lands you control have "{T}: Add one mana of any color."
// {T}: Add one mana of any color.
func chromaticLantern() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Chromatic Lantern", ManaCost: model.ManaCost{Generic: 3}, Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: model.AbilitiesOf(
			model.Continuously(youControl(land()), model.Has(model.ManaAbility{})),
			model.ManaAbility{},
		),
	})
}
