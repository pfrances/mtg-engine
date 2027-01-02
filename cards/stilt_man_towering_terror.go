package cards

import "mtg-engine/model"

func stiltManToweringTerror() *model.OracleCard {
	dealsCombatDamage := model.DealCombatDamage(model.OneOrMore(villain()).ControlledBy(model.You()), model.APlayer())
	return creatureCard(face("Stilt-Man, Towering Terror", model.CopiableValues{
		Keywords: keywords(model.KeywordReach),
		Abilities: []model.Ability{
			model.WheneverThat(dealsCombatDamage, func(dealt model.List[model.CombatDamage]) model.Effect {
				damage, _ := dealt.First()
				player, _ := damage.To.Player()
				theirs := controlledBy(player, model.ObjectFilter{ExcludedTypes: model.NewTypeSet(model.CardTypeCreature, model.CardTypeLand)})
				return model.On(model.TargetPermanent(theirs), func(ctx model.Ctx, targets []model.ObjectID) {
					ctx.Create(model.UntilEndOfYourNextTurn, model.Continuous{
						Objects: model.TheseObjects(targets),
						Mods:    []model.Mod{model.GainControl{}, model.GrantAbility{Ability: cantBeSacrificed()}},
					})
				})
			}).Paragraph(2),
		},
	}))
}

// cantBeSacrificed is "This permanent can't be sacrificed".
func cantBeSacrificed() model.Ability {
	return model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{
		Scope: model.Matching{Filter: this()},
		Mod:   model.CantBeSacrificed{},
	}}}}
}
