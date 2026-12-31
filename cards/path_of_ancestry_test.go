package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestPathOfAncestryScriesAsItsManaCastsAKindredCreature checks "When that mana is spent to cast a creature spell that shares a creature type with your commander, scry 1.":
// with Tobias Andrion, a Human Advisor, as the commander, in the command zone, the mana spent on Coppercoat Vanguard, a Human, triggers, and that spent on Grizzly Bears, a Bear,
// doesn't (106.6, 603.7).
func TestPathOfAncestryScriesAsItsManaCastsAKindredCreature(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name      string
		spell     string
		other     string // the land that pays the rest of the cost
		wantStack int
	}{
		{name: "a_human", spell: "Coppercoat Vanguard", other: "Plains", wantStack: 2},
		{name: "a_bear", spell: "Grizzly Bears", other: "Forest", wantStack: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := pathGame(t, tc.spell, tc.other)

			castWithPath(t, g, g.Permanents(0)[1])

			if got := len(g.Stack()); got != tc.wantStack {
				t.Errorf("after casting %s, len(Stack()) = %d, want %d", tc.spell, got, tc.wantStack)
			}
		})
	}
}

// TestPathOfAncestryReadsTheCommanderOnTheBattlefield checks that Coppercoat Vanguard, a Human, shares a creature type with Tobias Andrion on the battlefield too (903.3).
func TestPathOfAncestryReadsTheCommanderOnTheBattlefield(t *testing.T) {
	t.Parallel()

	g := pathGame(t, "Coppercoat Vanguard", "Plains", "Plains", "Island", "Island", "Island", "Island")
	mustCastFromCommandZone(t, g, g.Permanents(0)[2:])

	castWithPath(t, g, g.Permanents(0)[1])

	if got := len(g.Stack()); got != 2 {
		t.Errorf("after casting Coppercoat Vanguard, len(Stack()) = %d, want 2", got)
	}
}

// pathGame is player 0's main phase of a Commander game, with Tobias Andrion as both commanders, Path of Ancestry and the lands, in that order, and the spell in their hand.
func pathGame(t *testing.T, spell string, lands ...string) *engine.Game {
	t.Helper()

	start := engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 40, Hand: []string{spell}, Commanders: []engine.Commander{{Card: "Tobias Andrion"}}},
			{Life: 40, Commanders: []engine.Commander{{Card: "Tobias Andrion"}}},
		},
		Battlefield: []engine.Permanent{{Card: "Path of Ancestry"}},
	}
	for _, land := range lands {
		start.Battlefield = append(start.Battlefield, engine.Permanent{Card: land})
	}
	return mustGameOfFormatAt(t, model.FormatCommander, nil, start)
}

// castWithPath has player 0 cast the spell in their hand with a white mana of Path of Ancestry and the mana of the other land.
func castWithPath(t *testing.T, g *engine.Game, other model.ObjectID) {
	t.Helper()

	if err := g.TapForMana(0, g.Permanents(0)[0], engine.ManaChoice{Ability: 1, Color: model.ColorWhite}); err != nil {
		t.Fatalf("TapForMana(0, Path of Ancestry) returned unexpected error: %v", err)
	}
	if err := g.TapForMana(0, other, engine.ManaChoice{}); err != nil {
		t.Fatalf("TapForMana(0, %s) returned unexpected error: %v", mustObject(t, g, other).Name, err)
	}
	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, the spell) returned unexpected error: %v", err)
	}
}

// mustCastFromCommandZone taps the lands, casts player 0's commander with their mana and has it resolve.
func mustCastFromCommandZone(t *testing.T, g *engine.Game, lands []model.ObjectID) {
	t.Helper()

	for _, land := range lands {
		if err := g.TapForMana(0, land, engine.ManaChoice{}); err != nil {
			t.Fatalf("TapForMana(0, %d) returned unexpected error: %v", land, err)
		}
	}
	if err := g.CastSpell(0, g.CommandZone(0)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, the commander) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
}

// TestOmnathLocusOfTheVoidCountsTheManaLeftAsARiderIsRead checks 613.4c as mana is paid (601.2h): the rider of each Path of Ancestry mana reads the characteristics of the commander
// on the battlefield, one once the white mana of the generic cost has left the pool, and Omnath's +1/+1 counts what is left.
func TestOmnathLocusOfTheVoidCountsTheManaLeftAsARiderIsRead(t *testing.T) {
	t.Parallel()

	g := pathGame(t, "Brightspear Zealot", "Path of Ancestry", "Path of Ancestry", "Omnath, Locus of the Void", "Plains", "Island", "Island", "Island", "Island")
	mustCastFromCommandZone(t, g, g.Permanents(0)[4:9])
	for i, color := range []model.Color{model.ColorWhite, model.ColorWhite, model.ColorBlue} {
		if err := g.TapForMana(0, g.Permanents(0)[i], engine.ManaChoice{Ability: 1, Color: color}); err != nil {
			t.Fatalf("TapForMana(0, Path of Ancestry) returned unexpected error: %v", err)
		}
	}

	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Brightspear Zealot) returned unexpected error: %v", err)
	}

	if got := len(g.Stack()); got != 4 {
		t.Errorf("after casting Brightspear Zealot, len(Stack()) = %d, want 4", got)
	}
}
