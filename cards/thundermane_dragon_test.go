package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// thundermaneStart is a start of player 0's main phase with Thundermane Dragon and five Plains on the battlefield, the hand, and the card on top of their library.
func thundermaneStart(top string, hand ...string) engine.Start {
	return engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: hand, Library: engine.NewLibrary("Island", top)}, {Life: 20, Library: engine.NewLibrary("Island")}},
		Battlefield: permanentsNamed("Thundermane Dragon", "Plains", "Plains", "Plains", "Plains", "Plains"),
	}
}

// TestThundermaneDragonGivesHasteUntilEndOfTurnToTheCreatureCastFromTheTopOfYourLibrary checks "If you cast a creature spell this way, it gains haste until end of turn.",
// which the permanent the spell becomes keeps (611.3d, 400.7b).
func TestThundermaneDragonGivesHasteUntilEndOfTurnToTheCreatureCastFromTheTopOfYourLibrary(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, thundermaneStart("Serra Angel"))
	library := g.Library(0)

	if err := g.CastSpell(0, library[len(library)-1], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, the Serra Angel on top) returned unexpected error: %v", err)
	}
	if spell := mustObject(t, g, g.Stack()[0]); !spell.Keywords.Has(model.KeywordHaste) {
		t.Errorf("the Serra Angel spell's keywords = %v, want haste among them", spell.Keywords)
	}
	spell := g.Stack()[0]
	clone := g.Clone()
	mustResolveStack(t, clone)
	if !mustObject(t, g, spell).Keywords.Has(model.KeywordHaste) {
		t.Error("the spell lost haste as a clone of the game resolved it")
	}
	mustResolveStack(t, g)

	angel := mustPermanentNamed(t, g, 0, "Serra Angel")
	if !angel.Keywords.Has(model.KeywordHaste) {
		t.Errorf("Serra Angel's keywords = %v, want haste among them", angel.Keywords)
	}
	mustPassTo(t, g, 4, model.StepUpkeep)
	if angel := mustPermanentNamed(t, g, 0, "Serra Angel"); angel.Keywords.Has(model.KeywordHaste) {
		t.Errorf("Serra Angel's keywords on the next turn = %v, want no haste", angel.Keywords)
	}
}

// TestThundermaneDragonsHasteEndsWithTheSpellThatDoesNotBecomeAPermanent checks that a countered spell's haste doesn't follow its card (400.7).
func TestThundermaneDragonsHasteEndsWithTheSpellThatDoesNotBecomeAPermanent(t *testing.T) {
	t.Parallel()

	s := thundermaneStart("Serra Angel")
	s.Players[1].Hand = []string{"Counterspell"}
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Island", Owner: 1, EnteredUnder: 1}, engine.Permanent{Card: "Island", Owner: 1, EnteredUnder: 1})
	g := mustGameAt(t, s)
	library := g.Library(0)

	if err := g.CastSpell(0, library[len(library)-1], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, the Serra Angel on top) returned unexpected error: %v", err)
	}
	spell := g.Stack()[0]
	mustPass(t, g, 0)
	if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(spell)}}}); err != nil {
		t.Fatalf("CastSpell(1, Counterspell) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	graveyard := g.Graveyard(0)
	if angel := mustObject(t, g, graveyard[0]); angel.Name != "Serra Angel" || angel.Keywords.Has(model.KeywordHaste) {
		t.Errorf("card in the graveyard = %s with keywords %v, want the Serra Angel without haste", angel.Name, angel.Keywords)
	}
}

func TestThundermaneDragonCastsFromTheTopOfYourLibraryOnlyCreatureSpellsWithPower4OrGreater(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, thundermaneStart("Grizzly Bears"))
	library := g.Library(0)
	top := library[len(library)-1]

	if err := g.CastSpell(0, top, engine.CastChoices{}); err == nil {
		t.Error("CastSpell(0, the Grizzly Bears on top) succeeded, want it refused")
	}
	if o, ok := g.ViewOf(0).Object(top); !ok || o.Name != "Grizzly Bears" {
		t.Errorf("ViewOf(0).Object(the top card) = %q, %t, want the Grizzly Bears", o.Name, ok)
	}
}

func TestThundermaneDragonGivesNoHasteToACreatureCastFromHand(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, thundermaneStart("Forest", "Serra Angel"))
	mustCastFromHandAndResolve(t, g)

	if angel := mustPermanentNamed(t, g, 0, "Serra Angel"); angel.Keywords.Has(model.KeywordHaste) {
		t.Errorf("Serra Angel's keywords = %v, want no haste", angel.Keywords)
	}
}
