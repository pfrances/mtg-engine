package engine_test

// What an observer of a game is told (#245, docs/adr/0003-events-told-per-act.md).

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// observed records what a game tells its observer, one telling for each act that had something happen.
type observed struct {
	tellings [][]engine.Observed
}

func (o *observed) Observe(_ *engine.Game, happened []engine.Observed) {
	o.tellings = append(o.tellings, slices.Clone(happened))
}

// events returns the events told, in order.
func (o *observed) events() []model.Event { return slices.Concat(o.acts()...) }

// acts returns the events of each telling.
func (o *observed) acts() [][]model.Event {
	acts := make([][]model.Event, len(o.tellings))
	for i, told := range o.tellings {
		for _, e := range told {
			acts[i] = append(acts[i], e.Event)
		}
	}
	return acts
}

// strikeStart is player 0's main phase of turn 3, with Lightning Strike in hand and two Mountains, player 1 having 20 life.
func strikeStart() engine.Start {
	s := startInMainPhase(engine.Permanent{Card: "Mountain"}, engine.Permanent{Card: "Mountain"})
	s.Players[0].Hand = []string{lightningStrike}
	return s
}

// observedStrike starts [strikeStart] with the observer.
func observedStrike(t *testing.T, cfg engine.Config) *engine.Game {
	t.Helper()

	cfg.Catalog = mustCatalog(t, lightningStrikeCard())
	return mustStartAt(t, cfg, strikeStart())
}

func castStrike(t *testing.T, g *engine.Game) {
	t.Helper()

	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: oneEach(model.Target{Player: 1})}); err != nil {
		t.Fatalf("CastSpell(%s) returned unexpected error: %v", lightningStrike, err)
	}
}

func TestObserverIsToldWhatHappensInEachActInOrder(t *testing.T) {
	t.Parallel()

	o := &observed{}
	g := observedStrike(t, engine.Config{Observer: o})

	castStrike(t, g)

	want := [][]model.Event{
		{model.StepBegan{Step: model.StepPrecombatMain, Active: 0}},
		{
			model.Tapped{Object: 1, First: true},
			model.TappedForMana{Permanent: 1, Player: 0},
			model.Tapped{Object: 2, First: true},
			model.TappedForMana{Permanent: 2, Player: 0},
			model.LeftZone{Object: 5, Became: 8, From: model.ZoneHand, To: model.ZoneStack},
			model.EnteredZone{Object: 8, Was: 5, From: model.ZoneHand, To: model.ZoneStack},
			model.ManaSpent{Player: 0, Object: 8, Mana: model.Mana{model.ColorRed: 2}},
			model.SpellCast{Spell: 8},
		},
	}
	if got := o.acts(); !reflect.DeepEqual(got, want) {
		t.Errorf("observer was told %#v, want %#v", got, want)
	}
	for _, told := range o.tellings {
		for _, e := range told {
			if e.Turn != 3 {
				t.Errorf("event %#v told of turn %d, want 3", e.Event, e.Turn)
			}
		}
	}
}

// TestRule603_2c_EventsThatHappenAtOnceAreToldAsOneBatch checks 603.2c: Rout destroys the two Grizzly Bears at once, and then goes to the graveyard.
func TestRule603_2c_EventsThatHappenAtOnceAreToldAsOneBatch(t *testing.T) {
	t.Parallel()

	o := &observed{}
	g := mustStartAt(t, engine.Config{Observer: o}, startAt(model.StepPrecombatMain,
		engine.Permanent{Card: "Grizzly Bears"}, permanentOfPlayer(1, "Grizzly Bears")))
	engine.PutInHand(g, 0, "Rout")

	mustCastWith(t, g, 0, "Rout", engine.CastChoices{}, model.ColorWhite, model.ColorWhite, model.ColorColorless, model.ColorColorless, model.ColorColorless)
	resolveStack(t, g)

	var died, resolved []int
	for _, e := range o.tellings[len(o.tellings)-1] {
		if left, ok := e.Event.(model.LeftZone); ok && left.From == model.ZoneBattlefield {
			died = append(died, e.Batch)
		} else if ok && left.From == model.ZoneStack {
			resolved = append(resolved, e.Batch)
		}
	}
	if len(died) != 2 || died[0] != died[1] {
		t.Fatalf("the Bears left the battlefield in batches %v, want the same one twice", died)
	}
	if len(resolved) != 1 || resolved[0] <= died[0] {
		t.Errorf("Rout left the stack in batches %v, want one after the Bears' %d", resolved, died[0])
	}
}

// TestRule800_4a_APlayersLossIsToldBeforeWhatTheyOwnLeaves checks 603.10f, 800.4a: player 1, dealt 3 damage at 3 life, loses, and their Forest leaves the game after.
func TestRule800_4a_APlayersLossIsToldBeforeWhatTheyOwnLeaves(t *testing.T) {
	t.Parallel()

	o := &observed{}
	s := strikeStart()
	s.Players[1].Life, s.Players[1].Hand = 3, []string{"Forest"}
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, lightningStrikeCard()), Observer: o}, s)
	forest := g.Hand(1)[0]
	castStrike(t, g)

	resolveStack(t, g)

	events := o.events()
	lost := slices.Index(events, model.Event(model.PlayerLost{Player: 1}))
	left := slices.IndexFunc(events, func(e model.Event) bool { l, ok := e.(model.LeftZone); return ok && l.Object == forest })
	if lost < 0 || left < lost {
		t.Errorf("PlayerLost told at %d and the Forest's departure at %d, want both, the loss first", lost, left)
	}
}

func TestObserverIsToldNothingOfARefusedAct(t *testing.T) {
	t.Parallel()

	o := &observed{}
	g := observedStrike(t, engine.Config{Observer: o})
	told := len(o.tellings)

	err := g.CastSpell(1, g.Hand(0)[0], engine.CastChoices{})

	if err == nil {
		t.Fatal("CastSpell by a player without priority returned no error")
	}
	if got := o.tellings[told:]; len(got) != 0 {
		t.Errorf("observer was told %v of a refused act", got)
	}
}

// TestObserverIsToldOnceOfAnActThatWaitedForAChoice checks that the act done again from the game kept, as each choice is made, is told once, when it is done.
func TestObserverIsToldOnceOfAnActThatWaitedForAChoice(t *testing.T) {
	t.Parallel()

	atOnce, waited := &observed{}, &observed{}
	castStrike(t, observedStrike(t, engine.Config{Observer: atOnce}))
	g := observedStrike(t, engine.Config{Observer: waited, Chooser: engine.Declining{}})

	castStrike(t, g)
	for w, _ := g.WaitsOn(); w.Kind == engine.WaitKindChoice; w, _ = g.WaitsOn() {
		if got := len(waited.tellings); got != 1 {
			t.Fatalf("observer was told %d times while the game waits, want only of the start", got)
		}
		mustChoose(t, g, 0)
	}

	if got, want := waited.tellings, atOnce.tellings; !reflect.DeepEqual(got, want) {
		t.Errorf("observer was told %v, want %v", got, want)
	}
}

func TestObserverIsToldInAGameThatCantBeReplayed(t *testing.T) {
	t.Parallel()

	replayed, unreplayable := &observed{}, &observed{}
	castStrike(t, observedStrike(t, engine.Config{Observer: replayed}))

	castStrike(t, observedStrike(t, engine.Config{Observer: unreplayable, Unreplayable: true}))

	if got, want := unreplayable.tellings, replayed.tellings; !reflect.DeepEqual(got, want) {
		t.Errorf("observer was told %v, want %v", got, want)
	}
}

// TestRule104_1_TheObserverIsToldOfTheActThatEndsTheGame checks 104.1: the spell has its controller win the game and then choose a permanent. The game, over at once, waits for no choice,
// so that the act is done and told, the spell's departure from the stack included.
func TestRule104_1_TheObserverIsToldOfTheActThatEndsTheGame(t *testing.T) {
	t.Parallel()

	triumph := instant("Hollow Triumph", model.Do(func(ctx model.Ctx) {
		ctx.WinGame(ctx.You())
		ctx.Choose(ctx.You(), model.Purpose{Action: model.ActionPutCounters, Counter: model.CounterKindPlusOnePlusOne}, ctx.Permanents(model.ObjectFilter{}))
	}))
	o := &observed{}
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, triumph), Observer: o, Chooser: engine.Declining{}}, attackStart())

	mustCastWith(t, g, 1, "Hollow Triumph", engine.CastChoices{})
	passAll(t, g)

	resolved := slices.ContainsFunc(o.events(), func(e model.Event) bool { left, ok := e.(model.LeftZone); return ok && left.From == model.ZoneStack })
	if !g.IsOver() || !resolved {
		t.Errorf("IsOver() = %t, observer told of the spell leaving the stack = %t, want both", g.IsOver(), resolved)
	}
}

// TestRule104_1_AnActFromTheObserverOnceTheGameIsOverIsToldSo checks 104.1: the game ends as the spell that has its controller win it resolves, and an act from the observer told of that gets [engine.ErrGameOver].
func TestRule104_1_AnActFromTheObserverOnceTheGameIsOverIsToldSo(t *testing.T) {
	t.Parallel()

	triumph := instant("Hollow Triumph", model.Do(func(ctx model.Ctx) { ctx.WinGame(ctx.You()) }))
	var refused []error
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, triumph), Observer: observing(func(g *engine.Game) {
		if g.IsOver() {
			refused = append(refused, g.Concede(0))
		}
	})}, attackStart())

	mustCastWith(t, g, 1, "Hollow Triumph", engine.CastChoices{})
	passAll(t, g)

	if len(refused) != 1 || !errors.Is(refused[0], engine.ErrGameOver) {
		t.Errorf("Concede(0) from inside Observe, the game over, = %v, want %v once", refused, engine.ErrGameOver)
	}
}

func TestObserverIsToldNothingOfAClone(t *testing.T) {
	t.Parallel()

	o := &observed{}
	g := observedStrike(t, engine.Config{Observer: o})
	told := len(o.tellings)

	castStrike(t, g.Clone())

	if got := o.tellings[told:]; len(got) != 0 {
		t.Errorf("observer was told %v of what a clone did", got)
	}
}

// TestObserverIsToldOfTheOpeningHands checks that the first act, which [engine.NewGame] does before the caller holds the game, is told.
func TestObserverIsToldOfTheOpeningHands(t *testing.T) {
	t.Parallel()

	o := &observed{}
	deck := engine.Deck{Library: slices.Repeat([]string{"Forest"}, 20)}

	mustNewGameWithOpeningHands(t, engine.Config{Format: model.FormatNoCommander, Observer: o}, []engine.Deck{deck, deck})

	drawn := 0
	for _, e := range o.events() {
		if _, ok := e.(model.Drawn); ok {
			drawn++
		}
	}
	if drawn != 14 {
		t.Errorf("observer was told of %d draws, want the 14 of two opening hands", drawn)
	}
}

// observing calls its function as it is told of an act.
type observing func(g *engine.Game)

func (f observing) Observe(g *engine.Game, _ []engine.Observed) { f(g) }

// TestObserverCannotAct checks that the game is read, not played, from inside Observe, and that an observer that panics leaves it playable.
func TestObserverCannotAct(t *testing.T) {
	t.Parallel()

	var fail, panics bool
	var refused error
	g := observedStrike(t, engine.Config{Observer: observing(func(g *engine.Game) {
		if panics {
			panic("observer") //nolint:forbidigo // an observer that panics is what the test is about
		}
		if fail {
			refused = g.CastSpell(0, 0, engine.CastChoices{})
		}
	})})

	fail = true
	castStrike(t, g)
	if !errors.Is(refused, engine.ErrActUnderWay) {
		t.Errorf("CastSpell from inside Observe = %v, want %v", refused, engine.ErrActUnderWay)
	}

	fail, panics = false, true
	func() {
		defer func() { _ = recover() }()
		mustPass(t, g, 0)
	}()
	panics = false
	if err := g.CastSpell(0, 0, engine.CastChoices{}); errors.Is(err, engine.ErrActUnderWay) {
		t.Errorf("CastSpell after a panic of the observer = %v, want the game still playable", err)
	}
}

// tapsOf returns the events about the tapping and untapping of the permanent.
func tapsOf(events []model.Event, id model.ObjectID) []model.Event {
	var taps []model.Event
	for _, e := range events {
		tapped, isTapped := e.(model.Tapped)
		untapped, isUntapped := e.(model.Untapped)
		forMana, isForMana := e.(model.TappedForMana)
		if isTapped && tapped.Object == id || isUntapped && untapped.Object == id || isForMana && forMana.Permanent == id {
			taps = append(taps, e)
		}
	}
	return taps
}

// TestRule734_1_TheObserverIsNotToldOfAReversedManaAbility checks 734.1: as the madness ability resolves, player 0 taps their Forest to cast Arrogant Wurm, which costs {2}{G},
// then stops. The cast is reversed, and the Forest with it, in an act that stands.
func TestRule734_1_TheObserverIsNotToldOfAReversedManaAbility(t *testing.T) {
	t.Parallel()

	activated := 0
	chooser := picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionActivateMana || v.Name(c.Object) != "Arrogant Wurm" {
			return nil
		}
		activated++
		if activated > 1 {
			return []int{}
		}
		return []int{slices.IndexFunc(c.Options, func(o choices.Option) bool { return v.Name(o.Object) == "Forest" })}
	}}
	s := madnessStart("Arrogant Wurm", "Island")
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Forest"})
	o := &observed{}
	g := mustStartAt(t, engine.Config{Chooser: chooser, Observer: o}, s)
	forest := model.ObjectID(len(s.Battlefield))

	mustDiscardToMindRot(t, g)

	if activated == 0 {
		t.Fatal("player 0 was never asked for mana for Arrogant Wurm")
	}
	if got := tapsOf(o.events(), forest); len(got) != 0 {
		t.Errorf("observer was told %#v of the Forest, whose tapping was reversed", got)
	}
}

// TestRule734_1_TheObserverIsNotToldOfAReversedDeclarationOfAttackers checks 734.1: Fallowsage attacks into Propaganda, player 0 sacrifices their Treasure for mana,
// which can't be reversed, then stops. The sacrifice happened; Fallowsage never became tapped.
func TestRule734_1_TheObserverIsNotToldOfAReversedDeclarationOfAttackers(t *testing.T) {
	t.Parallel()

	activated := false
	chooser := picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionActivateMana {
			return nil
		}
		if activated {
			return []int{}
		}
		activated = true
		return []int{slices.IndexFunc(c.Options, func(o choices.Option) bool { return v.Name(o.Object) == treasureName })}
	}}
	o := &observed{}
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, fallowsage()), Chooser: chooser, Observer: o},
		startAt(model.StepPrecombatMain, engine.Permanent{Card: "Fallowsage"}, permanentOfPlayer(1, "Propaganda"), engine.Permanent{Card: "Forest"}))
	engine.PutTokenOntoBattlefield(g, 0, model.TreasureToken())
	mustReachDeclareAttackers(t, g)
	const fallowsageID = model.ObjectID(1)

	err := g.DeclareAttackers(0, []model.Attack{{Attacker: fallowsageID, Defender: 1}})

	if !errors.Is(err, engine.ErrNotReversed) {
		t.Fatalf("DeclareAttackers error = %v, want %v", err, engine.ErrNotReversed)
	}
	declaration := o.tellings[len(o.tellings)-1]
	sacrificed := slices.ContainsFunc(declaration, func(e engine.Observed) bool { _, ok := e.Event.(model.Sacrificed); return ok })
	if !sacrificed {
		t.Errorf("observer was told %v, want the Treasure's sacrifice", declaration)
	}
	if got := tapsOf(o.events(), fallowsageID); len(got) != 0 {
		t.Errorf("observer was told %#v of Fallowsage, whose tapping was reversed", got)
	}
}
