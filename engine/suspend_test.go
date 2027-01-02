package engine_test

// Chronomantic Escape: "Until your next turn, creatures can't attack you. Exile Chronomantic Escape with three time counters on it.
// Suspend 3—{2}{W}"
// Void Winnower: "Your opponents can't cast spells with even mana values."
// Chromatic Orrery: "You may spend mana as though it were mana of any color. {T}: Add {C}{C}{C}{C}{C}."

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestRule702_62a_ACardWithSuspendIsExiledWithTimeCounters checks 702.62a, 116.2f, 117.3c: its owner pays {2}{W}, the card goes to exile with three time
// counters without using the stack, and they keep priority.
func TestRule702_62a_ACardWithSuspendIsExiledWithTimeCounters(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, suspendStart(model.StepPrecombatMain))

	if err := suspend(g, g.Hand(0)[0]); err != nil {
		t.Fatalf("suspend returned unexpected error: %v", err)
	}

	mustBeSuspended(t, g)
	if got := g.Stack(); len(got) != 0 {
		t.Errorf("Stack() = %v, want it empty", names(g, got))
	}
	if !slices.Contains(actionKinds(g.Actions(0)), engine.ActionKindPass) {
		t.Error("Actions(0) has no pass after suspending, want player 0 to keep priority")
	}
}

// TestRule702_62a_ASuspendedCardIsCastWhenItsLastTimeCounterIsRemoved checks 702.62a, 702.62b, 702.62d: a time counter is removed at each of its owner's
// upkeeps, not the opponent's, and removing the last casts it without its mana cost; here it exiles itself with three time counters again.
func TestRule702_62a_ASuspendedCardIsCastWhenItsLastTimeCounterIsRemoved(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, suspendStart(model.StepPrecombatMain))
	if err := suspend(g, g.Hand(0)[0]); err != nil {
		t.Fatalf("suspend returned unexpected error: %v", err)
	}
	card := g.Exile()[0]

	for _, upkeep := range []struct{ turn, counters int }{{4, 3}, {5, 2}, {6, 2}, {7, 1}} {
		mustPassUntil(t, g, upkeep.turn, model.StepUpkeep)
		mustResolveStack(t, g)
		if got := g.Counters(card, model.CounterKindTime); got != upkeep.counters {
			t.Fatalf("Counters(the card, time) in the upkeep of turn %d = %d, want %d", upkeep.turn, got, upkeep.counters)
		}
	}
	mustPassUntil(t, g, 9, model.StepUpkeep)
	mustResolveStack(t, g)

	if got := g.Exile(); len(got) != 1 || got[0] == card {
		t.Fatalf("Exile() = %v after the cast, want the Chronomantic Escape it became, not %d", got, card)
	}
	mustBeSuspended(t, g)
}

// TestRule702_62a_ADeclinedSuspendedCardStaysExiled checks 702.62a, 702.62b: a card not cast as its last counter is removed stays exiled, and is no longer
// suspended, so nothing triggers for it at the next upkeep.
func TestRule702_62a_ADeclinedSuspendedCardStaysExiled(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{Chooser: noCastChooser{}}, suspendStart(model.StepPrecombatMain))
	if err := suspend(g, g.Hand(0)[0]); err != nil {
		t.Fatalf("suspend returned unexpected error: %v", err)
	}
	card := g.Exile()[0]

	mustPassUntil(t, g, 9, model.StepUpkeep)
	mustResolveStack(t, g)
	mustPassUntil(t, g, 11, model.StepUpkeep)

	if got := g.Stack(); len(got) != 0 {
		t.Errorf("Stack() in the upkeep after = %v, want it empty", names(g, got))
	}
	if got := g.Exile(); !slices.Equal(got, []model.ObjectID{card}) || g.Counters(card, model.CounterKindTime) != 0 {
		t.Errorf("Exile() = %v with %d time counters, want the card with none", got, g.Counters(card, model.CounterKindTime))
	}
}

// TestRule702_62a_OnlyRemovingTheLastTimeCounterOffersTheCast checks 702.62a, 603.2: neither a removal from a card that has no time counter left
// nor that of its last counter of another kind triggers anything.
func TestRule702_62a_OnlyRemovingTheLastTimeCounterOffersTheCast(t *testing.T) {
	t.Parallel()

	for name, removal := range map[string]func(ctx model.Ctx){
		"of no time counter": func(ctx model.Ctx) { ctx.RemoveCounters(model.CounterKindTime, 1, ctx.Source()) },
		"of the last counter of another kind": func(ctx model.Ctx) {
			ctx.PutCounters(model.CounterKindCharge, 1, ctx.Source())
			ctx.RemoveCounters(model.CounterKindCharge, 1, ctx.Source())
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			removes := model.Whenever(model.BeginningOf(model.You(), model.StepUpkeep), model.Do(removal)).FunctioningIn(model.ZoneExile).Paragraph(1)
			card := model.Sorcery(model.CopiableValues{Name: "Delay", Oracle: "Suspend", Abilities: append(model.Suspend(1, model.ManaCost{}, 1), removes,
				model.SpellAbility{Effect: model.Do(func(model.Ctx) {})})})
			library := slices.Repeat([]string{"Island"}, 8)
			g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, card)}, engine.Start{Turn: 3, Step: model.StepPrecombatMain, Players: []engine.PlayerStart{
				{Life: 20, Exile: []string{"Delay"}, Library: engine.NewLibrary(library...)},
				{Life: 20, Library: engine.NewLibrary(library...)},
			}})

			mustPassUntil(t, g, 5, model.StepUpkeep)
			mustPass(t, g, 0)
			mustPass(t, g, 1)

			if got := g.Stack(); len(got) != 0 {
				t.Errorf("Stack() once the removal resolved = %v, want it empty", names(g, got))
			}
		})
	}
}

// TestRule702_62a_ASuspendedCardIsOfferedWhenItsOwnLastTimeCounterIsRemoved checks 702.62a: the last counter of another suspended card offers it nothing.
func TestRule702_62a_ASuspendedCardIsOfferedWhenItsOwnLastTimeCounterIsRemoved(t *testing.T) {
	t.Parallel()

	start := suspendStart(model.StepPrecombatMain)
	start.Players[0].Hand = []string{"Chronomantic Escape", "Chronomantic Escape"}
	g := mustStartAt(t, engine.Config{}, start)
	for _, turn := range []int{3, 5} {
		mustPassUntil(t, g, turn, model.StepPrecombatMain)
		if err := suspend(g, g.Hand(0)[0]); err != nil {
			t.Fatalf("suspend on turn %d returned unexpected error: %v", turn, err)
		}
	}

	mustPassUntil(t, g, 9, model.StepUpkeep)
	mustResolveStack(t, g)

	var counters []int
	for _, id := range g.Exile() {
		counters = append(counters, g.Counters(id, model.CounterKindTime))
	}
	slices.Sort(counters)
	if !slices.Equal(counters, []int{1, 3}) {
		t.Errorf("time counters of the cards in exile = %v, want the one cast with 3 and the other with 1", counters)
	}
}

// TestRule702_62c_ACardThatCouldNotBeginToBeCastCannotBeSuspended checks 702.62a, 702.62c: a sorcery can't be suspended where it couldn't be cast, by timing
// or by a prohibition, as Void Winnower's of even mana values.
func TestRule702_62c_ACardThatCouldNotBeginToBeCastCannotBeSuspended(t *testing.T) {
	t.Parallel()

	winnower := suspendStart(model.StepPrecombatMain)
	winnower.Battlefield = append(winnower.Battlefield, engine.Permanent{Card: "Void Winnower", Owner: 1, EnteredUnder: 1})
	for name, start := range map[string]engine.Start{"in an upkeep": suspendStart(model.StepUpkeep), "under Void Winnower": winnower} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustStartAt(t, engine.Config{}, start)

			if err := suspend(g, g.Hand(0)[0]); err == nil {
				t.Error("suspend returned no error")
			}
			if slices.Contains(actionKinds(g.Actions(0)), engine.ActionKindSuspend) {
				t.Error("Actions(0) lists suspending the card")
			}
			if len(g.Exile()) != 0 {
				t.Errorf("Exile() = %v, want it empty", names(g, g.Exile()))
			}
		})
	}
}

// TestRule116_2f_SuspendingAsksForPriority checks 116.2f: a player without priority is refused.
func TestRule116_2f_SuspendingAsksForPriority(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, suspendStart(model.StepPrecombatMain))
	card := g.Hand(0)[0]
	mustPass(t, g, 0)

	if err := suspend(g, card); !errors.Is(err, engine.ErrNoPriority) {
		t.Fatalf("suspend returned %v, want %v", err, engine.ErrNoPriority)
	}
	if got := g.Exile(); len(got) != 0 {
		t.Errorf("Exile() = %v, want it empty", names(g, got))
	}
}

// TestRule116_2f_SuspendingAsksForACardInHandWithSuspendAndItsCost checks 116.2f, 702.62a: each is refused, and nothing is paid or exiled.
func TestRule116_2f_SuspendingAsksForACardInHandWithSuspendAndItsCost(t *testing.T) {
	t.Parallel()

	poor := suspendStart(model.StepPrecombatMain)
	poor.Battlefield = poor.Battlefield[:2]
	exiled := suspendStart(model.StepPrecombatMain)
	exiled.Players[0].Exile = []string{"Chronomantic Escape"}
	escape := func(g *engine.Game) model.ObjectID { return g.Hand(0)[0] }
	for name, try := range map[string]struct {
		start engine.Start
		card  func(g *engine.Game) model.ObjectID
		want  error
	}{
		"a card without suspend": {suspendStart(model.StepPrecombatMain), func(g *engine.Game) model.ObjectID { return g.Hand(0)[1] }, engine.ErrNoSuspend},
		"a permanent":            {suspendStart(model.StepPrecombatMain), func(g *engine.Game) model.ObjectID { return g.Permanents(0)[0] }, engine.ErrNoSuspend},
		"a card in exile":        {exiled, func(g *engine.Game) model.ObjectID { return g.Exile()[0] }, engine.ErrNoSuspend},
		"without its cost":       {poor, escape, engine.ErrNotEnoughMana},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			asked := picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
				t.Errorf("Choose(%v) was asked, want the refusal before any choice (601.2g-h)", c.Purpose)
				return nil
			}}
			g := mustStartAt(t, engine.Config{Chooser: asked}, try.start)
			card, before := try.card(g), g.Exile()

			if err := suspend(g, card); !errors.Is(err, try.want) {
				t.Fatalf("suspend returned %v, want %v", err, try.want)
			}
			if got := g.Exile(); !slices.Equal(got, before) {
				t.Errorf("Exile() = %v, want %v", names(g, got), names(g, before))
			}
			for _, id := range g.Permanents(0) {
				if tapped, _ := g.IsTapped(id); tapped {
					t.Errorf("IsTapped(%s) = true, want nothing paid", g.Name(id))
				}
			}
		})
	}
}

// TestRule609_4b_ASuspendCostIsPaidWithManaSpentAsThoughItWereOfAnyColor checks 609.4b, 702.62a: under Chromatic Orrery, three Islands pay {2}{W}.
func TestRule609_4b_ASuspendCostIsPaidWithManaSpentAsThoughItWereOfAnyColor(t *testing.T) {
	t.Parallel()

	start := suspendStart(model.StepPrecombatMain)
	start.Battlefield = []engine.Permanent{{Card: "Chromatic Orrery"}, {Card: "Island"}, {Card: "Island"}, {Card: "Island"}}
	g := mustStartAt(t, engine.Config{}, start)
	if act := mustSuspendAction(t, g); !act.Payable {
		t.Errorf("Actions(0) lists %+v, want it payable", act)
	}

	if err := suspend(g, g.Hand(0)[0]); err != nil {
		t.Fatalf("suspend returned unexpected error: %v", err)
	}

	mustBeSuspended(t, g)
}

// TestRule117_3c_APlayerWhoSuspendsACardReceivesPriorityAndThePassesBeforeItCountNoLonger checks 117.3c, 117.4: after the opponent acted and passed, one more pass doesn't end the step.
func TestRule117_3c_APlayerWhoSuspendsACardReceivesPriorityAndThePassesBeforeItCountNoLonger(t *testing.T) {
	t.Parallel()

	start := suspendStart(model.StepPrecombatMain)
	start.Battlefield = append(start.Battlefield, engine.Permanent{Card: "Plains", Owner: 1, EnteredUnder: 1})
	g := mustStartAt(t, engine.Config{}, start)
	mustPass(t, g, 0)
	if err := g.TapForMana(1, g.Permanents(1)[0], engine.ManaChoice{}); err != nil {
		t.Fatalf("TapForMana(1) = %v, want nil", err)
	}
	mustPass(t, g, 1)
	if err := suspend(g, g.Hand(0)[0]); err != nil {
		t.Fatalf("suspend = %v, want nil", err)
	}
	mustPass(t, g, 0)

	if p, ok := engine.PriorityPlayer(g); !ok || p != 1 || g.Step() != model.StepPrecombatMain {
		t.Errorf("PriorityPlayer() = %d, %t in %v, want player 1 in the precombat main phase", p, ok, g.Step())
	}
}

// TestRule116_2f_ACostThatCannotBePaidIsRefusedBeforeAnyChoice checks 601.2g-h for a suspend cost: its hybrid symbol isn't announced.
func TestRule116_2f_ACostThatCannotBePaidIsRefusedBeforeAnyChoice(t *testing.T) {
	t.Parallel()

	hybrid := model.ManaCost{Hybrid: model.HybridMana{model.HybridSymbolWU: 1}}
	card := model.Sorcery(model.CopiableValues{Name: "Delay", Oracle: "Suspend", Abilities: append(model.Suspend(1, hybrid, 1), model.SpellAbility{Effect: model.Do(func(model.Ctx) {})})})
	asked := picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		t.Errorf("Choose(%v) was asked, want none", c.Purpose)
		return nil
	}}
	library := slices.Repeat([]string{"Island"}, 8)
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, card), Chooser: asked}, engine.Start{Turn: 3, Step: model.StepPrecombatMain, Players: []engine.PlayerStart{
		{Life: 20, Hand: []string{"Delay"}, Library: engine.NewLibrary(library...)},
		{Life: 20, Library: engine.NewLibrary(library...)},
	}})

	if err := suspend(g, g.Hand(0)[0]); err == nil {
		t.Error("suspend = nil, want the unpaid cost refused")
	}
}

// TestRule116_2f_ActionsListsSuspendingAndPerformDoesIt checks 116.2f: the option is listed, unpayable or not, and performing it suspends the card.
func TestRule116_2f_ActionsListsSuspendingAndPerformDoesIt(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, suspendStart(model.StepPrecombatMain))
	act := mustSuspendAction(t, g)
	if !act.Payable || act.Object != g.Hand(0)[0] {
		t.Fatalf("Actions(0) lists %+v, want suspending Chronomantic Escape, payable", act)
	}

	if err := g.Perform(0, act); err != nil {
		t.Fatalf("Perform(0, %+v) returned unexpected error: %v", act, err)
	}

	mustBeSuspended(t, g)

	poor := suspendStart(model.StepPrecombatMain)
	poor.Battlefield = poor.Battlefield[:2]
	if act := mustSuspendAction(t, mustStartAt(t, engine.Config{}, poor)); act.Payable {
		t.Errorf("Actions(0) lists %+v with two lands, want it unpayable", act)
	}
}

// suspendStart is player 0's turn 3 at the step, with Chronomantic Escape and Grizzly Bears in hand and three Plains.
func suspendStart(step model.Step) engine.Start {
	library := slices.Repeat([]string{"Island"}, 8)
	s := engine.Start{Turn: 3, Step: step, Players: []engine.PlayerStart{
		{Life: 20, Hand: []string{"Chronomantic Escape", "Grizzly Bears"}, Library: engine.NewLibrary(library...)},
		{Life: 20, Library: engine.NewLibrary(library...)},
	}}
	for range 3 {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Plains"})
	}
	return s
}

// mustBeSuspended fails unless the one card in exile is Chronomantic Escape with three time counters.
func mustBeSuspended(t *testing.T, g *engine.Game) {
	t.Helper()

	exiled := g.Exile()
	if got := names(g, exiled); !slices.Equal(got, []string{"Chronomantic Escape"}) {
		t.Fatalf("Exile() = %q, want Chronomantic Escape", got)
	}
	if got := g.Counters(exiled[0], model.CounterKindTime); got != 3 {
		t.Fatalf("Counters(the card, time) = %d, want 3", got)
	}
}

// mustSuspendAction returns the one option to suspend of player 0.
func mustSuspendAction(t *testing.T, g *engine.Game) engine.Action {
	t.Helper()

	actions := g.Actions(0)
	i := slices.Index(actionKinds(actions), engine.ActionKindSuspend)
	if i < 0 {
		t.Fatalf("Actions(0) = %+v, want one that suspends", actions)
	}
	return actions[i]
}

// actionKinds returns the kind of each action.
func actionKinds(actions []engine.Action) []engine.ActionKind {
	kinds := make([]engine.ActionKind, len(actions))
	for i, a := range actions {
		kinds[i] = a.Kind
	}
	return kinds
}

// suspend has player 0 suspend the card, as [engine.Game.Perform] does it.
func suspend(g *engine.Game, id model.ObjectID) error {
	return g.Perform(0, engine.Action{Kind: engine.ActionKindSuspend, Object: id})
}
