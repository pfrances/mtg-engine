package engine_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

const akroma = "Akroma, Angel of Fury"

// TestRule702_37a_ACardWithMorphIsCastFaceDownForThree checks that a card with morph is cast as a 2/2 face-down creature for {3}, which is what cost changes look at
// (702.37c, 708.4), and enters the battlefield face down (708.3): Krosan Drover, which reduces the creature spells with mana value 6 or greater, doesn't see Akroma.
func TestRule702_37a_ACardWithMorphIsCastFaceDownForThree(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, morphStart(3, engine.Permanent{Card: "Krosan Drover"}))

	spell := mustCastFaceDown(t, g)

	if got := mustObject(t, g, spell); !isFaceDownCreature(got) {
		t.Errorf("Object(%d) = %+v, want a face-down 2/2 creature spell with no other characteristic", spell, got)
	}
	for _, id := range g.Permanents(0) {
		if mustObject(t, g, id).Name == "Mountain" && !isTapped(g, id) {
			t.Errorf("Mountain %d is untapped, want the three tapped: the spell costs {3}", id)
		}
	}
	passAll(g)
	if got := mustObject(t, g, mustHiddenPermanent(t, g)); !isFaceDownCreature(got) {
		t.Errorf("Object(%d) = %+v, want a face-down 2/2 creature with no other characteristic", got.ID, got)
	}

	g = mustStartAt(t, engine.Config{}, morphStart(2, engine.Permanent{Card: "Krosan Drover"}))
	if err := g.CastSpell(0, g.Hand(0)[0], faceDown()); !errors.Is(err, engine.ErrNotEnoughMana) {
		t.Errorf("CastSpell(0, %s, face down) with two Mountains error = %v, want %v", akroma, err, engine.ErrNotEnoughMana)
	}
}

// TestRule702_37c_AFaceDownSpellIsCounteredThoughItsCardCantBe checks that what applies to a spell cast face down looks at its face-down characteristics, not at those of its card
// (702.37c), which is revealed as it goes to the graveyard (708.9): Akroma can't be countered face up.
func TestRule702_37c_AFaceDownSpellIsCounteredThoughItsCardCantBe(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, counterspell())}, morphStart(3))
	spell := mustCastFaceDown(t, g)

	mustCastWith(t, g, 0, "Counterspell", engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(spell)}}}, model.ColorBlue, model.ColorBlue)
	passAll(g)

	if got := g.Graveyard(0); len(got) != 2 || mustObject(t, g, got[0]).Name != akroma || mustObject(t, g, got[0]).FaceDown {
		t.Errorf("Graveyard(0) = %v, want Akroma face up and Counterspell", got)
	}
}

// TestRule702_37a_ACommanderIsCastFaceDownFromTheCommandZone checks that morph lets the card be cast face down from any zone its owner could cast it from (702.37a, 903.8).
func TestRule702_37a_ACommanderIsCastFaceDownFromTheCommandZone(t *testing.T) {
	t.Parallel()

	s := morphStart(3)
	s.Players[0].Hand = nil
	for p := range s.Players {
		s.Players[p].Life, s.Players[p].Commanders = 40, []engine.Commander{{Card: akroma}}
	}
	g := mustStartAt(t, engine.Config{Format: model.FormatCommander}, s)

	if err := g.CastSpell(0, g.CommandZone(0)[0], faceDown()); err != nil {
		t.Fatalf("CastSpell(0, %s in the command zone, face down) returned unexpected error: %v", akroma, err)
	}

	if got := mustObject(t, g, g.Stack()[0]); !isFaceDownCreature(got) {
		t.Errorf("Object(%d) = %+v, want a face-down 2/2 creature spell", got.ID, got)
	}
}

// TestRule702_37c_CastingFaceDownTakesTheTimingOfACreatureSpell checks that a card with morph is cast face down only when a creature spell without flash could be (702.37c, 302.1).
func TestRule702_37c_CastingFaceDownTakesTheTimingOfACreatureSpell(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, morphStart(3))
	mustPassUntil(t, g, 3, model.StepBeginningOfCombat)

	err := g.CastSpell(0, g.Hand(0)[0], faceDown())

	if !errors.Is(err, engine.ErrCantCastNow) {
		t.Errorf("CastSpell(0, %s, face down) error = %v, want %v", akroma, err, engine.ErrCantCastNow)
	}
}

// TestRule702_37c_AFaceDownSpellHasNoneOfItsCardsCosts checks that a card isn't cast face down with an optional cost of its text paid, which the face-down spell has
// none of (702.37c, 708.2a). No card of the catalog has both morph and such a cost.
func TestRule702_37c_AFaceDownSpellHasNoneOfItsCardsCosts(t *testing.T) {
	t.Parallel()

	kicked := model.Permanent(model.CopiableValues{
		Name: "Test Kicked Morph", Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1,
		Abilities:     []model.Ability{model.Morph(model.ManaCost{Generic: 1})},
		OptionalCosts: []model.OptionalCost{model.Kicker(model.ManaCost{Generic: 1})},
	})
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, kicked)}, morphStart(4))
	choices := faceDown()
	choices.Optional = []int{0}

	err := g.CastSpell(0, engine.PutCardInHand(g, 0, kicked), choices)

	if !errors.Is(err, engine.ErrNoSuchWay) {
		t.Errorf("CastSpell(0, Test Kicked Morph, face down and kicked) error = %v, want %v", err, engine.ErrNoSuchWay)
	}
}

// TestRule708_5_OnlyItsControllerLooksAtAFaceDownSpellOrPermanentCastWithMorph checks that a player may look at the face-down spells and permanents they control (708.5),
// and the others learn neither the card nor that it is a commander.
func TestRule708_5_OnlyItsControllerLooksAtAFaceDownSpellOrPermanentCastWithMorph(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, morphStart(3))
	check := func(id model.ObjectID) {
		t.Helper()

		for p, may := range map[model.PlayerID]bool{0: true, 1: false} {
			view := g.ViewOf(p)
			under, ok := view.LookAtFaceDown(id)
			if ok != may || may && under.Name != akroma {
				t.Errorf("LookAtFaceDown(%d) of player %d's view = %q, %t, want ok = %t", id, p, under.Name, ok, may)
			}
			if o, seen := view.Object(id); !seen || o.Name != "" || !may && o.Card != 0 {
				t.Errorf("Object(%d) of player %d's view = %+v, %t, want a face-down object whose card only its controller is told", id, p, o, seen)
			}
		}
	}

	check(mustCastFaceDown(t, g))
	passAll(g)
	check(mustHiddenPermanent(t, g))
}

// TestRule707_10_ACopyOfAFaceDownSpellIsFaceDown checks that a copy of a spell cast face down is a face-down 2/2 too, and so is the token it becomes: its face-down characteristics
// are all it copied, so there is no card under it to look at (707.2, 707.10, 608.3f).
func TestRule707_10_ACopyOfAFaceDownSpellIsFaceDown(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, morphStart(3))
	spell := mustCastFaceDown(t, g)
	var copied model.ObjectID
	copying := copyIt(func(_ model.Ctx, made model.ObjectID) { copied = made })
	if err := g.CastSpell(0, engine.PutCardInHand(g, 0, copying), engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(spell)}}}); err != nil {
		t.Fatalf("CastSpell(0, Copy It) returned unexpected error: %v", err)
	}
	passRound(g)

	if got := mustObject(t, g, copied); !isFaceDownCreature(got) {
		t.Errorf("Object(%d) = %+v, want a face-down 2/2 creature spell", copied, got)
	}
	passRound(g)

	i := slices.IndexFunc(g.Permanents(0), func(id model.ObjectID) bool { return mustObject(t, g, id).Token })
	if i < 0 {
		t.Fatalf("Permanents(0) = %v, want the token of the copy", g.Permanents(0))
	}
	token := g.Permanents(0)[i]
	if under, ok := g.ViewOf(0).LookAtFaceDown(token); !ok || under.Name != "" {
		t.Errorf("LookAtFaceDown(%d) = %q, %t, want a token with nothing of %s under it", token, under.Name, ok, akroma)
	}
}

// faceDown is the choices of a spell cast face down with morph.
func faceDown() engine.CastChoices {
	return engine.CastChoices{Way: spellcast.Way{AlternativeCost: model.AlternativeCostKindMorph}}
}

// morphStart is player 0's main phase with Akroma in their hand, n Mountains of theirs and the other permanents.
func morphStart(n int, others ...engine.Permanent) engine.Start {
	for range n {
		others = append(others, engine.Permanent{Card: "Mountain"})
	}
	s := startAt(model.StepPrecombatMain, others...)
	s.Players[0].Hand = []string{akroma}
	return s
}

// mustCastFaceDown has player 0 cast Akroma, in their hand, face down, and returns the spell.
func mustCastFaceDown(t *testing.T, g *engine.Game) model.ObjectID {
	t.Helper()

	if err := g.CastSpell(0, g.Hand(0)[0], faceDown()); err != nil {
		t.Fatalf("CastSpell(0, %s, face down) returned unexpected error: %v", akroma, err)
	}
	return g.Stack()[0]
}

// isFaceDownCreature reports whether the object is a face-down 2/2 creature with nothing of its card's (708.2a).
func isFaceDownCreature(o engine.Object) bool {
	return o.FaceDown && o.Name == "" && o.Power == 2 && o.Toughness == 2 && o.Types == model.NewTypeSet(model.CardTypeCreature) && o.Supertypes == 0 &&
		o.ManaCost == (model.ManaCost{}) && o.Colors == 0 && o.Keywords == 0
}

// mustHiddenPermanent returns the face-down permanent of player 0, which has no name (708.2a).
func mustHiddenPermanent(t *testing.T, g *engine.Game) model.ObjectID {
	t.Helper()

	for _, id := range g.Permanents(0) {
		if mustObject(t, g, id).Name == "" {
			return id
		}
	}
	t.Fatalf("Permanents(0) = %v, want a face-down one", g.Permanents(0))
	return 0
}
