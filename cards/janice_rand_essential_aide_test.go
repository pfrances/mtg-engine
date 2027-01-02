package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// janiceStart is a start of player 0's main phase of a Commander game, with an Island under a Hill Giant under a Grizzly Bears in their library,
// and a Swamp under them all.
func janiceStart(commander string, permanents ...string) engine.Start {
	return engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 40, Commanders: []engine.Commander{{Card: commander}}, Library: engine.NewLibrary("Swamp", "Island", "Hill Giant", "Grizzly Bears")},
			{Life: 40, Commanders: []engine.Commander{{Card: "Tobias Andrion"}}},
		},
		Battlefield: permanentsNamed(permanents...),
	}
}

// TestJaniceRandPutsACounterOnAnAttackingCommanderAndALandOntoTheBattlefield checks "Whenever a commander you control enters or attacks, put a +1/+1
// counter on it, then reveal cards from the top of your library until you reveal a land card. Put that card onto the battlefield tapped and the rest on the
// bottom of your library in a random order.".
func TestJaniceRandPutsACounterOnAnAttackingCommanderAndALandOntoTheBattlefield(t *testing.T) {
	t.Parallel()

	g := mustGameOfFormatAt(t, model.FormatCommander, nil, janiceStart("Tobias Andrion", "Janice Rand, Essential Aide", "Tobias Andrion"))
	andrion := mustPermanentNamed(t, g, 0, "Tobias Andrion").ID

	passRound(t, g) // precombat main
	passRound(t, g) // beginning of combat
	if err := g.DeclareAttackers(0, []model.Attack{{Attacker: andrion, Defender: 1}}); err != nil {
		t.Fatalf("DeclareAttackers() returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := mustPermanentNamed(t, g, 0, "Tobias Andrion").Counters.Of(model.CounterKindPlusOnePlusOne); got != 1 {
		t.Errorf("Tobias Andrion has %d +1/+1 counters, want 1", got)
	}
	assertLandRevealed(t, g)
}

// TestJaniceRandPutsACounterOnACommanderAsItEnters checks "enters", of a Janice Rand cast as her own commander: she is a commander her controller controls.
func TestJaniceRandPutsACounterOnACommanderAsItEnters(t *testing.T) {
	t.Parallel()

	g := mustGameOfFormatAt(t, model.FormatCommander, nil, janiceStart("Janice Rand, Essential Aide", "Forest", "Forest", "Forest", "Forest"))

	if err := g.CastSpell(0, g.CommandZone(0)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell() returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	mustResolveStack(t, g)

	if got := mustPermanentNamed(t, g, 0, "Janice Rand, Essential Aide").Counters.Of(model.CounterKindPlusOnePlusOne); got != 1 {
		t.Errorf("Janice Rand has %d +1/+1 counters, want 1", got)
	}
	assertLandRevealed(t, g)
}

// assertLandRevealed checks that the Island is on the battlefield tapped, and the two creature cards revealed before it are under the Swamp.
func assertLandRevealed(t *testing.T, g *engine.Game) {
	t.Helper()

	if island := mustPermanentNamed(t, g, 0, "Island"); !island.Tapped {
		t.Error("Island is untapped, want tapped")
	}
	got := names(g, g.Library(0))
	if len(got) != 3 || got[2] != "Swamp" {
		t.Errorf("Library(0) = %q, want the Swamp on top, last of three", got)
	}
}

// TestJaniceRandAsksNothingOfAnOtherCreature checks "a commander you control": an attacking creature that isn't one gets no counter.
func TestJaniceRandAsksNothingOfAnOtherCreature(t *testing.T) {
	t.Parallel()

	g := mustHitWith(t, nil, "Janice Rand, Essential Aide", "Grizzly Bears")

	if got := mustPermanentNamed(t, g, 0, "Grizzly Bears").Counters.Of(model.CounterKindPlusOnePlusOne); got != 0 {
		t.Errorf("Grizzly Bears has %d +1/+1 counters, want none", got)
	}
}

// TestJaniceRandWhoIsNoCommanderGetsNoCounter checks "a commander you control": a Janice Rand cast from the hand, who isn't one, triggers nothing as she enters.
func TestJaniceRandWhoIsNoCommanderGetsNoCounter(t *testing.T) {
	t.Parallel()

	start := janiceStart("Tobias Andrion", "Forest", "Forest", "Forest", "Forest")
	start.Players[0].Hand = []string{"Janice Rand, Essential Aide"}
	g := mustGameOfFormatAt(t, model.FormatCommander, nil, start)

	mustCastFromHandAndResolve(t, g)
	mustResolveStack(t, g)

	if got := mustPermanentNamed(t, g, 0, "Janice Rand, Essential Aide").Counters.Of(model.CounterKindPlusOnePlusOne); got != 0 {
		t.Errorf("Janice Rand has %d +1/+1 counters, want none", got)
	}
}
