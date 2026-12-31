package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestBreachingDragonstormCastsTheFirstNonlandCardOrPutsItIntoYourHand checks "exile cards from the top of your library until you exile a nonland card. You may cast
// it without paying its mana cost if that spell's mana value is 8 or less. If you don't, put that card into your hand.".
func TestBreachingDragonstormCastsTheFirstNonlandCardOrPutsItIntoYourHand(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		card      string
		chooser   engine.Chooser
		hand      []string
		permanent int
	}{
		{name: "cast", card: "Grizzly Bears", permanent: 1},
		{name: "declined", card: "Grizzly Bears", chooser: decliner{declined: []model.Action{model.ActionCast}}, hand: []string{"Grizzly Bears"}},
		{name: "mana_value_8", card: "Avacyn, Angel of Hope", permanent: 1},
		{name: "mana_value_above_8", card: "Blasphemous Act", hand: []string{"Blasphemous Act"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			s := mainPhase([]string{"Breaching Dragonstorm"}, lands("Mountain", 5)...)
			s.Players[0].Library = engine.NewLibrary("Hill Giant", tc.card, "Island")
			g := mustGameChoosingAt(t, tc.chooser, s)

			mustCastFromHandAndResolve(t, g)

			if got := names(g, g.Hand(0)); !slices.Equal(got, tc.hand) {
				t.Errorf("Hand(0) = %q, want %q", got, tc.hand)
			}
			if got := countNamed(g, 0, tc.card); got != tc.permanent {
				t.Errorf("%d %s on the battlefield, want %d", got, tc.card, tc.permanent)
			}
			if got := names(g, g.Exile()); !slices.Equal(got, []string{"Island"}) {
				t.Errorf("Exile() = %q, want the Island", got)
			}
			if got := names(g, g.Library(0)); !slices.Equal(got, []string{"Hill Giant"}) {
				t.Errorf("Library(0) = %q, want Hill Giant", got)
			}
		})
	}
}

// TestBreachingDragonstormReturnsAsADragonOfItsControllerEnters checks "When a Dragon you control enters, return this enchantment to its owner's hand.".
func TestBreachingDragonstormReturnsAsADragonOfItsControllerEnters(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		caster   model.PlayerID
		card     string
		returned bool
	}{
		{name: "your_Dragon", card: "Rapacious Dragon", returned: true},
		{name: "a_creature_that_is_no_Dragon", card: "Hill Giant"},
		{name: "an_opponents_Dragon", caster: 1, card: "Rapacious Dragon"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			permanents := append(lands("Mountain", 5), engine.Permanent{Card: "Breaching Dragonstorm"})
			permanents = append(permanents, opponents("Mountain", "Mountain", "Mountain", "Mountain", "Mountain")...)
			s := mainPhase(nil, permanents...)
			s.Active = tc.caster
			s.Players[tc.caster].Hand = []string{tc.card}
			g := mustGameAt(t, s)

			if err := g.CastSpell(tc.caster, g.Hand(tc.caster)[0], engine.CastChoices{}); err != nil {
				t.Fatalf("CastSpell() returned unexpected error: %v", err)
			}
			mustResolveStack(t, g)

			if got := slices.Contains(names(g, g.Hand(0)), "Breaching Dragonstorm"); got != tc.returned {
				t.Errorf("returned = %t, want %t", got, tc.returned)
			}
		})
	}
}
