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

// mustHideAway has player 0 play Mosswort Bridge with the card on top of their library, which hideaway exiles, the creatures being theirs, and pass to their next
// turn's precombat main phase, in which the Bridge is untapped.
func mustHideAway(t *testing.T, chooser engine.Chooser, card string, creatures ...string) *engine.Game {
	t.Helper()

	battlefield := []engine.Permanent{{Card: "Forest"}}
	for _, c := range creatures {
		battlefield = append(battlefield, engine.Permanent{Card: c})
	}
	g := mustGameChoosingAt(t, chooser, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Mosswort Bridge"}, Library: []string{"Mountain", "Island", "Island", "Plains", "Plains", "Swamp", card}},
			{Life: 20, Library: []string{"Island", "Island"}},
		},
		Battlefield: battlefield,
	})
	if _, err := g.PlayLand(0, g.Hand(0)[0]); err != nil {
		t.Fatalf("PlayLand(0, Mosswort Bridge) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	mustPassTo(t, g, 5, model.StepPrecombatMain)
	return g
}

// mustActivateBridge has player 0 activate Mosswort Bridge's "you may play the exiled card" and everyone pass until the stack is empty.
func mustActivateBridge(t *testing.T, g *engine.Game) {
	t.Helper()

	bridge := mustPermanentNamed(t, g, 0, "Mosswort Bridge").ID
	if err := g.ActivateAbility(0, bridge, 3, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(0, Mosswort Bridge, 3) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
}
