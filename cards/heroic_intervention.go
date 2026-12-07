package cards

import "mtg-engine/model"

// Permanents you control gain hexproof and indestructible until end of turn.
func heroicIntervention() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name: "Heroic Intervention", ManaCost: cost(1, green),
		Oracle: "Permanents you control gain hexproof and indestructible until end of turn.",
	}, model.Do(func(ctx model.Ctx) {
		ctx.Pump(0, 0, model.NewKeywordSet(model.KeywordHexproof, model.KeywordIndestructible), ctx.Permanents(youControl(model.ObjectFilter{}))...)
	}))
}
