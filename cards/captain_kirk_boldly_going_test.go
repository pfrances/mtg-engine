package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestCaptainKirkFindsABasicLandOrTheStarshipEnterprise checks "Whenever Captain Kirk enters or attacks, search your library and/or graveyard for a basic land card or a card
// named Starship Enterprise, reveal it, and put it into your hand.": Dryad Arbor, a land that isn't basic, isn't found.
func TestCaptainKirkFindsABasicLandOrTheStarshipEnterprise(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name               string
		attacks            bool
		graveyard, library []string
		hand, left         []string
	}{
		{name: "enters, from the graveyard", graveyard: []string{"Dryad Arbor", "Island"}, library: []string{"Plains"}, hand: []string{"Island"}, left: []string{"Plains"}},
		{name: "enters, from the library", graveyard: []string{"Dryad Arbor"}, library: []string{"Dryad Arbor", "Starship Enterprise"}, hand: []string{"Starship Enterprise"}, left: []string{"Dryad Arbor"}},
		{name: "attacks", attacks: true, library: []string{"Plains"}, hand: []string{"Plains"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			s := searchStart("Captain Kirk, Boldly Going", test.library...)
			s.Players[0].Graveyard = test.graveyard
			s.Battlefield = []engine.Permanent{{Card: "Forest"}, {Card: "Forest"}, {Card: "Plains"}, {Card: "Island"}}
			if test.attacks {
				s.Players[0].Hand = nil
				s.Battlefield = []engine.Permanent{{Card: "Captain Kirk, Boldly Going"}}
			}
			g := mustGameAt(t, s)

			if test.attacks {
				mustAttackWithFirstAndResolve(t, g)
			} else {
				mustCastFromHandAndResolve(t, g)
			}

			if got := names(g, g.Hand(0)); !slices.Equal(got, test.hand) {
				t.Errorf("Hand(0) = %q, want %q", got, test.hand)
			}
			if got := names(g, g.Library(0)); !slices.Equal(got, test.left) {
				t.Errorf("Library(0) = %q, want %q", got, test.left)
			}
		})
	}
}

// TestCaptainKirkShufflesTheLibraryOnlyWhenSearched checks "search your library and/or graveyard ... If you search your library this way, shuffle." (701.24a):
// the library is shuffled when searched, even if nothing is found or the card came from the graveyard, and left as it is when the player declines to search it.
func TestCaptainKirkShufflesTheLibraryOnlyWhenSearched(t *testing.T) {
	t.Parallel()

	noSearch := decliner{declined: []model.Action{model.ActionSearch}}
	for _, test := range []struct {
		name            string
		graveyard, hand []string
		chooser         engine.Chooser
		shuffled        bool
	}{
		{name: "nothing found", shuffled: true},
		{name: "from the graveyard, then searched", graveyard: []string{"Island"}, hand: []string{"Island"}, shuffled: true},
		{name: "search declined", chooser: noSearch},
		{name: "from the graveyard, search declined", graveyard: []string{"Island"}, hand: []string{"Island"}, chooser: noSearch},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			library := []string{"Sol Ring", "Grizzly Bears", "Counterspell", "Dismember", "Farseek", "Rout", "Silence", "Berserk"}
			s := searchStart("Captain Kirk, Boldly Going", library...)
			s.Players[0].Graveyard = test.graveyard
			s.Battlefield = []engine.Permanent{{Card: "Forest"}, {Card: "Forest"}, {Card: "Plains"}, {Card: "Island"}}
			g := mustGameChoosingAt(t, test.chooser, s)

			mustCastFromHandAndResolve(t, g)

			if got := names(g, g.Hand(0)); !slices.Equal(got, test.hand) {
				t.Errorf("Hand(0) = %q, want %q", got, test.hand)
			}
			if got := names(g, g.Library(0)); slices.Equal(got, library) == test.shuffled {
				t.Errorf("Library(0) = %q, want it shuffled: %t", got, test.shuffled)
			}
		})
	}
}

// TestCaptainKirkGivesSpacecraftCreaturesPlusThree checks "Spacecraft creatures you control get +3/+3.".
func TestCaptainKirkGivesSpacecraftCreaturesPlusThree(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20}, {Life: 20}},
		Battlefield: []engine.Permanent{
			{Card: "Captain Kirk, Boldly Going"}, {Card: "Grizzly Bears"},
			{Card: "Fell Gravship", Counters: model.CountersOf(model.CounterKindCharge, 8)},
		},
	})

	if o := mustPermanentNamed(t, g, 0, "Grizzly Bears"); o.Power != 2 || o.Toughness != 2 {
		t.Errorf("Grizzly Bears is %d/%d, want 2/2", o.Power, o.Toughness)
	}
	if o := mustPermanentNamed(t, g, 0, "Fell Gravship"); o.Power != 6 || o.Toughness != 5 {
		t.Errorf("Fell Gravship is %d/%d, want 6/5", o.Power, o.Toughness)
	}
}
