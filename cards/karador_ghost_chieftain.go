package cards

import "mtg-engine/model"

func karadorGhostChieftain() *model.OracleCard {
	return model.Permanent(face("Karador, Ghost Chieftain", model.CopiableValues{
		Cast: func(v model.View, _ model.AnnouncedCasting, cost model.Cost) model.Cost {
			return cost.Less(model.Generic(len(v.Graveyard(v.You(), creature()))))
		},
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CastPermission{
				From: model.ZoneGraveyard, PerTurn: 1, OnYourTurn: true,
				Spells: func(_ model.View, c model.Casting) bool { return c.Spell.Types.Has(model.CardTypeCreature) },
			}}}}},
		},
	}))
}
