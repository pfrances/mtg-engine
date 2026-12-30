package cards

import "mtg-engine/model"

func augurOfAutumn() *model.OracleCard {
	return creatureCard(face("Augur of Autumn", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.MayLookAtTopCard{Players: model.You()}}}}},
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.LandPermission{From: model.ZoneLibrary, Lands: model.AnyCard}}}}},
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CastPermission{
				From:   model.ZoneLibrary,
				Spells: func(v model.View, c model.Casting) bool { return c.Spell.Types.Has(model.CardTypeCreature) && coven(v) },
			}}}}},
		},
	}))
}

// coven reports whether "you control three or more creatures with different powers".
func coven(v model.View) bool {
	powers := map[int]bool{}
	for _, id := range v.Permanents(creatureYouControl()) {
		powers[v.Object(id).Power] = true
	}
	return len(powers) >= 3
}
