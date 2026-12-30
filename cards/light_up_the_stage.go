package cards

import "mtg-engine/model"

func lightUpTheStage() *model.OracleCard {
	return model.PartlyWired(model.Sorcery(face("Light Up the Stage", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) { exileTopToPlay(ctx, 2, model.UntilEndOfYourNextTurn) })},
		},
	})), "spectacle {R} (702.137): the engine casts it only for its mana cost")
}
