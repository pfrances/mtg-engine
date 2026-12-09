package cards

import "mtg-engine/model"

// This artifact doesn't untap during your untap step.
// {T}: Add {C}{C}{C}.
// {4}: Untap this artifact.
func grimMonolith() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Grim Monolith", ManaCost: cost(2), Types: model.NewTypeSet(model.CardTypeArtifact),
		Oracle: "This artifact doesn't untap during your untap step.\n{T}: Add {C}{C}{C}.\n{4}: Untap this artifact.",
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Scope: model.Matching{Filter: this()}, Mod: model.DoesntUntap{}}}}},
			model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindFixed, Mana: model.Mana{model.ColorColorless: 3}},
			model.ActivatedAbility{
				Cost:   model.Cost{Mana: cost(4)},
				Effect: model.Do(func(ctx model.Ctx) { ctx.Untap(ctx.Source()) }),
			},
		},
	})
}
