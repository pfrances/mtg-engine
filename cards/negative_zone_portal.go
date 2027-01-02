package cards

import "mtg-engine/model"

func negativeZonePortal() *model.OracleCard {
	return model.Permanent(face("Negative Zone Portal", model.CopiableValues{
		Abilities: []model.Ability{
			model.ActivatedAbility{
				Cost: model.Cost{Mana: cost(2), Tap: true},
				Effect: model.On(model.TargetCardIn(model.ZoneGraveyard, ownedByAnOpponent(model.ObjectFilter{})), func(ctx model.Ctx, targets []model.ObjectID) {
					exiled := model.Became(ctx.Exile(targets...))
					ctx.Link(exiled...)
					for _, id := range exiled {
						if isCreatureCard(ctx.Object(id)) {
							ctx.Draw(1, ctx.You())
						}
					}
				}),
			},
			model.Whenever(model.BeginningOf(model.You(), model.StepUpkeep).If(fourCreatureCardsExiledWithIt), model.Do(flipToKeepThePortal)).Paragraph(2),
		},
	}))
}

// fourCreatureCardsExiledWithIt is "if there are four or more creature cards exiled with this artifact".
func fourCreatureCardsExiledWithIt(v model.View, _ model.StepBegan) bool {
	n := 0
	for _, id := range v.Linked() {
		if o := v.Object(id); o.Zone == model.ZoneExile && isCreatureCard(o) {
			n++
		}
	}
	return n >= 4
}

// flipToKeepThePortal is "flip a coin. If you lose the flip, sacrifice this artifact and return a card exiled with it at random to its owner's hand.".
func flipToKeepThePortal(ctx model.Ctx) {
	if ctx.FlipCoin() {
		return
	}
	exiled := linked(ctx, func(o model.Object) bool { return o.Zone == model.ZoneExile })
	ctx.SacrificeChosen(1, this(), ctx.You())
	if card, ok := ctx.AtRandom(exiled...); ok {
		ctx.ReturnToHand(card)
	}
}
