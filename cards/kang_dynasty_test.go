package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestKangDynastyDrawsAsTheGoadedCreaturesDealCombatDamageUntilItsControllersNextTurn checks "I, II — For each opponent, tap up to one target creature that player
// controls. Goad those creatures. Until your next turn, whenever any of those creatures deals combat damage to a player, draw a card." (603.7b, 611.2a): each time
// one does, through the turns of the opponents, and no more once its controller's next turn begins.
func TestKangDynastyDrawsAsTheGoadedCreaturesDealCombatDamageUntilItsControllersNextTurn(t *testing.T) {
	t.Parallel()

	s := engine.Start{Turn: 3, Step: model.StepPrecombatMain, Players: []engine.PlayerStart{
		{Life: 20, Hand: []string{"Kang Dynasty"}, Library: engine.NewLibrary("Island", "Island", "Island", "Island")},
		{Life: 20, Library: engine.NewLibrary("Island", "Island", "Island")},
		{Life: 20, Library: engine.NewLibrary("Island", "Island", "Island")},
	}}
	s.Battlefield = lands("Island", 4)
	for _, p := range []model.PlayerID{1, 2} {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Grizzly Bears", Owner: p, EnteredUnder: p})
	}
	g := mustGameChoosingAt(t, targetingOnTurn(3), s)
	first, second := g.Permanents(1)[0], g.Permanents(2)[0]
	mustCastAndResolve(t, g, "Kang Dynasty")

	for _, id := range []model.ObjectID{first, second} {
		if o := mustPermanent(t, g, id); !o.Tapped {
			t.Errorf("%s isn't tapped, want it tapped", o.Name)
		}
	}
	// Each opponent attacks the other, as goad has them.
	mustPassTo(t, g, 4, model.StepDeclareAttackers)
	if err := g.DeclareAttackers(1, []model.Attack{{Attacker: first, Defender: 0}}); err == nil {
		t.Error("DeclareAttackers() against the goading player returned no error, want one while another opponent can be attacked")
	}
	mustDeclareAttackersOf(t, g, 1, model.Attack{Attacker: first, Defender: 2})
	mustPassTo(t, g, 5, model.StepDeclareAttackers)
	if got := len(g.Hand(0)); got != 1 {
		t.Errorf("cards in hand after the first opponent's creature dealt combat damage = %d, want 1", got)
	}
	mustDeclareAttackersOf(t, g, 2, model.Attack{Attacker: second, Defender: 1})
	mustPassTo(t, g, 6, model.StepPrecombatMain)
	mustResolveStack(t, g)
	if got := len(g.Hand(0)); got != 3 {
		t.Errorf("cards in hand after both did and a draw step = %d, want 3", got)
	}
	mustPassTo(t, g, 7, model.StepDeclareAttackers)
	mustDeclareAttackersOf(t, g, 1, model.Attack{Attacker: first, Defender: 0})
	mustPassTo(t, g, 7, model.StepPostcombatMain)
	if got := len(g.Hand(0)); got != 3 {
		t.Errorf("cards in hand after a combat following your next turn began = %d, want 3", got)
	}
}

// TestKangDynastysSecondChapterGoadsAndWatchesAsItsFirstDoes checks "I, II": chapter II taps, goads and draws too.
func TestKangDynastysSecondChapterGoadsAndWatchesAsItsFirstDoes(t *testing.T) {
	t.Parallel()

	s := threePlayers(engine.Permanent{Card: "Kang Dynasty", Counters: model.CountersOf(model.CounterKindLore, 1)},
		engine.Permanent{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1})
	s.Step = model.StepDraw
	g := mustGameChoosingAt(t, allTargets{}, s)
	mustPassTo(t, g, 3, model.StepPrecombatMain)
	mustResolveStack(t, g)
	bears, before := g.Permanents(1)[0], len(g.Hand(0))

	if !mustPermanent(t, g, bears).Tapped {
		t.Error("the opponent's creature isn't tapped, want it tapped")
	}
	mustPassTo(t, g, 4, model.StepDeclareAttackers)
	mustDeclareAttackersOf(t, g, 1, model.Attack{Attacker: bears, Defender: 2})
	mustPassTo(t, g, 4, model.StepPostcombatMain)
	mustResolveStack(t, g)
	if got := len(g.Hand(0)) - before; got != 1 {
		t.Errorf("cards drawn as the goaded creature dealt combat damage = %d, want 1", got)
	}
}

// TestKangDynastyGrowsACreatureByTheCardsInHand checks "III — Target creature you control gets +1/+1 until end of turn for each card in your hand and can't be
// blocked this turn.": one of its controller's creatures, not another's, and until the turn ends.
func TestKangDynastyGrowsACreatureByTheCardsInHand(t *testing.T) {
	t.Parallel()

	start := mainPhase([]string{"Forest", "Forest"}, opponents("Grizzly Bears")...)
	start.Battlefield = append(start.Battlefield, engine.Permanent{Card: "Kang Dynasty", Counters: model.CountersOf(model.CounterKindLore, 2)},
		engine.Permanent{Card: "Grizzly Bears"})
	start.Step = model.StepDraw
	g := mustGameChoosingAt(t, allTargets{}, start)
	mustPassTo(t, g, 3, model.StepPrecombatMain)
	mustResolveStack(t, g)

	bears := g.Permanents(0)[0]
	if got := powerToughness(t, g, "Grizzly Bears"); got != [2]int{5, 5} {
		t.Errorf("Grizzly Bears with two cards in hand and the one drawn = %v, want 5/5", got)
	}
	mustPassTo(t, g, 3, model.StepBeginningOfCombat)
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 1})
	mustPassTo(t, g, 3, model.StepDeclareBlockers)

	if err := g.DeclareBlockers(1, []model.Block{{Blocker: g.Permanents(1)[0], Attacker: bears}}); err == nil {
		t.Errorf("DeclareBlockers() returned no error, want the creature unblockable")
	}
	mustPassTo(t, g, 4, model.StepPrecombatMain)
	if got := powerToughness(t, g, "Grizzly Bears"); got != [2]int{2, 2} {
		t.Errorf("Grizzly Bears on the next turn = %v, want 2/2", got)
	}
}

// targetingOnTurn chooses as many targets as may be during that turn and the fewest in the others, and as [engine.DefaultChooser] does otherwise.
type targetingOnTurn int

func (turn targetingOnTurn) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	switch {
	case c.Purpose.Action != model.ActionTarget:
		return engine.DefaultChooser{}.Choose(v, c)
	case v.Turn() != int(turn):
		return make([]int, 0, c.Least), true
	}
	return allTargets{}.Choose(v, c)
}
