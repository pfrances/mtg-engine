package cards

import "mtg-engine/model"

// Creatures you control are artifacts in addition to their other types. The same is true for creature spells you control and creature cards you own that aren't on the battlefield.
// Whenever you cast an artifact spell, you lose 1 life and create a 2/2 black Necron Warrior artifact creature token.
// (Warhammer 40,000 Commander. The triggered ability is left out.)
func biotransference() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Biotransference", ManaCost: cost(2, black, black), Types: model.NewTypeSet(model.CardTypeEnchantment),
		Oracle: "Creatures you control are artifacts in addition to their other types. The same is true for creature spells you control and creature cards you own that aren't on the battlefield.\n" +
			"Whenever you cast an artifact spell, you lose 1 life and create a 2/2 black Necron Warrior artifact creature token.",
		Statics: model.Statics{Layered: []model.LayeredEffect{{
			Objects: func(v model.View, o model.Object) bool {
				if !o.Types.Has(model.CardTypeCreature) {
					return false
				}
				if o.Zone == model.ZoneBattlefield || o.Zone == model.ZoneStack {
					return o.Controller == v.You()
				}
				return o.Owner == v.You()
			},
			Mods: []model.Mod{model.AddTypes{Types: model.NewTypeSet(model.CardTypeArtifact)}},
		}}},
	})
}
