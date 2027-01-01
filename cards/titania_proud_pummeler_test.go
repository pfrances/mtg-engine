package cards_test

import (
	"testing"

	"mtg-engine/model"
)

const titania = "Titania, Proud Pummeler"

// TestTitaniaGivesYourCreaturesMelee checks "First strike", "Melee" and "Other creatures you control have melee.".
func TestTitaniaGivesYourCreaturesMelee(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, with(theirs("Hill Giant"), titania, "Grizzly Bears")...))

	mustAttackWith(t, g, []string{titania, "Grizzly Bears"}, []model.PlayerID{1, 1})
	mustResolveStack(t, g)

	if got, want := powerToughness(t, g, titania), [2]int{4, 4}; got != want {
		t.Errorf("Titania is %v, want %v", got, want)
	}
	if got, want := powerToughness(t, g, "Grizzly Bears"), [2]int{3, 3}; got != want {
		t.Errorf("Grizzly Bears is %v, want %v", got, want)
	}
	if !mustPermanentNamed(t, g, 0, titania).Keywords.Has(model.KeywordFirstStrike) {
		t.Error("Titania has no first strike")
	}
	if mustPermanentNamed(t, g, 1, "Hill Giant").Keywords.Has(model.KeywordMelee) {
		t.Error("their Hill Giant has melee")
	}
}
