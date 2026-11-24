package engine_test

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// waiter has the game wait for every choice but those its function chooses, and orders and returns as DefaultChooser does.
type waiter struct {
	engine.DefaultChooser

	pick func(g *engine.Game, c engine.Choice) []int
}

func (w waiter) Choose(g *engine.Game, c engine.Choice) (chosen []int, now bool) {
	if w.pick != nil {
		chosen = w.pick(g, c)
	}
	return chosen, chosen != nil
}

// summary says what a game has come to.
func summary(g *engine.Game) string {
	var s strings.Builder
	fmt.Fprintln(&s, g.Turn(), g.Step(), names(g, g.Stack()), g.Exile())
	for p := range engine.PlayerID(g.PlayerCount()) {
		fmt.Fprintln(&s, p, g.Life(p), g.PoisonCounters(p), engine.Library(g, p), names(g, g.Hand(p)), g.Hand(p), g.Graveyard(p), permanentNames(g, p))
		for _, id := range g.Permanents(p) {
			fmt.Fprintln(&s, id, g.Power(id), g.Counters(id, engine.CounterKindPlusOnePlusOne))
		}
	}
	for _, id := range g.Stack() {
		fmt.Fprintln(&s, g.Modes(id), g.Targets(id))
	}
	priority, ok := g.PriorityPlayer()
	fmt.Fprintln(&s, priority, ok)
	return s.String()
}

// mustAnswer makes the choice the game waits for.
func mustAnswer(t *testing.T, g *engine.Game, chosen ...int) {
	t.Helper()

	if err := g.Answer(chosen); err != nil {
		t.Fatalf("Answer(%v) returned unexpected error: %v", chosen, err)
	}
}

// gamble draws a card, has a player choose a permanent to put a counter on, then has each player choose one to sacrifice:
// its resolution does things before, between and after its choices.
func gamble() *model.OracleCard {
	purpose := model.Purpose{Action: model.ActionPutCounters, Counter: model.CounterKindPlusOnePlusOne}
	return instant("Gamble", model.Do(func(ctx model.Ctx) {
		ctx.Draw(1, ctx.You())
		if id, ok := ctx.Choose(ctx.You(), purpose, ctx.Permanents(model.ObjectFilter{})); ok {
			ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, id)
			ctx.Reflexive("when you do", destroyOrGain())
		}
		ctx.GainLife(1, ctx.You())
		ctx.SacrificeChosen(1, model.ObjectFilter{}, 0, 1)
		ctx.Draw(1, ctx.You())
	}))
}

// newGamble starts a game in which Gamble is about to resolve.
func newGamble(t *testing.T, chooser engine.Chooser) *engine.Game {
	t.Helper()

	g := mustNewMainPhaseWith(t, chooser, gamble())
	for p := range engine.PlayerID(2) {
		engine.PutOntoBattlefield(g, p, "Grizzly Bears")
		engine.PutOntoBattlefield(g, p, "Hill Giant")
		engine.PutOntoBattlefield(g, p, "Zulaport Cutthroat")
	}
	mustCastWith(t, g, 0, "Gamble", engine.CastChoices{})
	return g
}

// TestRule608_2d_CloneMadeInAChoiceGoesOn checks 608.2c-d: a clone made while a choice of a resolution is made is the game as it is then, waiting for that choice;
// given the answers given in the game, at any of its choices, it comes to the same, and given another it comes to something else, the game being unaffected.
func TestRule608_2d_CloneMadeInAChoiceGoesOn(t *testing.T) {
	t.Parallel()

	answers := [][]int{{4}, {1}, {0}, {1}} // a permanent, what each player sacrifices, then the mode: to gain life
	var clones []*engine.Game
	var seen []string
	given, cloning := 0, true
	g := newGamble(t, picker{pick: func(g *engine.Game, _ engine.Choice) []int {
		if given >= len(answers) {
			return nil
		}
		if cloning {
			clones = append(clones, g.Clone())
			seen = append(seen, summary(g))
		}
		given++
		return answers[given-1]
	}})

	passAll(g)

	if len(clones) != len(answers) {
		t.Fatalf("choices made = %d, want %d", len(clones), len(answers))
	}
	want := summary(g)
	cloning = false
	for i, clone := range clones {
		if got := summary(clone); got != seen[i] {
			t.Errorf("clone made in choice %d =\n%s, want the game as it was:\n%s", i, got, seen[i])
		}
		other := clone.Clone()
		clone.PassPriority() // nothing, as it waits
		given = i + 1        // the answers the chooser goes on giving, to the clone
		mustAnswer(t, clone, answers[i]...)
		if got := summary(clone); got != want {
			t.Errorf("clone made in choice %d came to\n%s, want\n%s", i, got, want)
		}
		given = i + 1
		mustAnswer(t, other, (answers[i][0]+1)%2)
		if got := summary(other); got == want {
			t.Errorf("clone made in choice %d, given another answer, came to the same:\n%s", i, got)
		}
	}
	if got := summary(g); got != want {
		t.Errorf("the game has become\n%s, want it as it was:\n%s", got, want)
	}
}

// TestRule608_2d_GameWaitsForTheChoicesOfAResolution checks 608.2d, 603.3c: a game whose chooser doesn't choose at once waits for each choice, nobody having priority;
// answered one after the other, they have it come to what choosing at once does. So do the clones made as it waits, each with its own answers.
func TestRule608_2d_GameWaitsForTheChoicesOfAResolution(t *testing.T) {
	t.Parallel()

	answers := [][]int{{4}, {1}, {0}, {1}}
	given := 0
	atOnce := newGamble(t, picker{pick: func(*engine.Game, engine.Choice) []int {
		given++
		return answers[given-1]
	}})
	passAll(atOnce)
	want := summary(atOnce)
	g := newGamble(t, waiter{})
	hand := len(g.Hand(0))
	passAll(g)
	if got := len(g.Hand(0)); got != hand+1 {
		t.Errorf("len(Hand(0)) = %d as the game waits, want %d: the card is drawn", got, hand+1)
	}

	var clones []*engine.Game
	for i, chosen := range answers {
		c, ok := g.Waiting()
		if !ok {
			t.Fatalf("Waiting() = false before answer %d", i)
		}
		if p, ok := g.PriorityPlayer(); ok {
			t.Errorf("player %d has priority before answer %d, want nobody", p, i)
		}
		for _, illegal := range [][]int{{}, {len(c.Options)}, {0, 1, 0}} {
			if err := g.Answer(illegal); !errors.Is(err, engine.ErrIllegalChoice) {
				t.Errorf("Answer(%v) error = %v, want %v", illegal, err, engine.ErrIllegalChoice)
			}
		}
		clones = append(clones, g.Clone())
		mustAnswer(t, g, chosen...)
	}

	if _, ok := g.Waiting(); ok {
		t.Error("Waiting() = true once every choice is made")
	}
	if err := g.Answer([]int{0}); !errors.Is(err, engine.ErrNoChoice) {
		t.Errorf("Answer() error = %v, want %v", err, engine.ErrNoChoice)
	}
	if got := summary(g); got != want {
		t.Errorf("game that waited came to\n%s, want\n%s", got, want)
	}
	for i, clone := range clones {
		for _, chosen := range answers[i:] {
			mustAnswer(t, clone, chosen...)
		}
		if got := summary(clone); got != want {
			t.Errorf("clone made before answer %d came to\n%s, want\n%s", i, got, want)
		}
	}
}

// TestRule603_3d_GameWaitsForTheTargetsOfATriggeredAbility checks 603.3b-d: a game waits for the targets of an ability that triggers as a spell is cast, then goes on as if they were chosen at once:
// the player who cast the spell has priority.
func TestRule603_3d_GameWaitsForTheTargetsOfATriggeredAbility(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhaseWith(t, waiter{})
	rotpriest := engine.TargetObject(engine.PutOntoBattlefield(g, 0, "Venerated Rotpriest"))
	engine.PutOntoBattlefield(g, 0, "Venerated Rotpriest")
	bears := engine.TargetObject(engine.PutOntoBattlefield(g, 1, "Grizzly Bears"))
	mustCastWith(t, g, 0, "Infectious Bite", engine.CastChoices{Targets: oneEach(rotpriest, bears)}, engine.ColorGreen, engine.ColorGreen)

	for _, p := range []int{0, 2} {
		if c, ok := g.Waiting(); !ok || c.Purpose.Action != model.ActionTarget || c.Player != 0 {
			t.Fatalf("Waiting() = %+v, %t, want player 0's choice of a target", c, ok)
		}
		mustAnswer(t, g, p)
	}

	stack := g.Stack()
	if got, want := slices.Concat(g.Targets(stack[1]), g.Targets(stack[2])), []engine.Target{engine.TargetPlayer(1), engine.TargetPlayer(3)}; !slices.Equal(got, want) {
		t.Errorf("targets = %v, want %v", got, want)
	}
	if p, ok := g.PriorityPlayer(); p != 0 || !ok {
		t.Errorf("PriorityPlayer() = %d, %t, want 0, true", p, ok)
	}
	passAll(g)
	passAll(g)
	if got1, got3 := g.PoisonCounters(1), g.PoisonCounters(3); got1 != 1 || got3 != 1 {
		t.Errorf("PoisonCounters(1), PoisonCounters(3) = %d, %d, want 1, 1", got1, got3)
	}
}

// TestRule514_3a_GameWaitsInTheCleanupStep checks 514.3a: a game that waits for the target of an ability that triggers in the cleanup step goes on in that step, whose players get priority.
func TestRule514_3a_GameWaitsInTheCleanupStep(t *testing.T) {
	t.Parallel()

	sweeper := testCreature("Sweeper", model.Whenever(model.Each(func(_ model.View, e model.StepBegan) bool { return e.Step == model.StepCleanup }),
		model.OnTarget(model.TargetAPlayer(nil), func(ctx model.Ctx, p model.PlayerID) { ctx.GainLife(1, p) })))
	g := mustNewMainPhaseWith(t, waiter{}, sweeper)
	engine.PutOntoBattlefield(g, 0, "Sweeper")
	mustPassUntil(t, g, 1, engine.StepEnd)
	passAll(g)

	mustAnswer(t, g, 1)

	if p, ok := g.PriorityPlayer(); p != 0 || !ok || g.Step() != engine.StepCleanup || len(g.Stack()) != 1 {
		t.Errorf("PriorityPlayer() = %d, %t in %v, want player 0 in the cleanup step, the ability on the stack", p, ok, g.Step())
	}
	passAll(g)
	if got := g.Life(1); got != 41 {
		t.Errorf("Life(1) = %d, want 41", got)
	}
}

// TestUnreplayableGameCantWait checks that a game that keeps nothing to go on from makes its choices at once, and that a clone made during one says it can't go on rather than go wrong.
func TestUnreplayableGameCantWait(t *testing.T) {
	t.Parallel()

	var clone *engine.Game
	cfg := testConfig(t, gamble())
	cfg.Unreplayable = true
	cfg.Chooser = waiter{pick: func(g *engine.Game, _ engine.Choice) []int {
		clone = g.Clone()
		return nil
	}}
	g := mustNewGameFrom(t, cfg)
	mustPassUntil(t, g, 1, engine.StepPrecombatMain)
	engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.PutOntoBattlefield(g, 0, "Hill Giant")
	mustCastWith(t, g, 0, "Gamble", engine.CastChoices{})
	passAll(g)

	if _, ok := g.Waiting(); ok {
		t.Error("Waiting() = true, want false")
	}
	if err := clone.Answer([]int{0}); !errors.Is(err, engine.ErrNoChoice) {
		t.Errorf("Answer() in a clone made during a choice: error = %v, want %v", err, engine.ErrNoChoice)
	}
}

// TestGameIsntAnsweredDuringAChoice checks that a chooser can't answer, in the game it is asked by, the choice it is asked for, nor act.
func TestGameIsntAnsweredDuringAChoice(t *testing.T) {
	t.Parallel()

	g := newGamble(t, picker{pick: func(g *engine.Game, _ engine.Choice) []int {
		if err := g.Answer([]int{0}); !errors.Is(err, engine.ErrNoChoice) {
			t.Errorf("Answer() error = %v, want %v", err, engine.ErrNoChoice)
		}
		before := summary(g)
		g.PassPriority()
		if got := summary(g); got != before {
			t.Errorf("the game became\n%s, want it as it was:\n%s", got, before)
		}
		return nil
	}})
	passAll(g)
}

// TestRule701_24a_WaitingGameShufflesAsOneThatDoesnt checks 701.24a, 701.23b: a library shuffled after a choice waited for is in the order it would be in without waiting, in clones too.
func TestRule701_24a_WaitingGameShufflesAsOneThatDoesnt(t *testing.T) {
	t.Parallel()

	var want string
	for _, chooser := range []engine.Chooser{picker{pick: func(*engine.Game, engine.Choice) []int { return []int{1} }}, waiter{}} {
		g := mustNewGameInMainPhaseWith(t, chooser)
		engine.PutOnTopOfLibrary(g, 0, "Forest", "Forest", "Swamp", "Plains", "Mountain")
		mustCastWithFloatingMana(t, g, 0, "Nature's Lore", engine.ColorGreen, engine.ColorGreen)
		passAll(g)
		if want == "" {
			want = summary(g)
			continue
		}
		clone := g.Clone()
		for _, g := range []*engine.Game{g, clone} {
			mustAnswer(t, g, 1)
			if got := summary(g); got != want {
				t.Errorf("game that waited came to\n%s, want\n%s", got, want)
			}
		}
	}
}

// countingWaiter waits for every choice, counting what it is asked otherwise, and orders triggered abilities one way, then the other.
type countingWaiter struct {
	waiter

	asked *int
}

func (w countingWaiter) OrderTriggers(g *engine.Game, p engine.PlayerID, triggered []engine.TriggeredAbility) []engine.TriggeredAbility {
	*w.asked++
	if *w.asked%2 == 0 {
		return reversingChooser{}.OrderTriggers(g, p, triggered)
	}
	return triggered
}

// TestRule603_3b_OrderIsKeptAsTheGameWaits checks 603.3b-d, 117.4: the abilities are ordered once, before the targets of the first are waited for, and that order is kept;
// the passes so far don't count once they are on the stack.
func TestRule603_3b_OrderIsKeptAsTheGameWaits(t *testing.T) {
	t.Parallel()

	asked := 0
	mourner := testCreature("Mourner", model.Whenever(model.Dies(model.ObjectFilter{}), model.OnTarget(model.TargetAPlayer(nil), func(ctx model.Ctx, p model.PlayerID) { ctx.GainLife(1, p) })))
	g := mustNewMainPhaseWith(t, countingWaiter{asked: &asked}, mourner)
	first, second := engine.PutOntoBattlefield(g, 0, "Mourner"), engine.PutOntoBattlefield(g, 0, "Mourner")
	engine.PutCounters(g, engine.PutOntoBattlefield(g, 1, "Grizzly Bears"), engine.CounterKindMinusOneMinusOne, 2)
	g.PassPriority() // it dies

	chosen := []int{1}
	for range 2 {
		mustAnswer(t, g, chosen...)
		chosen[0] = 0
	}

	var sources []engine.ObjectID
	stack := g.Stack()
	for _, id := range stack {
		sources = append(sources, g.Source(id))
	}
	if want := []engine.ObjectID{first, second}; !slices.Equal(sources, want) || asked != 1 {
		t.Errorf("sources of Stack() = %v, ordered %d times, want %v, once", sources, asked, want)
	}
	if got, want := slices.Concat(g.Targets(stack[0]), g.Targets(stack[1])), []engine.Target{engine.TargetPlayer(1), engine.TargetPlayer(0)}; !slices.Equal(got, want) {
		t.Errorf("targets = %v, want %v", got, want)
	}
	g.PassPriority()
	if got := len(g.Stack()); got != 2 {
		t.Errorf("len(Stack()) = %d once one player passed, want 2", got)
	}
}

// TestRule603_3b_NobodyIsAskedInVain checks that a chooser isn't asked anything about what comes after the choice the game waits for.
func TestRule603_3b_NobodyIsAskedInVain(t *testing.T) {
	t.Parallel()

	asked := 0
	g := newGamble(t, countingWaiter{asked: &asked})
	passAll(g)

	if _, ok := g.Waiting(); !ok || asked != 0 {
		t.Errorf("Waiting() = %t, the chooser asked to order abilities %d times, want true, 0", ok, asked)
	}
}
