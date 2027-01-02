package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestMosswortBridgeHidesACardAway checks hideaway 4 (702.75a) and "this land enters tapped": one of the top four cards is exiled face down, with no
// characteristics (406.3a), and the other three go to the bottom of the library.
func TestMosswortBridgeHidesACardAway(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, searchStart("Mosswort Bridge", "Mountain", "Island", "Plains", "Swamp", "Serra Angel"))

	if _, err := g.PlayLand(0, g.Hand(0)[0]); err != nil {
		t.Fatalf("PlayLand(0, Mosswort Bridge) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := names(g, g.Exile()); !slices.Equal(got, []string{""}) {
		t.Errorf("the names of the cards of Exile() = %q, want one card with none", got)
	}
	if got := g.Library(0); len(got) != 4 || mustObject(t, g, got[3]).Name != "Mountain" {
		t.Errorf("Library(0) = %v, want Mountain on top of the three other cards looked at", names(g, got))
	}
	if o := mustPermanentNamed(t, g, 0, "Mosswort Bridge"); !o.Tapped {
		t.Error("Mosswort Bridge is untapped, want it to enter tapped")
	}
}

// TestMosswortBridgePlaysTheHiddenCard checks "you may play the exiled card without paying its mana cost if creatures you control have total power 10 or greater":
// a spell is cast as the ability resolves (608.2g), and one that isn't played stays face down (406.3a).
func TestMosswortBridgePlaysTheHiddenCard(t *testing.T) {
	t.Parallel()

	twelve := []string{"Colossal Dreadmaw", "Colossal Dreadmaw"}
	for _, tc := range []struct {
		name      string
		chooser   engine.Chooser
		creatures []string
		wantExile []string
		wantAngel bool
	}{
		{name: "twelve_power", creatures: twelve, wantAngel: true},
		{name: "six_power", creatures: twelve[:1], wantExile: []string{""}},
		{name: "declined", chooser: decliner{declined: []model.Action{model.ActionCast}}, creatures: twelve, wantExile: []string{""}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustHideAway(t, tc.chooser, "Serra Angel", tc.creatures...)

			mustActivateBridge(t, g)

			if got := names(g, g.Exile()); !slices.Equal(got, tc.wantExile) {
				t.Errorf("the names of the cards of Exile() = %q, want %q", got, tc.wantExile)
			}
			if got := slices.Contains(names(g, g.Permanents(0)), "Serra Angel"); got != tc.wantAngel {
				t.Errorf("Serra Angel on the battlefield = %t, want %t", got, tc.wantAngel)
			}
		})
	}
}

// TestMosswortBridgePlaysAHiddenLand checks that a land is played only if its controller has a land play left (305.2b) and it is their turn (305.3).
func TestMosswortBridgePlaysAHiddenLand(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name       string
		before     func(t *testing.T, g *engine.Game)
		wantPlayed bool
	}{
		{name: "land_play_left", before: func(*testing.T, *engine.Game) {}, wantPlayed: true},
		{name: "land_already_played", before: func(t *testing.T, g *engine.Game) {
			t.Helper()

			if _, err := g.PlayLand(0, g.Hand(0)[0]); err != nil {
				t.Fatalf("PlayLand(0, Island) returned unexpected error: %v", err)
			}
		}},
		{name: "another_players_turn", before: func(t *testing.T, g *engine.Game) {
			t.Helper()

			mustPassTo(t, g, 6, model.StepPrecombatMain)
			g.PassPriority()
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustHideAway(t, nil, "Forest", "Colossal Dreadmaw", "Colossal Dreadmaw")
			tc.before(t, g)

			mustActivateBridge(t, g)

			if got := len(g.Exile()) == 0; got != tc.wantPlayed {
				t.Errorf("Exile() = %q, played = %t, want %t", names(g, g.Exile()), got, tc.wantPlayed)
			}
		})
	}
}

// TestMosswortBridgePlayingAHiddenLandUsesTheLandPlay checks that the hidden land played takes one of its controller's land plays (305.2b).
func TestMosswortBridgePlayingAHiddenLandUsesTheLandPlay(t *testing.T) {
	t.Parallel()

	g := mustHideAway(t, nil, "Forest", "Colossal Dreadmaw", "Colossal Dreadmaw")

	mustActivateBridge(t, g)

	if _, err := g.PlayLand(0, g.Hand(0)[0]); err == nil {
		t.Error("PlayLand(0) returned no error after the hidden land was played, want one")
	}
}

// TestMosswortBridgeHidesANightmareWithoutItsAbilities checks that a card exiled face down has no characteristic-defining ability either (406.3a, 604.3):
// a hidden Nightmare's power and toughness don't count its owner's Swamps.
func TestMosswortBridgeHidesANightmareWithoutItsAbilities(t *testing.T) {
	t.Parallel()

	g := mustHideAway(t, nil, "Nightmare", "Swamp")

	o, ok := g.Object(g.Exile()[0])
	if !ok || o.Name != "" || o.ManaValue != 0 || o.Power != 0 || o.Toughness != 0 {
		t.Errorf("Object(hidden) = %q, mana value %d, %d/%d, want no name and 0, 0/0", o.Name, o.ManaValue, o.Power, o.Toughness)
	}
}

// TestMosswortBridgeControllerLooksAtTheHiddenCard checks "The player who controls the permanent that exiled this card may look at this card" (702.75a):
// player 1 sees the card Mosswort Bridge exiled once Confiscate gives them the Bridge, and goes on seeing it once Beast Within has destroyed Confiscate (406.3),
// as player 0, who exiled it, does throughout.
func TestMosswortBridgeControllerLooksAtTheHiddenCard(t *testing.T) {
	t.Parallel()

	players := []engine.PlayerStart{{Life: 20}, {Life: 20, Hand: []string{"Confiscate", "Beast Within"}}}
	var battlefield []engine.Permanent
	for _, land := range []string{"Island", "Island", "Island", "Island", "Island", "Island", "Forest", "Forest", "Forest"} {
		battlefield = append(battlefield, engine.Permanent{Card: land, Owner: 1, EnteredUnder: 1})
	}
	g := mustHideAwayUnder(t, nil, "Mosswort Bridge", "Colossal Dreadmaw", players, battlefield)
	bridge, hidden := mustPermanentNamed(t, g, 0, "Mosswort Bridge").ID, g.Exile()[0]
	wantSeenBy := func(when string, want ...string) {
		t.Helper()

		for p, name := range want {
			if o, _ := g.ViewOf(model.PlayerID(p)).Object(hidden); o.Name != name {
				t.Errorf("%s, ViewOf(%d).Object(the exiled card) = %q, want %q", when, p, o.Name, name)
			}
		}
	}
	wantSeenBy("once exiled", "Colossal Dreadmaw", "")
	cast := func(target model.ObjectID) {
		t.Helper()

		if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(target)}}}); err != nil {
			t.Fatalf("CastSpell(1, %s) returned unexpected error: %v", mustObject(t, g, g.Hand(1)[0]).Name, err)
		}
		mustResolveStack(t, g)
	}
	mustPassTo(t, g, g.Turn()+1, model.StepPrecombatMain)

	cast(bridge)
	wantSeenBy("once Confiscate gives player 1 the Bridge", "Colossal Dreadmaw", "Colossal Dreadmaw")

	cast(mustPermanentNamed(t, g, 1, "Confiscate").ID)
	mustPermanentNamed(t, g, 0, "Mosswort Bridge")
	wantSeenBy("once the Bridge is player 0's again", "Colossal Dreadmaw", "Colossal Dreadmaw")
}

// mustHideAway is [mustHideAwayUnder] for Mosswort Bridge, the creatures being player 0's.
func mustHideAway(t *testing.T, chooser engine.Chooser, card string, creatures ...string) *engine.Game {
	t.Helper()

	battlefield := []engine.Permanent{{Card: "Forest"}}
	for _, c := range creatures {
		battlefield = append(battlefield, engine.Permanent{Card: c})
	}
	return mustHideAwayUnder(t, chooser, "Mosswort Bridge", card, []engine.PlayerStart{{Life: 20}, {Life: 20}}, battlefield)
}

// mustActivateBridge is [mustActivateHideaway] for Mosswort Bridge.
func mustActivateBridge(t *testing.T, g *engine.Game) {
	t.Helper()

	mustActivateHideaway(t, g, "Mosswort Bridge")
}

// TestMosswortBridgeCastsTheCardWithItsAdditionalCost checks 406.3a: Thrill of Possibility, cast from face down in exile, still has you discard a card.
func TestMosswortBridgeCastsTheCardWithItsAdditionalCost(t *testing.T) {
	t.Parallel()

	g := mustHideAway(t, nil, "Thrill of Possibility", "Colossal Dreadmaw", "Colossal Dreadmaw")
	before := len(g.Hand(0))

	mustActivateBridge(t, g)

	if got := len(g.Hand(0)) - before; before < 1 || got != 1 || len(g.Exile()) != 0 {
		t.Errorf("hand of %d changed by %+d with %d cards exiled, want one discarded, two drawn and none exiled", before, got, len(g.Exile()))
	}
}

// TestMosswortBridgeCantCastACardThatProhibitsIt checks 406.3a and 601.3: Serra Avenger can't be cast before your fourth turn, from face down in exile either.
func TestMosswortBridgeCantCastACardThatProhibitsIt(t *testing.T) {
	t.Parallel()

	g := mustHideAway(t, nil, "Serra Avenger", "Colossal Dreadmaw", "Colossal Dreadmaw")

	mustActivateBridge(t, g)

	if got := len(g.Exile()); got != 1 {
		t.Errorf("len(Exile()) = %d, want Serra Avenger still there", got)
	}
}
