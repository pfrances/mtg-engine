package cards_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// voxStart has player 0 of four, in the step of their third turn, with the permanents on the battlefield and Darksteel Myr twice, I.K.S. Negh'Var and Arcane Signet in hand, besides the cards of held.
func voxStart(step model.Step, permanents []string, held ...string) engine.Start {
	hand := append([]string{"Darksteel Myr", "Darksteel Myr", "I.K.S. Negh'Var, Imperial Flagship", "Arcane Signet"}, held...)
	return engine.Start{
		Turn: 3, Step: step,
		Players: []engine.PlayerStart{
			{Life: 40, Hand: hand, Library: engine.NewLibrary("Forest", "Forest")},
			{Life: 40, Library: engine.NewLibrary("Forest")}, {Life: 40}, {Life: 40},
		},
		Battlefield: permanentsNamed(permanents...),
	}
}

// assertNextSpellsUndaunted checks, with no mana left, that the next artifact creature spell and the next Spacecraft spell are cast for nothing,
// three opponents taking {3} off, and that no other spell is.
func assertNextSpellsUndaunted(t *testing.T, g *engine.Game) {
	t.Helper()

	assertNotCastable(t, g, "Arcane Signet") // an artifact, but no creature and no Spacecraft
	mustCastAndResolve(t, g, "Darksteel Myr")
	assertNotCastable(t, g, "Darksteel Myr")
	mustCastAndResolve(t, g, "I.K.S. Negh'Var, Imperial Flagship")
}

// assertNotCastable checks that player 0 can't pay to cast the card of that name from their hand.
func assertNotCastable(t *testing.T, g *engine.Game, name string) {
	t.Helper()

	if err := g.CastSpell(0, mustInHand(t, g, name), engine.CastChoices{}); !errors.Is(err, engine.ErrNotEnoughMana) {
		t.Errorf("CastSpell(0, %s) error = %v, want %v", name, err, engine.ErrNotEnoughMana)
	}
}

func TestVoxChildOfTheCollective_EnteringMakesTheNextSpellsUndaunted(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, voxStart(model.StepPrecombatMain, []string{"Island", "Island", "Island", "Island", "Island"}, "Võx, Child of the Collective"))
	mustCastAndResolve(t, g, "Võx, Child of the Collective")
	assertNextSpellsUndaunted(t, g)
}

func TestVoxChildOfTheCollective_TheFirstMainPhaseMakesTheNextSpellsUndaunted(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, voxStart(model.StepDraw, []string{"Võx, Child of the Collective", "Forest"}, "Devoted Druid"))
	mustPassTo(t, g, 3, model.StepPrecombatMain)
	mustResolveStack(t, g)
	assertNotCastable(t, g, "Devoted Druid") // a creature, but no artifact: the Forest doesn't pay {1}{G}
	assertNextSpellsUndaunted(t, g)
	mustPassTo(t, g, 4, model.StepPrecombatMain)
	if got := names(g, g.Stack()); len(got) != 0 {
		t.Errorf("Stack() = %q in another player's main phase, want nothing", got)
	}
}

func TestVoxChildOfTheCollective_OnlyYourSpellsAreUndaunted(t *testing.T) {
	t.Parallel()

	s := voxStart(model.StepPrecombatMain, []string{"Island", "Island", "Island", "Island", "Island"}, "Võx, Child of the Collective")
	s.Players[1].Hand = []string{"Darksteel Myr"}
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Vedalken Orrery", Owner: 1, EnteredUnder: 1})
	g := mustGameAt(t, s)
	mustCastAndResolve(t, g, "Võx, Child of the Collective")
	mustPass(t, g, 0)
	if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{}); !errors.Is(err, engine.ErrNotEnoughMana) {
		t.Errorf("CastSpell(1, Darksteel Myr) error = %v, want %v", err, engine.ErrNotEnoughMana)
	}
}
