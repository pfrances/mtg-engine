package cards

import "mtg-engine/model"

// Choose one —
// • Target creature gains first strike until end of turn.
// • Target player gains 2 life.
// • Destroy target Aura.
func hopeCharm() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name: "Hope Charm", ManaCost: cost(0, white),
	}, model.ChooseOne(
		model.NewMode("Target creature gains first strike until end of turn.",
			model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Pump(0, 0, model.NewKeywordSet(model.KeywordFirstStrike), targets...)
			})),
		model.NewMode("Target player gains 2 life.",
			model.On(model.TargetAPlayer(nil), func(ctx model.Ctx, players []model.PlayerID) { ctx.GainLife(2, players...) })),
		model.NewMode("Destroy target Aura.",
			model.On(model.TargetPermanent(model.ObjectFilter{Subtypes: model.ListOf(model.SubtypeAura)}), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Destroy(targets...)
			})),
	))
}
