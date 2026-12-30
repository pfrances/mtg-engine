package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestAvacynAngelOfHorrorReturnsWhatDiedAtTheNextEndStep checks "Whenever Avacyn or another nontoken creature you control dies, return that card to the battlefield
// under your control at the beginning of the next end step.": Avacyn itself and the others that die with it, a creature you control and don't own, and neither a token
// nor an opponent's creature.
func TestAvacynAngelOfHorrorReturnsWhatDiedAtTheNextEndStep(t *testing.T) {
	t.Parallel()

	battlefield := []engine.Permanent{
		{Card: "Avacyn, Angel of Horror"},
		{Card: "Grizzly Bears"},
		{Card: "Hill Giant", Owner: 1, EnteredUnder: 0},
		{Card: "Llanowar Elves", Token: true},
		{Card: "Boggart Brute", Owner: 1, EnteredUnder: 1},
	}
	g := mustGameAt(t, mainPhase([]string{"Day of Judgment"}, append(lands("Plains", 4), battlefield...)...))

	mustCastAndResolve(t, g, "Day of Judgment")

	if got := len(g.Permanents(0)); got != 4 {
		t.Fatalf("before the end step, player 0 controls %q, want the four Plains alone", names(g, g.Permanents(0)))
	}

	mustPassTo(t, g, 3, model.StepEnd)
	mustResolveStack(t, g)

	back := slices.DeleteFunc(names(g, g.Permanents(0)), func(n string) bool { return n == "Plains" })
	slices.Sort(back)
	if want := []string{"Avacyn, Angel of Horror", "Grizzly Bears", "Hill Giant"}; !slices.Equal(back, want) {
		t.Errorf("player 0 has %q back, want %q", back, want)
	}
	if got := names(g, g.Permanents(1)); len(got) != 0 {
		t.Errorf("player 1 controls %q, want nothing", got)
	}
}

// TestAvacynAngelOfHorrorLeavesACardThatLeftTheGraveyard checks "that card": one exiled before the end step stays in exile.
func TestAvacynAngelOfHorrorLeavesACardThatLeftTheGraveyard(t *testing.T) {
	t.Parallel()

	battlefield := append(lands("Plains", 5), permanentsNamed("Avacyn, Angel of Horror", "Grizzly Bears")...)
	g := mustGameChoosingAt(t, targeting{"Grizzly Bears"}, mainPhase([]string{"Day of Judgment", "Soul-Guide Lantern"}, battlefield...))

	mustCastAndResolve(t, g, "Day of Judgment")
	mustCastAndResolve(t, g, "Soul-Guide Lantern")
	mustPassTo(t, g, 3, model.StepEnd)
	mustResolveStack(t, g)

	if got := countNamed(g, 0, "Grizzly Bears"); got != 0 {
		t.Errorf("player 0 has Grizzly Bears back though it was exiled")
	}
	if got := countNamed(g, 0, "Avacyn, Angel of Horror"); got != 1 {
		t.Errorf("player 0 controls %q, want Avacyn back", names(g, g.Permanents(0)))
	}
}

// TestAvacynAngelOfHorrorDoesntTriggerForAToken checks "nontoken": no ability waits for the end step after a token alone has died.
func TestAvacynAngelOfHorrorDoesntTriggerForAToken(t *testing.T) {
	t.Parallel()

	battlefield := append(lands("Plains", 3), permanentsNamed("Avacyn, Angel of Horror")...)
	g := mustGameAt(t, mainPhase([]string{"Stroke of Midnight"}, append(battlefield, engine.Permanent{Card: "Llanowar Elves", Token: true})...))

	mustCast(t, g, "Stroke of Midnight", model.TargetObject(mustPermanentNamed(t, g, 0, "Llanowar Elves").ID))
	mustResolveStack(t, g)
	mustPassTo(t, g, 3, model.StepEnd)

	if got := g.Stack(); len(got) != 0 {
		t.Errorf("at the end step the stack holds %q, want nothing", names(g, got))
	}
}
