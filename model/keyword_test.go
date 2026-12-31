package model_test

import (
	"slices"
	"testing"

	"mtg-engine/model"
)

// lastKeyword is the last keyword of the catalog.
const lastKeyword = model.KeywordDefender

// TestKeywordRulesAreAboutTheCreatureThatHasThem checks 113.3d, 604.1: a keyword ability is a static ability, so the rules a keyword changes are each about the object that has it
// (a Scope of This), a static ability can have them, and a keyword changes none exactly when KeywordsWithRules, the filter of the walk over the keywords in force, leaves it out.
func TestKeywordRulesAreAboutTheCreatureThatHasThem(t *testing.T) {
	t.Parallel()

	for k := model.Keyword(1); k <= lastKeyword; k++ {
		rules := model.RulesOfKeyword(k)
		if got, want := rules != nil, model.KeywordsWithRules.Has(k); got != want {
			t.Errorf("RulesOfKeyword(%d) != nil = %t, want %t as KeywordsWithRules says", k, got, want)
		}
		for _, r := range rules {
			m, ok := r.Scope.(model.Matching)
			only := m.Filter
			only.This = false
			if !ok || !m.Filter.This || m.Zones != 0 || !only.IsZero() {
				t.Errorf("RulesOfKeyword(%d) has a rule with the scope %+v, want the creature that has the keyword", k, r.Scope)
			}
		}
		card := model.Permanent(model.CopiableValues{
			Name: "Test Artifact", Types: model.NewTypeSet(model.CardTypeArtifact),
			Abilities: []model.Ability{model.Static{Effect: model.Continuous{Rules: rules}}},
		})
		if err := card.Check(); err != nil {
			t.Errorf("Check() of a permanent whose static ability has the rules of Keyword(%d) = %v, want nil", k, err)
		}
	}
}

// TestKeywordSetAllListsItsKeywordsInTheOrderOfTheirValues checks that a set yields each of its keywords once, lowest first.
func TestKeywordSetAllListsItsKeywordsInTheOrderOfTheirValues(t *testing.T) {
	t.Parallel()

	set := model.NewKeywordSet(model.KeywordMenace, model.KeywordFlying, model.KeywordWard)

	got, want := slices.Collect(set.All()), []model.Keyword{model.KeywordFlying, model.KeywordMenace, model.KeywordWard}
	if !slices.Equal(got, want) {
		t.Errorf("All() of %v = %v, want %v", set, got, want)
	}
}
