package engine

// The white-box claims about the effects and designations: what they store, which no answer of the game shows.

import (
	"slices"
	"testing"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// TestRule613_7b_WhatIsLeftOfAnEffectKeepsItsPlaceAmongTheEffects checks 613.7b, 502.3: an effect used up for the permanents of one player leaves, for those of another, an effect
// that keeps its timestamp, and its place in the effects, which are stored in timestamp order.
func TestRule613_7b_WhatIsLeftOfAnEffectKeepsItsPlaceAmongTheEffects(t *testing.T) {
	t.Parallel()

	g := mustCorpusGame(t, DefaultChooser{}, 2)
	mine := PutOntoBattlefield(g, 0, "Chromatic Lantern")
	theirs := PutOntoBattlefield(g, 1, "Chromatic Lantern")
	Create(g, mine, 0, model.Next(model.UntilEndOfGame), model.Continuous{Rules: []model.ScopedRulesMod{{Scope: model.TheseObjects{mine, theirs}, Mod: model.DoesntUntap{}}}})
	Create(g, mine, 0, model.UntilEndOfGame, model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CantBeBlocked{}}}})
	for g.turn.Number() < 2 || g.turn.Step() != StepUpkeep {
		g.PassPriority()
	}

	stamps := make([]cardtext.Timestamp, len(g.effects.effects))
	for i, e := range g.effects.effects {
		stamps[i] = e.Timestamp
	}
	if len(stamps) != 2 || !slices.IsSorted(stamps) {
		t.Errorf("timestamps of the effects, as stored = %v, want 2 in order", stamps)
	}
}

// TestRule400_7_ACreatureThatHasLeftIsNotGoadedWhileItsDesignationWaitsForTheBatchToClose checks 400.7, 701.15b.
func TestRule400_7_ACreatureThatHasLeftIsNotGoadedWhileItsDesignationWaitsForTheBatchToClose(t *testing.T) {
	t.Parallel()

	g := mustCorpusGame(t, DefaultChooser{}, 2)
	bears := PutOntoBattlefield(g, 0, "Grizzly Bears")
	g.effects.designate(designation{kind: designationGoaded, holder: bears, by: 1})
	g.batch.begin()
	defer g.batch.end((*batchPort)(g))
	g.zoneChanges.move((*zoneChangesPort)(g), objects.ZoneMove{ID: bears, Enters: layers.ObjectState{Zone: zoneGraveyard}})

	if g.IsGoaded(bears) {
		t.Error("IsGoaded(Grizzly Bears) = true once it is in the graveyard, want false")
	}
}

// TestFingerprintLeavesOutTheOrderDesignationsWereGivenIn checks #277: two games whose creatures were goaded in another order are the same game.
func TestFingerprintLeavesOutTheOrderDesignationsWereGivenIn(t *testing.T) {
	t.Parallel()

	g := mustCorpusGame(t, DefaultChooser{}, 2)
	first := designation{kind: designationGoaded, holder: PutOntoBattlefield(g, 0, "Grizzly Bears"), by: 1}
	second := designation{kind: designationGoaded, holder: PutOntoBattlefield(g, 0, "Hill Giant"), by: 1}
	other := g.Clone()
	g.effects.designate(first)
	g.effects.designate(second)
	other.effects.designate(second)
	other.effects.designate(first)

	if got, want := string(appendFingerprint(nil, other)), string(appendFingerprint(nil, g)); got != want {
		t.Errorf("fingerprints differ:\n%s\n%s", got, want)
	}
}
