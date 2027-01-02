package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// jailerStart has player 0 cast Palace Jailer, with player 1's Grizzly Bears to exile, and player 1 holding a Throne of the High City and the mana to activate it.
func jailerStart(t *testing.T) *engine.Game {
	t.Helper()

	return mustGameAt(t, monarchStart([]string{"Palace Jailer"}, append(permanentsNamed("Plains", "Plains", "Plains", "Plains"),
		theirs("Grizzly Bears", "Throne of the High City", "Forest", "Forest", "Forest", "Forest")...)...))
}

// mustTakeTheCrown has player 1 activate their Throne of the High City.
func mustTakeTheCrown(t *testing.T, g *engine.Game) {
	t.Helper()

	if w := g.WaitsOn(); w.Player != 1 {
		mustPass(t, g, 0)
	}
	throne := mustPermanentNamed(t, g, 1, "Throne of the High City").ID
	if err := g.ActivateAbility(1, throne, 1, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(Throne of the High City) returned unexpected error: %v", err)
	}
}

func wantExiled(t *testing.T, g *engine.Game, want ...string) {
	t.Helper()

	if got := names(g, g.Exile()); !slices.Equal(got, want) {
		t.Errorf("Exile() = %v, want %v", got, want)
	}
}

// TestPalaceJailerKeepsTheCreatureExiledUntilAnOpponentBecomesTheMonarch checks "exile target creature an opponent controls until an opponent becomes the monarch":
// it returns under its owner's control as the opponent is crowned (610.3, 610.3c).
func TestPalaceJailerKeepsTheCreatureExiledUntilAnOpponentBecomesTheMonarch(t *testing.T) {
	t.Parallel()

	g := jailerStart(t)
	mustCastFromHandAndResolve(t, g)
	mustResolveStack(t, g)
	wantMonarch(t, g, 0)
	wantExiled(t, g, "Grizzly Bears")

	mustTakeTheCrown(t, g)
	mustResolveStack(t, g)

	wantMonarch(t, g, 1)
	wantExiled(t, g)
	mustPermanentNamed(t, g, 1, "Grizzly Bears")
}

// TestPalaceJailerLeavingKeepsTheCreatureExiled: the exile lasts until the monarch changes, whatever becomes of the Jailer.
func TestPalaceJailerLeavingKeepsTheCreatureExiled(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, monarchStart([]string{"Palace Jailer", "Beast Within"},
		append(permanentsNamed("Plains", "Plains", "Plains", "Plains", "Forest", "Forest", "Forest"), theirs("Grizzly Bears")...)...))
	mustCastFromHandAndResolve(t, g)
	mustResolveStack(t, g)

	jailer := mustPermanentNamed(t, g, 0, "Palace Jailer").ID
	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(jailer)}}}); err != nil {
		t.Fatalf("CastSpell(0, Beast Within) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	wantExiled(t, g, "Grizzly Bears")
}

// TestPalaceJailerExilesNothingOnceAnOpponentHasBecomeTheMonarch: the opponent is crowned with the ability on the stack, so the creature doesn't move (610.3b).
func TestPalaceJailerExilesNothingOnceAnOpponentHasBecomeTheMonarch(t *testing.T) {
	t.Parallel()

	g := jailerStart(t)
	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Palace Jailer) returned unexpected error: %v", err)
	}
	mustPass(t, g, 0)
	mustPass(t, g, 1) // the spell resolves, and the abilities of Palace Jailer wait on the stack
	mustPermanentNamed(t, g, 0, "Palace Jailer")
	bears := mustPermanentNamed(t, g, 1, "Grizzly Bears").ID
	mustTakeTheCrown(t, g)
	mustResolveStack(t, g)

	wantExiled(t, g)
	if got := mustPermanentNamed(t, g, 1, "Grizzly Bears").ID; got != bears {
		t.Errorf("Grizzly Bears = object %d, want %d, which never moved", got, bears)
	}
}

// TestPalaceJailerExilesNothingThoughItsControllerTookTheCrownBack: an opponent became the monarch with the ability on the stack, whoever is the monarch as it resolves (610.3b).
func TestPalaceJailerExilesNothingThoughItsControllerTookTheCrownBack(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, monarchStart([]string{"Palace Jailer"}, append(
		permanentsNamed("Plains", "Plains", "Plains", "Plains", "Throne of the High City", "Forest", "Forest", "Forest", "Forest"),
		theirs("Grizzly Bears", "Throne of the High City", "Forest", "Forest", "Forest", "Forest")...)...))
	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Palace Jailer) returned unexpected error: %v", err)
	}
	mustPass(t, g, 0)
	mustPass(t, g, 1) // the spell resolves, and the abilities of Palace Jailer wait on the stack
	waiting := len(g.Stack())
	mustTakeTheCrown(t, g)
	mustPass(t, g, 1)
	mustPass(t, g, 0)
	wantMonarch(t, g, 1)
	if got := len(g.Stack()); got != waiting {
		t.Fatalf("len(Stack()) = %d, want %d, the abilities of Palace Jailer", got, waiting)
	}

	throne := mustPermanentNamed(t, g, 0, "Throne of the High City").ID
	if err := g.ActivateAbility(0, throne, 1, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(Throne of the High City) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	wantMonarch(t, g, 0)
	wantExiled(t, g)
	mustPermanentNamed(t, g, 1, "Grizzly Bears")
}

// TestPalaceJailerExilesThoughAnOpponentWasTheMonarchBefore: only an opponent becoming the monarch after the ability triggered counts (610.3b).
func TestPalaceJailerExilesThoughAnOpponentWasTheMonarchBefore(t *testing.T) {
	t.Parallel()

	g := jailerStart(t)
	mustTakeTheCrown(t, g)
	mustResolveStack(t, g)
	mustCastFromHandAndResolve(t, g)
	mustResolveStack(t, g)

	wantMonarch(t, g, 0)
	wantExiled(t, g, "Grizzly Bears")
}

// TestPalaceJailerKeepsTheCreatureExiledAsTheMonarchStaysTheMonarch: an opponent who is the monarch doesn't become it again (726.3).
func TestPalaceJailerKeepsTheCreatureExiledAsTheMonarchStaysTheMonarch(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, monarchStart([]string{"Palace Jailer"}, append(permanentsNamed("Plains", "Plains", "Plains", "Plains"),
		theirs("Grizzly Bears", "Throne of the High City", "Heart-Shaped Herb", "Hill Giant",
			"Forest", "Forest", "Forest", "Forest", "Forest", "Forest")...)...))
	mustTakeTheCrown(t, g)
	mustResolveStack(t, g)
	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Palace Jailer) returned unexpected error: %v", err)
	}
	for range 4 { // the spell resolves, then the exile, the second of the two abilities
		mustPass(t, g, g.WaitsOn().Player)
	}
	wantMonarch(t, g, 1)
	wantExiled(t, g, "Grizzly Bears")

	mustPass(t, g, 0)
	herb := mustPermanentNamed(t, g, 1, "Heart-Shaped Herb").ID
	if err := g.ActivateAbility(1, herb, 1, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(Heart-Shaped Herb) returned unexpected error: %v", err)
	}
	mustPass(t, g, 1)
	mustPass(t, g, 0)

	mustPermanentNamed(t, g, 1, "Hill Giant")
	wantMonarch(t, g, 1)
	wantExiled(t, g, "Grizzly Bears")
}

// TestPalaceJailerCannotExileItsControllersCreature leaves out a creature no opponent controls.
func TestPalaceJailerCannotExileItsControllersCreature(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, monarchStart([]string{"Palace Jailer"}, permanentsNamed("Plains", "Plains", "Plains", "Plains", "Grizzly Bears")...))
	mustCastFromHandAndResolve(t, g)
	mustResolveStack(t, g)

	wantExiled(t, g)
	mustPermanentNamed(t, g, 0, "Grizzly Bears")
}
