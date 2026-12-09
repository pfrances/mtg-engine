package cards

import "mtg-engine/model"

func trumpetingCarnosaur() *model.OracleCard {
	return model.PartlyWired(model.Permanent(face("Trumpeting Carnosaur", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordTrample),
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) { discover(ctx, 5) })).Paragraph(2),
		},
	})), "its ability activated from the hand: the engine activates abilities on the battlefield only")
}
