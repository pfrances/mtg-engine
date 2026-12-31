package cards

import "mtg-engine/model"

func hawkeyeAvengingArcher() *model.OracleCard {
	damagedThisTurn := func(v model.View, died model.List[model.LeftZone]) bool {
		e, ok := died.First()
		return ok && v.DealtDamageThisTurn(v.Source(), e.Object)
	}
	return creatureCard(face("Hawkeye, Avenging Archer", model.CopiableValues{
		Keywords: keywords(model.KeywordReach),
		Abilities: []model.Ability{
			model.Whenever(model.Dies(model.A(anOpponentControls(creature()))).If(damagedThisTurn), model.Do(drawACard)).Paragraph(2),
			model.ActivatedAbility{
				Cost: model.Cost{Tap: true},
				Effect: model.On(model.AnyTarget(), func(ctx model.Ctx, targets []model.Recipient) {
					ctx.Damage(ctx.Source(), 1, targets...)
				}),
			},
		},
	}))
}
