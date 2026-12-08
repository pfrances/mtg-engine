package cards

import "mtg-engine/model"

// Choose one —
// • Target creature gains first strike until end of turn.
// • Target player gains 2 life.
// • Destroy target Aura.
func hopeCharm() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name: "Hope Charm", ManaCost: cost(0, white),
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.ChooseOne(
				model.NewMode("Target creature gains first strike until end of turn.",
					model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) {
						ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordFirstStrike)}}})
					})),
				model.NewMode("Target player gains 2 life.",
					model.On(model.TargetAPlayer(nil), func(ctx model.Ctx, players []model.PlayerID) { ctx.GainLife(2, players...) })),
				model.NewMode("Destroy target Aura.",
					model.On(model.TargetPermanent(model.ObjectFilter{Subtypes: model.ListOf(model.SubtypeAura)}), func(ctx model.Ctx, targets []model.ObjectID) {
						ctx.Destroy(targets...)
					})),
			)},
		},
	})
}
