package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestTheBeaconOfKahlessBeforeAnyoneAttacks checks "{T}: Add one mana of any color." and "Battlefront — {T}: Choose a color. Add an amount of mana of that color equal to the number of
// opponents you attacked this turn." before its controller attacks anyone: one mana, and nothing.
func TestTheBeaconOfKahlessBeforeAnyoneAttacks(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name    string
		ability int
		want    int
	}{
		{name: "any color", ability: 0, want: 1},
		{name: "no one attacked", ability: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			s := battlefrontStart("Hill Giant")
			s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "The Beacon of Kahless"})
			g := mustGameAt(t, s)

			beacon := g.Permanents(0)[2]
			if err := g.TapForMana(0, beacon, engine.ManaChoice{Ability: tc.ability, Color: model.ColorRed}); err != nil {
				t.Fatalf("TapForMana(0, The Beacon of Kahless, {Ability: %d}) returned unexpected error: %v", tc.ability, err)
			}
			if got := mustPlayer(t, g, 0).ManaPool[model.ColorRed]; got != tc.want {
				t.Errorf("Player(0).ManaPool[Red] = %d, want %d", got, tc.want)
			}
		})
	}
}

// TestTheBeaconOfKahlessAddsManaForEachOpponentAttacked checks "Add an amount of mana of that color equal to the number of opponents you attacked this turn.": after attacking two
// opponents, {R}{R}.
func TestTheBeaconOfKahlessAddsManaForEachOpponentAttacked(t *testing.T) {
	t.Parallel()

	s := battlefrontStart("Hill Giant")
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "The Beacon of Kahless"})
	g := mustGameAt(t, s)
	mustAttackBoth(t, g)
	mustPassTo(t, g, 3, model.StepPostcombatMain)

	beacon := g.Permanents(0)[2]
	if err := g.TapForMana(0, beacon, engine.ManaChoice{Ability: 1, Color: model.ColorRed}); err != nil {
		t.Fatalf("TapForMana(0, The Beacon of Kahless, {Ability: 1}) returned unexpected error: %v", err)
	}
	if got := mustPlayer(t, g, 0).ManaPool[model.ColorRed]; got != 2 {
		t.Errorf("Player(0).ManaPool[Red] = %d, want 2", got)
	}
}
