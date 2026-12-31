package cards

import "mtg-engine/model"

func orbOfDragonkind() *model.OracleCard {
	return model.Permanent(face("Orb of Dragonkind", model.CopiableValues{
		Abilities: []model.Ability{
			model.ManaAbility{
				Cost: model.Cost{Mana: cost(1), Tap: true}, Kind: model.ManaAbilityKindAnyCombination, Amount: func(model.View) int { return 2 },
				Terms: model.ManaTerms{Only: dragonSpellsAndAbilitiesOfDragons},
			},
			model.ActivatedAbility{
				Cost:   model.Cost{Mana: cost(0, model.ColorRed), Tap: true, SacrificeSelf: true},
				Effect: model.Do(func(ctx model.Ctx) { revealFromTheTop(ctx, 7, dragon(), onTheBottomInARandomOrder()) }),
			},
		},
	}))
}

// dragonSpellsAndAbilitiesOfDragons is "spend this mana only to cast Dragon spells or activate abilities of Dragons", a Dragon being a permanent (109.2).
func dragonSpellsAndAbilitiesOfDragons(v model.View, use model.ManaUse) bool {
	if use.Spell != nil {
		return use.Spell.Subtypes.Has(subtypeDragon)
	}
	return use.Source != 0 && v.Object(use.Source).Zone == model.ZoneBattlefield && v.Object(use.Source).Subtypes.Has(subtypeDragon)
}
