package cards

import (
	"slices"

	"mtg-engine/model"
)

func ussPrometheusPrototype() *model.OracleCard {
	multivector := model.WheneverThat(model.DealCombatDamage(model.This(), model.AnOpponent()), model.DoThat(func(ctx model.Ctx, damages model.List[model.CombatDamage]) {
		damage, ok := damages.First()
		if !ok {
			return
		}
		hit, _ := damage.To.Player()
		others := slices.DeleteFunc(ctx.Opponents(), func(p model.PlayerID) bool { return p == hit })
		ctx.Damage(ctx.Source(), damage.Amount, model.RecipientPlayers(others...)...)
	})).Paragraph(3)
	return model.Permanent(face("U.S.S. Prometheus, Prototype", model.CopiableValues{
		Abilities: append([]model.Ability{model.Station()}, model.Stations(
			model.StationSymbol{N: 4, Keywords: keywords(model.KeywordFlying), PT: ptBox("U.S.S. Prometheus, Prototype")},
			model.StationSymbol{N: 8, Abilities: []model.Ability{multivector}},
		)...),
	}))
}
