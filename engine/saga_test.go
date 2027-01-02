// Sagas (715): lore counters, chapter abilities and the sacrifice after the final chapter.

package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

const (
	benalia = "History of Benalia"
	knight  = "Knight Token"
	choco   = "Summon: Choco/Mog"
	reborn  = "The Eldest Reborn"
	song    = "Love Song of Night and Day"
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

// TestRule715_3c_ThePrecombatMainPhaseAddsALoreCounterToTheActivePlayersSagas checks 715.3c, 505.4: as player 0's precombat main phase begins, History of Benalia
// that player 0 controls gets a lore counter, which puts chapter II on the stack, and player 1's gets none. No counter is put in the postcombat main phase (505.1a).
func TestRule715_3c_ThePrecombatMainPhaseAddsALoreCounterToTheActivePlayersSagas(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, sagaInUpkeep(withLore(benalia, 0, 1), withLore(benalia, 1, 2)))

	mustPassUntil(t, g, 3, model.StepPrecombatMain)

	if got0, got1 := mustLore(t, g, 0, benalia), mustLore(t, g, 1, benalia); got0 != 2 || got1 != 2 || len(g.Stack()) != 1 {
		t.Fatalf("lore counters of each player's Saga, len(Stack()) = %d, %d, %d, want 2, 2, 1", got0, got1, len(g.Stack()))
	}
	resolveStack(t, g)
	mustPassUntil(t, g, 3, model.StepPostcombatMain)
	if got := mustLore(t, g, 0, benalia); got != 2 {
		t.Errorf("lore counters in the postcombat main phase = %d, want 2", got)
	}
}

// TestRule505_4_TheLoreCountersOfTheTurnBasedActionArePutThroughReplacements checks 505.4, 715.2b, 614.1a: with Vorinclex, Monstrous Raider, the turn-based action
// takes History of Benalia from one lore counter to three, and chapters II and III both trigger.
func TestRule505_4_TheLoreCountersOfTheTurnBasedActionArePutThroughReplacements(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, sagaInUpkeep(withLore(benalia, 0, 1), engine.Permanent{Card: vorinclex}))

	mustPassUntil(t, g, 3, model.StepPrecombatMain)

	if got := len(g.Stack()); got != 2 {
		t.Errorf("len(Stack()) = %d, want 2: chapters II and III", got)
	}
}

// TestRule715_3c_ASagaWithoutChapterAbilitiesGetsNoLoreCounter checks 715.3c: Turn to Frog leaves Summon: Choco/Mog a Saga with no abilities, which gets no lore counter.
func TestRule715_3c_ASagaWithoutChapterAbilitiesGetsNoLoreCounter(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, sagaInUpkeep(withLore(choco, 0, 1)))
	saga, _ := hasCardNamed(g, g.Permanents(0), choco)
	mustCastWith(t, g, 0, "Turn to Frog", engine.CastChoices{Targets: oneEach(model.TargetObject(saga))}, model.ColorBlue, model.ColorColorless)
	passAll(t, g)

	mustPassUntil(t, g, 3, model.StepPrecombatMain)

	if got := g.Counters(saga, model.CounterKindLore); got != 1 || len(g.Stack()) != 0 {
		t.Errorf("lore counters, len(Stack()) = %d, %d, want 1, 0", got, len(g.Stack()))
	}
}

// TestRule715_4_ASagaIsSacrificedOnceItsFinalChapterHasLeftTheStack checks 715.4, 704.5s: History of Benalia stays on the battlefield while its chapter III ability
// waits and is on the stack, and is sacrificed once it has resolved.
func TestRule715_4_ASagaIsSacrificedOnceItsFinalChapterHasLeftTheStack(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, sagaInUpkeep(withLore(benalia, 0, 2)))

	mustPassUntil(t, g, 3, model.StepPrecombatMain)

	if _, ok := hasCardNamed(g, g.Permanents(0), benalia); !ok || len(g.Stack()) != 1 {
		t.Fatalf("Permanents(0), len(Stack()) = %q, %d, want History of Benalia and its chapter III", permanentNames(g, 0), len(g.Stack()))
	}
	resolveStack(t, g)
	if !inGraveyard(g, 0, benalia) {
		t.Errorf("Graveyard(0) = %q, want History of Benalia", names(g, g.Graveyard(0)))
	}
}

// TestRule704_5s_ASagaWhoseFinalChapterCantBePutOnTheStackIsSacrificed checks 704.5s, 603.3d: The Eldest Reborn's chapter III has no card to target, so it is removed
// from the stack and the Saga is sacrificed.
func TestRule704_5s_ASagaWhoseFinalChapterCantBePutOnTheStackIsSacrificed(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, sagaInUpkeep(withLore(reborn, 0, 2)))

	mustPassUntil(t, g, 3, model.StepPrecombatMain)

	if len(g.Stack()) != 0 || !inGraveyard(g, 0, reborn) {
		t.Errorf("len(Stack()), Graveyard(0) = %d, %q, want 0, The Eldest Reborn", len(g.Stack()), names(g, g.Graveyard(0)))
	}
}

// TestRule704_5s_ASagaBeyondItsFinalChapterNumberIsSacrificed checks 704.5s: a Saga a start gives more lore counters than its final chapter number is sacrificed
// by its controller, to its owner's graveyard (701.21a), and one with fewer stays.
func TestRule704_5s_ASagaBeyondItsFinalChapterNumberIsSacrificed(t *testing.T) {
	t.Parallel()

	stolen := withLore(benalia, 1, 4)
	stolen.EnteredUnder = 0
	g := mustStartAt(t, engine.Config{}, sagaInUpkeep(stolen, withLore(reborn, 0, 2)))

	if !inGraveyard(g, 1, benalia) {
		t.Errorf("Graveyard(1) = %q, want History of Benalia", names(g, g.Graveyard(1)))
	}
	if _, ok := hasCardNamed(g, g.Permanents(0), reborn); !ok {
		t.Errorf("Permanents(0) = %q, want The Eldest Reborn", permanentNames(g, 0))
	}
}

// TestRule715_2d_ASagaWithoutChapterAbilitiesIsNotSacrificed checks 715.2d, 704.5s: Turn to Frog leaves Summon: Choco/Mog without abilities, so without a final chapter
// number to have reached, until it ends and the Saga is sacrificed.
func TestRule715_2d_ASagaWithoutChapterAbilitiesIsNotSacrificed(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, sagaInUpkeep(withLore(choco, 0, 3)))
	saga, _ := hasCardNamed(g, g.Permanents(0), choco)
	mustCastWith(t, g, 0, "Turn to Frog", engine.CastChoices{Targets: oneEach(model.TargetObject(saga))}, model.ColorBlue, model.ColorColorless)
	passAll(t, g)
	engine.PutCounters(g, saga, model.CounterKindLore, 1)
	passRound(t, g)

	if _, ok := hasCardNamed(g, g.Permanents(0), choco); !ok {
		t.Fatalf("Permanents(0) = %q, want Summon: Choco/Mog, a Saga with no chapter ability", permanentNames(g, 0))
	}
	mustPassUntil(t, g, 4, model.StepUpkeep)
	if !inGraveyard(g, 0, choco) {
		t.Errorf("Graveyard(0) = %q, want Summon: Choco/Mog once it has its abilities back", names(g, g.Graveyard(0)))
	}
}

// TestRule704_5s_AnotherSagasChapterAbilityDoesNotKeepASaga checks 704.5s: with the chapter III ability of one History of Benalia on the stack, another that reaches three
// lore counters, its own chapters not triggered, is sacrificed at once.
func TestRule704_5s_AnotherSagasChapterAbilityDoesNotKeepASaga(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, sagaInUpkeep(withLore(benalia, 0, 2), withLore(reborn, 1, 2)))
	mustPassUntil(t, g, 3, model.StepPrecombatMain)
	other, _ := hasCardNamed(g, g.Permanents(1), reborn)

	engine.PutCounters(g, other, model.CounterKindLore, 1)
	mustPass(t, g, 0)

	if _, ok := hasCardNamed(g, g.Permanents(0), benalia); !ok || !inGraveyard(g, 1, reborn) {
		t.Errorf("Permanents(0), Graveyard(1) = %q, %q, want History of Benalia kept and The Eldest Reborn sacrificed", permanentNames(g, 0), names(g, g.Graveyard(1)))
	}
}

// TestRule704_5s_AnAbilityThatIsNoChapterAbilityDoesNotKeepASaga checks 704.5s: Summon: Choco/Mog, which Fire Whip gives an activated ability, is sacrificed as it has
// four lore counters, though that ability of it is on the stack.
func TestRule704_5s_AnAbilityThatIsNoChapterAbilityDoesNotKeepASaga(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, sagaStart(withLore(choco, 0, 1), engine.Permanent{Card: "Fire Whip", AttachedTo: 1}))
	saga, _ := hasCardNamed(g, g.Permanents(0), choco)
	resolveStack(t, g)
	if err := g.ActivateAbility(0, saga, 4, engine.CastChoices{Targets: oneEach(model.TargetPlayer(1))}); err != nil {
		t.Fatalf("ActivateAbility() returned unexpected error: %v", err)
	}

	engine.PutCounters(g, saga, model.CounterKindLore, 2)
	mustPass(t, g, 0)

	if len(g.Stack()) != 1 || !inGraveyard(g, 0, choco) {
		t.Errorf("len(Stack()), Graveyard(0) = %d, %q, want the activated ability on the stack and Summon: Choco/Mog sacrificed", len(g.Stack()), names(g, g.Graveyard(0)))
	}
}

// TestRule701_21a_AnIndestructibleSagaIsSacrificed checks 704.5s, 701.21a, 702.12b: indestructible keeps a permanent from being destroyed, not from being sacrificed.
func TestRule701_21a_AnIndestructibleSagaIsSacrificed(t *testing.T) {
	t.Parallel()

	saga := withLore(choco, 0, 4)
	saga.Counters = saga.Counters.With(model.CounterKindIndestructible, 1)

	g := mustStartAt(t, engine.Config{}, sagaInUpkeep(saga))

	if !inGraveyard(g, 0, choco) {
		t.Errorf("Graveyard(0) = %q, want Summon: Choco/Mog", names(g, g.Graveyard(0)))
	}
}

// TestRule704_3_AnAuraOnASagaThatIsSacrificedIsPutIntoTheGraveyardBeforeAnyoneHasPriority checks 704.3: state-based actions are checked again once Summon: Choco/Mog
// is sacrificed, so Control Magic, which enchanted it, is in the graveyard when a player next has priority (704.5m).
func TestRule704_3_AnAuraOnASagaThatIsSacrificedIsPutIntoTheGraveyardBeforeAnyoneHasPriority(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, sagaInUpkeep(withLore(choco, 0, 3), engine.Permanent{Card: "Control Magic", AttachedTo: 1}))
	mustPassUntil(t, g, 3, model.StepPrecombatMain)

	passAll(t, g)

	if !inGraveyard(g, 0, choco) || !inGraveyard(g, 0, "Control Magic") {
		t.Errorf("Graveyard(0) = %q, want Summon: Choco/Mog and Control Magic", names(g, g.Graveyard(0)))
	}
}

// TestRule704_5s_AnotherSagasPendingChapterAbilityDoesNotKeepASaga checks 704.5s: Brokers Confluence counters chapter IV of Summon: Choco/Mog and proliferates,
// so chapter III of The Eldest Reborn has triggered but isn't on the stack yet. Choco/Mog is sacrificed then, and that ability, put on the stack afterwards, targets
// its card in the graveyard.
func TestRule704_5s_AnotherSagasPendingChapterAbilityDoesNotKeepASaga(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{Chooser: proliferatingEverything()}, sagaStart(withLore(choco, 0, 3), withLore(reborn, 0, 1)))
	var chapterIV model.ObjectID
	for _, id := range g.Stack() {
		if g.Name(g.Source(id)) == choco {
			chapterIV = id
		}
	}
	mustCastWith(t, g, 0, "Brokers Confluence", engine.CastChoices{Modes: []int{0, 0, 2}, Targets: [][]model.Target{{model.TargetObject(chapterIV)}}},
		model.ColorWhite, model.ColorBlue, model.ColorGreen, model.ColorGreen, model.ColorGreen)

	resolveStack(t, g)

	if _, ok := hasCardNamed(g, g.Permanents(0), choco); !ok {
		t.Errorf("Permanents(0) = %q, want Summon: Choco/Mog, returned by The Eldest Reborn", permanentNames(g, 0))
	}
}

// TestRule704_5s_ATriggeredAbilityThatIsNoChapterAbilityDoesNotKeepASaga checks 704.5s, 715.4: Summon: Choco/Mog, which Infinity Formula gives an ability that
// triggers when it attacks, gets a fourth lore counter and more from Brokers Confluence while that ability is on the stack. It is sacrificed as its chapter IV leaves the stack.
func TestRule704_5s_ATriggeredAbilityThatIsNoChapterAbilityDoesNotKeepASaga(t *testing.T) {
	t.Parallel()

	s := sagaStart(withLore(choco, 0, 3), engine.Permanent{Card: "Infinity Formula", AttachedTo: 1})
	s.Step = model.StepBeginningOfCombat
	g := mustStartAt(t, engine.Config{Chooser: proliferatingEverything()}, s)
	saga, _ := hasCardNamed(g, g.Permanents(0), choco)
	mustPassUntil(t, g, 3, model.StepDeclareAttackers)
	mustDeclareAttackers(t, g, model.Attack{Attacker: saga, Defender: 1})
	mustCastWith(t, g, 0, "Brokers Confluence", engine.CastChoices{Modes: []int{0, 0, 0}}, model.ColorWhite, model.ColorBlue, model.ColorGreen, model.ColorGreen, model.ColorGreen)
	passAll(t, g) // Brokers Confluence resolves, and chapter IV is put on the stack

	passAll(t, g)

	if !inGraveyard(g, 0, choco) || len(g.Stack()) != 1 {
		t.Errorf("Graveyard(0), len(Stack()) = %q, %d, want Summon: Choco/Mog, 1", names(g, g.Graveyard(0)), len(g.Stack()))
	}
}

// TestRule715_3b_ASagaWithReadAheadEntersWithTheChosenNumberOfLoreCounters checks 715.3b, 702.155a-b: the controller of Love Song of Night and Day chooses among one,
// two and three, its final chapter number, and only the chapter ability of the number chosen triggers.
func TestRule715_3b_ASagaWithReadAheadEntersWithTheChosenNumberOfLoreCounters(t *testing.T) {
	t.Parallel()

	var offered []int
	g := mustStartAt(t, engine.Config{Chooser: choosingLore{n: 2, offered: &offered}}, sagaStart())

	saga := mustCastLoveSong(t, g)

	if got := g.Counters(saga, model.CounterKindLore); got != 2 || !slices.Equal(offered, []int{1, 2, 3}) {
		t.Errorf("lore counters, numbers offered = %d, %v, want 2, [1 2 3]", got, offered)
	}
	if got := len(g.Stack()); got != 1 {
		t.Fatalf("len(Stack()) = %d, want 1: chapter II", got)
	}
	resolveStack(t, g)
	if got := count(g, "Bird Token"); got != 1 {
		t.Errorf("Bird tokens = %d, want 1", got)
	}
}

// TestRule702_155a_ReadAheadSkipsTheChaptersPassedTheTurnTheSagaEntered checks 702.155a: with Vorinclex, Monstrous Raider doubling the one lore counter chosen,
// Love Song of Night and Day enters with two, and chapter I, which isn't the number it has, doesn't trigger.
func TestRule702_155a_ReadAheadSkipsTheChaptersPassedTheTurnTheSagaEntered(t *testing.T) {
	t.Parallel()

	var offered []int
	g := mustStartAt(t, engine.Config{Chooser: choosingLore{n: 1, offered: &offered}}, sagaStart(engine.Permanent{Card: vorinclex}))

	mustCastLoveSong(t, g)

	if got := len(g.Stack()); got != 1 {
		t.Fatalf("len(Stack()) = %d, want 1: chapter II", got)
	}
	resolveStack(t, g)
	if got := count(g, "Bird Token"); got != 1 {
		t.Errorf("Bird tokens = %d, want 1: chapter II alone triggered", got)
	}
}

// TestRule702_155a_ReadAheadSkipsChaptersForTheWholeTurn checks 702.155a: Love Song of Night and Day enters with one lore counter, then, the same turn, Vorinclex's
// controller proliferates, which takes it to three: chapter II, passed, doesn't trigger, and III does.
func TestRule702_155a_ReadAheadSkipsChaptersForTheWholeTurn(t *testing.T) {
	t.Parallel()

	var offered []int
	g := mustStartAt(t, engine.Config{Chooser: choosingLore{n: 1, offered: &offered}}, sagaStart())
	saga := mustCastLoveSong(t, g)
	resolveStack(t, g)
	engine.PutOntoBattlefield(g, 0, vorinclex)

	mustCastWith(t, g, 0, "Steady Progress", engine.CastChoices{}, model.ColorBlue, model.ColorColorless, model.ColorColorless)
	passAll(t, g)

	if got := g.Counters(saga, model.CounterKindLore); got != 3 || len(g.Stack()) != 1 {
		t.Fatalf("lore counters, len(Stack()) = %d, %d, want 3, 1: chapter III", got, len(g.Stack()))
	}
}

// TestRule702_155a_ReadAheadSkipsNothingAfterTheTurnTheSagaEntered checks 702.155a: on a later turn, the turn-based action takes Love Song of Night and Day, doubled by
// Vorinclex, from one lore counter to three, and chapters II and III both trigger.
func TestRule702_155a_ReadAheadSkipsNothingAfterTheTurnTheSagaEntered(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, sagaInUpkeep(withLore(song, 0, 1), engine.Permanent{Card: vorinclex}))

	mustPassUntil(t, g, 3, model.StepPrecombatMain)

	if got := len(g.Stack()); got != 2 {
		t.Errorf("len(Stack()) = %d, want 2: chapters II and III", got)
	}
}

// TestRule702_155a_ASagaASummoningSickStartHasEnteredThisTurn checks 702.155a: a Saga a start has summoning sick entered this turn, so that the turn-based action of the
// precombat main phase the start begins, doubled by Vorinclex, skips chapter II.
func TestRule702_155a_ASagaASummoningSickStartHasEnteredThisTurn(t *testing.T) {
	t.Parallel()

	sick := withLore(song, 0, 1)
	sick.SummoningSick = true
	s := sagaStart(sick, engine.Permanent{Card: vorinclex})

	g := mustStartAt(t, engine.Config{}, s)

	if got := len(g.Stack()); got != 1 {
		t.Errorf("len(Stack()) = %d, want 1: chapter III, as II is skipped", got)
	}
}

// TestRule702_155b_TheControllerOfAReadAheadSagaChoosesItsNumber checks 702.155b, 614.12a: player 1, casting Love Song of Night and Day, chooses the lore counters
// it enters with.
func TestRule702_155b_TheControllerOfAReadAheadSagaChoosesItsNumber(t *testing.T) {
	t.Parallel()

	var offered []int
	var asked model.PlayerID
	s := sagaStart()
	s.Active = 1
	g := mustStartAt(t, engine.Config{Chooser: choosingLore{n: 3, offered: &offered, asked: &asked}}, s)

	mustCastWith(t, g, 1, song, engine.CastChoices{}, model.ColorWhite, model.ColorColorless, model.ColorColorless)
	passAll(t, g)

	if asked != 1 || mustLore(t, g, 1, song) != 3 {
		t.Errorf("player asked, lore counters = %d, %d, want 1, 3", asked, mustLore(t, g, 1, song))
	}
}

// TestRule715_3a_ASagaWithoutReadAheadOffersNoChoice checks 715.3a: History of Benalia enters with one lore counter, without its controller being asked for a number.
func TestRule715_3a_ASagaWithoutReadAheadOffersNoChoice(t *testing.T) {
	t.Parallel()

	var offered []int
	g := mustStartAt(t, engine.Config{Chooser: choosingLore{n: 2, offered: &offered}}, sagaStart())

	saga := mustCastBenalia(t, g)

	if got := g.Counters(saga, model.CounterKindLore); got != 1 || len(offered) != 0 {
		t.Errorf("lore counters, numbers offered = %d, %v, want 1, none", got, offered)
	}
}

// TestRule715_2b_ACounterOfAnotherKindTriggersNoChapter checks 715.2b: the +1/+1 counter that chapter III of Love Song of Night and Day puts on player 1's
// Summon: Choco/Mog is its first counter of that kind, and triggers none of its chapter abilities.
func TestRule715_2b_ACounterOfAnotherKindTriggersNoChapter(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, sagaInUpkeep(withLore(song, 0, 2), withLore(choco, 1, 1)))
	mustPassUntil(t, g, 3, model.StepPrecombatMain)

	passAll(t, g)

	saga, _ := hasCardNamed(g, g.Permanents(1), choco)
	if got := g.Counters(saga, model.CounterKindPlusOnePlusOne); got != 1 || len(g.Stack()) != 0 {
		t.Errorf("+1/+1 counters, len(Stack()) = %d, %d, want 1, 0", got, len(g.Stack()))
	}
}

// sagaStart is a game in player 0's precombat main phase with the permanents on the battlefield, every player having cards to draw.
func sagaStart(permanents ...engine.Permanent) engine.Start {
	islands := []string{"Island", "Island", "Island"}
	return engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary(islands...)}, {Life: 20, Library: engine.NewLibrary(islands...)}},
		Battlefield: permanents,
	}
}

// mustCastSaga has player 0 cast the card with the mana and resolve it, and returns the permanent it becomes, its abilities that triggered waiting on the stack.
func mustCastSaga(t *testing.T, g *engine.Game, name string, mana ...model.Color) model.ObjectID {
	t.Helper()

	mustCastWith(t, g, 0, name, engine.CastChoices{}, mana...)
	passAll(t, g)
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

// mustLore returns how many lore counters the Saga of player p of the name has.
func mustLore(t *testing.T, g *engine.Game, p model.PlayerID, name string) int {
	t.Helper()

	id, ok := hasCardNamed(g, g.Permanents(p), name)
	if !ok {
		t.Fatalf("Permanents(%d) = %q, want %s", p, permanentNames(g, p), name)
	}
	return g.Counters(id, model.CounterKindLore)
}

// sagaInUpkeep is [sagaStart] in player 0's upkeep, so that their precombat main phase comes next.
func sagaInUpkeep(permanents ...engine.Permanent) engine.Start {
	s := sagaStart(permanents...)
	s.Step = model.StepUpkeep
	return s
}

// withLore is the Saga on the battlefield with n lore counters, under player p's control.
func withLore(name string, p model.PlayerID, n int) engine.Permanent {
	return engine.Permanent{Card: name, Owner: p, EnteredUnder: p, Counters: model.CountersOf(model.CounterKindLore, n)}
}

// inGraveyard reports whether player p's graveyard holds a card of the name.
func inGraveyard(g *engine.Game, p model.PlayerID, name string) bool {
	_, ok := hasCardNamed(g, g.Graveyard(p), name)
	return ok
}

// choosingLore chooses the number of lore counters a read ahead Saga enters with, chooses as [proliferatingEverything] does otherwise;
// it keeps the numbers offered, and the player who was asked last.
type choosingLore struct {
	n       int
	offered *[]int
	asked   *model.PlayerID
}

func (c choosingLore) Choose(v engine.PlayerView, choice choices.Choice) ([]int, bool) {
	if choice.Purpose != (model.Purpose{Action: model.ActionPutCounters, Counter: model.CounterKindLore}) {
		return proliferatingEverything().Choose(v, choice)
	}
	for _, o := range choice.Options {
		*c.offered = append(*c.offered, o.Number)
	}
	if c.asked != nil {
		*c.asked = choice.Player
	}
	return []int{c.n - 1}, true
}

func mustCastLoveSong(t *testing.T, g *engine.Game) model.ObjectID {
	t.Helper()

	return mustCastSaga(t, g, song, model.ColorWhite, model.ColorColorless, model.ColorColorless)
}
