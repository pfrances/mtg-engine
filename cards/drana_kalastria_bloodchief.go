package cards

import "mtg-engine/model"

// Flying
// {X}{B}{B}: Target creature gets -0/-X until end of turn and Drana gets +X/+0 until end of turn.
func dranaKalastriaBloodchief() *model.OracleCard {
	return creatureCard(model.CopiableValues{
		Name: "Drana, Kalastria Bloodchief", ManaCost: cost(3, black, black), Supertypes: model.NewSupertypeSet(model.SupertypeLegendary),
		Oracle:   "Flying\n{X}{B}{B}: Target creature gets -0/-X until end of turn and Drana gets +X/+0 until end of turn.",
		Subtypes: model.ListOf("Vampire", "Shaman"), Keywords: keywords(model.KeywordFlying), Power: 4, Toughness: 4,
		Abilities: []model.Ability{
			model.ActivatedAbility{
				Cost: model.Cost{Mana: model.ManaCost{X: 1, Symbols: model.Mana{black: 2}}},
				Effect: model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) {
					x := ctx.X()
					ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{model.ModifyPT{PT: model.PT{Toughness: -x}}}})
					ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects{ctx.Source()}, Mods: []model.Mod{model.ModifyPT{PT: model.PT{Power: x}}}})
				}),
			},
		},
	})
}
