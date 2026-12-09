package cards

// PROTOTYPE (explore/mdfc): modal double-faced cards (712.3), each with the Oracle text of its faces and only what the engine has of it.

import "mtg-engine/model"

func shatterskullSmashing() *model.OracleCard {
	smashing := model.Sorcery(face("Shatterskull Smashing", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(creatureOrPlaneswalker()),
				func(ctx model.Ctx, targets []model.ObjectID) {
					damage := ctx.X()
					if damage >= 6 {
						damage *= 2
					}
					for _, t := range targets {
						ctx.Damage(ctx.Source(), damage, model.RecipientObject(t))
					}
				})},
		},
	}))
	return model.PartlyWired(model.ModalDFC(smashing, landFace("Shatterskull, the Hammer Pass", model.ColorRed)), "dividing the damage among up to two targets: it deals all of it to one", "Shatterskull, the Hammer Pass's choice to pay 3 life as it enters: it enters untapped")
}

func valentinDeanOfTheVein() *model.OracleCard {
	valentin := model.Permanent(face("Valentin, Dean of the Vein", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordMenace, model.KeywordLifelink),
	}))
	lisette := model.Permanent(face("Lisette, Dean of the Root", model.CopiableValues{}))
	return model.PartlyWired(model.ModalDFC(valentin, lisette), "Valentin's replacement effect that exiles a nontoken creature an opponent controls instead, and the Pest token it may create", "Lisette, Dean of the Root's triggered ability")
}

// landFace is the back face of a modal double-faced card that is a basic-land-like land: "{T}: Add" the color.
func landFace(name string, color model.Color) *model.OracleCard {
	var m model.Mana
	m[color] = 1
	return model.Permanent(face(name, model.CopiableValues{
		Abilities: []model.Ability{
			model.AddsMana(m),
		},
	}))
}
