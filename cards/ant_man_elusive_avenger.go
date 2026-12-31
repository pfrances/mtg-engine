package cards

import "mtg-engine/model"

// strongerThanTheSource is "with greater power" than the source's.
func strongerThanTheSource(v model.View, o model.Object) bool {
	return o.Power > v.Object(v.Source()).Power
}

func antManElusiveAvenger() *model.OracleCard {
	return creatureCard(face("Ant-Man, Elusive Avenger", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{
				Scope: model.Matching{Filter: this()},
				Mod:   model.CantBeBlocked{By: where(creature(), strongerThanTheSource)},
			}}}},
			model.WheneverThat(model.DealCombatDamage(model.This(), model.APlayer()), model.DoThat(func(ctx model.Ctx, dealt model.List[model.CombatDamage]) {
				ctx.CreateTokens(model.TreasureToken(), combatDamageDealt(dealt))
			})).Paragraph(2),
		},
	}))
}
