package cards

import "mtg-engine/model"

func heartShapedHerb() *model.OracleCard {
	return model.Permanent(face("Heart-Shaped Herb", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedDamage]{
				Text: "If a source an opponent controls would deal damage to you, prevent 1 of that damage.",
				Kind: model.ReplacementKindPrevention,
				Applies: func(v model.View, d model.ProposedDamage) bool {
					return d.To.Is(v.You()) && model.AnOpponent().Matches(v, v.Object(d.Source).Controller)
				},
				Modify: func(_ model.Replacing, d model.ProposedDamage) model.ProposedDamage {
					d.Amount--
					return d
				},
			}}}}},
			model.ActivatedAbility{Cost: model.Cost{Mana: model.Generic(2), Tap: true, SacrificeSelf: true}, Effect: model.Do(func(ctx model.Ctx) {
				if !ctx.May(ctx.You(), model.Purpose{Action: model.ActionSacrifice}) {
					return
				}
				for _, sacrificed := range ctx.SacrificeChosen(1, creature(), ctx.You()) {
					ctx.PutOntoBattlefield(model.Entering{Under: model.OwnersControl{}, Counters: model.CountersOf(model.CounterKindPlusOnePlusOne, 3)}, sacrificed.Became)
					becomeMonarch(ctx)
				}
			})},
		},
	}))
}
