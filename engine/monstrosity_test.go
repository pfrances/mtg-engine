package engine_test

// Fleecemane Lion: "{3}{G}{W}: Monstrosity 1. As long as this creature is monstrous, it has hexproof and indestructible."

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule701_37a_MonstrosityDoesNothingForAPermanentThatIsMonstrous checks 701.37a: the second activation puts no counter.
func TestRule701_37a_MonstrosityDoesNothingForAPermanentThatIsMonstrous(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, startInMainPhase(engine.Permanent{Card: "Fleecemane Lion"}))
	lion := g.Permanents(0)[0]

	for range 2 {
		mustActivateMonstrosity(t, g, lion)
		passAll(t, g)
	}

	if got := mustObject(t, g, lion).Counters.Of(model.CounterKindPlusOnePlusOne); got != 1 {
		t.Errorf("+1/+1 counters on Fleecemane Lion after two activations = %d, want 1", got)
	}
}

// TestRule701_37b_ACopyOfAMonstrousPermanentIsNotMonstrous checks 701.37b: monstrous is no copiable value, so Chameleon as a copy of the monstrous Lion
// has neither hexproof nor indestructible, and its own monstrosity puts a counter.
func TestRule701_37b_ACopyOfAMonstrousPermanentIsNotMonstrous(t *testing.T) {
	t.Parallel()

	var lion model.ObjectID
	s := startInMainPhase(engine.Permanent{Card: "Fleecemane Lion"})
	s.Players[0].Hand = []string{chameleon}
	g := mustStartAt(t, engine.Config{Chooser: copyChooser(&lion)}, s)
	lion = g.Permanents(0)[0]
	mustActivateMonstrosity(t, g, lion)
	passAll(t, g)

	copied := mustEnterChameleon(t, g)

	if o := mustObject(t, g, copied); o.Keywords.Has(model.KeywordHexproof) || o.Keywords.Has(model.KeywordIndestructible) {
		t.Errorf("Chameleon as a copy of a monstrous Fleecemane Lion has hexproof or indestructible")
	}
	mustActivateMonstrosity(t, g, copied)
	passAll(t, g)
	if got := mustObject(t, g, copied).Counters.Of(model.CounterKindPlusOnePlusOne); got != 1 {
		t.Errorf("+1/+1 counters on the copy after its monstrosity = %d, want 1", got)
	}
}

// TestRule701_37a_APermanentGivenNoCounterIsStillMonstrous checks 701.37a: under the opponent's Vorinclex, half of the one counter is none, and the Lion becomes monstrous all the same.
func TestRule701_37a_APermanentGivenNoCounterIsStillMonstrous(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, startInMainPhase(
		engine.Permanent{Card: "Fleecemane Lion"}, engine.Permanent{Card: "Vorinclex, Monstrous Raider", Owner: 1, EnteredUnder: 1}))
	lion := g.Permanents(0)[0]

	mustActivateMonstrosity(t, g, lion)
	passAll(t, g)

	o := mustObject(t, g, lion)
	if got := o.Counters.Of(model.CounterKindPlusOnePlusOne); got != 0 {
		t.Errorf("+1/+1 counters on Fleecemane Lion = %d, want 0", got)
	}
	if !o.Keywords.Has(model.KeywordHexproof) || !o.Keywords.Has(model.KeywordIndestructible) {
		t.Errorf("monstrous Fleecemane Lion lacks hexproof or indestructible")
	}
}

// mustActivateMonstrosity has player 0 activate Fleecemane Lion's monstrosity ability with the mana for it, which is left on the stack.
func mustActivateMonstrosity(t *testing.T, g *engine.Game, lion model.ObjectID) {
	t.Helper()

	mustActivate(t, g, lion, model.ColorGreen, model.ColorWhite, model.ColorColorless, model.ColorColorless, model.ColorColorless)
}
