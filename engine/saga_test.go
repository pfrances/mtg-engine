// Sagas (715): lore counters, chapter abilities and the sacrifice after the final chapter.

package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const (
	benalia = "History of Benalia"
	knight  = "Knight Token"
)

// TestRule715_3a_ASagaEntersWithALoreCounterAndItsFirstChapterTriggers checks 715.3a, 715.2b, 122.6: History of Benalia enters with one lore counter,
// which puts its chapter I ability on the stack, and that alone: it creates a Knight token as it resolves.
func TestRule715_3a_ASagaEntersWithALoreCounterAndItsFirstChapterTriggers(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, sagaStart())

	saga := mustCastBenalia(t, g)

	if got := g.Counters(saga, model.CounterKindLore); got != 1 {
		t.Errorf("Counters(History of Benalia, lore) = %d, want 1", got)
	}
	if got := len(g.Stack()); got != 1 {
		t.Fatalf("len(Stack()) = %d, want 1: chapter I", got)
	}
	resolveStack(t, g)
	if got := count(g, knight); got != 1 {
		t.Errorf("Knight tokens = %d, want 1", got)
	}
}

// TestRule715_2b_EveryChapterTheLoreCountersReachTriggers checks 715.2b, 614.1c: Vorinclex, Monstrous Raider has History of Benalia enter with two lore counters,
// put at once, so that chapters I and II both trigger, and III doesn't.
func TestRule715_2b_EveryChapterTheLoreCountersReachTriggers(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, sagaStart(engine.Permanent{Card: vorinclex}))

	mustCastBenalia(t, g)

	if got := len(g.Stack()); got != 2 {
		t.Fatalf("len(Stack()) = %d, want 2: chapters I and II", got)
	}
	resolveStack(t, g)
	if got := count(g, knight); got != 2 {
		t.Errorf("Knight tokens = %d, want 2", got)
	}
}

// TestRule715_3a_ASagaNoCounterCanBePutOnEntersWithoutOne checks 715.3a, 614.1a: an opponent's Vorinclex halves the one lore counter History of Benalia would enter with
// to none, so no chapter triggers.
func TestRule715_3a_ASagaNoCounterCanBePutOnEntersWithoutOne(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, sagaStart(engine.Permanent{Card: vorinclex, Owner: 1, EnteredUnder: 1}))

	saga := mustCastBenalia(t, g)

	if got := g.Counters(saga, model.CounterKindLore); got != 0 || len(g.Stack()) != 0 {
		t.Errorf("lore counters, len(Stack()) = %d, %d, want 0, 0", got, len(g.Stack()))
	}
}

// TestASagaSetUpByAStartTriggersNothing checks that the lore counters a start states were put on the Saga before the game begins (engine.Start, #204).
func TestASagaSetUpByAStartTriggersNothing(t *testing.T) {
	t.Parallel()

	s := sagaStart(engine.Permanent{Card: benalia, Counters: model.CountersOf(model.CounterKindLore, 2)})
	s.Step = model.StepUpkeep
	g := mustStartAt(t, engine.Config{}, s)

	if got := len(g.Stack()); got != 0 {
		t.Errorf("len(Stack()) = %d, want 0", got)
	}
}

// sagaStart is a game in player 0's precombat main phase with the permanents on the battlefield, every player having cards to draw.
func sagaStart(permanents ...engine.Permanent) engine.Start {
	islands := []string{"Island", "Island", "Island"}
	return engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Library: islands}, {Life: 20, Library: islands}},
		Battlefield: permanents,
	}
}

// mustCastSaga has player 0 cast the card with the mana and resolve it, and returns the permanent it becomes, its abilities that triggered waiting on the stack.
func mustCastSaga(t *testing.T, g *engine.Game, name string, mana ...model.Color) model.ObjectID {
	t.Helper()

	mustCastWith(t, g, 0, name, engine.CastChoices{}, mana...)
	passAll(g)
	id, ok := hasCardNamed(g, g.Permanents(0), name)
	if !ok {
		t.Fatalf("Permanents(0) = %q, want %s", permanentNames(g, 0), name)
	}
	return id
}

func mustCastBenalia(t *testing.T, g *engine.Game) model.ObjectID {
	t.Helper()

	return mustCastSaga(t, g, benalia, model.ColorWhite, model.ColorWhite, model.ColorColorless)
}

// count returns how many permanents of player 0 have the name.
func count(g *engine.Game, name string) int {
	return len(slices.DeleteFunc(permanentNames(g, 0), func(n string) bool { return n != name }))
}
