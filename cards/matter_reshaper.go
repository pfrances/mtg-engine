package cards

import "mtg-engine/model"

// "Your library" is that of the player who controlled it as it died, whose trigger it is: Hostage Taker's controller, for a Matter Reshaper they cast.
// "Otherwise" covers both a card that can't be put onto the battlefield and one its controller chooses not to put there.
func matterReshaper() *model.OracleCard {
	return creatureCard(face("Matter Reshaper", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Dies(model.This()), model.Do(func(ctx model.Ctx) {
				top := revealTop(ctx, ctx.You(), 1)
				if len(top) == 0 {
					return
				}
				if card := ctx.Object(top[0]); card.Types.IsPermanent() && card.ManaValue() <= 3 && ctx.May(ctx.You(), model.Purpose{Action: model.ActionPutOntoBattlefield}) {
					ctx.PutOntoBattlefield(model.Entering{}, top...)
					return
				}
				ctx.PutIntoHand(top...)
			})).Paragraph(2),
		},
	}))
}
