package engine_test

// Niv-Mizzet, the Firemind: "Flying. Whenever you draw a card, Niv-Mizzet deals 1 damage to any target. {T}: Draw a card."
// Tobias Andrion is a legendary creature, here a commander.
// Dr. Pulaski, Cynical Clinician: "Whenever you draw your second card each turn, you gain 4 life."
// Careful Study: "Draw two cards, then discard two cards."

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestRule121_2_AnAbilityTriggersForEachCardDrawn checks 121.2: the two cards Careful Study has its caster draw are drawn one at a time,
// so Niv-Mizzet triggers twice.
func TestRule121_2_AnAbilityTriggersForEachCardDrawn(t *testing.T) {
	t.Parallel()

	s := discardStart("Careful Study", []string{"Forest", "Forest"}, []string{"Forest", "Forest"}, nil, nil)
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Niv-Mizzet, the Firemind"})
	g := mustStartAt(t, engine.Config{Chooser: pingPlayer1()}, s)

	mustCastDiscardSpell(t, g, engine.CastChoices{})

	if got := []int{g.Life(0), g.Life(1)}; got[0] != 20 || got[1] != 18 {
		t.Errorf("life totals = %v, want [20 18]", got)
	}
}

// TestRule504_1_TheDrawOfTheDrawStepIsADraw checks 504.1, 603.2: the card the active player draws in their draw step triggers Niv-Mizzet,
// and the one their opponent draws in theirs doesn't, "you" being Niv-Mizzet's controller.
func TestRule504_1_TheDrawOfTheDrawStepIsADraw(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{Chooser: pingPlayer1()}, engine.Start{
		Turn: 3, Step: model.StepUpkeep,
		Players: []engine.PlayerStart{
			{Life: 20, Library: engine.NewLibrary("Forest", "Forest")},
			{Life: 20, Library: engine.NewLibrary("Forest", "Forest")},
		},
		Battlefield: []engine.Permanent{{Card: "Niv-Mizzet, the Firemind"}},
	})

	mustPassUntil(t, g, 3, model.StepPrecombatMain)
	if got := g.Life(1); got != 19 {
		t.Errorf("Life(1) after player 0's draw step = %d, want 19", got)
	}
	mustPassUntil(t, g, 4, model.StepPrecombatMain)
	if got := g.Life(1); got != 19 {
		t.Errorf("Life(1) after player 1's draw step = %d, want 19", got)
	}
}

// TestRule903_9b_ACommanderNeverPutIntoTheHandIsNotDrawn checks 121.1, 903.9b: the commander its owner puts into the command zone as they would draw it
// is not drawn, so Niv-Mizzet doesn't trigger.
func TestRule903_9b_ACommanderNeverPutIntoTheHandIsNotDrawn(t *testing.T) {
	t.Parallel()

	decks := commanderDecks("Tobias Andrion", "Tobias Andrion")
	g := mustNewGameFrom(t, engine.Config{Chooser: pingPlayer1()}, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	engine.PutOntoBattlefield(g, 0, "Niv-Mizzet, the Firemind")
	engine.PutCommanderOnTopOfLibrary(g, 0, "Tobias Andrion")

	engine.Draw(g, 0)

	passAll(t, g)
	mustResolveStack(t, g)

	if got := g.Life(1); got != 40 {
		t.Errorf("Life(1) after the commander went to the command zone = %d, want 40", got)
	}
}

// TestRule603_2_AnAbilityTriggersOnTheSecondCardDrawnInATurnOnly checks 603.2, 121.2: of the draw step's card and the two Careful Study draws,
// only the second triggers Dr. Pulaski.
func TestRule603_2_AnAbilityTriggersOnTheSecondCardDrawnInATurnOnly(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{Chooser: pingPlayer1()}, pulaskiStart(model.StepUpkeep))
	mustPassUntil(t, g, 3, model.StepPrecombatMain)
	if got := g.Life(0); got != 20 {
		t.Fatalf("Life(0) after the first card of the turn = %d, want 20", got)
	}

	mustCastDiscardSpell(t, g, engine.CastChoices{})

	if got := g.Life(0); got != 24 {
		t.Errorf("Life(0) after the second and third cards of the turn = %d, want 24", got)
	}
}

// TestRule603_2_TheCardsDrawnAreCountedAnewEachTurn checks 603.2: the card player 0 draws in their opponent's turn is their first of that turn,
// though they drew one in their own, and the two they draw in each of their turns trigger Dr. Pulaski each time.
func TestRule603_2_TheCardsDrawnAreCountedAnewEachTurn(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{Chooser: pingPlayer1()}, pulaskiStart(model.StepUpkeep))
	mustPassUntil(t, g, 3, model.StepPrecombatMain)
	mustPassUntil(t, g, 4, model.StepPrecombatMain)
	mustPass(t, g, 1)

	mustDrawWithNivMizzet(t, g)

	if got := g.Life(0); got != 20 {
		t.Errorf("Life(0) after a card drawn in each of two turns = %d, want 20", got)
	}
	mustPassUntil(t, g, 5, model.StepPrecombatMain)
	mustDrawWithNivMizzet(t, g)
	if got := g.Life(0); got != 24 {
		t.Errorf("Life(0) after a second card drawn in turn 5 = %d, want 24", got)
	}
}

// TestRule603_2_AnAbilityCountsTheCardsDrawnBeforeItExisted checks 603.2: the card drawn before Dr. Pulaski is cast is the first of the turn,
// so the next one is the second.
func TestRule603_2_AnAbilityCountsTheCardsDrawnBeforeItExisted(t *testing.T) {
	t.Parallel()

	s := pulaskiStart(model.StepUpkeep)
	s.Battlefield = []engine.Permanent{{Card: "Niv-Mizzet, the Firemind"}, {Card: "Plains"}, {Card: "Island"}}
	s.Players[0].Hand = []string{"Dr. Pulaski, Cynical Clinician"}
	g := mustStartAt(t, engine.Config{Chooser: pingPlayer1()}, s)
	mustPassUntil(t, g, 3, model.StepPrecombatMain)
	mustCastDiscardSpell(t, g, engine.CastChoices{})

	mustDrawWithNivMizzet(t, g)

	if got := g.Life(0); got != 24 {
		t.Errorf("Life(0) after the second card of the turn = %d, want 24", got)
	}
}

// TestRule603_2_AnOpponentsSecondCardIsNotYours checks 603.2: the second card player 1 draws in their turn doesn't trigger player 0's Dr. Pulaski.
func TestRule603_2_AnOpponentsSecondCardIsNotYours(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, pulaskiStart(model.StepPrecombatMain))
	mustPassUntil(t, g, 4, model.StepPrecombatMain)

	engine.Draw(g, 1)
	passAll(t, g)
	mustResolveStack(t, g)

	if got := []int{g.Life(0), g.Life(1)}; got[0] != 20 || got[1] != 20 {
		t.Errorf("life totals = %v, want [20 20]", got)
	}
}

// TestRule103_5_TheOpeningHandIsDrawnInNoTurn checks 103.5, 603.2: the cards of player 0's opening hand count toward no turn, so the second card
// they draw in turn 1 is their second of the turn.
func TestRule103_5_TheOpeningHandIsDrawnInNoTurn(t *testing.T) {
	t.Parallel()

	deck := engine.Deck{Library: slices.Repeat([]string{"Forest"}, 10)}
	g := mustNewGameWithOpeningHands(t, engine.Config{Format: model.FormatNoCommander}, []engine.Deck{deck, deck})
	engine.PutOntoBattlefield(g, 0, "Dr. Pulaski, Cynical Clinician")

	engine.Draw(g, 0)
	engine.Draw(g, 0)
	passAll(t, g)
	mustResolveStack(t, g)

	if got := g.Life(0); got != 24 {
		t.Errorf("Life(0) after the second card of turn 1 = %d, want 24", got)
	}
}

// TestRule603_2_EveryPlayersCardsDrawnAreCountedAnewEachTurn checks 603.2: the card player 1 draws in their own turn is their first of that turn,
// though they drew one in their opponent's, so only the next one triggers their Dr. Pulaski.
func TestRule603_2_EveryPlayersCardsDrawnAreCountedAnewEachTurn(t *testing.T) {
	t.Parallel()

	s := pulaskiStart(model.StepPrecombatMain)
	s.Battlefield = []engine.Permanent{{Card: "Dr. Pulaski, Cynical Clinician", Owner: 1, EnteredUnder: 1}}
	g := mustStartAt(t, engine.Config{}, s)
	engine.Draw(g, 1)
	mustPassUntil(t, g, 4, model.StepPrecombatMain) // their draw step's card is their first of turn 4

	engine.Draw(g, 1)
	passAll(t, g)
	mustResolveStack(t, g)

	if got := g.Life(1); got != 24 {
		t.Errorf("Life(1) after their second card of turn 4 = %d, want 24", got)
	}
}

// TestRule903_9b_ACommanderNotDrawnIsNotCounted checks 121.1, 903.9b: the commander redirected as it would be drawn isn't among the cards drawn this turn,
// so the next card is the first and the one after it the second.
func TestRule903_9b_ACommanderNotDrawnIsNotCounted(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		draws, life int
	}{
		{name: "next_card_is_the_first", draws: 1, life: 40},
		{name: "the_one_after_is_the_second", draws: 2, life: 44},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			decks := commanderDecks("Tobias Andrion", "Tobias Andrion")
			for p := range decks {
				decks[p].Library = []string{"Island", "Island", "Island"}
			}
			g := mustNewGameFrom(t, engine.Config{}, decks)
			mustPassUntil(t, g, 1, model.StepPrecombatMain)
			engine.PutOntoBattlefield(g, 0, "Dr. Pulaski, Cynical Clinician")
			engine.PutCommanderOnTopOfLibrary(g, 0, "Tobias Andrion")

			engine.Draw(g, 0) // the commander
			for range tc.draws {
				engine.Draw(g, 0)
			}
			passAll(t, g)
			mustResolveStack(t, g)

			if got := g.Life(0); got != tc.life {
				t.Errorf("Life(0) after %d cards drawn = %d, want %d", tc.draws, got, tc.life)
			}
		})
	}
}

// pingPlayer1 aims every ability that asks for a target at player 1.
func pingPlayer1() picker {
	return picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionTarget {
			return nil
		}
		return []int{slices.IndexFunc(c.Options, func(o choices.Option) bool { return o.Kind == choices.OptionKindPlayer && o.Player == 1 })}
	}}
}

// pulaskiStart is turn 3 of player 0, who controls Dr. Pulaski and Niv-Mizzet, whose activated ability draws them a card, and has Careful Study in hand.
func pulaskiStart(step model.Step) engine.Start {
	return engine.Start{
		Turn: 3, Step: step,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Careful Study"}, Library: engine.NewLibrary("Forest", "Forest", "Forest", "Forest", "Forest", "Forest")},
			{Life: 20, Library: engine.NewLibrary("Forest", "Forest", "Forest")},
		},
		Battlefield: []engine.Permanent{{Card: "Dr. Pulaski, Cynical Clinician"}, {Card: "Niv-Mizzet, the Firemind"}, {Card: "Island"}},
	}
}

// mustDrawWithNivMizzet has player 0 activate Niv-Mizzet to draw a card, and everyone pass until what follows has resolved.
func mustDrawWithNivMizzet(t *testing.T, g *engine.Game) {
	t.Helper()

	if err := g.ActivateAbility(0, permanentNamed(g, 0, "Niv-Mizzet, the Firemind"), 1, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(Niv-Mizzet) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
}
