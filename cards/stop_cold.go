package cards

import "mtg-engine/model"

func stopCold() *model.OracleCard {
	return model.Permanent(face("Stop Cold", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordFlash),
		Enchant:  &model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature)},
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) { ctx.Tap(ctx.Object(ctx.Source()).AttachedTo) })).Paragraph(3),
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}}, Mods: []model.Mod{model.LoseAll{}},
				Rules: []model.ScopedRulesMod{{Scope: model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}}, Mod: model.DoesntUntap{}}},
			}},
		},
	}))
}
