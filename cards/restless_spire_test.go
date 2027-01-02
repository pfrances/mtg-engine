package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/model"
)

// TestRestlessSpireIsABlueAndRedElementalWithFirstStrikeInItsControllersTurn checks "Until end of turn, this land becomes a 2/1 blue and red Elemental creature with "During your turn,
// this creature has first strike." It's still a land.": it has first strike in its controller's turn only.
func TestRestlessSpireIsABlueAndRedElementalWithFirstStrikeInItsControllersTurn(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name        string
		active      model.PlayerID
		firstStrike bool
	}{
		{name: "your turn", active: 0, firstStrike: true},
		{name: "an opponent's turn", active: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			start := mainPhase(nil, permanentsNamed("Island", "Mountain", "Restless Spire")...)
			start.Active = tc.active
			g := mustGameAt(t, start)
			spire := mustPermanentNamed(t, g, 0, "Restless Spire").ID
			if tc.active == 1 {
				mustPass(t, g, 1) // player 0 has priority next
			}

			mustActivateAndResolve(t, g, "Restless Spire", restlessAbility)

			o := mustObject(t, g, spire)
			if o.Colors != model.NewColors(model.ColorBlue, model.ColorRed) || o.Types != model.NewTypeSet(model.CardTypeLand, model.CardTypeCreature) || !o.Subtypes.Has("Elemental") ||
				o.Power != 2 || o.Toughness != 1 || o.Keywords.Has(model.KeywordFirstStrike) != tc.firstStrike {
				t.Errorf("Restless Spire activated: colors %v, types %v, subtypes %v, %d/%d, keywords %v; want a blue and red Elemental land creature 2/1, first strike %t",
					o.Colors, o.Types, o.Subtypes, o.Power, o.Toughness, o.Keywords, tc.firstStrike)
			}
		})
	}
}

// TestRestlessSpireScriesAsItAttacks checks "Whenever this land attacks, scry 1.".
func TestRestlessSpireScriesAsItAttacks(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, bottomer{}, mainPhase(nil, permanentsNamed("Island", "Mountain", "Restless Spire")...))
	spire := mustPermanentNamed(t, g, 0, "Restless Spire").ID
	library := names(g, g.Library(0))

	mustActivateAndResolve(t, g, "Restless Spire", restlessAbility)
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	mustDeclareAttackers(t, g, model.Attack{Attacker: spire, Defender: 1})
	mustResolveStack(t, g)

	top := len(library) - 1
	if got, want := names(g, g.Library(0)), append([]string{library[top]}, library[:top]...); !slices.Equal(got, want) {
		t.Errorf("Library(0) = %q, want %q: its top card on the bottom", got, want)
	}
}
