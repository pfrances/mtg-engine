package cards

import "mtg-engine/model"

// Gain control of target creature until end of turn. Untap that creature. It gains haste until end of turn. (It can attack and {T} this turn.)
func actOfTreason() *model.OracleCard {
	return model.Sorcery(model.CopiableValues{
		Name: "Act of Treason", ManaCost: cost(2, red),
		Oracle: "Gain control of target creature until end of turn. Untap that creature. It gains haste until end of turn. (It can attack and {T} this turn.)",
	}, model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) {
		ctx.GainControl(model.UntilEndOfTurn, targets...)
		ctx.Untap(targets...)
		ctx.Pump(0, 0, model.NewKeywordSet(model.KeywordHaste), targets...)
	}))
}
