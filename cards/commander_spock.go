package cards

import "mtg-engine/model"

func commanderSpock() *model.OracleCard {
	explore := model.Do(strangeNewWorlds)
	return creatureCard(face("Commander Spock", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), explore).Paragraph(1),
			model.Whenever(model.Attacks(model.This()), explore).Paragraph(1),
		},
	}))
}

// strangeNewWorlds is "Reveal the top card of your library. You may cast that card without paying its mana cost if that spell's mana value is equal to or less than
// the number of differently named lands you control. If it's a land card, you may put it onto the battlefield tapped. If that card is still on top of your library, draw a card.".
// Nothing is revealed, as the engine has no hidden information to show.
func strangeNewWorlds(ctx model.Ctx) {
	top := ctx.LookAtTop(ctx.You(), 1)
	if len(top) == 0 {
		return
	}
	stillOnTop := func() bool {
		now := ctx.LookAtTop(ctx.You(), 1)
		return len(now) > 0 && now[0] == top[0]
	}
	// A land can't be cast (305.9), so this asks nothing of one, unless it has a spell to be cast as, as an Adventure.
	ctx.MayCastWithoutPaying(top[0], model.AtMost(differentlyNamed(ctx, ctx.Permanents(youControl(land())))))
	if stillOnTop() && ctx.Object(top[0]).Types.Has(model.CardTypeLand) && ctx.May(ctx.You(), model.Purpose{Action: model.ActionPutOntoBattlefield}) {
		ctx.PutOntoBattlefield(model.Entering{Tapped: true}, top...)
	}
	if stillOnTop() {
		ctx.Draw(1, ctx.You())
	}
}

// differentlyNamed returns how many different names the objects have: objects are differently named if they have no name in common, so one with no name is not (201.2b).
func differentlyNamed(ctx model.Ctx, ids []model.ObjectID) int {
	names := map[string]bool{}
	for _, id := range ids {
		if name := ctx.Object(id).Name; name != "" {
			names[name] = true
		}
	}
	return len(names)
}
