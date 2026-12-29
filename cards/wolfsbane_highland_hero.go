package cards

import "mtg-engine/model"

func wolfsbaneHighlandHero() *model.OracleCard {
	pump := model.ActivatedAbility{
		Cost:        model.Cost{Mana: cost(2, model.ColorGreen)},
		OncePerTurn: true,
		Effect: model.Do(func(ctx model.Ctx) {
			ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects{ctx.Source()}, Mods: []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 2, Toughness: 2})}}})
		}),
	}
	return creatureCard(face("Wolfsbane, Highland Hero", model.CopiableValues{
		Keywords:  keywords(model.KeywordTrample),
		Abilities: []model.Ability{pump},
	}))
}
