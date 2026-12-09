package cards

import "mtg-engine/model"

// ({B/P} can be paid with either {B} or 2 life.)
// Target creature gets -5/-5 until end of turn.
func dismember() *model.OracleCard {
	return model.Instant(face("Dismember", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{model.ModifyPT{PT: model.PT{Power: -5, Toughness: -5}}}})
			})},
		},
	}))
}
