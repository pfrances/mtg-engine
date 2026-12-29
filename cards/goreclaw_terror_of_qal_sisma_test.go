package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestGoreclawMakesYourPowerfulCreatureSpellsCheaper checks "Creature spells you cast with power 4 or greater cost {2} less to cast.": a 3/3 costs what it says.
func TestGoreclawMakesYourPowerfulCreatureSpellsCheaper(t *testing.T) {
	t.Parallel()

	for card, c := range map[string]struct {
		permanents []engine.Permanent
		want       bool
	}{
		"Colossal Dreadmaw": {with(forests(2), "Goreclaw, Terror of Qal Sisma", "Mountain", "Mountain"), true},
		"Hill Giant":        {with(forests(1), "Goreclaw, Terror of Qal Sisma", "Mountain"), false},
	} {
		g := mustGameAt(t, mainPhase([]string{card}, c.permanents...))

		if got := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}) == nil; got != c.want {
			t.Errorf("casting %s = %v, want %v", card, got, c.want)
		}
	}
}

// TestGoreclawMakesNoSpellOfAnOpponentsCheaper checks "you cast": an opponent's creature spell with power 6 costs them its six mana.
func TestGoreclawMakesNoSpellOfAnOpponentsCheaper(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, opponentsTurn("Colossal Dreadmaw", []string{"Forest", "Forest", "Forest", "Forest"}, "Goreclaw, Terror of Qal Sisma"))

	if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{}); err == nil {
		t.Error("CastSpell(1, Colossal Dreadmaw) with four Forests returned no error")
	}
}

// TestGoreclawPumpsYourPowerfulCreaturesAsItAttacks checks "Whenever Goreclaw attacks, each creature you control with power 4 or greater gets +1/+1 and gains trample".
func TestGoreclawPumpsYourPowerfulCreaturesAsItAttacks(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, with(opponents("Colossal Dreadmaw"), "Goreclaw, Terror of Qal Sisma", "Gigantosaurus", "Grizzly Bears")...))

	mustAttackWithFirstAndResolve(t, g)

	if got := powerToughness(t, g, "Gigantosaurus"); got != [2]int{11, 11} {
		t.Errorf("Gigantosaurus = %v, want 11/11", got)
	}
	if got := powerToughness(t, g, "Grizzly Bears"); got != [2]int{2, 2} {
		t.Errorf("Grizzly Bears = %v, want 2/2", got)
	}
	if !mustPermanentNamed(t, g, 0, "Goreclaw, Terror of Qal Sisma").Keywords.Has(model.KeywordTrample) {
		t.Error("Goreclaw has no trample")
	}
	if got := mustPermanentNamed(t, g, 1, "Colossal Dreadmaw").Power; got != 6 {
		t.Errorf("an opponent's Colossal Dreadmaw = %d power, want 6", got)
	}
}
