package cards

// Nonmodal double-faced cards with disturb (712.2, 702.146).

import "mtg-engine/model"

func lunarchVeteran() *model.OracleCard {
	veteran := model.Permanent(face("Lunarch Veteran", model.CopiableValues{
		Own: model.CastRules{Permissions: []model.CastPermission{model.Disturb(model.Cost{Mana: cost(1, model.ColorWhite)})}},
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.A(another(creatureYouControl()))), youGainLife(1)).Paragraph(1),
		},
	}))
	phantom := model.Permanent(face("Luminous Phantom", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Whenever(model.LeavesTheBattlefield(model.A(another(creatureYouControl()))), youGainLife(1)).Paragraph(2),
			model.ExileInsteadOfGraveyard(),
		},
	}))
	return model.NonmodalDoubleFaced(veteran, phantom)
}
