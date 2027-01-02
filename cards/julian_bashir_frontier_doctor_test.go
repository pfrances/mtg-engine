package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestJulianBashirPutsACounterOnHimself checks "Whenever you draw your second card each turn, put a +1/+1 counter on Julian Bashir.".
func TestJulianBashirPutsACounterOnHimself(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, carefulStudyStart("Julian Bashir, Frontier Doctor"))

	mustCastFromHandAndResolve(t, g)

	julian := mustPermanentNamed(t, g, 0, "Julian Bashir, Frontier Doctor")
	if julian.Power != 2 || julian.Toughness != 2 {
		t.Errorf("Julian Bashir = %d/%d after the second card of the turn, want 2/2", julian.Power, julian.Toughness)
	}
}

// TestJulianBashirReturnsACreatureCardOfManaValueUpToHisPower checks "Whenever Julian Bashir attacks, return target creature card with mana value X or less
// from your graveyard to the battlefield, where X is Julian Bashir's power.".
func TestJulianBashirReturnsACreatureCardOfManaValueUpToHisPower(t *testing.T) {
	t.Parallel()

	const julianBashir = "Julian Bashir, Frontier Doctor"
	for _, c := range []struct {
		name            string
		counters        int
		yours, opponent []string // the graveyards
		left            int      // the cards of your graveyard afterwards
		want            []string // your permanents afterwards
	}{
		{name: "power_1", yours: []string{"Grizzly Bears", "Llanowar Elves"}, left: 1, want: []string{julianBashir, "Llanowar Elves"}},
		{name: "power_2", counters: 1, yours: []string{"Grizzly Bears", "Llanowar Elves"}, left: 1, want: []string{julianBashir, "Grizzly Bears"}},
		{name: "opponents_graveyard", yours: []string{"Grizzly Bears"}, opponent: []string{"Llanowar Elves"}, left: 1, want: []string{julianBashir}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			s := engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players: []engine.PlayerStart{{Life: 20, Graveyard: c.yours}, {Life: 20, Graveyard: c.opponent}},
				Battlefield: []engine.Permanent{
					{Card: julianBashir, Counters: model.CountersOf(model.CounterKindPlusOnePlusOne, c.counters)},
				},
			}
			g := mustGameAt(t, s)
			passRound(t, g) // precombat main
			passRound(t, g) // beginning of combat

			julian := mustPermanentNamed(t, g, 0, julianBashir)
			if err := g.DeclareAttackers(0, []model.Attack{{Attacker: julian.ID, Defender: 1}}); err != nil {
				t.Fatalf("DeclareAttackers(Julian Bashir) returned unexpected error: %v", err)
			}
			mustResolveStack(t, g)

			if got := names(g, g.Permanents(0)); !slices.Equal(got, c.want) {
				t.Errorf("Permanents(0) = %q, want %q", got, c.want)
			}
			if got := []int{len(g.Graveyard(0)), len(g.Graveyard(1))}; got[0] != c.left || got[1] != len(c.opponent) {
				t.Errorf("cards in the graveyards = %v, want [%d %d]", got, c.left, len(c.opponent))
			}
		})
	}
}
