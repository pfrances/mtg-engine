package cards

import "mtg-engine/model"

// What several cards say of the artifacts of a player.

// artifactsYouControl is "the number of artifacts you control".
func artifactsYouControl(v model.View) int { return len(v.Permanents(youControl(artifact()))) }

// yourArtifactSpells is "artifact spells you cast".
func yourArtifactSpells(v model.View, c model.Casting) bool {
	return youCast(v, c) && c.Spell.Types.Has(model.CardTypeArtifact)
}

// artifactSpellsCostOneLess is "Artifact spells you cast cost {1} less to cast." (118.7).
func artifactSpellsCostOneLess() model.Static {
	return model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CostLess(1, model.CostFilterOf(yourArtifactSpells))}}}}
}
