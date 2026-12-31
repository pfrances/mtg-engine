package cards

import (
	"slices"

	"mtg-engine/model"
)

func doraMilajeElite() *model.OracleCard {
	legendary := model.ObjectFilter{Supertypes: model.NewSupertypeSet(model.SupertypeLegendary)}
	return creatureCard(face("Dora Milaje Elite", model.CopiableValues{
		Keywords: keywords(model.KeywordFirstStrike),
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()).If(func(v model.View, _ model.List[model.EnteredZone]) bool {
				return anOpponentControlsMoreLands(v)
			}), model.Do(createTappedVibranium)).Paragraph(2),
			model.ActivatedAbility{
				Cost: model.Cost{SacrificeSelf: true},
				Effect: model.Do(func(ctx model.Ctx) {
					gainUntilEndOfTurn(ctx, model.KeywordIndestructible, ctx.Permanents(youControl(legendary))...)
				}),
			},
		},
	}))
}

// anOpponentControlsMoreLands is "if an opponent controls more lands than you".
func anOpponentControlsMoreLands(v model.View) bool {
	yours := len(v.Permanents(controlledBy(v.You(), land())))
	return slices.ContainsFunc(v.Opponents(), func(p model.PlayerID) bool { return len(v.Permanents(controlledBy(p, land()))) > yours })
}
