package cards

import "mtg-engine/model"

// Permanents you control gain hexproof and indestructible until end of turn.
func heroicIntervention() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name: "Heroic Intervention", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorGreen: 1}, Generic: 1},
	}, model.NewSpellAbility(func(ctx model.Ctx) {
		ctx.Affect(model.DurationEndOfTurn, ctx.Permanents(youControl(model.ObjectFilter{})), model.Has(model.KeywordHexproof, model.KeywordIndestructible))
	}))
}
