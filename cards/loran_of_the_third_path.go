package cards

import (
	"slices"

	"mtg-engine/model"
)

func loranOfTheThirdPath() *model.OracleCard {
	destroy := model.On(model.UpTo(1, model.TargetPermanent(artifactOrEnchantment())), func(ctx model.Ctx, targets []model.ObjectID) { ctx.Destroy(targets...) })
	return creatureCard(face("Loran of the Third Path", model.CopiableValues{
		Keywords: keywords(model.KeywordVigilance),
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), destroy).Paragraph(2),
			model.ActivatedAbility{
				Cost: model.Cost{Tap: true},
				Effect: model.On(model.TargetOpponent(), func(ctx model.Ctx, targets []model.PlayerID) {
					ctx.Draw(1, slices.Concat(targets, []model.PlayerID{ctx.You()})...) // one instruction, so the active player draws first (121.2c)
				}),
			},
		},
	}))
}
