package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// tpringGame is a game in which player 0 casts T'Pring, with a Grizzly Bears against player 1's Hill Giant, and everything it triggers resolves.
func tpringGame(t *testing.T, chooser engine.Chooser) *engine.Game {
	t.Helper()

	g := mustGameChoosingAt(t, chooser, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"T'Pring, Never Parted", "Diabolic Edict", "Diabolic Edict"}, Library: engine.NewLibrary("Island", "Island", "Island")},
			{Life: 20},
		},
		Battlefield: append(permanentsNamed("Forest", "Island", "Swamp", "Swamp", "Swamp", "Swamp", "Swamp", "Swamp", "Swamp", "Grizzly Bears"),
			engine.Permanent{Card: "Hill Giant", Owner: 1, EnteredUnder: 1}),
	})
	mustCast(t, g, "T'Pring, Never Parted")
	mustResolveStack(t, g)
	return g
}

// TestTPringMakesTheChosenCreaturesFightAndDrawsForEachThatDies checks "choose another target creature you control and target creature an opponent controls. You may
// have the chosen creatures fight each other. Whenever a creature that fought this way dies this turn, you draw a card.": the Bears die in the fight, and the Giant
// to a Diabolic Edict later in the turn.
func TestTPringMakesTheChosenCreaturesFightAndDrawsForEachThatDies(t *testing.T) {
	t.Parallel()

	g := tpringGame(t, allTargets{})

	if got := permanentsCount(g, "Grizzly Bears"); got != 0 {
		t.Errorf("Grizzly Bears on the battlefield = %d, want 0: the Hill Giant fought them", got)
	}
	if o, _ := g.Object(mustPermanentNamed(t, g, 1, "Hill Giant").ID); o.Damage != 2 {
		t.Errorf("Hill Giant has %d damage, want the 2 of the Grizzly Bears", o.Damage)
	}
	if got := len(g.Hand(0)); got != 3 {
		t.Errorf("player 0 has %d cards in hand, want 3: two Edicts and the card drawn as the Bears died", got)
	}

	mustCast(t, g, "Diabolic Edict", model.TargetPlayer(1))
	mustResolveStack(t, g)

	if got := len(g.Hand(0)); got != 3 {
		t.Errorf("player 0 has %d cards in hand, want 3: an Edict and a card drawn as each died", got)
	}

	mustCast(t, g, "Diabolic Edict", model.TargetPlayer(0))
	mustResolveStack(t, g)

	if got := permanentsCount(g, "T'Pring, Never Parted"); got != 0 {
		t.Fatalf("T'Pring on the battlefield = %d, want her sacrificed", got)
	}
	if got := len(g.Hand(0)); got != 2 {
		t.Errorf("player 0 has %d cards in hand, want 2: T'Pring didn't fight, so her death draws nothing", got)
	}
}

// TestTPringDrawsNothingWithoutAFight checks that a creature that didn't fight "this way" draws nothing when it dies.
func TestTPringDrawsNothingWithoutAFight(t *testing.T) {
	t.Parallel()

	g := tpringGame(t, decliner{declined: []model.Action{model.ActionFight}})
	giant := mustPermanentNamed(t, g, 1, "Hill Giant")

	if got := permanentsCount(g, "Grizzly Bears"); got != 1 || giant.Damage != 0 {
		t.Fatalf("Grizzly Bears on the battlefield = %d, the Giant's damage = %d, want no fight", got, giant.Damage)
	}

	mustCast(t, g, "Diabolic Edict", model.TargetPlayer(1))
	mustResolveStack(t, g)

	if got := len(g.Hand(0)); got != 1 {
		t.Errorf("player 0 has %d cards in hand, want 1, the other Edict: the Giant didn't fight", got)
	}
}

// TestTPringDrawsNothingForAFighterThatIsNoLongerACreatureAsItLeaves checks that "a creature that fought this way dies" (700.4): Glorious Anthem, a creature by Opalescence,
// fights the Hill Giant, and is destroyed once Opalescence is.
func TestTPringDrawsNothingForAFighterThatIsNoLongerACreatureAsItLeaves(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, allTargets{}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"T'Pring, Never Parted", "Beast Within", "Beast Within"}, Library: engine.NewLibrary("Island", "Island", "Island")},
			{Life: 20},
		},
		Battlefield: append(permanentsNamed("Forest", "Forest", "Forest", "Forest", "Forest", "Forest", "Forest", "Forest", "Forest", "Island", "Swamp", "Plains",
			"Opalescence", "Glorious Anthem"), engine.Permanent{Card: "Hill Giant", Owner: 1, EnteredUnder: 1}),
	})
	mustCast(t, g, "T'Pring, Never Parted")
	mustResolveStack(t, g)
	if o, _ := g.Object(mustPermanentNamed(t, g, 0, "Glorious Anthem").ID); o.Damage == 0 {
		t.Fatal("Glorious Anthem has no damage, want it to have fought the Hill Giant")
	}

	mustCast(t, g, "Beast Within", model.TargetObject(mustPermanentNamed(t, g, 0, "Opalescence").ID))
	mustResolveStack(t, g)
	mustCast(t, g, "Beast Within", model.TargetObject(mustPermanentNamed(t, g, 0, "Glorious Anthem").ID))
	mustResolveStack(t, g)

	if got := len(g.Hand(0)); got != 1 {
		t.Errorf("player 0 has %d cards in hand, want 1, drawn as the Giant died: what the Anthem was as it was put into the graveyard wasn't a creature", got)
	}
}
