package cards

import "mtg-engine/model"

// "You may look at the top card of your library any time" (401.5) has nothing to play: a chooser reads every library of the game it is given.
// TODO(#113): have the permission show the card to its "you" alone, once a player sees only what they may.
func augurOfAutumn() *model.OracleCard {
	return creatureCard(face("Augur of Autumn", model.CopiableValues{
		Abilities: []model.Ability{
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
