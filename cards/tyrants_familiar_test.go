package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestTyrantsFamiliarWithYourCommanderDealsSevenToADefendingCreature checks "Lieutenant — As long as you control your commander, this creature gets +2/+2 and
// has "Whenever this creature attacks, it deals 7 damage to target creature defending player controls."".
func TestTyrantsFamiliarWithYourCommanderDealsSevenToADefendingCreature(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		commander engine.Permanent
		pt        [2]int
		left      int // the defending player's Craw Giants
	}{
		{name: "your_commander", commander: engine.Permanent{Card: "Tobias Andrion"}, pt: [2]int{7, 7}},
		{name: "your_commander_under_an_opponents_control", commander: engine.Permanent{Card: "Tobias Andrion", EnteredUnder: 2}, pt: [2]int{5, 5}, left: 1},
		{name: "no_commander", commander: engine.Permanent{Card: "Grizzly Bears"}, pt: [2]int{5, 5}, left: 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			s := threePlayers(
				engine.Permanent{Card: "Tyrant's Familiar"}, tc.commander,
				engine.Permanent{Card: "Craw Giant", Owner: 1, EnteredUnder: 1}, engine.Permanent{Card: "Craw Giant", Owner: 2, EnteredUnder: 2},
			)
			for i := range s.Players {
				s.Players[i].Commanders = []engine.Commander{{Card: "Tobias Andrion"}} // in the command zone, unless it is on the battlefield
			}
			g := mustGameOfFormatAt(t, model.FormatCommander, leavingCommandersWhereTheyGo{}, s)
			familiar := mustPermanentNamed(t, g, 0, "Tyrant's Familiar")

			mustPassTo(t, g, g.Turn(), model.StepDeclareAttackers)
			mustDeclareAttackers(t, g, model.Attack{Attacker: familiar.ID, Defender: 2}) // the last opponent: another one's creature would be offered first
			mustResolveStack(t, g)

			if got := powerToughness(t, g, "Tyrant's Familiar"); got != tc.pt {
				t.Errorf("Tyrant's Familiar = %v, want %v", got, tc.pt)
			}
			if got := countNamed(g, 2, "Craw Giant"); got != tc.left {
				t.Errorf("defending player's Craw Giants = %d, want %d", got, tc.left)
			}
			if got := countNamed(g, 1, "Craw Giant"); got != 1 {
				t.Errorf("other opponent's Craw Giants = %d, want 1", got)
			}
		})
	}
}
