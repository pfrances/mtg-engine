package cards

import "mtg-engine/model"

const subtypeHero = "Hero"

func avengersTower() *model.OracleCard {
	return model.Permanent(face("Avengers Tower", model.CopiableValues{
		Abilities: []model.Ability{
			model.AddsMana(one(model.ColorColorless)),
			model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindAnyColor, Terms: model.ManaTerms{Only: heroSpellsAndSources}},
			model.ActivatedAbility{
				Cost: model.Cost{Mana: cost(4), Tap: true},
				Effect: model.Do(func(ctx model.Ctx) {
					hero := model.ObjectFilter{Subtypes: model.ListOf(subtypeHero)}
					revealFromTheTop(ctx, 3, hero, model.LibraryPlacement{At: model.LibraryPositionBottom})
				}),
			},
		},
	}))
}

// heroSpellsAndSources is "Spend this mana only to cast a Hero spell or to activate an ability of a Hero source.".
func heroSpellsAndSources(v model.View, use model.ManaUse) bool {
	if use.Spell != nil {
		return use.Spell.Subtypes.Has(subtypeHero)
	}
	return use.Source != 0 && v.Object(use.Source).Subtypes.Has(subtypeHero)
}
