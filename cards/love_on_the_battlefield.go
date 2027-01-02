package cards

import (
	"slices"

	"mtg-engine/model"
)

func loveOnTheBattlefield() *model.OracleCard {
	exactlyTwo := func(_ model.View, attacks model.List[model.AttackerDeclared]) bool { return attacks.Len() == 2 }
	return model.Permanent(face("Love on the Battlefield", model.CopiableValues{
		Abilities: []model.Ability{
			model.WheneverThat(model.PlayerAttacks(model.You()).If(exactlyTwo), model.DoThat(thoseCreaturesGainFirstStrike)).Paragraph(1),
		},
	}))
}

// thoseCreaturesGainFirstStrike is "those creatures gain first strike until end of turn, then draw a card. Whenever either of those creatures deals combat damage
// to a player this combat, put a +1/+1 counter on it.".
func thoseCreaturesGainFirstStrike(ctx model.Ctx, attacks model.List[model.AttackerDeclared]) {
	var those model.TheseObjects
	for a := range attacks.All {
		those = append(those, a.Attacker)
	}
	ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: those, Mods: []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordFirstStrike)}}})
	drawACard(ctx)
	either := where(creature(), func(_ model.View, o model.Object) bool { return slices.Contains(those, o.ID) })
	ctx.CreateDelayedTriggerThisCombat(model.WheneverThat(model.DealCombatDamage(model.A(either), model.APlayer()), model.DoThat(func(ctx model.Ctx, dealt model.List[model.CombatDamage]) {
		for d := range dealt.All {
			ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, d.Source)
		}
	})))
}
