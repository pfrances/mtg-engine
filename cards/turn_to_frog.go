package cards

import "mtg-engine/model"

// Until end of turn, target creature loses all abilities and becomes a blue Frog with base power and toughness 1/1.
// (Ravnica: Clue Edition. The color is left out: the engine has no effect that changes color, 105.3.)
func turnToFrog() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name: "Turn to Frog", ManaCost: cost(1, blue),
		Oracle: "Until end of turn, target creature loses all abilities and becomes a blue Frog with base power and toughness 1/1.",
	}, model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) {
		ctx.Become([]model.Mod{
			model.SetTypes{Types: model.TypeLine{Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Frog")}},
			model.LoseAll{},
			model.SetPT{PT: model.Fixed(model.PT{Power: 1, Toughness: 1})},
		}, model.UntilEndOfTurn, targets...)
	}))
}
