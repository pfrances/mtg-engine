package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
)

// TestTombstoneReturnsAVillainCardAsItEnters checks "When Tombstone enters, return target Villain card from your graveyard to your hand.": not another card, nor one
// of an opponent's graveyard.
func TestTombstoneReturnsAVillainCardAsItEnters(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Tombstone, Career Criminal"}, lands("Swamp", 3)...)
	s.Players[0].Graveyard = []string{"Grizzly Bears", "The Frightful Four"}
	s.Players[1].Graveyard = []string{"Madame Hydra"}
	g := mustGameChoosingAt(t, targeting{"Madame Hydra", "The Frightful Four"}, s)

	mustCastAndResolve(t, g, "Tombstone, Career Criminal")

	if got, want := names(g, g.Hand(0)), []string{"The Frightful Four"}; !slices.Equal(got, want) {
		t.Errorf("Hand(0) = %q, want %q", got, want)
	}
}

// TestTombstoneMakesOnlyYourVillainSpellsCheaper checks "Villain spells you cast cost {1} less to cast.".
func TestTombstoneMakesOnlyYourVillainSpellsCheaper(t *testing.T) {
	t.Parallel()

	for name, c := range map[string]struct {
		spell string
		lands []engine.Permanent
		cast  bool
	}{
		"a Villain":     {"The Frightful Four", lands("Swamp", 3), true},
		"not a Villain": {"Grizzly Bears", lands("Forest", 1), false},
	} {
		g := mustGameAt(t, mainPhase([]string{c.spell}, append(c.lands, permanentsNamed("Tombstone, Career Criminal")...)...))

		err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{})

		if got := err == nil; got != c.cast {
			t.Errorf("%s: cast = %t (%v), want %t", name, got, err, c.cast)
		}
	}

	g := mustGameAt(t, opponentsTurn("The Frightful Four", []string{"Swamp", "Swamp", "Swamp"}, "Tombstone, Career Criminal"))
	if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{}); err == nil {
		t.Error("an opponent cast a Villain spell with a mana less than its cost")
	}
}
