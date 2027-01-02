package engine_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/google/go-cmp/cmp"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// attackStart is a start of the main phase of player 1, of three players, who controls two Grizzly Bears; each other player controls one.
func attackStart() engine.Start {
	bears := func(p model.PlayerID) engine.Permanent {
		return engine.Permanent{Card: "Grizzly Bears", Owner: p, EnteredUnder: p}
	}
	return engine.Start{
		Turn: 3, Active: 1, Step: model.StepPrecombatMain, Players: []engine.PlayerStart{{Life: 20}, {Life: 20}, {Life: 20}},
		Battlefield: []engine.Permanent{bears(1), bears(1), bears(0), bears(2)},
	}
}

func TestRule117_1_TheQuestionAsksThePlayerWithPriority(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, attackStart())

	if got, ok := g.Question(); !ok || !cmp.Equal(got, engine.Question{Kind: engine.QuestionKindPriority, Player: 1}) {
		t.Errorf("Question() = %+v, %t, want a question of kind priority asked of player 1", got, ok)
	}
	mustPass(t, g, 1)
	if got, ok := g.Question(); !ok || !cmp.Equal(got, engine.Question{Kind: engine.QuestionKindPriority, Player: 2}) {
		t.Errorf("Question() = %+v, %t, want a question of kind priority asked of player 2", got, ok)
	}
}

func TestRule508_1_TheQuestionAsksTheActivePlayerToDeclareAttackers(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, attackStart())
	mustReachDeclareAttackers(t, g)

	if got, ok := g.Question(); !ok || !cmp.Equal(got, engine.Question{Kind: engine.QuestionKindAttackers, Player: 1}) {
		t.Errorf("Question() = %+v, %t, want a question of kind attackers asked of player 1", got, ok)
	}
}

func TestRule802_4_TheQuestionAsksEachAttackedPlayerInTurnToDeclareBlockers(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, attackStart())
	mustReachDeclareAttackers(t, g)
	mine := g.Permanents(1)
	mustDeclareAttackers(t, g, model.Attack{Attacker: mine[0], Defender: 0}, model.Attack{Attacker: mine[1], Defender: 2})
	passAll(t, g)

	if got, ok := g.Question(); !ok || !cmp.Equal(got, engine.Question{Kind: engine.QuestionKindBlockers, Player: 2}) { // the first in APNAP order after player 1
		t.Errorf("Question() = %+v, %t, want a question of kind blockers asked of player 2", got, ok)
	}
	mustDeclareBlockers(t, g, 2)
	if got, ok := g.Question(); !ok || !cmp.Equal(got, engine.Question{Kind: engine.QuestionKindBlockers, Player: 0}) {
		t.Errorf("Question() = %+v, %t, want a question of kind blockers asked of player 0", got, ok)
	}
	mustDeclareBlockers(t, g, 0)
	if got, ok := g.Question(); !ok || !cmp.Equal(got, engine.Question{Kind: engine.QuestionKindPriority, Player: 1}) {
		t.Errorf("Question() = %+v, %t, want a question of kind priority asked of player 1", got, ok)
	}
}

// Player 0, who has priority as Mind Rot resolves, is asked nothing: player 1 is, to choose what they discard (701.9b).
func TestRule608_2d_TheQuestionOfAChoiceHidesPriority(t *testing.T) {
	t.Parallel()

	var asked []choices.Choice
	var during []engine.Question
	var clones []*engine.Game
	g := mustStartAt(t, engine.Config{Chooser: waiter{pick: func(v engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionDiscard {
			g := engine.Referee(v)
			q, _ := g.Question()
			asked, during, clones = append(asked, c), append(during, q), append(clones, g.Clone())
		}
		return nil // not at once: the game waits
	}}}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20}, {Life: 20, Hand: []string{"Forest", "Island", "Swamp"}}},
	})
	mustCastWith(t, g, 0, "Mind Rot", engine.CastChoices{Targets: oneEach(model.TargetPlayer(1))}, model.ColorBlack, model.ColorBlack, model.ColorBlack)
	passAll(t, g)
	if len(asked) != 1 {
		t.Fatalf("discards asked of the chooser = %d, want 1", len(asked))
	}
	if asked[0].Player != 1 || len(asked[0].Options) != 3 {
		t.Errorf("discard asked = %+v, want player 1's among three cards", asked[0])
	}

	want := engine.Question{Kind: engine.QuestionKindChoice, Player: 1, Choice: asked[0]}
	got, ok := g.Question()
	for _, c := range []struct {
		when string
		got  engine.Question
	}{
		{"as the game waits", got},
		{"while the choice is made", during[0]},
		{"of a clone made then", questionOf(clones[0])},
		{"of a clone made as the game waits", questionOf(g.Clone())},
	} {
		if !ok || !cmp.Equal(c.got, want) {
			t.Errorf("Question() %s = %+v, want %+v", c.when, c.got, want)
		}
	}
	mustChoose(t, g, 0, 1)
	if got, ok := g.Question(); !ok || !cmp.Equal(got, engine.Question{Kind: engine.QuestionKindPriority}) {
		t.Errorf("Question() = %+v, %t, want a question of priority asked of player 0", got, ok)
	}
}

// questionOf returns what the game waits on, the zero Question for none.
func questionOf(g *engine.Game) engine.Question {
	q, _ := g.Question()
	return q
}

// The cards Assimilate the Wounded's wording targets, one for each opponent, make a choice that holds the opponent of each option (601.2c).
func TestQuestionReturnsACopyOfTheChoice(t *testing.T) {
	t.Parallel()

	gather := instant("Gather the Fallen", model.On(model.UpToOneForEachOpponent(model.TargetCardIn(model.ZoneGraveyard, model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)})),
		func(model.Ctx, []model.ObjectID) {}))
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, gather), Chooser: engine.Declining{}}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Gather the Fallen"}}, {Life: 20, Graveyard: []string{"Grizzly Bears"}}, {Life: 20, Graveyard: []string{"Grizzly Bears"}}},
	})
	mustPerform(t, g, mustListed(t, g, engine.ActionKindCast, g.Hand(0)[0]))

	first := questionOf(g)
	if len(first.Choice.Options) != 2 || len(first.Choice.Opponents) != 2 {
		t.Fatalf("Question() = %+v, want a choice of two targets and their opponents", first)
	}
	want := first
	want.Choice.Options, want.Choice.Opponents = slices.Clone(first.Choice.Options), slices.Clone(first.Choice.Opponents)
	first.Choice.Options[0], first.Choice.Opponents[0] = choices.Option{}, 0

	if got := questionOf(g); !cmp.Equal(got, want) {
		t.Errorf("Question() = %+v once the caller changed what it returned, want %+v", got, want)
	}
}

func TestRule104_1_NoQuestionOnceTheGameIsOver(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, attackStart())
	mustConcede(t, g, 0)
	mustConcede(t, g, 1)

	if got, ok := g.Question(); ok {
		t.Errorf("Question() = %+v, true once the game is over, want none", got)
	}
}

// The spell has its controller win the game and then choose a permanent, a choice a game that has ended no longer asks.
func TestRule104_1_NoQuestionForAChoiceOfAGameThatHasEnded(t *testing.T) {
	t.Parallel()

	triumph := instant("Hollow Triumph", model.Do(func(ctx model.Ctx) {
		ctx.WinGame(ctx.You())
		ctx.Choose(ctx.You(), model.Purpose{Action: model.ActionPutCounters, Counter: model.CounterKindPlusOnePlusOne}, ctx.Permanents(model.ObjectFilter{}))
	}))
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, triumph), Chooser: engine.Declining{}}, attackStart())
	mustCastWith(t, g, 1, "Hollow Triumph", engine.CastChoices{})
	passAll(t, g)

	if !g.IsOver() {
		t.Fatal("IsOver() = false, want the game won")
	}
	if got, ok := g.Question(); ok {
		t.Errorf("Question() = %+v, true once the game is over, want none", got)
	}
	for name, err := range map[string]error{"Concede(0)": g.Concede(0), "Concede(1)": g.Concede(1)} {
		if !errors.Is(err, engine.ErrGameOver) {
			t.Errorf("%s error = %v, want %v", name, err, engine.ErrGameOver)
		}
	}
	if err := g.Choose(1, []int{0}); !errors.Is(err, engine.ErrNoChoice) {
		t.Errorf("Choose error = %v once the game is over, want %v", err, engine.ErrNoChoice)
	}
	if got := g.Stack(); len(got) != 0 {
		t.Errorf("Stack() = %v, want the spell resolved", got)
	}
}

// TestRule104_1_ACloneMadeInAChoiceOfAGameThatHasEndedTakesNone checks 104.1: the spell has its controller win the game and then choose a permanent,
// and a clone its [engine.Chooser] makes then is of a game that is over, which takes no choice, legal or not.
func TestRule104_1_ACloneMadeInAChoiceOfAGameThatHasEndedTakesNone(t *testing.T) {
	t.Parallel()

	triumph := instant("Hollow Triumph", model.Do(func(ctx model.Ctx) {
		ctx.WinGame(ctx.You())
		ctx.Choose(ctx.You(), model.Purpose{Action: model.ActionPutCounters, Counter: model.CounterKindPlusOnePlusOne}, ctx.Permanents(model.ObjectFilter{}))
	}))
	var clone *engine.Game
	var chooses model.PlayerID
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, triumph), Chooser: picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
		clone, chooses = engine.Referee(v).Clone(), c.Player
		return []int{0}
	}}}, attackStart())
	mustCastWith(t, g, 1, "Hollow Triumph", engine.CastChoices{})
	passAll(t, g)
	if clone == nil || !clone.IsOver() {
		t.Fatalf("clone made in the choice = %v, want one of a game that is over", clone)
	}
	stack := clone.Stack()

	for _, chosen := range [][]int{{0}, {99}} {
		if err := clone.Choose(chooses, chosen); !errors.Is(err, engine.ErrNoChoice) {
			t.Errorf("Choose(%d, %v) error = %v once the game is over, want %v", chooses, chosen, err, engine.ErrNoChoice)
		}
	}
	if got := clone.Stack(); !slices.Equal(got, stack) {
		t.Errorf("Stack() = %v, want it as it was, %v", got, stack)
	}
	if err := clone.Concede(0); !errors.Is(err, engine.ErrGameOver) {
		t.Errorf("Concede(0) error = %v once the game is over, want %v", err, engine.ErrGameOver)
	}
}
