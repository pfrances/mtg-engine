package cards

import "mtg-engine/model"

func ambulatoryReactor() *model.OracleCard {
	return creatureCard(face("Ambulatory Reactor", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature), Controller: model.You()}},
				Mods: []model.Mod{model.GrantAbility{Ability: model.ManaAbility{
					Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindFixed, Mana: one(model.ColorColorless),
					Terms: model.ManaTerms{Only: artifactSpellsAndAbilities},
				}}},
			}},
		},
	}))
}

// artifactSpellsAndAbilities is "Spend this mana only to cast an artifact spell or activate an ability of an artifact source.".
func artifactSpellsAndAbilities(v model.View, use model.ManaUse) bool {
	if use.Spell != nil {
		return use.Spell.Types.Has(model.CardTypeArtifact)
	}
	return use.Source != 0 && v.Object(use.Source).Types.Has(model.CardTypeArtifact)
}
