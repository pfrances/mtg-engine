package engine_test

// The one order of timestamps (613.7): objects that receive a timestamp at the same time (613.7m).

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// newTimestampGame returns a game of two players in player 0's precombat main phase, whose players order the timestamps of their objects as order names them,
// and the choices of that order they were asked.
func newTimestampGame(t *testing.T, order []string, cards ...*model.OracleCard) (*engine.Game, *[]choices.Choice) {
	t.Helper()

	asked := new([]choices.Choice)
	cfg, decks := testConfig(t, cards...)
	cfg.Chooser = picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionOrderTimestamps {
			return nil
		}
		*asked = append(*asked, c)
		return byName(v, c, order...)
	}}
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	return g, asked
}

// mustCastOpenTheVaults has player 0 cast Open the Vaults, "Return all artifact and enchantment cards from all graveyards to the battlefield under their owners' control.",
// and the spell resolve.
func mustCastOpenTheVaults(t *testing.T, g *engine.Game) {
	t.Helper()

	white, generic := model.ColorWhite, model.ColorColorless
	mustCastWith(t, g, 0, "Open the Vaults", engine.CastChoices{}, white, white, generic, generic, generic, generic)
	mustResolveStack(t, g)
}

// TestRule613_7m_APlayerChoosesTheTimestampOrderOfTheirObjectsEnteringAtOnce checks 613.7m, 101.4c, 613.7d: Open the Vaults returns player 0's Opalescence and Humility
// to the battlefield at once, and player 0, the active player, chooses the order of their timestamps. Humility's effect in layer 7b sets the base power and toughness
// of the creatures to 1/1, and Opalescence's sets Humility's to 4/4, its mana value: the later one decides what Humility is.
func TestRule613_7m_APlayerChoosesTheTimestampOrderOfTheirObjectsEnteringAtOnce(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name   string
		order  []string
		wantPT int
	}{
		{name: "humility_earlier", order: []string{"Humility", "Opalescence"}, wantPT: 4},
		{name: "opalescence_earlier", order: []string{"Opalescence", "Humility"}, wantPT: 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			g, asked := newTimestampGame(t, test.order)
			engine.PutInGraveyard(g, 0, "Opalescence")
			engine.PutInGraveyard(g, 0, "Humility")
			mustCastOpenTheVaults(t, g)

			if !onBattlefield(g, 0, "Humility") || !onBattlefield(g, 0, "Opalescence") {
				t.Fatalf("Permanents(0) = %q, want Humility and Opalescence", permanentNames(g, 0))
			}
			wantPT(t, g, permanentNamed(g, 0, "Humility"), test.wantPT, test.wantPT)
			if len(*asked) != 1 || (*asked)[0].Player != 0 || len((*asked)[0].Options) != 2 {
				t.Errorf("choices of the order of timestamps = %+v, want one of player 0's, of their two enchantments", *asked)
			}
		})
	}
}

// TestRule613_7m_ObjectsEnteringAtOnceReceiveTimestampsInAPNAPOrder checks 613.7m, 101.4: Open the Vaults returns player 0's Humility and player 1's Opalescence
// at once: player 0's, the active player's, receives the earlier timestamp, and Opalescence's effect, the later, makes Humility 4/4.
// Each player has one object entering, so neither is asked an order.
func TestRule613_7m_ObjectsEnteringAtOnceReceiveTimestampsInAPNAPOrder(t *testing.T) {
	t.Parallel()

	g, asked := newTimestampGame(t, nil)
	engine.PutInGraveyard(g, 0, "Humility")
	engine.PutInGraveyard(g, 1, "Opalescence")
	mustCastOpenTheVaults(t, g)

	if !onBattlefield(g, 0, "Humility") || !onBattlefield(g, 1, "Opalescence") {
		t.Fatalf("Permanents(0) = %q, Permanents(1) = %q, want Humility under player 0 and Opalescence under player 1", permanentNames(g, 0), permanentNames(g, 1))
	}
	wantPT(t, g, permanentNamed(g, 0, "Humility"), 4, 4)
	wantCreature(t, g, permanentNamed(g, 1, "Opalescence"), false, "Opalescence")
	if len(*asked) != 0 {
		t.Errorf("choices of the order of timestamps = %+v, want none", *asked)
	}
}

// TestRule303_4f_AnAuraCantEnchantWhatEntersTheBattlefieldWithIt checks 303.4f and the Open the Vaults ruling (2020-08-07): the Aura put onto the battlefield
// can be attached only to what was there before the event; Darksteel Myr, an artifact creature entering with Control Magic, isn't, whichever has the earlier timestamp,
// so Control Magic, with nothing to enchant, stays in its owner's graveyard and the Myr enters under its owner's control.
func TestRule303_4f_AnAuraCantEnchantWhatEntersTheBattlefieldWithIt(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name      string
		auraOwner model.PlayerID
		order     []string
	}{
		{name: "owners_in_apnap_order", auraOwner: 1},
		{name: "one_owner_myr_earlier", auraOwner: 0, order: []string{"Darksteel Myr", "Control Magic"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			g, _ := newTimestampGame(t, test.order)
			engine.PutInGraveyard(g, 0, "Darksteel Myr")
			engine.PutInGraveyard(g, test.auraOwner, "Control Magic")
			mustCastOpenTheVaults(t, g)

			if !onBattlefield(g, 0, "Darksteel Myr") {
				t.Errorf("Permanents(0) = %q, want Darksteel Myr under player 0", permanentNames(g, 0))
			}
			if onBattlefield(g, test.auraOwner, "Control Magic") {
				t.Errorf("Permanents(%d) = %q, want Control Magic left in the graveyard", test.auraOwner, permanentNames(g, test.auraOwner))
			}
		})
	}
}
