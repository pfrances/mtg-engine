package cards

import "mtg-engine/model"

func queensDiamond() *model.OracleCard {
	return model.Permanent(face("Queen's Diamond", model.CopiableValues{
		Abilities: append([]model.Ability{
			model.ManaAbility{
				Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindAnyColor, Amount: countersOnSource(model.CounterKindCharge),
				Terms: model.ManaTerms{Only: yourCommander},
			},
			model.Station(),
		}, model.Stations(
			model.StationSymbol{N: 8, Keywords: model.NewKeywordSet(model.KeywordFlying, model.KeywordVigilance, model.KeywordHaste), PT: ptBox("Queen's Diamond")},
		)...),
	}))
}

// yourCommander is "Spend this mana only to cast your commander.".
func yourCommander(v model.View, use model.ManaUse) bool {
	return use.Spell != nil && use.Spell.Commander && use.Spell.Owner == v.You()
}
