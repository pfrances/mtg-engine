package engine_test

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// waiter has the game wait for every choice but those its function chooses, and orders and returns as DefaultChooser does.
type waiter struct {
	engine.DefaultChooser

	pick func(v engine.PlayerView, c choices.Choice) []int
}

func (w waiter) Choose(v engine.PlayerView, c choices.Choice) (chosen []int, ok bool) {
	if w.pick != nil {
		chosen = w.pick(v, c)
	}
	return chosen, chosen != nil
}

// summary says what a game has come to.
func summary(g *engine.Game) string {
	var s strings.Builder
	fmt.Fprintln(&s, g.Turn(), g.Step(), names(g, g.Stack()), g.Exile())
	for p := range model.PlayerID(g.PlayerCount()) {
		fmt.Fprintln(&s, p, g.Life(p), g.PoisonCounters(p), g.Library(p), names(g, g.Hand(p)), g.Hand(p), g.Graveyard(p), permanentNames(g, p))
		for _, id := range g.Permanents(p) {
			fmt.Fprintln(&s, id, g.Power(id), g.Counters(id, model.CounterKindPlusOnePlusOne))
		}
	}
	for _, id := range g.Stack() {
		fmt.Fprintln(&s, g.Modes(id), g.Targets(id))
	}
	priority, ok := engine.PriorityPlayer(g)
	fmt.Fprintln(&s, priority, ok)
	return s.String()
}

// gamble draws a card, has a player choose a permanent to put a counter on, then has each player choose one to sacrifice:
// its resolution does things before, between and after its choices.
func gamble() *model.OracleCard {
	purpose := model.Purpose{Action: model.ActionPutCounters, Counter: model.CounterKindPlusOnePlusOne}
	return instant("Gamble", doAndWhenYouDo(func(ctx model.Ctx, whenYouDo func(model.Ctx)) {
		ctx.Draw(1, ctx.You())
		if id, ok := ctx.Choose(ctx.You(), purpose, ctx.Permanents(model.ObjectFilter{})); ok {
			ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, id)
			whenYouDo(ctx)
		}
		ctx.GainLife(1, ctx.You())
		ctx.SacrificeChosen(1, model.ObjectFilter{}, 0, 1)
		ctx.Draw(1, ctx.You())
	}, destroyOrGain()))
}

// newGamble starts a game in which Gamble is about to resolve.
func newGamble(t *testing.T, chooser engine.Chooser) *engine.Game {
	t.Helper()

	g := mustNewMainPhaseWith(t, chooser, gamble())
	for p := range model.PlayerID(2) {
		engine.PutOntoBattlefield(g, p, "Grizzly Bears")
		engine.PutOntoBattlefield(g, p, "Hill Giant")
		engine.PutOntoBattlefield(g, p, "Zulaport Cutthroat")
	}
	mustCastWith(t, g, 0, "Gamble", engine.CastChoices{})
	return g
}

// TestRule608_2d_CloneMadeInAChoiceGoesOn checks 608.2c-d: a clone made while a choice of a resolution is made is the game as it is then, waiting for that choice;
// given the choices made in the game, at any of its choices, it comes to the same, and given another it comes to something else, the game being unaffected.
func TestRule608_2d_CloneMadeInAChoiceGoesOn(t *testing.T) {
	t.Parallel()

	picks := [][]int{{4}, {1}, {0}, {0, 1}, {1}} // a permanent, what each player sacrifices, the order of what triggered, then the mode: to gain life
	var clones []*engine.Game
	var seen []string
	given, cloning := 0, true
	g := newGamble(t, picker{pick: func(v engine.PlayerView, _ choices.Choice) []int {
		if given >= len(picks) {
			return nil
		}
		if cloning {
			clones = append(clones, engine.Referee(v).Clone())
			seen = append(seen, summary(engine.Referee(v)))
		}
		given++
		return picks[given-1]
	}})

	passAll(t, g)

	if len(clones) != len(picks) {
		t.Fatalf("choices made = %d, want %d", len(clones), len(picks))
	}
	want := summary(g)
	cloning = false
	for i, clone := range clones {
		if got := summary(clone); got != seen[i] {
			t.Errorf("clone made in choice %d =\n%s, want the game as it was:\n%s", i, got, seen[i])
		}
		other := clone.Clone()
		if err := clone.PassPriority(clone.WaitsOn().Player); !errors.Is(err, engine.ErrActUnderWay) {
			t.Errorf("PassPriority(%d) while the clone waits: error = %v, want %v", clone.WaitsOn().Player, err, engine.ErrActUnderWay)
		}
		given = i + 1 // what the chooser goes on choosing, to the clone
		mustChoose(t, clone, picks[i]...)
		if got := summary(clone); got != want {
			t.Errorf("clone made in choice %d came to\n%s, want\n%s", i, got, want)
		}
		given = i + 1
		another := []int{(picks[i][0] + 1) % 2}
		if len(picks[i]) == 2 {
			another = []int{1, 0}
		}
		mustChoose(t, other, another...)
		if got := summary(other); got == want {
			t.Errorf("clone made in choice %d, given other options, came to the same:\n%s", i, got)
		}
	}
	if got := summary(g); got != want {
		t.Errorf("the game has become\n%s, want it as it was:\n%s", got, want)
	}
}

// TestRule608_2d_GameWaitsForTheChoicesOfAResolution checks 608.2d, 603.3c: a game whose chooser doesn't choose at once waits for each choice, nobody having priority, and takes it from its player alone;
// made one after the other, they have it come to what choosing at once does. So do the clones made as it waits, each with choices of its own.
func TestRule608_2d_GameWaitsForTheChoicesOfAResolution(t *testing.T) {
	t.Parallel()

	picks := [][]int{{4}, {1}, {0}, {0, 1}, {1}}
	given := 0
	atOnce := newGamble(t, picker{pick: func(engine.PlayerView, choices.Choice) []int {
		given++
		return picks[given-1]
	}})
	passAll(t, atOnce)
	want := summary(atOnce)
	g := newGamble(t, engine.Deferring{})
	hand := len(g.Hand(0))
	passAll(t, g)
	if got := len(g.Hand(0)); got != hand+1 {
		t.Errorf("len(Hand(0)) = %d as the game waits, want %d: the card is drawn", got, hand+1)
	}

	var clones []*engine.Game
	for i, chosen := range picks {
		c, ok := engine.Waiting(g)
		if !ok {
			t.Fatalf("Waiting() = false before choice %d", i)
		}
		if p, ok := engine.PriorityPlayer(g); ok {
			t.Errorf("player %d has priority before choice %d, want nobody", p, i)
		}
		for _, illegal := range [][]int{{}, {len(c.Options)}, {0, 1, 0}} {
			if err := g.Choose(g.WaitsOn().Player, illegal); !errors.Is(err, engine.ErrIllegalChoice) {
				t.Errorf("Choose(%v) error = %v, want %v", illegal, err, engine.ErrIllegalChoice)
			}
		}
		// another player's reply, legal or not, is not one to this choice
		for p := range model.PlayerID(g.PlayerCount() + 1) {
			if p == c.Player {
				continue
			}
			for _, reply := range [][]int{chosen, {}} {
				if err := g.Choose(p, reply); !errors.Is(err, engine.ErrNoChoice) {
					t.Errorf("Choose(%d, %v) error = %v, want %v: the choice is player %d's", p, reply, err, engine.ErrNoChoice, c.Player)
				}
			}
		}
		clones = append(clones, g.Clone())
		mustChoose(t, g, chosen...)
	}

	if _, ok := engine.Waiting(g); ok {
		t.Error("Waiting() = true once every choice is made")
	}
	if err := g.Choose(g.WaitsOn().Player, []int{0}); !errors.Is(err, engine.ErrNoChoice) {
		t.Errorf("Choose() error = %v, want %v", err, engine.ErrNoChoice)
	}
	if got := summary(g); got != want {
		t.Errorf("game that waited came to\n%s, want\n%s", got, want)
	}
	for i, clone := range clones {
		for _, chosen := range picks[i:] {
			mustChoose(t, clone, chosen...)
		}
		if got := summary(clone); got != want {
			t.Errorf("clone made before choice %d came to\n%s, want\n%s", i, got, want)
		}
	}
}

// TestRule603_3d_GameWaitsForTheTargetsOfATriggeredAbility checks 603.3b-d: a game waits for the targets of an ability that triggers as a spell is cast, then goes on as if they were chosen at once:
// the player who cast the spell has priority.
func TestRule603_3d_GameWaitsForTheTargetsOfATriggeredAbility(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhaseWith(t, engine.Deferring{})
	rotpriest := model.TargetObject(engine.PutOntoBattlefield(g, 0, "Venerated Rotpriest"))
	engine.PutOntoBattlefield(g, 0, "Venerated Rotpriest")
	bears := model.TargetObject(engine.PutOntoBattlefield(g, 1, "Grizzly Bears"))
	mustCastWith(t, g, 0, "Infectious Bite", engine.CastChoices{Targets: oneEach(rotpriest, bears)}, model.ColorGreen, model.ColorGreen)

	mustChoose(t, g, 0, 1) // the order of the two abilities
	for _, p := range []int{0, 2} {
		if c, ok := engine.Waiting(g); !ok || c.Purpose.Action != model.ActionTarget || c.Player != 0 {
			t.Fatalf("Waiting() = %+v, %t, want player 0's choice of a target", c, ok)
		}
		mustChoose(t, g, p)
	}

	stack := g.Stack()
	if got, want := slices.Concat(g.Targets(stack[1]), g.Targets(stack[2])), []model.Target{model.TargetPlayer(1), model.TargetPlayer(3)}; !slices.Equal(got, want) {
		t.Errorf("targets = %v, want %v", got, want)
	}
	if p, ok := engine.PriorityPlayer(g); p != 0 || !ok {
		t.Errorf("PriorityPlayer() = %d, %t, want 0, true", p, ok)
	}
	passAll(t, g)
	passAll(t, g)
	if got1, got3 := g.PoisonCounters(1), g.PoisonCounters(3); got1 != 1 || got3 != 1 {
		t.Errorf("PoisonCounters(1), PoisonCounters(3) = %d, %d, want 1, 1", got1, got3)
	}
}

// TestRule514_3a_GameWaitsInTheCleanupStep checks 514.3a: a game that waits for the target of an ability that triggers in the cleanup step goes on in that step, whose players get priority.
func TestRule514_3a_GameWaitsInTheCleanupStep(t *testing.T) {
	t.Parallel()

	sweeper := testCreature("Sweeper", model.Whenever(model.Each(func(_ model.View, e model.StepBegan) bool { return e.Step == model.StepCleanup }),
		model.On(model.TargetAPlayer(), func(ctx model.Ctx, ps []model.PlayerID) { ctx.GainLife(1, ps...) })))
	g := mustNewMainPhaseWith(t, engine.Deferring{}, sweeper)
	engine.PutOntoBattlefield(g, 0, "Sweeper")
	mustPassUntil(t, g, 1, model.StepEnd)
	passAll(t, g)

	mustChoose(t, g, 1)

	if p, ok := engine.PriorityPlayer(g); p != 0 || !ok || g.Step() != model.StepCleanup || len(g.Stack()) != 1 {
		t.Errorf("PriorityPlayer() = %d, %t in %v, want player 0 in the cleanup step, the ability on the stack", p, ok, g.Step())
	}
	passAll(t, g)
	if got := g.Life(1); got != 41 {
		t.Errorf("Life(1) = %d, want 41", got)
	}
}

// TestUnreplayableGameCantWait checks that a game that keeps nothing to go on from makes its choices at once, as does a clone made between its acts,
// and that a clone made during one says it can't go on rather than go wrong.
func TestUnreplayableGameCantWait(t *testing.T) {
	t.Parallel()

	var clone *engine.Game
	cfg, decks := testConfig(t, gamble())
	cfg.Unreplayable = true
	cfg.Chooser = waiter{pick: func(v engine.PlayerView, _ choices.Choice) []int {
		clone = engine.Referee(v).Clone()
		return nil
	}}
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.PutOntoBattlefield(g, 0, "Hill Giant")
	between := g.Clone()
	mustCastWith(t, g, 0, "Gamble", engine.CastChoices{})
	passAll(t, g)

	if _, ok := engine.Waiting(g); ok {
		t.Error("Waiting() = true, want false")
	}
	if err := clone.Choose(clone.WaitsOn().Player, []int{0}); !errors.Is(err, engine.ErrNoChoice) {
		t.Errorf("Choose() in a clone made during a choice: error = %v, want %v", err, engine.ErrNoChoice)
	}
	mustCastWith(t, between, 0, "Gamble", engine.CastChoices{})
	passAll(t, between)
	if _, ok := engine.Waiting(between); ok {
		t.Error("Waiting() in a clone made between acts = true, want false")
	}
}

// TestGameTakesNoChoiceWhileItsChooserMakesOne checks that a chooser can't make, in the game it is asked by, the choice it is asked for, nor act.
func TestGameTakesNoChoiceWhileItsChooserMakesOne(t *testing.T) {
	t.Parallel()

	g := newGamble(t, picker{pick: func(v engine.PlayerView, _ choices.Choice) []int {
		g := engine.Referee(v)
		if err := g.Choose(g.WaitsOn().Player, []int{0}); !errors.Is(err, engine.ErrNoChoice) {
			t.Errorf("Choose() error = %v, want %v", err, engine.ErrNoChoice)
		}
		before := summary(g)
		if err := g.PassPriority(g.WaitsOn().Player); !errors.Is(err, engine.ErrActUnderWay) {
			t.Errorf("PassPriority(%d) error = %v, want %v", g.WaitsOn().Player, err, engine.ErrActUnderWay)
		}
		if got := summary(g); got != before {
			t.Errorf("the game became\n%s, want it as it was:\n%s", got, before)
		}
		return nil
	}})
	passAll(t, g)
}

// TestRule701_24a_WaitingGameShufflesAsOneThatDoesnt checks 701.24a, 701.23b: a library shuffled after a choice waited for is in the order it would be in without waiting, in clones too.
func TestRule701_24a_WaitingGameShufflesAsOneThatDoesnt(t *testing.T) {
	t.Parallel()

	var want string
	for _, chooser := range []engine.Chooser{picker{pick: func(engine.PlayerView, choices.Choice) []int { return []int{1} }}, engine.Deferring{}} {
		g := mustNewGameInMainPhaseWith(t, chooser)
		engine.PutOnTopOfLibrary(g, 0, "Forest", "Forest", "Swamp", "Plains", "Mountain")
		mustCastWithManaInPool(t, g, 0, "Nature's Lore", model.ColorGreen, model.ColorGreen)
		passAll(t, g)
		if want == "" {
			want = summary(g)
			continue
		}
		clone := g.Clone()
		for _, g := range []*engine.Game{g, clone} {
			mustChoose(t, g, 1)
			if got := summary(g); got != want {
				t.Errorf("game that waited came to\n%s, want\n%s", got, want)
			}
		}
	}
}

// countingWaiter waits for every choice but the order of triggered abilities, which it counts being asked for, and orders one way, then the other.
func countingWaiter(asked *int) engine.Chooser {
	return waiter{pick: func(v engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionOrderTriggers {
			return nil
		}
		*asked++
		if *asked%2 == 0 {
			return reversing(v, c)
		}
		return []int{0, 1}
	}}
}

// TestRule603_3b_OrderIsKeptAsTheGameWaits checks 603.3b-d, 117.4: the abilities are ordered once, before the targets of the first are waited for, and that order is kept;
// the passes so far don't count once they are on the stack.
func TestRule603_3b_OrderIsKeptAsTheGameWaits(t *testing.T) {
	t.Parallel()

	asked := 0
	mourner := testCreature("Mourner", model.Whenever(model.Dies(model.A(model.ObjectFilter{})), model.On(model.TargetAPlayer(), func(ctx model.Ctx, ps []model.PlayerID) { ctx.GainLife(1, ps...) })))
	g := mustNewMainPhaseWith(t, countingWaiter(&asked), mourner)
	first, second := engine.PutOntoBattlefield(g, 0, "Mourner"), engine.PutOntoBattlefield(g, 0, "Mourner")
	engine.PutCounters(g, engine.PutOntoBattlefield(g, 1, "Grizzly Bears"), model.CounterKindMinusOneMinusOne, 2)
	mustPass(t, g, 0) // it dies

	chosen := []int{1}
	for range 2 {
		mustChoose(t, g, chosen...)
		chosen[0] = 0
	}

	var sources []model.ObjectID
	stack := g.Stack()
	for _, id := range stack {
		sources = append(sources, g.Source(id))
	}
	if want := []model.ObjectID{first, second}; !slices.Equal(sources, want) || asked != 1 {
		t.Errorf("sources of Stack() = %v, ordered %d times, want %v, once", sources, asked, want)
	}
	if got, want := slices.Concat(g.Targets(stack[0]), g.Targets(stack[1])), []model.Target{model.TargetPlayer(1), model.TargetPlayer(0)}; !slices.Equal(got, want) {
		t.Errorf("targets = %v, want %v", got, want)
	}
	mustPass(t, g, 1)
	if got := len(g.Stack()); got != 2 {
		t.Errorf("len(Stack()) = %d once one player passed, want 2", got)
	}
}

// TestRule603_3b_NobodyIsAskedInVain checks that a chooser isn't asked anything about what comes after the choice the game waits for.
func TestRule603_3b_NobodyIsAskedInVain(t *testing.T) {
	t.Parallel()

	asked := 0
	g := newGamble(t, countingWaiter(&asked))
	passAll(t, g)

	if _, ok := engine.Waiting(g); !ok || asked != 0 {
		t.Errorf("Waiting() = %t, the chooser asked to order abilities %d times, want true, 0", ok, asked)
	}
}

// gainTarget returns the effect "target player gains 1 life".
func gainTarget() model.Effect {
	return model.On(model.TargetAPlayer(), func(ctx model.Ctx, ps []model.PlayerID) { ctx.GainLife(1, ps...) })
}

// TestRule305_2_LandWhoseTriggerIsWaitedForIsPlayed checks 305.2: once the choice of a target for what triggers as a land is played is made, the land counts as the one played this turn.
func TestRule305_2_LandWhoseTriggerIsWaitedForIsPlayed(t *testing.T) {
	t.Parallel()

	g := mustNewMainPhaseWith(t, engine.Deferring{}, testCreature("Landfaller", model.Whenever(model.Enters(model.A(model.ObjectFilter{})), gainTarget())))
	engine.PutOntoBattlefield(g, 0, "Landfaller")
	lands := engine.PutInHand(g, 0, "Forest", "Forest")
	forest, err := g.PlayLand(0, lands[0])
	if err != nil {
		t.Fatalf("PlayLand() returned unexpected error: %v", err)
	}
	if _, err := g.PlayLand(0, lands[1]); !errors.Is(err, engine.ErrActUnderWay) {
		t.Errorf("PlayLand() while the game waits: error = %v, want %v", err, engine.ErrActUnderWay)
	}
	mustChoose(t, g, 1)
	passAll(t, g)

	if _, err := g.PlayLand(0, lands[1]); !errors.Is(err, engine.ErrLandAlreadyPlayed) {
		t.Errorf("PlayLand() of a second land: error = %v, want %v", err, engine.ErrLandAlreadyPlayed)
	}
	if !controls(g, 0, forest) || g.Name(forest) != "Forest" {
		t.Errorf("PlayLand() = %d, want the Forest", forest)
	}
}

// TestRule508_2_AttackersWhoseTriggerIsWaitedForAreDeclared checks 508.2: once the choice of a target for what triggers as attackers are declared is made, they are declared,
// and the active player has priority.
func TestRule508_2_AttackersWhoseTriggerIsWaitedForAreDeclared(t *testing.T) {
	t.Parallel()

	g := mustNewMainPhaseWith(t, engine.Deferring{}, testCreature("Charger", model.Whenever(model.Attacks(model.A(model.ObjectFilter{})), gainTarget())))
	charger := engine.PutOntoBattlefield(g, 0, "Charger")
	mustPassUntil(t, g, 1, model.StepDeclareAttackers)
	mustDeclareAttackers(t, g, model.Attack{Attacker: charger, Defender: 1})
	mustChoose(t, g, 1)

	if p, ok := engine.PriorityPlayer(g); !ok || p != 0 {
		t.Errorf("PriorityPlayer() = %d, %t, want 0, true", p, ok)
	}
	if p, ok := engine.DeclaringPlayer(g); ok {
		t.Errorf("DeclaringPlayer() = %d, true, want nobody", p)
	}
}

// TestRule903_8_CastWhoseTriggerIsWaitedForCounts checks 903.8: once the choice of a target for what triggers as a commander is cast is made, the cast counts for the commander tax.
func TestRule903_8_CastWhoseTriggerIsWaitedForCounts(t *testing.T) {
	t.Parallel()

	g := mustNewMainPhaseWith(t, engine.Deferring{}, testCreature("Caster", model.Whenever(model.Cast(model.You(), model.A(model.ObjectFilter{})), gainTarget())))
	engine.PutOntoBattlefield(g, 0, "Caster")
	commander := engine.PutCommanderInCommandZone(g, 0, model.Permanent(model.CopiableValues{
		Name: "Commander", Types: model.NewTypeSet(model.CardTypeCreature), Supertypes: model.NewSupertypeSet(model.SupertypeLegendary), Power: 1, Toughness: 1,
	}))
	if err := g.CastSpell(0, commander, engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell() returned unexpected error: %v", err)
	}
	mustChoose(t, g, 1)
	passAll(t, g)
	passAll(t, g)
	engine.ExilePermanent(g, g.Permanents(0)[1])
	mustPass(t, g, 0)
	mustChoose(t, g, 0) // it goes to the command zone
	passRound(t, g)

	mustPassUntil(t, g, 1, model.StepPostcombatMain)
	if err := g.CastSpell(0, g.CommandZone(0)[0], engine.CastChoices{}); !errors.Is(err, engine.ErrNotEnoughMana) {
		t.Errorf("CastSpell() without mana for the tax: error = %v, want %v", err, engine.ErrNotEnoughMana)
	}
}

// TestRule903_9a_GameWaitsForAChoiceOfStateBasedActions checks 903.9a, 704.3: a game waits for the choice a state-based action requires; left where it is, the commander isn't asked about again.
func TestRule903_9a_GameWaitsForAChoiceOfStateBasedActions(t *testing.T) {
	t.Parallel()

	g := mustNewAtraxaGameInTurn1(t, engine.Deferring{})
	engine.ExilePermanent(g, engine.PutCommanderOntoBattlefield(g, 1, 1))
	mustPass(t, g, 0)
	if c, ok := engine.Waiting(g); !ok || c.Player != 1 || c.Purpose.Action != model.ActionReturnToCommandZone || g.Name(c.Object) != atraxa {
		t.Fatalf("Waiting() = %+v, %t, want player 1's choice about their commander", c, ok)
	}
	returning := g.Clone()
	mustChoose(t, g)
	mustChoose(t, returning, 0)

	for name, test := range map[string]struct {
		g    *engine.Game
		want int
	}{"left": {g, 0}, "returned": {returning, 1}} {
		if got := len(test.g.CommandZone(1)); got != test.want {
			t.Errorf("%s: cards in the command zone = %d, want %d", name, got, test.want)
		}
		if p, ok := engine.PriorityPlayer(test.g); !ok || p != 1 {
			t.Errorf("%s: PriorityPlayer() = %d, %t, want 1, true", name, p, ok)
		}
	}
}

// TestRule601_2h_GameWaitsForTheManaThatPaysACost checks 601.2h-i: a game waits for the choice of the mana that pays a cost, and a clone made during it, as in any choice, goes on:
// the cost is paid in full, and what triggers as the spell is cast does.
func TestRule601_2h_GameWaitsForTheManaThatPaysACost(t *testing.T) {
	t.Parallel()

	g := mustNewMainPhaseWith(t, engine.Deferring{}, testCreature("Magecraft", model.Whenever(model.Cast(model.You(), model.A(model.ObjectFilter{})), model.Do(func(ctx model.Ctx) { ctx.GainLife(1, ctx.You()) }))))
	engine.PutOntoBattlefield(g, 0, "Magecraft")
	mustCastWith(t, g, 0, "Steady Progress", engine.CastChoices{}, model.ColorBlue, model.ColorBlue, model.ColorRed, model.ColorGreen)
	if c, ok := engine.Waiting(g); !ok || c.Player != 0 || c.Purpose.Action != model.ActionPayMana || len(c.Options) != 3 || c.Least != 2 || c.Most != 2 {
		t.Fatalf("Waiting() = %+v, %t, want player 0's choice of 2 mana among 3", c, ok)
	}
	clone := g.Clone()
	mustChoose(t, clone, 0, 1) // blue and red
	mustChoose(t, g, 1, 2)     // red and green

	for name, test := range map[string]struct {
		g    *engine.Game
		left model.Color
	}{"game": {g, model.ColorBlue}, "clone": {clone, model.ColorGreen}} {
		if got := test.g.ManaInPool(0, test.left); got != 1 {
			t.Errorf("%s: mana of color %v left = %d, want 1", name, test.left, got)
		}
		passAll(t, test.g)
		if got := test.g.Life(0); got != 41 {
			t.Errorf("%s: Life(0) = %d, want 41", name, got)
		}
	}
}

// TestRule103_8_GameWaitsInTheFirstUpkeep checks 603.3d: a game waits for the target of an ability that triggers in the first upkeep, as it starts.
func TestRule103_8_GameWaitsInTheFirstUpkeep(t *testing.T) {
	t.Parallel()

	first := model.Permanent(model.CopiableValues{
		Name: "First", Types: model.NewTypeSet(model.CardTypeCreature), Supertypes: model.NewSupertypeSet(model.SupertypeLegendary), Power: 1, Toughness: 1,
		Abilities: []model.Ability{
			model.Whenever(model.BeginningOf(model.You(), model.StepUpkeep), gainTarget()).FunctioningIn(model.ZoneCommand),
		},
	})
	g := mustNewGameFrom(t, engine.Config{Catalog: mustCatalog(t, first), Chooser: engine.Deferring{}}, commanderDecks("First", "First"))

	mustChoose(t, g, 1)
	passAll(t, g)

	if got := g.Life(1); got != 41 {
		t.Errorf("Life(1) = %d, want 41", got)
	}
}

// TestRule608_2d_RepeatedProcessIsWaitedForEachTime checks 608.2d: a process repeated for as long as a player chooses is waited for each time, and no more;
// an act that wasn't possible before it isn't done again.
func TestRule608_2d_RepeatedProcessIsWaitedForEachTime(t *testing.T) {
	t.Parallel()

	g := mustNewMainPhaseWith(t, engine.Deferring{}, instant("Again", model.Do(func(ctx model.Ctx) {
		for ctx.May(ctx.You(), model.Purpose{}) {
			ctx.GainLife(1, ctx.You())
		}
	})))
	mustCastWith(t, g, 0, "Again", engine.CastChoices{})
	if err := g.CastSpell(0, g.Stack()[0], engine.CastChoices{}); !errors.Is(err, engine.ErrNoPermission) {
		t.Errorf("CastSpell() of a spell on the stack: error = %v, want %v", err, engine.ErrNoPermission)
	}
	passAll(t, g)

	mustChoose(t, g, 0)
	mustChoose(t, g, 0)
	mustChoose(t, g)

	if got := g.Life(0); got != 42 || len(g.Stack()) > 0 {
		t.Errorf("Life(0) = %d, %d objects on the stack, want 42, 0", got, len(g.Stack()))
	}
}

// TestRule608_2g_SpellCastInAResolution checks 608.2g, 704.4, 603.3: a spell cast as another spell resolves goes on the stack without any player receiving priority, and the resolution goes on:
// what it triggers goes on the stack, and state-based actions are performed, once that is over. So it does in a game that waits for the target of what triggers.
func TestRule608_2g_SpellCastInAResolution(t *testing.T) {
	t.Parallel()

	for name, chooser := range map[string]engine.Chooser{"at_once": nil, "waiting": engine.Deferring{}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			onStack := -1
			outer := instant("Outer", model.Do(func(ctx model.Ctx) {
				ctx.LoseLife(40, ctx.You())
				for _, id := range ctx.Hand(ctx.You(), model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeInstant)}) {
					engine.CastDuring(ctx, id)
				}
				if ctx.May(ctx.You(), model.Purpose{}) {
					ctx.GainLife(50, ctx.You())
				}
			}))
			bell := testCreature("Bell", model.Whenever(model.Cast(model.You(), model.A(model.ObjectFilter{})), model.On(model.TargetAPlayer(), func(ctx model.Ctx, ps []model.PlayerID) { ctx.LoseLife(1, ps...) })))
			blank := instant("Blank", model.Do(func(model.Ctx) {}))
			g := mustNewMainPhaseWith(t, chooser, outer, bell, blank)
			mustCastWith(t, g, 0, "Outer", engine.CastChoices{})
			engine.PutOntoBattlefield(g, 0, "Bell")
			engine.PutInHand(g, 0, "Blank")
			passAll(t, g)
			if name == "waiting" {
				onStack = len(g.Stack())
				mustChoose(t, g, 0) // to gain life
				mustChoose(t, g, 1) // the target
			}

			if want := []string{"Blank", "Bell"}; !slices.Equal(names(g, g.Stack()), want) || g.HasLost(0) {
				t.Errorf("Stack() = %q, player 0 lost %t, want %q, false", names(g, g.Stack()), g.HasLost(0), want)
			}
			if onStack > 2 {
				t.Errorf("objects on the stack as the spell that resolves waits = %d, want 2, it and the one cast", onStack)
			}
			passAll(t, g)
			if got0, got1 := g.Life(0), g.Life(1); got0 != 50 || got1 != 39 {
				t.Errorf("Life(0), Life(1) = %d, %d, want 50, 39", got0, got1)
			}
		})
	}
}

// TestRule608_2f_ChoiceInTheMiddleOfAnEvent checks that a choice waited for while several things happen at once leaves nothing of that batch of events behind (608.2f, 603.2):
// made, it has the game come to what choosing at once does, in which what triggers sees one event.
func TestRule608_2f_ChoiceInTheMiddleOfAnEvent(t *testing.T) {
	t.Parallel()

	var want string
	for _, chooser := range []engine.Chooser{picker{pick: func(engine.PlayerView, choices.Choice) []int { return []int{1} }}, engine.Deferring{}} {
		purge := instant("Purge", model.Do(func(ctx model.Ctx) {
			creatures := ctx.Permanents(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)})
			engine.AtOnce(ctx, func() {
				ctx.Destroy(creatures[0])
				if id, ok := ctx.Choose(ctx.You(), model.Purpose{}, creatures[1:]); ok {
					ctx.Destroy(id)
				}
			})
		}))
		mourner := testCreature("Mourner", model.Whenever(model.OncePer(func(_ model.View, e model.LeftZone) (struct{}, bool) { return struct{}{}, e.Dies() }), model.Do(func(ctx model.Ctx) { ctx.GainLife(1, ctx.You()) })))
		g := mustNewMainPhaseWith(t, chooser, purge, mourner)
		for range 2 {
			engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
		}
		engine.PutOntoBattlefield(g, 0, "Mourner")
		mustCastWith(t, g, 0, "Purge", engine.CastChoices{})
		passAll(t, g)
		if want == "" {
			want = summary(g)
			passAll(t, g)
			if got := g.Life(0); got != 41 {
				t.Errorf("Life(0) = %d, want 41: two creatures died at once, one of them the Mourner", got)
			}
			continue
		}

		mustChoose(t, g, 1)

		if got := summary(g); got != want {
			t.Errorf("game that waited came to\n%s, want\n%s", got, want)
		}
	}
}

// TestClonesGoOnOnceTheGameHas checks that clones made in a choice and between acts go on as they were when the game they were made of has been kept again and has done other acts since, each on its own.
func TestClonesGoOnOnceTheGameHas(t *testing.T) {
	t.Parallel()

	for _, every := range []int{1, 2, 3, 8} {
		t.Run(strconv.Itoa(every), func(t *testing.T) {
			t.Parallel()

			g := newGamble(t, engine.Deferring{})
			engine.KeepEvery(g, every)
			passAll(t, g)
			play := func(g *engine.Game) string {
				for _, chosen := range [][]int{{4}, {1}, {0}, {0, 1}, {1}} {
					mustChoose(t, g, chosen...)
				}
				passAll(t, g)
				return summary(g)
			}
			inChoice, again := g.Clone(), g.Clone()
			want := play(g.Clone())

			play(g)
			between := g.Clone()
			passAll(t, g)
			wantBetween := summary(g)
			mustPassUntil(t, g, 2, model.StepUpkeep)

			if got := play(inChoice); got != want {
				t.Errorf("clone made in a choice came to\n%s, want\n%s", got, want)
			}
			passAll(t, between)
			if got := summary(between); got != wantBetween {
				t.Errorf("clone made between acts came to\n%s, want\n%s", got, wantBetween)
			}
			if got := play(again); got != want {
				t.Errorf("another clone made in the choice came to\n%s, want\n%s", got, want)
			}
		})
	}
}

// TestCloneActsOnItsOwn checks that what is done and chosen in a clone isn't done again in the game it was made of, nor the other way around.
func TestCloneActsOnItsOwn(t *testing.T) {
	t.Parallel()

	ask := func(name string) *model.OracleCard {
		return instant(name, model.Do(func(ctx model.Ctx) {
			ctx.GainLife(ctx.ChooseNumber(ctx.You(), model.Purpose{}, 0, 100), ctx.You())
			if name != "Nothing" && ctx.May(ctx.You(), model.Purpose{}) {
				ctx.GainLife(1000, ctx.You())
			}
		}))
	}
	g := mustNewMainPhaseWith(t, waiter{pick: func(v engine.PlayerView, c choices.Choice) []int {
		if len(c.Options) == 1 {
			return nil
		}
		return []int{map[string]int{"Nothing": 0, "One": 1, "Ten": 10}[v.Name(c.Object)]}
	}}, ask("Nothing"), ask("One"), ask("Ten"))
	hand := engine.PutInHand(g, 0, "Nothing", "Nothing", "Nothing", "One", "Ten")
	cast := func(g *engine.Game, id model.ObjectID) {
		if err := g.CastSpell(0, id, engine.CastChoices{}); err != nil {
			t.Fatalf("CastSpell() returned unexpected error: %v", err)
		}
	}
	for _, id := range hand[:3] {
		cast(g, id)
	}
	for range 3 {
		passAll(t, g)
	}
	engine.KeepEvery(g, 100) // so that the game and its clone do again the same acts first
	for range 2 {            // to the next main phase, to have an odd number of acts
		passAll(t, g)
	}

	clone := g.Clone()
	cast(g, hand[3])
	cast(clone, hand[4])
	passAll(t, g)
	passAll(t, clone)
	mustChoose(t, g, 0)
	mustChoose(t, clone, 0)

	if got, inClone := g.Life(0), clone.Life(0); got != 1041 || inClone != 1050 {
		t.Errorf("Life(0) = %d, in the clone %d, want 1041, 1050", got, inClone)
	}
	for name, test := range map[string]struct {
		g    *engine.Game
		want string
	}{"game": {g, "One"}, "clone": {clone, "Ten"}} {
		if got := names(test.g, test.g.Graveyard(0)); got[len(got)-1] != test.want {
			t.Errorf("%s: last spell that resolved = %q, want %q", name, got[len(got)-1], test.want)
		}
	}
}

// TestChooseSaysAnEffectIsntDeterministic checks that an effect that asks for something else as it is done again is told, rather than given what was chosen for another choice.
func TestChooseSaysAnEffectIsntDeterministic(t *testing.T) {
	t.Parallel()

	for name, ask := range map[string]func(ctx model.Ctx, times int){
		"another_choice": func(ctx model.Ctx, times int) {
			if times%2 == 0 {
				ctx.May(ctx.You(), model.Purpose{})
			}
			ctx.ChooseNumber(ctx.You(), model.Purpose{}, 0, times)
		},
		"no_choice": func(ctx model.Ctx, times int) {
			if times == 1 {
				ctx.May(ctx.You(), model.Purpose{})
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			times := 0
			cfg, decks := testConfig(t, instant("Fickle", model.Do(func(ctx model.Ctx) {
				times++
				ask(ctx, times)
			})))
			cfg.Chooser, cfg.Checks = engine.Deferring{}, engine.Checks{Cards: true, RecomputeEvery: 1, Report: testReport(t)}
			g, err := startGame(t, cfg, decks, engine.NewGameWithoutOpeningHands) // whose acts aren't done again ([engine.Checks.Replay])
			if err != nil {
				t.Fatalf("NewGame() returned unexpected error: %v", err)
			}
			mustPassUntil(t, g, 1, model.StepPrecombatMain)
			mustCastWith(t, g, 0, "Fickle", engine.CastChoices{})
			passAll(t, g)

			if err := g.Choose(g.WaitsOn().Player, []int{0}); !errors.Is(err, engine.ErrNotDeterministic) {
				t.Errorf("Choose() error = %v, want %v", err, engine.ErrNotDeterministic)
			}
			if _, ok := engine.Waiting(g); !ok {
				t.Error("Waiting() = false, want the choice that couldn't be made")
			}
		})
	}
}

// TestRule608_2d_GameWaitsForTheChoiceOfATriggeredAbility checks 608.2d: a game waits for the choice of a triggered ability as it resolves, and goes on from it, as does a clone made meanwhile.
func TestRule608_2d_GameWaitsForTheChoiceOfATriggeredAbility(t *testing.T) {
	t.Parallel()

	uprising := testCreature("Uprising", model.Whenever(model.Enters(model.A(model.ObjectFilter{})), model.Do(func(ctx model.Ctx) {
		ctx.Draw(1, ctx.You())
		if id, ok := ctx.Choose(ctx.You(), model.Purpose{}, ctx.Permanents(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)})); ok {
			ctx.Destroy(id)
		}
		ctx.GainLife(1, ctx.You())
	})))
	g := mustNewMainPhaseWith(t, engine.Deferring{}, uprising)
	source, giant := engine.PutOntoBattlefield(g, 0, "Uprising"), engine.PutOntoBattlefield(g, 0, "Hill Giant")
	if _, err := g.PlayLand(0, engine.PutInHand(g, 0, "Forest")[0]); err != nil {
		t.Fatalf("PlayLand() returned unexpected error: %v", err)
	}
	ability := g.Stack()[0]
	hand := len(g.Hand(0))
	passAll(t, g)
	if c, ok := engine.Waiting(g); !ok || c.Object != ability || c.Player != 0 {
		t.Fatalf("Waiting() = %+v, %t, want player 0's choice for the ability", c, ok)
	}
	clone := g.Clone()
	mustChoose(t, g, 1)
	mustChoose(t, clone, 0)

	for name, test := range map[string]struct {
		g          *engine.Game
		dead, left model.ObjectID
	}{"game": {g, giant, source}, "clone": {clone, source, giant}} {
		if controls(test.g, 0, test.dead) || !controls(test.g, 0, test.left) {
			t.Errorf("%s: Permanents(0) = %v, want %d destroyed, not %d", name, test.g.Permanents(0), test.dead, test.left)
		}
		if drawn, life := len(test.g.Hand(0))-hand, test.g.Life(0); drawn != 1 || life != 41 || len(test.g.Stack()) > 0 {
			t.Errorf("%s: drawn %d, Life(0) = %d, %d objects on the stack, want 1, 41, 0", name, drawn, life, len(test.g.Stack()))
		}
	}
}

// actOnWait has the player the game waits on pass, or declare nothing. It returns the error, so that a goroutine can call it.
func actOnWait(g *engine.Game) error {
	w := g.WaitsOn()
	switch w.Kind {
	case engine.WaitKindAttackers:
		return g.DeclareAttackers(w.Player, nil)
	case engine.WaitKindBlockers:
		return g.DeclareBlockers(w.Player, nil)
	case engine.WaitKindPriority, engine.WaitKindChoice: // a choice is refused
		return g.PassPriority(w.Player)
	}
	return nil
}

// TestClonesGoOnConcurrently checks that clones made in a choice, which share what the game kept, can go on in goroutines of their own, as the game does, to the same.
func TestClonesGoOnConcurrently(t *testing.T) {
	t.Parallel()

	g := newGamble(t, engine.Deferring{})
	passAll(t, g)
	games := []*engine.Game{g, g.Clone(), g.Clone(), g.Clone()}
	var came [4]string
	var all sync.WaitGroup
	for i, game := range games {
		all.Go(func() {
			for _, chosen := range [][]int{{4}, {1}, {0}, {0, 1}, {1}} {
				if err := game.Choose(game.WaitsOn().Player, chosen); err != nil {
					t.Errorf("Choose(%v) returned unexpected error: %v", chosen, err)
				}
			}
			for range 20 { // the game is kept again meanwhile
				for _, g := range []*engine.Game{game.Clone(), game} {
					if err := actOnWait(g); err != nil {
						t.Errorf("going on: %v", err)
					}
				}
			}
			came[i] = summary(game)
		})
	}
	all.Wait()

	for i, got := range came {
		if got != came[0] {
			t.Errorf("game %d came to\n%s, want\n%s", i, got, came[0])
		}
	}
}

// TestActsKeepWhatTheyWereGiven checks #112: the game keeps its own copy of the slices a player gives as they act, so that the caller can change them afterwards
// and the act is still done again as it was done, which the checks of the next act do (engine.Checks.Replay).
func TestActsKeepWhatTheyWereGiven(t *testing.T) {
	t.Parallel()

	for name, act := range map[string]func(t *testing.T, g *engine.Game){
		"CastSpell": func(t *testing.T, g *engine.Game) {
			t.Helper()

			targets := [][]model.Target{{model.TargetPlayer(1)}}
			mustCastWith(t, g, 0, "Stroke of Genius", engine.CastChoices{X: 1, Targets: targets}, model.ColorBlue, model.ColorBlue, model.ColorBlue, model.ColorBlue)
			targets[0][0] = model.TargetPlayer(0)
		},
		"ActivateAbility": func(t *testing.T, g *engine.Game) {
			t.Helper()

			breaker := engine.PutOntoBattlefield(g, 0, "Cryptbreaker")
			paid := engine.PutInHand(g, 0, "Grizzly Bears")
			engine.AddMana(g, 0, model.ColorBlack)
			engine.AddMana(g, 0, model.ColorBlack)
			if err := g.ActivateAbility(0, breaker, 0, engine.CastChoices{Paid: paid}); err != nil {
				t.Fatalf("ActivateAbility(0, Cryptbreaker) returned unexpected error: %v", err)
			}
			paid[0] = breaker
		},
		"Perform": func(t *testing.T, g *engine.Game) {
			t.Helper()

			rout := engine.PutInHand(g, 0, "Rout")[0]
			for range 7 {
				engine.AddMana(g, 0, model.ColorWhite)
			}
			actions := g.Actions(0)
			i := slices.IndexFunc(actions, func(a engine.Action) bool { return a.Object == rout && len(a.Optional) == 1 })
			if i < 0 {
				t.Fatalf("Actions(0) = %+v, want Rout cast with flash among them", actions)
			}
			if err := g.Perform(0, actions[i]); err != nil {
				t.Fatalf("Perform(0, Rout) returned unexpected error: %v", err)
			}
			actions[i].Optional[0] = 1
		},
		"DeclareAttackers": func(t *testing.T, g *engine.Game) {
			t.Helper()

			attacks := []model.Attack{{Attacker: engine.PutOntoBattlefield(g, 0, "Grizzly Bears"), Defender: 1}}
			passToDeclareAttackers(t, g)
			mustDeclareAttackers(t, g, attacks...)
			attacks[0] = model.Attack{}
		},
		"DeclareBlockers": func(t *testing.T, g *engine.Game) {
			t.Helper()

			attacker, blocker := engine.PutOntoBattlefield(g, 0, "Grizzly Bears"), engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
			passToDeclareAttackers(t, g)
			mustDeclareAttackers(t, g, model.Attack{Attacker: attacker, Defender: 1})
			passAll(t, g)
			blocks := []model.Block{{Blocker: blocker, Attacker: attacker}}
			mustDeclareBlockers(t, g, 1, blocks...)
			blocks[0] = model.Block{}
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustNewMainPhaseWith(t, nil)
			engine.KeepEvery(g, 20) // so that the game kept is older than the act whose slice is changed
			act(t, g)
			mustPass(t, g, 0)
		})
	}
}

// passToDeclareAttackers passes priority until the game waits for the attackers to be declared.
func passToDeclareAttackers(t *testing.T, g *engine.Game) {
	t.Helper()

	for range 3 {
		if _, ok := engine.DeclaringPlayer(g); ok {
			return
		}
		passAll(t, g)
	}
	t.Fatalf("Step() = %v, want the game waiting for attackers", g.Step())
}
