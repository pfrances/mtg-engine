package cards

import "mtg-engine/model"

func kingSolomonsFrogs() *model.OracleCard {
	valuable := withManaValue(model.ObjectFilter{}, model.AtLeast(3))
	return model.Permanent(face("King Solomon's Frogs", model.CopiableValues{
		Keywords: keywords(model.KeywordFlash),
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()).If(youCastIt), model.On(
				model.UpToOneForEachOpponent(model.TargetPermanent(anOpponentControls(valuable))), exileAndLetThemDraw)).Paragraph(2),
			model.ActivatedAbility{
				Cost:   model.Cost{Mana: cost(3), Tap: true, ExileSelf: true},
				Effect: model.Do(becomeMonarch),
			},
		},
	}))
}

// youCastIt is the intervening "if you cast it" of a permanent's own enters ability (603.4, 400.7d).
func youCastIt(v model.View, _ model.List[model.EnteredZone]) bool {
	return v.Object(v.Source()).CastBy == model.CasterOf(v.You())
}

// exileAndLetThemDraw is "exile [them]. For each permanent exiled this way, its controller draws a card.".
func exileAndLetThemDraw(ctx model.Ctx, permanents []model.ObjectID) {
	var controllers []model.PlayerID
	for _, left := range ctx.Exile(permanents...) {
		if left.To == model.ZoneExile {
			controllers = append(controllers, ctx.Object(left.Object).Controller)
		}
	}
	ctx.Draw(1, controllers...)
}
