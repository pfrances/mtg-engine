package cards

import "mtg-engine/model"

func firemaneCommando() *model.OracleCard {
	twoOrMore := func(_ model.View, attacks model.List[model.AttackerDeclared]) bool { return attacks.Len() >= 2 }
	return creatureCard(face("Firemane Commando", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Whenever(model.PlayerAttacks(model.You()).If(twoOrMore), model.Do(drawACard)).Paragraph(2),
			model.WheneverThat(model.PlayerAttacks(model.AnOpponent()).If(twoOrMore), model.DoThat(theyDrawIfTheyLeftYouAlone)).Paragraph(3),
		},
	}))
}

// theyDrawIfTheyLeftYouAlone is "they draw a card if none of those creatures attacked you": a planeswalker of yours attacked isn't you (508.1b).
func theyDrawIfTheyLeftYouAlone(ctx model.Ctx, attacks model.List[model.AttackerDeclared]) {
	for a := range attacks.All {
		if a.Attacked.Is(ctx.You()) {
			return
		}
	}
	a, _ := attacks.First()
	ctx.Draw(1, a.Player)
}
