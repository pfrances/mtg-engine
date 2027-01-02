package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// holodeckStart is a start of player 0's main phase in which they hold Malfunctioning Holodeck and Beast Within, the mana to cast both, and player 1 controls
// a Grizzly Bears player 0 owns.
func holodeckStart() engine.Start {
	return engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Malfunctioning Holodeck", "Beast Within"}},
			{Life: 20},
		},
		Battlefield: []engine.Permanent{
			{Card: "Plains"}, {Card: "Plains"}, {Card: "Plains"}, {Card: "Forest"}, {Card: "Forest"}, {Card: "Forest"},
			{Card: "Grizzly Bears", Owner: 0, EnteredUnder: 1},
		},
	}
}

// mustCastBeastWithinOnHolodeck has player 0 cast Beast Within on their Malfunctioning Holodeck, and resolves the stack.
func mustCastBeastWithinOnHolodeck(t *testing.T, g *engine.Game) {
	t.Helper()

	holodeck := mustPermanentNamed(t, g, 0, "Malfunctioning Holodeck").ID
	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(holodeck)}}}); err != nil {
		t.Fatalf("CastSpell(0, Beast Within) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
}

// TestMalfunctioningHolodeckExilesUntilItLeavesTheBattlefield checks "exile target nonland permanent an opponent controls until this artifact leaves the battlefield":
// as Beast Within destroys the Holodeck, the Grizzly Bears player 1 controlled return to the battlefield under their owner's control (610.3, 610.3c).
func TestMalfunctioningHolodeckExilesUntilItLeavesTheBattlefield(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, holodeckStart())

	mustCastFromHandAndResolve(t, g)

	if got, want := names(g, g.Exile()), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
		t.Fatalf("Exile() = %v, want %v", got, want)
	}

	mustCastBeastWithinOnHolodeck(t, g)

	mustPermanentNamed(t, g, 0, "Grizzly Bears")
	if got := g.Exile(); len(got) != 0 {
		t.Errorf("Exile() = %v, want it empty", names(g, got))
	}
}

// TestMalfunctioningHolodeckExilesNothingOnceItHasLeft checks 610.3a: destroyed before its ability resolves, the Holodeck exiles nothing.
func TestMalfunctioningHolodeckExilesNothingOnceItHasLeft(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, holodeckStart())
	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Malfunctioning Holodeck) returned unexpected error: %v", err)
	}
	passRound(t, g) // the Holodeck resolves; its ability is put on the stack

	mustCastBeastWithinOnHolodeck(t, g)

	mustPermanentNamed(t, g, 1, "Grizzly Bears")
	if got := g.Exile(); len(got) != 0 {
		t.Errorf("Exile() = %v, want it empty", names(g, got))
	}
}

// TestMalfunctioningHolodecksDestroyedAtOnceReturnTheirCardsAtOnce checks 610.3d: Austere Command destroys two Holodecks, so that the two Champions of Lambholt
// they exiled return at once, each seeing the other enter.
func TestMalfunctioningHolodecksDestroyedAtOnceReturnTheirCardsAtOnce(t *testing.T) {
	t.Parallel()

	start := engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Malfunctioning Holodeck", "Malfunctioning Holodeck", "Austere Command"}},
			{Life: 20},
		},
		Battlefield: []engine.Permanent{
			{Card: "Champion of Lambholt", Owner: 1, EnteredUnder: 1}, {Card: "Champion of Lambholt", Owner: 1, EnteredUnder: 1},
		},
	}
	for range 12 {
		start.Battlefield = append(start.Battlefield, engine.Permanent{Card: "Plains"})
	}
	g := mustGameAt(t, start)
	mustCastFromHandAndResolve(t, g)
	mustCastFromHandAndResolve(t, g)

	const artifacts, enchantments = 0, 1
	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Modes: []int{artifacts, enchantments}}); err != nil {
		t.Fatalf("CastSpell(0, Austere Command) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	champions := g.Permanents(1)
	if len(champions) != 2 {
		t.Fatalf("Permanents(1) = %v, want the two Champions of Lambholt", names(g, champions))
	}
	for _, id := range champions {
		if o, _ := g.Object(id); o.Counters.Of(model.CounterKindPlusOnePlusOne) != 1 {
			t.Errorf("a Champion of Lambholt has %d +1/+1 counters, want 1", o.Counters.Of(model.CounterKindPlusOnePlusOne))
		}
	}
}

// TestMalfunctioningHolodeckReturnsOnlyAsItLeaves checks 610.3 and 303.4g: the Control Magic the Holodeck exiled finds no creature to enchant as the Holodeck
// leaves, so it stays in exile, and doesn't return once a Beast token is there to be enchanted.
func TestMalfunctioningHolodeckReturnsOnlyAsItLeaves(t *testing.T) {
	t.Parallel()

	start := engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Malfunctioning Holodeck", "Austere Command", "Beast Within"}},
			{Life: 20},
		},
		Battlefield: []engine.Permanent{
			{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1},
			{Card: "Control Magic", Owner: 1, EnteredUnder: 1, AttachedTo: 1}, // the Bears are object 1
		},
	}
	for range 12 {
		start.Battlefield = append(start.Battlefield, engine.Permanent{Card: "Plains"})
	}
	for range 4 {
		start.Battlefield = append(start.Battlefield, engine.Permanent{Card: "Forest"})
	}
	g := mustGameChoosingAt(t, atLastPlayer{}, start)

	mustCastFromHandAndResolve(t, g) // the Holodeck exiles Control Magic

	const smallCreatures, largeCreatures = 2, 3
	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Modes: []int{smallCreatures, largeCreatures}}); err != nil {
		t.Fatalf("CastSpell(0, Austere Command) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	mustCastBeastWithinOnHolodeck(t, g)

	if got, want := names(g, g.Exile()), []string{"Control Magic"}; !slices.Equal(got, want) {
		t.Errorf("Exile() = %q, want %q", got, want)
	}
}
