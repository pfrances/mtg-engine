package cards

// PROTOTYPE (explore/mdfc): modal double-faced cards (712.3), each with the Oracle text of its faces and only what the engine has of it.

import "mtg-engine/model"

// Shatterskull Smashing {X}{R}{R} (Sorcery): Shatterskull Smashing deals X damage divided as you choose among up to two target creatures and/or planeswalkers.
// If X is 6 or more, Shatterskull Smashing deals twice X damage divided as you choose among them instead.
// Shatterskull, the Hammer Pass (Land): As this land enters, you may pay 3 life. If you don't, it enters tapped. {T}: Add {R}.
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

// Valentin, Dean of the Vein: Menace, lifelink. If a nontoken creature an opponent controls would die, exile it instead.
// When you do, you may pay {2}. If you do, create a 1/1 black and green Pest creature token with "When this token dies, you gain 1 life."
// Lisette, Dean of the Root: Whenever you gain life, you may pay {1}.
// If you do, put a +1/+1 counter on each creature you control and those creatures gain trample until end of turn.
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
