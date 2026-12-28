package cards

import "mtg-engine/model"

func concertedEffort() *model.OracleCard {
	return model.Permanent(face("Concerted Effort", model.CopiableValues{
		Abilities: []model.Ability{model.Whenever(model.BeginningOf(model.APlayer(), model.StepUpkeep), model.Do(shareAbilities)).Paragraph(1)},
	}))
}

// shareAbilities gives the creatures you control, until end of turn, each of the abilities Concerted Effort names that one of them has.
func shareAbilities(ctx model.Ctx) {
	named := model.NewKeywordSet(model.KeywordFlying, model.KeywordFear, model.KeywordFirstStrike, model.KeywordDoubleStrike, model.KeywordTrample, model.KeywordVigilance)
	creatures := ctx.Permanents(creatureYouControl())
	var has model.KeywordSet
	var mods []model.Mod
	for _, id := range creatures {
		has |= ctx.Object(id).Keywords
		for _, k := range ctx.ParameterizedKeywords(id) {
			if k.Keyword == model.KeywordLandwalk || k.Keyword == model.KeywordProtection {
				mods = append(mods, model.GrantAbility{Ability: k})
			}
		}
	}
	if shared := has & named; shared != 0 {
		mods = append(mods, model.AddKeywords{Keywords: shared})
	}
	if len(mods) > 0 {
		ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(creatures), Mods: mods})
	}
}
