package cards

import "mtg-engine/model"

// Until end of turn, target creature loses all abilities and becomes a blue Frog with base power and toughness 1/1.
// (Ravnica: Clue Edition.)
// TODO(#136): the color, which the engine has no effect to change (105.3, 613.1e).
func turnToFrog() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name: "Turn to Frog", ManaCost: cost(1, blue),
		Oracle: "Until end of turn, target creature loses all abilities and becomes a blue Frog with base power and toughness 1/1.",
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{
					model.SetCreatureTypes{Types: model.ListOf("Frog")},
					model.LoseAll{},
					model.SetPT{PT: model.Fixed(model.PT{Power: 1, Toughness: 1})},
				}})
			})},
		},
	})
}
