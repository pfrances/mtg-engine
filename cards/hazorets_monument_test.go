package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestHazoretsMonumentMakesRedCreatureSpellsCostOneLess checks "Red creature spells you cast cost {1} less to cast.".
func TestHazoretsMonumentMakesRedCreatureSpellsCostOneLess(t *testing.T) {
	t.Parallel()

	got := []int{
		genericCostWith(t, "Hill Giant", permanentsNamed("Hazoret's Monument")...),
		genericCostWith(t, "Grizzly Bears", permanentsNamed("Hazoret's Monument")...),
		genericCostWith(t, "Mana Geyser", permanentsNamed("Hazoret's Monument")...),
		genericCostWith(t, "Hill Giant", opponents("Hazoret's Monument")...),
	}

	if want := []int{2, 1, 3, 3}; !slices.Equal(got, want) {
		t.Errorf("generic of a red creature, a green one, a red sorcery and a red creature with an opponent's Monument = %v, want %v", got, want)
	}
}

// TestHazoretsMonumentLootsAsYouCastACreatureSpell checks "Whenever you cast a creature spell, you may discard a card. If you do, draw a card.".
func TestHazoretsMonumentLootsAsYouCastACreatureSpell(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		hand      []string
		chooser   engine.Chooser
		graveyard []string
		cards     int
	}{
		{name: "a_creature_spell", hand: []string{"Grizzly Bears", "Island"}, graveyard: []string{"Island"}, cards: 1},
		{name: "declined", hand: []string{"Grizzly Bears", "Island"}, chooser: decliner{declined: []model.Action{model.ActionDiscard}}, cards: 1},
		{name: "nothing_to_discard", hand: []string{"Grizzly Bears"}},
		{name: "a_noncreature_spell", hand: []string{"Sol Ring", "Island"}, cards: 1},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameChoosingAt(t, tc.chooser, mainPhase(tc.hand, permanentsNamed("Hazoret's Monument", "Forest", "Forest")...))

			mustCastFromHandAndResolve(t, g)

			if got := names(g, g.Graveyard(0)); !slices.Equal(got, tc.graveyard) {
				t.Errorf("Graveyard(0) = %q, want %q", got, tc.graveyard)
			}
			if got := handSize(g); got != tc.cards {
				t.Errorf("hand = %q, want %d cards", names(g, g.Hand(0)), tc.cards)
			}
		})
	}
}

// TestHazoretsMonumentIgnoresAnOpponentsCreatureSpell checks the "you" of "Whenever you cast a creature spell".
func TestHazoretsMonumentIgnoresAnOpponentsCreatureSpell(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Island"}, permanentsNamed("Hazoret's Monument")...)
	s.Active = 1
	s.Players[1].Hand = []string{"Grizzly Bears"}
	s.Battlefield = append(s.Battlefield, opponents("Forest", "Forest")...)
	g := mustGameAt(t, s)

	if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(1, Grizzly Bears) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := names(g, g.Hand(0)); !slices.Equal(got, []string{"Island"}) {
		t.Errorf("Hand(0) = %q, want the Island kept", got)
	}
}
