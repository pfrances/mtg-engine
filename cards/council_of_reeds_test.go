package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const council = "Council of Reeds"

// TestCouncilOfReedsLegendRuleDoesntApplyToYourCreatures checks "The "legend rule" doesn't apply to creatures you control": neither to another player's creatures,
// nor to your permanents that aren't creatures (704.5j).
func TestCouncilOfReedsLegendRuleDoesntApplyToYourCreatures(t *testing.T) {
	t.Parallel()

	const padeem, spear = "Padeem, Consul of Innovation", "The Spear of Bashenga"
	theirs := engine.Permanent{Card: padeem, Owner: 1, EnteredUnder: 1}
	g := mustGameAt(t, mainPhase(nil, with([]engine.Permanent{theirs, theirs}, council, padeem, padeem, spear, spear)...))

	for name, want := range map[string]struct {
		player model.PlayerID
		count  int
	}{"your creatures": {0, 2}, "their creatures": {1, 1}} {
		if got := countNamed(g, want.player, padeem); got != want.count {
			t.Errorf("%s: %d Padeem, want %d", name, got, want.count)
		}
	}
	if got := countNamed(g, 0, spear); got != 1 {
		t.Errorf("%d Spears of Bashenga, want 1: they aren't creatures", got)
	}
}

// TestCouncilOfReedsCopiesItself checks "At the beginning of combat on your turn, if you've cast a noncreature spell this turn, create a token that's a copy of
// Council of Reeds", the copy staying as the legend rule doesn't apply to it.
func TestCouncilOfReedsCopiesItself(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		spell string // cast by player 0 in the turn, none if empty
		turn  int    // when they cast it
		want  int
	}{
		{name: "a_noncreature_spell", spell: "Opt", turn: 3, want: 2},
		{name: "no_spell", turn: 3, want: 1},
		{name: "a_creature_spell", spell: "Grizzly Bears", turn: 3, want: 1},
		{name: "on_an_opponents_turn", spell: "Opt", turn: 4, want: 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			hand := []string{}
			if tc.spell != "" {
				hand = []string{tc.spell}
			}
			g := mustGameAt(t, mainPhase(hand, permanentsNamed(council, "Island", "Forest")...))
			if tc.turn != 3 {
				mustPassTo(t, g, tc.turn, model.StepUpkeep)
				g.PassPriority() // player 1's, for player 0 to have it
			}
			if tc.spell != "" {
				if err := g.CastSpell(0, mustInHand(t, g, tc.spell), engine.CastChoices{}); err != nil {
					t.Fatalf("CastSpell(0, %s) returned unexpected error: %v", tc.spell, err)
				}
				mustResolveStack(t, g)
			}
			mustPassTo(t, g, tc.turn, model.StepPostcombatMain)

			if got := countNamed(g, 0, council); got != tc.want {
				t.Errorf("%d Councils of Reeds, want %d", got, tc.want)
			}
		})
	}
}
