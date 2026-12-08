package cards

// PROTOTYPE (explore/mdfc): modal double-faced cards (712.3), each with the Oracle text of its faces and only what the engine has of it.

import "mtg-engine/model"

// Shatterskull Smashing {X}{R}{R} (Sorcery): Shatterskull Smashing deals X damage divided as you choose among up to two target creatures and/or planeswalkers.
// If X is 6 or more, Shatterskull Smashing deals twice X damage divided as you choose among them instead.
// Shatterskull, the Hammer Pass (Land): As this land enters, you may pay 3 life. If you don't, it enters tapped. {T}: Add {R}.
// PROTOTYPE: the engine has no damage divided among targets, so the spell has one target and deals all the damage to it;
// and no "as this enters" choice for a land played, so Shatterskull enters untapped without the 3 life.
func shatterskullSmashing() *model.OracleCard {
	smashing := model.Sorcery(model.CopiableValues{
		Name: "Shatterskull Smashing", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorRed: 2}, X: 1},
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature, model.CardTypePlaneswalker)}),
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
	})
	return model.ModalDFC(smashing, landFace("Shatterskull, the Hammer Pass", model.ColorRed))
}

// Valentin, Dean of the Vein {B} (Legendary Creature — Vampire Warlock, 1/1): Menace, lifelink. If a nontoken creature an opponent controls would die, exile it instead.
// When you do, you may pay {2}. If you do, create a 1/1 black and green Pest creature token with "When this token dies, you gain 1 life." (both left out: the exile replacement and the token).
// Lisette, Dean of the Root {2}{G}{G} (Legendary Creature — Human Druid, 4/4): Whenever you gain life, you may pay {1}.
// If you do, put a +1/+1 counter on each creature you control and those creatures gain trample until end of turn. (left out).
func valentinDeanOfTheVein() *model.OracleCard {
	valentin := model.Permanent(model.CopiableValues{
		Name: "Valentin, Dean of the Vein", ManaCost: mana(0, model.ColorBlack), Supertypes: model.NewSupertypeSet(model.SupertypeLegendary),
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Vampire", "Warlock"), Power: 1, Toughness: 1,
		Keywords: model.NewKeywordSet(model.KeywordMenace, model.KeywordLifelink),
	})
	lisette := model.Permanent(model.CopiableValues{
		Name: "Lisette, Dean of the Root", ManaCost: mana(2, model.ColorGreen, model.ColorGreen), Supertypes: model.NewSupertypeSet(model.SupertypeLegendary),
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(human, druid), Power: 4, Toughness: 4,
	})
	return model.ModalDFC(valentin, lisette)
}

// landFace is the back face of a modal double-faced card that is a basic-land-like land: "{T}: Add" the color.
func landFace(name string, color model.Color) *model.OracleCard {
	var m model.Mana
	m[color] = 1
	return model.Permanent(model.CopiableValues{Name: name, Types: model.NewTypeSet(model.CardTypeLand),
		Abilities: []model.Ability{
			model.AddsMana(m),
		},
	})
}
