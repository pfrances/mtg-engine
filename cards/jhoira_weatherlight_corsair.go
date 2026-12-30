package cards

import "mtg-engine/model"

func jhoiraWeatherlightCorsair() *model.OracleCard {
	takes := model.On(model.TargetOpponent(), func(ctx model.Ctx, opponents []model.PlayerID) {
		for _, opponent := range opponents {
			takeAHistoricPermanentCard(ctx, opponent)
		}
	})
	return creatureCard(face("Jhoira, Weatherlight Corsair", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), takes).Paragraph(1),
			model.Whenever(model.Attacks(model.This()), takes).Paragraph(1),
		},
	}))
}

// takeAHistoricPermanentCard is "[the opponent] reveals cards from the top of their library until they reveal a historic permanent card. You put that card onto the
// battlefield under your control and lose life equal to that permanent's mana value. That player puts the rest of the revealed cards on the bottom of their library in a
// random order.". A card that can't enter stays where it is, and you lose no life for it.
func takeAHistoricPermanentCard(ctx model.Ctx, opponent model.PlayerID) {
	found, rest := revealUntilOne(ctx, opponent, func(o model.Object) bool { return o.Types.IsPermanent() && historic(o) })
	for _, put := range ctx.PutOntoBattlefield(model.Entering{Under: model.ControlOf(ctx.You())}, found...) {
		if put.To == model.ZoneBattlefield {
			ctx.LoseLife(ctx.Object(put.Became).ManaValue(), ctx.You())
		}
	}
	ctx.PutIntoLibrary(onTheBottomInARandomOrder(), rest...)
}
