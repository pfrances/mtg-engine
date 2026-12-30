package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestCommandBeaconPutsYourCommanderIntoYourHandFromTheCommandZone checks "{T}, Sacrifice this land: Put your commander into your hand from the command zone.".
func TestCommandBeaconPutsYourCommanderIntoYourHandFromTheCommandZone(t *testing.T) {
	t.Parallel()

	g := mustGameOfFormatAt(t, model.FormatCommander, leavingCommandersWhereTheyGo{}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 40, Commanders: []engine.Commander{{Card: "Tobias Andrion"}}},
			{Life: 40, Commanders: []engine.Commander{{Card: "Tobias Andrion"}}},
		},
		Battlefield: permanentsNamed("Command Beacon"),
	})
	beacon := mustPermanentNamed(t, g, 0, "Command Beacon")

	if err := g.ActivateAbility(0, beacon.ID, 1, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(0, Command Beacon) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got, want := names(g, g.Hand(0)), []string{"Tobias Andrion"}; !slices.Equal(got, want) {
		t.Errorf("Hand(0) = %q, want %q", got, want)
	}
	if got := g.CommandZone(1); len(got) != 1 {
		t.Errorf("CommandZone(1) = %q, want the opponent's commander there", names(g, got))
	}
	if got, want := names(g, g.Graveyard(0)), []string{"Command Beacon"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(0) = %q, want %q", got, want)
	}
}

// TestCommandBeaconLeavesACommanderOnTheBattlefield checks "from the command zone": a commander that has been cast stays where it is.
func TestCommandBeaconLeavesACommanderOnTheBattlefield(t *testing.T) {
	t.Parallel()

	g := mustGameOfFormatAt(t, model.FormatCommander, leavingCommandersWhereTheyGo{}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 40, Commanders: []engine.Commander{{Card: "Tobias Andrion"}}},
			{Life: 40, Commanders: []engine.Commander{{Card: "Tobias Andrion"}}},
		},
		Battlefield: permanentsNamed("Plains", "Plains", "Plains", "Island", "Island", "Command Beacon"),
	})
	if err := g.CastSpell(0, g.CommandZone(0)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Tobias Andrion) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if err := g.ActivateAbility(0, mustPermanentNamed(t, g, 0, "Command Beacon").ID, 1, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(0, Command Beacon) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	mustPermanentNamed(t, g, 0, "Tobias Andrion")
	if got := g.Hand(0); len(got) != 0 {
		t.Errorf("Hand(0) = %q, want empty", names(g, got))
	}
}

// leavingCommandersWhereTheyGo declines to put a commander into the command zone instead of where it goes (903.9b), and chooses as [engine.DefaultChooser] does otherwise.
type leavingCommandersWhereTheyGo struct{ engine.DefaultChooser }

func (l leavingCommandersWhereTheyGo) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action == model.ActionReturnToCommandZone {
		return nil, true
	}
	return l.DefaultChooser.Choose(v, c)
}
