package cards

import (
	"slices"

	"mtg-engine/model"
)

// "Your library" is that of the player who controlled it as it died, whose trigger it is: Hostage Taker's controller, for a Matter Reshaper they cast.
// "Otherwise" covers a card that can't be put onto the battlefield, an Aura with nothing to enchant among them (303.4g), and one its controller chooses not to put there.
func matterReshaper() *model.OracleCard {
	return creatureCard(face("Matter Reshaper", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Dies(model.This()), model.Do(func(ctx model.Ctx) {
				top := revealTop(ctx, ctx.You(), 1)
				if len(top) == 0 {
					return
				}
				if card := ctx.Object(top[0]); card.Types.IsPermanent() && card.ManaValue() <= 3 && ctx.May(ctx.You(), model.Purpose{Action: model.ActionPutOntoBattlefield}) &&
					slices.ContainsFunc(ctx.PutOntoBattlefield(model.Entering{}, top...), func(put model.LeftZone) bool { return put.To == model.ZoneBattlefield }) {
					return
				}
				ctx.PutIntoHand(top...)
			})).Paragraph(2),
		},
	}))
}
