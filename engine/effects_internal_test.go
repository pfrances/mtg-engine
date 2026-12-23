package engine

// The white-box claims about the effects and designations: what they store, which no answer of the game shows.

import (
	"slices"
	"testing"

	"mtg-engine/engine/internal/counters"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/zonechange"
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
	for g.turn.Number() < 2 || g.turn.Step() != model.StepUpkeep {
		g.PassPriority()
	}

	stamps := make([]cardtext.Timestamp, g.effects.Count())
	for i := range stamps {
		stamps[i] = g.effects.Layered(i).Timestamp
	}
	if len(stamps) != 2 || !slices.IsSorted(stamps) {
		t.Errorf("timestamps of the effects, as stored = %v, want 2 in order", stamps)
	}
}

// TestRule613_7_TheLaterOfTwoCopyEffectsOfAPermanentWins checks 613.2a, 613.7, 707.5: a permanent that entered as a copy of Grizzly Bears, and that a later effect of a resolution
// makes a copy of Hill Giant, as Cytoshape would, is Hill Giant: both effects apply in layer 1a, in timestamp order. The parts of a resolution's effect are made a copy's by hand, as no card can create one yet.
func TestRule613_7_TheLaterOfTwoCopyEffectsOfAPermanentWins(t *testing.T) {
	t.Parallel()

	g := mustCorpusGame(t, DefaultChooser{}, 2)
	id := PutOntoBattlefield(g, 0, "Sol Ring")
	st := g.objects.Object(id).ObjectState
	st.CopiedFace = &mustLookupCard(g, "Grizzly Bears").Face
	Create(g, id, 0, model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects{id}, Mods: []model.Mod{model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordFlying)}}})
	g.effects.Layered(0).Parts = cardtext.NewParts(cardtext.CopyOf{Values: &mustLookupCard(g, "Hill Giant").Face})
	g.layers.Changed()

	if got := g.characteristicsIn(id, st).Name; got != "Hill Giant" {
		t.Errorf("name of the permanent = %q, want Hill Giant, the later copy effect's", got)
	}
}

// TestRule113_6_MowuDoesNotReplaceTheCountersPutOnItInExile checks 113.6, 122.1: a card in exile can have counters, as suspend gives it (702.62a), and the ability of Mowu, Loyal Companion
// that adds one to those put on it functions only on the battlefield. The counter is put by hand, as no card puts a +1/+1 counter on a card in exile.
func TestRule113_6_MowuDoesNotReplaceTheCountersPutOnItInExile(t *testing.T) {
	t.Parallel()

	g := mustCorpusGame(t, DefaultChooser{}, 2)
	ExilePermanent(g, PutOntoBattlefield(g, 0, "Mowu, Loyal Companion"))
	exiled := g.Exile()[0]
	counters.PutOn((*countersPort)(g), 0, exiled, model.CountersOf(model.CounterKindPlusOnePlusOne, 1))

	if got := g.objects.Object(exiled).Counters.Of(model.CounterKindPlusOnePlusOne); got != 1 {
		t.Errorf("+1/+1 counters on Mowu in exile = %d, want 1", got)
	}
}

// TestRule603_2c_CountersOfTwoKindsPutAtOnceTriggerOneOrMoreOnce checks 603.2c, 122.6: "whenever one or more counters are put on" a permanent triggers once
// as counters of two kinds are put on it at once. No card puts two kinds at once, so they are put by hand.
func TestRule603_2c_CountersOfTwoKindsPutAtOnceTriggerOneOrMoreOnce(t *testing.T) {
	t.Parallel()

	g := mustCorpusGame(t, DefaultChooser{}, 2)
	onItself := model.OncePer(func(v model.View, e model.CountersPut) (model.ObjectID, bool) {
		return e.Object, e.Object == v.Source()
	})
	id := PutCardOntoBattlefield(g, 0, model.Permanent(model.CopiableValues{
		Name:      "Counter Watcher",
		Types:     model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{model.Whenever(onItself, model.Do(func(model.Ctx) {}))},
	}))

	counters.PutOn((*countersPort)(g), 0, id, model.CountersOf(model.CounterKindPlusOnePlusOne, 1).With(model.CounterKindCharge, 1))
	g.PassPriority()

	if got := len(g.Stack()); got != 1 {
		t.Errorf("len(Stack()) = %d, want 1", got)
	}
}

// TestRule400_7_ACreatureThatHasLeftIsNotGoadedWhileItsDesignationWaitsForTheBatchToClose checks 400.7, 701.15b.
func TestRule400_7_ACreatureThatHasLeftIsNotGoadedWhileItsDesignationWaitsForTheBatchToClose(t *testing.T) {
	t.Parallel()

	g := mustCorpusGame(t, DefaultChooser{}, 2)
	bears := PutOntoBattlefield(g, 0, "Grizzly Bears")
	g.effects.Goad(bears, 1)
	g.batch.Begin()
	defer g.batch.End((*batchPort)(g))
	zonechange.Move((*zoneChangesPort)(g), objects.ZoneChange{ID: bears, Enters: layers.ObjectState{Zone: model.ZoneGraveyard}})

	if g.IsGoaded(bears) {
		t.Error("IsGoaded(Grizzly Bears) = true once it is in the graveyard, want false")
	}
}

// TestFingerprintLeavesOutTheOrderDesignationsWereGivenIn checks #277: two games whose creatures were goaded in another order are the same game.
func TestFingerprintLeavesOutTheOrderDesignationsWereGivenIn(t *testing.T) {
	t.Parallel()

	g := mustCorpusGame(t, DefaultChooser{}, 2)
	first := PutOntoBattlefield(g, 0, "Grizzly Bears")
	second := PutOntoBattlefield(g, 0, "Hill Giant")
	other := g.Clone()
	g.effects.Goad(first, 1)
	g.effects.Goad(second, 1)
	other.effects.Goad(second, 1)
	other.effects.Goad(first, 1)

	if got, want := string(appendFingerprint(nil, other)), string(appendFingerprint(nil, g)); got != want {
		t.Errorf("fingerprints differ:\n%s\n%s", got, want)
	}
}
