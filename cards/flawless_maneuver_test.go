package cards_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

// TestFlawlessManeuverIsCastWithoutPayingItsManaCostWithACommander checks "If you control a commander, you may cast this spell without paying its mana cost.
// Creatures you control gain indestructible until end of turn." (118.9): a commander on the battlefield under their control, theirs or not (903.3d),
// and player 0 has no land.
func TestFlawlessManeuverIsCastWithoutPayingItsManaCostWithACommander(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name      string
		commander engine.Permanent
	}{
		{name: "their_own", commander: engine.Permanent{Card: "Tobias Andrion"}},
		{name: "an_opponents_that_they_control", commander: engine.Permanent{Card: "Tobias Andrion", Owner: 1, EnteredUnder: 0}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustFlawlessManeuverGame(t, engine.Permanent{Card: "Grizzly Bears"}, tc.commander)
			maneuver := g.Hand(0)[0]

			if got := len(payableCasts(g, maneuver)); got != 1 {
				t.Errorf("Actions(0) lists %d ways to pay for Flawless Maneuver, want 1", got)
			}
			if err := g.CastSpell(0, maneuver, withoutPaying()); err != nil {
				t.Fatalf("CastSpell(0, Flawless Maneuver, without paying) returned unexpected error: %v", err)
			}
			mustResolveStack(t, g)
			if bears := mustPermanentNamed(t, g, 0, "Grizzly Bears"); !bears.Keywords.Has(model.KeywordIndestructible) {
				t.Errorf("Grizzly Bears keywords = %v, want indestructible", bears.Keywords)
			}
		})
	}
}

// TestFlawlessManeuverIsNotCastWithoutPayingItsManaCostWithoutACommander checks "If you control a commander" (903.3d): a commander that an opponent
// controls, or that is in the command zone, isn't one player 0 controls.
func TestFlawlessManeuverIsNotCastWithoutPayingItsManaCostWithoutACommander(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name        string
		battlefield []engine.Permanent
	}{
		{name: "their_own_that_an_opponent_controls", battlefield: []engine.Permanent{{Card: "Tobias Andrion", Owner: 0, EnteredUnder: 1}}},
		{name: "their_own_in_the_command_zone"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustFlawlessManeuverGame(t, tc.battlefield...)
			maneuver := g.Hand(0)[0]

			if got := len(payableCasts(g, maneuver)); got != 0 {
				t.Errorf("Actions(0) lists %d ways to pay for Flawless Maneuver, want none", got)
			}
			if err := g.CastSpell(0, maneuver, withoutPaying()); !errors.Is(err, engine.ErrNoPermission) {
				t.Errorf("CastSpell(0, Flawless Maneuver, without paying) error = %v, want %v", err, engine.ErrNoPermission)
			}
		})
	}
}

// mustFlawlessManeuverGame is a commander game in player 0's main phase, in which they have Flawless Maneuver in hand and what is given on the battlefield.
func mustFlawlessManeuverGame(t *testing.T, battlefield ...engine.Permanent) *engine.Game {
	t.Helper()

	return mustGameOfFormatAt(t, model.FormatCommander, nil, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 40, Commanders: []engine.Commander{{Card: "Tobias Andrion"}}, Hand: []string{"Flawless Maneuver"}, Library: engine.NewLibrary("Island")},
			{Life: 40, Commanders: []engine.Commander{{Card: "Tobias Andrion"}}, Library: engine.NewLibrary("Island")},
		},
		Battlefield: battlefield,
	})
}

// withoutPaying is the choice to cast a spell without paying its mana cost.
func withoutPaying() engine.CastChoices {
	return engine.CastChoices{Way: spellcast.Way{AlternativeCost: model.AlternativeCostKindWithoutPayingManaCost}}
}
