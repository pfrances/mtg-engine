package cards

import "mtg-engine/model"

func steelHellkite() *model.OracleCard {
	pump := model.Do(func(ctx model.Ctx) {
		ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects{ctx.Source()}, Mods: []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 1})}}})
	})
	destroy := model.Do(func(ctx model.Ctx) {
		ofTheDamaged := where(withManaValue(nonland(), model.Equal(ctx.X())), func(v model.View, o model.Object) bool {
			return v.CombatDamagedBy(o.Controller, ctx.Source())
		})
		ctx.Destroy(ctx.Permanents(ofTheDamaged)...)
	})
	return creatureCard(face("Steel Hellkite", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.ActivatedAbility{Cost: model.Cost{Mana: cost(2)}, Effect: pump},
			model.ActivatedAbility{Cost: model.Cost{Mana: model.ManaCost{X: 1}}, OncePerTurn: true, Effect: destroy},
		},
	}))
}
