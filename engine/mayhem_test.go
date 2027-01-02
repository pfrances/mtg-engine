package engine_test

// Chameleon, Master of Disguise: "Mayhem {2}{U} (You may cast this card from your graveyard for {2}{U} if you discarded it this turn. Timing rules still apply.)"
// Careful Study: "Draw two cards, then discard two cards." Thrill of Possibility: "As an additional cost to cast this spell, discard a card. Draw two cards."

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

// mayhemStart is a game in player 0's step of their turn 3, where player 0 has the cards in hand and graveyard, cards to draw, and lands for two spells of three mana.
func mayhemStart(step model.Step, hand, graveyard []string) engine.Start {
	island, mountain := engine.Permanent{Card: "Island"}, engine.Permanent{Card: "Mountain"}
	library := []string{"Forest", "Forest", "Forest", "Forest", "Forest", "Forest"}
	return engine.Start{
		Turn: 3, Step: step,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: hand, Graveyard: graveyard, Library: engine.NewLibrary(library...)},
			{Life: 20, Library: engine.NewLibrary(library...)},
		},
		Battlefield: []engine.Permanent{island, island, island, island, mountain, mountain},
	}
}

// mayhemCast returns the choices of casting the card for its mayhem cost.
func mayhemCast() engine.CastChoices {
	return engine.CastChoices{Way: spellcast.Way{AlternativeCost: model.AlternativeCostKindMayhem}}
}

// mustDiscardChameleon has player 0 discard Chameleon to Careful Study in their main phase, and returns it as it is in their graveyard.
func mustDiscardChameleon(t *testing.T) (*engine.Game, model.ObjectID) {
	t.Helper()

	g := mustStartAt(t, engine.Config{Chooser: discardRecorder{asked: new([]choices.Choice), pick: pickNamed(chameleon, "Forest")}},
		mayhemStart(model.StepPrecombatMain, []string{"Careful Study", chameleon}, nil))
	mustCastDiscardSpell(t, g, engine.CastChoices{})
	return g, mustFindChameleon(t, g)
}

// mustFindChameleon returns the Chameleon in player 0's graveyard.
func mustFindChameleon(t *testing.T, g *engine.Game) model.ObjectID {
	t.Helper()

	for _, id := range g.Graveyard(0) {
		if g.Name(id) == chameleon {
			return id
		}
	}
	t.Fatalf("Graveyard(0) = %q, want %s in it", names(g, g.Graveyard(0)), chameleon)
	return 0
}

// TestRule702_187b_ACardDiscardedThisTurnIsCastFromTheGraveyardForItsMayhemCost checks 702.187b, 601.2b: Chameleon, discarded to Careful Study, is listed castable
// from the graveyard and is cast for {2}{U}.
func TestRule702_187b_ACardDiscardedThisTurnIsCastFromTheGraveyardForItsMayhemCost(t *testing.T) {
	t.Parallel()

	g, card := mustDiscardChameleon(t)

	want := model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorBlue: 1}}
	actions := g.Actions(0)
	if i := slices.IndexFunc(actions, func(a engine.Action) bool { return a.Object == card }); i < 0 || !actions[i].Payable || actions[i].Cost.Mana != want {
		t.Errorf("Actions(0) = %+v, want casting Chameleon from the graveyard listed, payable for {2}{U}", actions)
	}
	if err := g.CastSpell(0, card, mayhemCast()); err != nil {
		t.Fatalf("CastSpell(0, Chameleon) with mayhem returned unexpected error: %v", err)
	}
	resolveStack(t, g)

	if got := len(g.Permanents(0)); got != 7 {
		t.Errorf("Permanents(0) = %q, want the six lands and Chameleon", permanentNames(g, 0))
	}
}

// TestRule702_187b_ACardThatWasNotDiscardedThisTurnIsNotCastForMayhem checks 702.187b: Chameleon can't be cast from the graveyard if it was put there otherwise,
// nor on a later turn of the player who discarded it.
func TestRule702_187b_ACardThatWasNotDiscardedThisTurnIsNotCastForMayhem(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		game func(t *testing.T) (*engine.Game, model.ObjectID)
	}{
		{name: "never_discarded", game: func(t *testing.T) (*engine.Game, model.ObjectID) {
			t.Helper()

			g := mustStartAt(t, engine.Config{}, mayhemStart(model.StepPrecombatMain, nil, []string{chameleon}))
			return g, mustFindChameleon(t, g)
		}},
		{name: "discarded_an_earlier_turn", game: func(t *testing.T) (*engine.Game, model.ObjectID) {
			t.Helper()

			g, card := mustDiscardChameleon(t)
			mustPassUntil(t, g, 5, model.StepPrecombatMain)
			return g, card
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g, card := tc.game(t)

			for _, a := range g.Actions(0) {
				if a.Object == card {
					t.Errorf("Actions(0) offers %+v for the Chameleon in the graveyard, want nothing", a)
				}
			}
			if err := g.CastSpell(0, card, mayhemCast()); !errors.Is(err, engine.ErrNoPermission) {
				t.Errorf("CastSpell(0, Chameleon) with mayhem = %v, want %v", err, engine.ErrNoPermission)
			}
		})
	}
}

// TestRule400_7_ACardThatComesBackToTheGraveyardWasNotDiscarded checks 400.7, 702.187b: Chameleon, cast with mayhem and then dead the same turn, is a new object
// in the graveyard, which its owner did not discard.
func TestRule400_7_ACardThatComesBackToTheGraveyardWasNotDiscarded(t *testing.T) {
	t.Parallel()

	s := mayhemStart(model.StepPrecombatMain, []string{"Careful Study", chameleon, "Embrace Oblivion"}, nil)
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Swamp"}, engine.Permanent{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1})
	g := mustStartAt(t, engine.Config{Chooser: discardRecorder{asked: new([]choices.Choice), pick: pickNamed(chameleon, "Forest")}}, s)
	mustCastDiscardSpell(t, g, engine.CastChoices{})
	if err := g.CastSpell(0, mustFindChameleon(t, g), mayhemCast()); err != nil {
		t.Fatalf("CastSpell(0, Chameleon) with mayhem returned unexpected error: %v", err)
	}
	resolveStack(t, g)
	permanent := g.Permanents(0)[len(g.Permanents(0))-1]
	embrace := engine.CastChoices{Targets: oneEach(model.TargetObject(g.Permanents(1)[0])), Paid: []model.ObjectID{permanent}}
	if err := g.CastSpell(0, inHand(t, g, 0, "Embrace Oblivion"), embrace); err != nil {
		t.Fatalf("CastSpell(0, Embrace Oblivion) returned unexpected error: %v", err)
	}

	back := mustFindChameleon(t, g)
	resolveStack(t, g)
	if err := g.CastSpell(0, back, mayhemCast()); !errors.Is(err, engine.ErrNoPermission) {
		t.Errorf("CastSpell(0, Chameleon) with mayhem = %v, want %v", err, engine.ErrNoPermission)
	}
}

// TestRule702_187b_MayhemKeepsTheTimingOfTheSpell checks 702.187b, 302.1: discarded in the upkeep as a cost, Chameleon, a creature card, can't be cast before
// the main phase, when it can.
func TestRule702_187b_MayhemKeepsTheTimingOfTheSpell(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, mayhemStart(model.StepUpkeep, []string{thrill, chameleon}, nil))
	if err := g.CastSpell(0, inHand(t, g, 0, thrill), naming(inHand(t, g, 0, chameleon))); err != nil {
		t.Fatalf("CastSpell(0, Thrill of Possibility) returned unexpected error: %v", err)
	}
	resolveStack(t, g)
	card := mustFindChameleon(t, g)

	if err := g.CastSpell(0, card, mayhemCast()); !errors.Is(err, engine.ErrCantCastNow) {
		t.Errorf("CastSpell(0, Chameleon) with mayhem in the upkeep = %v, want %v", err, engine.ErrCantCastNow)
	}
	mustPassUntil(t, g, 3, model.StepPrecombatMain)
	if err := g.CastSpell(0, card, mayhemCast()); err != nil {
		t.Errorf("CastSpell(0, Chameleon) with mayhem in the main phase returned unexpected error: %v", err)
	}
}

// TestRule702_187b_ACardDiscardedInTheCleanupStepWasDiscardedThisTurn checks 514.1, 514.3a, 702.187b: Chameleon, discarded to the maximum hand size, may be cast with mayhem
// by the priority a state-based action gives in that cleanup step, but for its timing. Act of Treason's control of one Tobias Andrion ends there, leaving its owner two.
func TestRule702_187b_ACardDiscardedInTheCleanupStepWasDiscardedThisTurn(t *testing.T) {
	t.Parallel()

	mountain := engine.Permanent{Card: "Mountain"}
	hand := []string{"Act of Treason", chameleon, "Forest", "Forest", "Forest", "Forest", "Forest", "Forest", "Forest"}
	g := mustStartAt(t, engine.Config{Chooser: discardRecorder{asked: new([]choices.Choice), pick: pickNamed(chameleon)}}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: hand, Library: engine.NewLibrary("Forest")}, {Life: 20, Library: engine.NewLibrary("Forest")}},
		Battlefield: []engine.Permanent{mountain, mountain, mountain, {Card: tobias, Owner: 1, EnteredUnder: 1}},
	})
	theirs := g.Permanents(1)[0]
	if err := g.CastSpell(0, inHand(t, g, 0, "Act of Treason"), engine.CastChoices{Targets: oneEach(model.TargetObject(theirs))}); err != nil {
		t.Fatalf("CastSpell(0, Act of Treason) returned unexpected error: %v", err)
	}
	resolveStack(t, g)
	engine.PutOntoBattlefield(g, 1, tobias)
	mustPassUntil(t, g, 3, model.StepEnd)
	passAll(t, g)
	if p, ok := engine.PriorityPlayer(g); g.Step() != model.StepCleanup || !ok || p != 0 {
		t.Fatalf("Step() = %v, PriorityPlayer() = %d, %t, want %v, 0, true", g.Step(), p, ok, model.StepCleanup)
	}

	if err := g.CastSpell(0, mustFindChameleon(t, g), mayhemCast()); !errors.Is(err, engine.ErrCantCastNow) {
		t.Errorf("CastSpell(0, Chameleon) with mayhem in the cleanup step = %v, want %v", err, engine.ErrCantCastNow)
	}
}
