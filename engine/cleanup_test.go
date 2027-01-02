package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// activePlayer is the player whose turn it is in the games of this file, and so who discards in the cleanup step: never player 0.
const activePlayer = model.PlayerID(1)

// discardRecorder is a chooser that picks the cards its function returns for a discard, records every discard it is asked, and chooses everything else as DefaultChooser does.
type discardRecorder struct {
	asked  *[]choices.Choice
	pick   func(v engine.PlayerView, c choices.Choice) []int // nil for DefaultChooser's
	during func(g *engine.Game)                              // what the test looks at in the game as a discard is asked
}

func (d discardRecorder) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action != model.ActionDiscard {
		return engine.DefaultChooser{}.Choose(v, c)
	}
	*d.asked = append(*d.asked, c)
	if d.during != nil {
		d.during(engine.Referee(v))
	}
	if d.pick == nil {
		return engine.DefaultChooser{}.Choose(v, c)
	}
	return d.pick(v, c), true
}

// cleanupGame is a two-player game at the precombat main phase of player 1's first turn (turn 2), in which the players hold n[0] and n[1] cards, of
// Plains, Island, Swamp, Mountain and Forest in turn.
func cleanupGame(t *testing.T, chooser engine.Chooser, n [2]int) *engine.Game {
	t.Helper()

	cfg, decks := testConfig(t)
	cfg.Chooser = chooser
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	fillHand(g, 0, n[0])
	fillHand(g, activePlayer, n[1])
	return g
}

// endTurn plays on to the beginning of the next turn's upkeep, through the cleanup step.
func endTurn(t *testing.T, g *engine.Game) {
	t.Helper()

	mustPassUntil(t, g, 3, model.StepUpkeep)
}

// TestRule514_1_TheActivePlayerDiscardsDownToSevenChoosingTheCards checks 514.1, 402.2, 701.9a, 701.9b: at the cleanup step, the active player with nine cards in hand chooses two
// of them to discard, which are put into their graveyard; only they are asked.
func TestRule514_1_TheActivePlayerDiscardsDownToSevenChoosingTheCards(t *testing.T) {
	t.Parallel()

	var asked []choices.Choice
	var hand []model.ObjectID
	g := cleanupGame(t, discardRecorder{asked: &asked, pick: func(_ engine.PlayerView, c choices.Choice) []int {
		return indexes(c, hand[2], hand[5])
	}}, [2]int{3, 9})
	hand = g.Hand(activePlayer)
	chosen := names(g, []model.ObjectID{hand[2], hand[5]})
	if len(hand) != 9 || chosen[0] == chosen[1] {
		t.Fatalf("Hand(1) = %q, want 9 cards, the third and the sixth of different names", names(g, hand))
	}
	endTurn(t, g)

	if len(asked) != 1 {
		t.Fatalf("%d discards were asked, want 1", len(asked))
	}
	if c := asked[0]; c.Player != activePlayer || c.Least != 2 || c.Most != 2 || !slices.Equal(c.Options, objectOptions(hand)) {
		t.Errorf("the discard asked was %+v, want player 1 choosing 2 of their 9 cards", c)
	}
	if got := names(g, g.Graveyard(activePlayer)); !slices.Equal(got, chosen) {
		t.Errorf("Graveyard(1) = %q, want %q, the cards chosen", got, chosen)
	}
	wantHand := slices.DeleteFunc(slices.Clone(hand), func(id model.ObjectID) bool { return id == hand[2] || id == hand[5] })
	if got := g.Hand(activePlayer); !slices.Equal(got, wantHand) {
		t.Errorf("Hand(1) = %v, want %v", got, wantHand)
	}
}

// TestRule514_1_NoDiscardWithSevenCardsOrWhenNotTheActivePlayer checks 514.1, 402.2: a hand of exactly seven cards isn't discarded from and no choice is asked,
// and the player who isn't the active player keeps all of their cards, however many they hold.
func TestRule514_1_NoDiscardWithSevenCardsOrWhenNotTheActivePlayer(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		cards [2]int
	}{
		{name: "exactly_seven", cards: [2]int{3, 7}},
		{name: "fewer", cards: [2]int{3, 2}},
		{name: "the_other_player_holds_nine", cards: [2]int{9, 7}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var asked []choices.Choice
			g := cleanupGame(t, discardRecorder{asked: &asked}, tc.cards)
			endTurn(t, g)

			if len(asked) != 0 {
				t.Errorf("%d discards were asked, want none", len(asked))
			}
			for p, n := range tc.cards {
				if got := len(g.Hand(model.PlayerID(p))); got != n {
					t.Errorf("Hand(%d) holds %d cards, want %d", p, got, n)
				}
				if got := g.Graveyard(model.PlayerID(p)); len(got) != 0 {
					t.Errorf("Graveyard(%d) = %v, want none", p, got)
				}
			}
		})
	}
}

// TestRule514_1_TheNextActivePlayerDiscardsAtTheirOwnCleanupStep checks 514.1: the player with nine cards who wasn't the active player discards on their own turn, and is the one asked.
func TestRule514_1_TheNextActivePlayerDiscardsAtTheirOwnCleanupStep(t *testing.T) {
	t.Parallel()

	var asked []choices.Choice
	g := cleanupGame(t, discardRecorder{asked: &asked}, [2]int{9, 7})
	endTurn(t, g)
	mustPassUntil(t, g, 4, model.StepUpkeep)

	// player 0 drew for their turn, so held ten cards
	if len(asked) != 1 || asked[0].Player != 0 || asked[0].Least != 3 {
		t.Fatalf("the discards asked were %+v, want one, of player 0, of 3 cards", asked)
	}
	if got := len(g.Graveyard(0)); got != 3 {
		t.Errorf("Graveyard(0) holds %d cards, want 3", got)
	}
	if got := len(g.Hand(0)); got != 7 {
		t.Errorf("Hand(0) holds %d cards, want 7", got)
	}
}

// TestRule514_2_CardsAreDiscardedBeforeUntilEndOfTurnEffectsEnd checks 514.1, 514.2: as the active player chooses what to discard, Act of Treason's effect, which lasts until end of turn,
// still holds, and it has ended once the turn has.
func TestRule514_2_CardsAreDiscardedBeforeUntilEndOfTurnEffectsEnd(t *testing.T) {
	t.Parallel()

	var bears model.ObjectID
	var controllers []model.PlayerID
	var asked []choices.Choice
	g := cleanupGame(t, discardRecorder{asked: &asked, during: func(g *engine.Game) {
		p, _ := g.Controller(bears)
		controllers = append(controllers, p)
	}}, [2]int{3, 3})
	bears = engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	castActOfTreason(t, g, activePlayer, bears)
	passAll(t, g)
	fillHand(g, activePlayer, 9)
	if !controls(g, activePlayer, bears) {
		t.Fatalf("Permanents(1) = %q, want Grizzly Bears stolen", permanentNames(g, activePlayer))
	}
	endTurn(t, g)

	if !slices.Equal(controllers, []model.PlayerID{activePlayer}) {
		t.Errorf("Grizzly Bears was controlled by %v as the discard was chosen, want only player 1", controllers)
	}
	if !controls(g, 0, bears) {
		t.Errorf("Permanents(0) = %q, want Grizzly Bears back with its owner", permanentNames(g, 0))
	}
}

// TestDiscardChoiceIsWaitedForAndCloned checks that a game that waits for the choice of the cards to discard in the cleanup step, rather than have it made at once,
// comes to what making it at once does, and so does a clone made as it waits, given the same options; other options have it come to something else.
// Issue 53 decided that every choice is waited for.
func TestDiscardChoiceIsWaitedForAndCloned(t *testing.T) {
	t.Parallel()

	atOnce := cleanupGame(t, discardRecorder{asked: new([]choices.Choice), pick: func(engine.PlayerView, choices.Choice) []int { return []int{3, 0} }}, [2]int{3, 9})
	endTurn(t, atOnce)

	g := cleanupGame(t, engine.Declining{}, [2]int{3, 9})
	for range 12 {
		if _, ok := engine.Waiting(g); ok {
			break
		}
		passRound(t, g)
	}
	c, ok := engine.Waiting(g)
	if !ok || c.Player != activePlayer || c.Purpose.Action != model.ActionDiscard || g.Step() != model.StepCleanup {
		t.Fatalf("Waiting() = %+v, %t at %v, want player 1's discard in the cleanup step", c, ok, g.Step())
	}
	clone, other := g.Clone(), g.Clone()
	mustChoose(t, g, 3, 0)
	mustChoose(t, clone, 3, 0)
	mustChoose(t, other, 1, 2)
	endTurn(t, g)
	endTurn(t, clone)
	endTurn(t, other)

	if got, want := summary(g), summary(atOnce); got != want {
		t.Errorf("game that waited came to\n%s, want\n%s, as when the choice is made at once", got, want)
	}
	if got, want := summary(clone), summary(g); got != want {
		t.Errorf("clone came to\n%s, want\n%s", got, want)
	}
	if got, notWant := summary(other), summary(g); got == notWant {
		t.Errorf("clone given other options came to the same:\n%s", got)
	}
}

// TestRule402_2_NoMaximumHandSizeOfThePermanentsOfTheActivePlayer checks 402.2, 514.1, 613.11: the active player who controls Reliquary Tower, Thought Vessel or Curiosity Crafter
// has no maximum hand size, so keeps all nine cards; one that another player controls doesn't help them, and they discard two.
func TestRule402_2_NoMaximumHandSizeOfThePermanentsOfTheActivePlayer(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		card       string
		controller model.PlayerID
		discarded  int
	}{
		{name: "Reliquary_Tower_of_the_active_player", card: "Reliquary Tower", controller: activePlayer},
		{name: "Thought_Vessel_of_the_active_player", card: "Thought Vessel", controller: activePlayer},
		{name: "Curiosity_Crafter_of_the_active_player", card: "Curiosity Crafter", controller: activePlayer},
		{name: "Reliquary_Tower_of_the_other_player", card: "Reliquary Tower", controller: 0, discarded: 2},
		{name: "Thought_Vessel_of_the_other_player", card: "Thought Vessel", controller: 0, discarded: 2},
		{name: "Curiosity_Crafter_of_the_other_player", card: "Curiosity Crafter", controller: 0, discarded: 2},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var asked []choices.Choice
			g := cleanupGame(t, discardRecorder{asked: &asked}, [2]int{3, 9})
			engine.PutOntoBattlefield(g, tc.controller, tc.card)
			endTurn(t, g)

			if got, want := len(asked), min(tc.discarded, 1); got != want {
				t.Errorf("%d discards were asked, want %d", got, want)
			}
			if got := len(g.Graveyard(activePlayer)); got != tc.discarded {
				t.Errorf("Graveyard(1) holds %d cards, want %d", got, tc.discarded)
			}
			if got := len(g.Hand(activePlayer)); got != 9-tc.discarded {
				t.Errorf("Hand(1) holds %d cards, want %d", got, 9-tc.discarded)
			}
		})
	}
}

// TestRule613_1f_NoMaximumHandSizeEndsWithThePermanentOrItsAbilities checks 604.2, 613.1f, 514.1: Thought Vessel that has left the battlefield, and Curiosity Crafter that has lost all
// its abilities to Humility, no longer give their controller an unlimited hand: they discard down to seven.
func TestRule613_1f_NoMaximumHandSizeEndsWithThePermanentOrItsAbilities(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		setUp func(g *engine.Game)
	}{
		{name: "the_permanent_left_the_battlefield", setUp: func(g *engine.Game) {
			engine.PutIntoGraveyard(g, engine.PutOntoBattlefield(g, activePlayer, "Thought Vessel"))
		}},
		{name: "the_permanent_lost_its_abilities", setUp: func(g *engine.Game) {
			engine.PutOntoBattlefield(g, activePlayer, "Curiosity Crafter")
			engine.PutOntoBattlefield(g, 0, "Humility")
		}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var asked []choices.Choice
			g := cleanupGame(t, discardRecorder{asked: &asked}, [2]int{3, 9})
			tc.setUp(g)
			endTurn(t, g)

			if len(asked) != 1 {
				t.Errorf("%d discards were asked, want 1", len(asked))
			}
			if got := len(g.Hand(activePlayer)); got != 7 {
				t.Errorf("Hand(1) holds %d cards, want 7", got)
			}
		})
	}
}

// TestRule603_2_CuriosityCrafterDrawsForACreatureTokenItsControllerControlsThatDealsCombatDamageToAPlayer checks 603.2, 510.2, 510.3a: a creature token player 1 controls that deals combat damage
// to a player has them draw a card, and a creature that isn't a token doesn't.
func TestRule603_2_CuriosityCrafterDrawsForACreatureTokenItsControllerControlsThatDealsCombatDamageToAPlayer(t *testing.T) {
	t.Parallel()

	cfg, decks := testConfig(t)
	g := mustNewGameFrom(t, cfg, decks)
	engine.PutOntoBattlefield(g, activePlayer, "Curiosity Crafter")
	token := engine.PutTokenCopyOntoBattlefield(g, activePlayer, "Grizzly Bears")
	bears := engine.PutOntoBattlefield(g, activePlayer, "Grizzly Bears")
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	before, opponent, life := len(g.Hand(activePlayer)), len(g.Hand(0)), g.Life(0)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: token, Defender: 0}, model.Attack{Attacker: bears, Defender: 0})
	mustPassUntil(t, g, 2, model.StepEndOfCombat)

	if got := g.Life(0); got != life-4 {
		t.Fatalf("Life(0) = %d, want %d: both Grizzly Bears dealt combat damage", got, life-4)
	}
	if got := len(g.Hand(activePlayer)); got != before+1 {
		t.Errorf("Hand(1) holds %d cards, want %d: one card for the token, none for the other creature", got, before+1)
	}
	if got := len(g.Hand(0)); got != opponent {
		t.Errorf("Hand(0) holds %d cards, want %d", got, opponent)
	}
}

// TestRule603_2_CuriosityCrafterDoesNotDrawForACreatureTokenAnotherPlayerControls checks 603.2, 510.2, 510.3a: a creature token player 0 controls that deals combat damage
// to player 1 doesn't have player 1, who controls Curiosity Crafter, draw a card, nor does it have player 0 draw one.
func TestRule603_2_CuriosityCrafterDoesNotDrawForACreatureTokenAnotherPlayerControls(t *testing.T) {
	t.Parallel()

	cfg, decks := testConfig(t)
	g := mustNewGameFrom(t, cfg, decks)
	engine.PutOntoBattlefield(g, activePlayer, "Curiosity Crafter")
	token := engine.PutTokenCopyOntoBattlefield(g, 0, "Grizzly Bears")
	mustPassUntil(t, g, 3, model.StepPrecombatMain)
	crafter, opponent, life := len(g.Hand(activePlayer)), len(g.Hand(0)), g.Life(activePlayer)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: token, Defender: activePlayer})
	mustPassUntil(t, g, 3, model.StepEndOfCombat)

	if got := g.Life(activePlayer); got != life-2 {
		t.Fatalf("Life(1) = %d, want %d: the token dealt combat damage", got, life-2)
	}
	if got := len(g.Hand(activePlayer)); got != crafter {
		t.Errorf("Hand(1) holds %d cards, want %d: the token isn't theirs", got, crafter)
	}
	if got := len(g.Hand(0)); got != opponent {
		t.Errorf("Hand(0) holds %d cards, want %d: they don't control Curiosity Crafter", got, opponent)
	}
}

// TestRule514_1_TheCardsDiscardedAreDiscardedAtOnce checks 514.1, 603.2c: the two cards player 1 discards down to seven are discarded as one action,
// so that an ability that triggers when one or more cards are discarded triggers once.
func TestRule514_1_TheCardsDiscardedAreDiscardedAtOnce(t *testing.T) {
	t.Parallel()

	var asked []choices.Choice
	g := cleanupGame(t, discardRecorder{asked: &asked}, [2]int{3, 9})
	discarded := model.OncePer(func(_ model.View, e model.LeftZone) (struct{}, bool) {
		return struct{}{}, e.From == model.ZoneHand && e.To == model.ZoneGraveyard
	})
	engine.PutCardOntoBattlefield(g, activePlayer, model.Permanent(model.CopiableValues{
		Name: "Test Waste Watcher", Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{model.Whenever(discarded, gainLife(1))},
	}))
	life := g.Life(activePlayer)

	endTurn(t, g)

	if got := len(g.Graveyard(activePlayer)); got != 2 {
		t.Fatalf("len(Graveyard(1)) = %d, want the 2 cards discarded", got)
	}
	if got := g.Life(activePlayer) - life; got != 1 {
		t.Errorf("life player 1 gained = %d, want 1: the ability triggers once for both cards", got)
	}
}

// TestRule514_3a_AStateBasedActionInTheCleanupStepGivesPriority checks 514.2, 514.3a, 704.5j: player 0 takes player 1's Tobias Andrion with Act of Treason,
// and player 1 gets a second one. The control returns in the cleanup step, where the legend rule then applies and nothing triggers: player 0, the active player,
// gets priority there.
func TestRule514_3a_AStateBasedActionInTheCleanupStepGivesPriority(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	theirs := engine.PutOntoBattlefield(g, 1, tobias)
	mustCastWith(t, g, 0, "Act of Treason", engine.CastChoices{Targets: oneEach(model.TargetObject(theirs))}, model.ColorRed, model.ColorRed, model.ColorRed)
	mustResolveStack(t, g)
	engine.PutOntoBattlefield(g, 1, tobias)

	mustPassUntil(t, g, g.Turn(), model.StepEnd)
	passAll(t, g)

	if p, ok := engine.PriorityPlayer(g); g.Step() != model.StepCleanup || !ok || p != 0 {
		t.Errorf("Step() = %v, PriorityPlayer() = %d, %t, want %v, 0, true", g.Step(), p, ok, model.StepCleanup)
	}
}

// TestRule514_3a_AnotherCleanupStepFollowsOneWithPriority checks 514.2, 514.3a: in the cleanup step player 0 gets priority in, they turn Hill Giant into a 1/1 Frog
// until end of turn, which ends as the cleanup step that follows that one begins.
func TestRule514_3a_AnotherCleanupStepFollowsOneWithPriority(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	giant := engine.PutOntoBattlefield(g, 0, "Hill Giant")
	theirs := engine.PutOntoBattlefield(g, 1, tobias)
	mustCastWith(t, g, 0, "Act of Treason", engine.CastChoices{Targets: oneEach(model.TargetObject(theirs))}, model.ColorRed, model.ColorRed, model.ColorRed)
	mustResolveStack(t, g)
	engine.PutOntoBattlefield(g, 1, tobias)
	turn := g.Turn()
	mustPassUntil(t, g, turn, model.StepEnd)
	passAll(t, g)

	mustCastWith(t, g, 0, "Turn to Frog", engine.CastChoices{Targets: oneEach(model.TargetObject(giant))}, model.ColorBlue, model.ColorBlue)
	mustResolveStack(t, g)
	mustPassUntil(t, g, turn+1, model.StepUpkeep)

	if got := g.Power(giant); got != 3 {
		t.Errorf("Power(Hill Giant) in the next turn's upkeep = %d, want 3", got)
	}
}
