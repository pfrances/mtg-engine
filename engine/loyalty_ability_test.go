package engine_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
)

// putWalker puts the planeswalker under player p's control with the loyalty counters it would have entered with, as a test sets up a game in a given state.
func putWalker(g *engine.Game, p engine.PlayerID, name string, loyalty int) engine.ObjectID {
	id := engine.PutOntoBattlefield(g, p, name)
	engine.PutCounters(g, id, engine.CounterKindLoyalty, loyalty)
	return id
}

// offered returns the activations of player p's game the actions list for the permanent, by the index of the ability.
func offered(g *engine.Game, p engine.PlayerID, id engine.ObjectID) map[int]engine.Action {
	actions := map[int]engine.Action{}
	for _, a := range g.Actions(p) {
		if a.Kind == engine.ActionKindActivate && a.Object == id {
			actions[a.Ability] = a
		}
	}
	return actions
}

// TestRule606_3_ALoyaltyAbilityIsActivatedOnlyOnceEachTurnForEachPermanent checks 606.3: once player 1 has activated a loyalty ability of Jace Beleren this turn, none of its
// abilities can be activated again, though another planeswalker's still can; the game doesn't offer them either. On player 1's next turn they can.
func TestRule606_3_ALoyaltyAbilityIsActivatedOnlyOnceEachTurnForEachPermanent(t *testing.T) {
	t.Parallel()

	g := newPlayer1Game(t, nil, jaceBeleren())
	walker, other := putWalker(g, 1, jace, jaceLoyalty), putWalker(g, 1, vraska, vraskaLoyalty)
	if err := g.ActivateAbility(1, walker, jacePlusTwo, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(1, Jace Beleren, +2) returned unexpected error: %v", err)
	}
	resolveStack(t, g)

	for ability, choices := range map[int]engine.CastChoices{jacePlusTwo: {}, jaceMinusOne: {Targets: oneEach(engine.TargetPlayer(2))}} {
		if err := g.ActivateAbility(1, walker, ability, choices); !errors.Is(err, engine.ErrCantActivateNow) {
			t.Errorf("ActivateAbility(1, Jace Beleren, %d) a second time this turn error = %v, want %v", ability, err, engine.ErrCantActivateNow)
		}
	}
	if got := offered(g, 1, walker); len(got) != 0 {
		t.Errorf("Actions(1) offers %d abilities of Jace Beleren after one was activated, want none", len(got))
	}
	if got := offered(g, 1, other); len(got) == 0 {
		t.Errorf("Actions(1) offers no ability of Vraska, want its loyalty abilities: Jace's activation doesn't count for another permanent")
	}
	if err := g.ActivateAbility(1, other, vraskaZero, engine.CastChoices{}); err != nil {
		t.Errorf("ActivateAbility(1, Vraska, 0) after Jace's loyalty ability returned unexpected error: %v", err)
	}
	resolveStack(t, g)

	mustPassUntil(t, g, 6, engine.StepPrecombatMain)
	if got := g.ActivePlayer(); got != 1 {
		t.Fatalf("ActivePlayer() = %d, want 1", got)
	}
	if err := g.ActivateAbility(1, walker, jacePlusTwo, engine.CastChoices{}); err != nil {
		t.Errorf("ActivateAbility(1, Jace Beleren, +2) on their next turn returned unexpected error: %v", err)
	}
}

// TestRule606_3_ALoyaltyAbilityIsActivatedOnlyAsASorcery checks 606.3: player 1 can't activate a loyalty ability of a planeswalker they control outside a main phase of their turn,
// or while the stack isn't empty, and the game doesn't offer it then.
func TestRule606_3_ALoyaltyAbilityIsActivatedOnlyAsASorcery(t *testing.T) {
	t.Parallel()

	g := newPlayer1Game(t, nil, jaceBeleren())
	walker := putWalker(g, 1, jace, jaceLoyalty)
	mustCastWith(t, g, 1, "Grizzly Bears", engine.CastChoices{}, engine.ColorColorless, engine.ColorGreen)

	if err := g.ActivateAbility(1, walker, jacePlusTwo, engine.CastChoices{}); !errors.Is(err, engine.ErrCantActivateNow) {
		t.Errorf("ActivateAbility(1, Jace Beleren, +2) with a spell on the stack error = %v, want %v", err, engine.ErrCantActivateNow)
	}
	if got := offered(g, 1, walker); len(got) != 0 {
		t.Errorf("Actions(1) offers %d abilities of Jace Beleren with a spell on the stack, want none", len(got))
	}
	resolveStack(t, g)
	passAll(g) // precombat main
	if got := g.Step(); got != engine.StepBeginningOfCombat {
		t.Fatalf("Step() = %v, want %v", got, engine.StepBeginningOfCombat)
	}
	if err := g.ActivateAbility(1, walker, jacePlusTwo, engine.CastChoices{}); !errors.Is(err, engine.ErrCantActivateNow) {
		t.Errorf("ActivateAbility(1, Jace Beleren, +2) in the beginning of combat step error = %v, want %v", err, engine.ErrCantActivateNow)
	}
	if got := g.Counters(walker, engine.CounterKindLoyalty); got != jaceLoyalty {
		t.Errorf("loyalty counters on Jace Beleren = %d, want %d: a refused activation pays nothing", got, jaceLoyalty)
	}
}

// TestRule606_4_TheCostOfALoyaltyAbilityPutsCountersOnThePlaneswalkerOrRemovesThem checks 606.4: as player 1 activates Jace Beleren's +2 they put two loyalty counters on it, and
// as they activate its −1 they remove one, before the ability resolves: the cost is paid as the ability goes on the stack.
func TestRule606_4_TheCostOfALoyaltyAbilityPutsCountersOnThePlaneswalkerOrRemovesThem(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		ability     int
		choices     engine.CastChoices
		wantLoyalty int
	}{
		{name: "+2", ability: jacePlusTwo, wantLoyalty: jaceLoyalty + 2},
		{name: "-1", ability: jaceMinusOne, choices: engine.CastChoices{Targets: oneEach(engine.TargetPlayer(2))}, wantLoyalty: jaceLoyalty - 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := newPlayer1Game(t, nil, jaceBeleren())
			walker := putWalker(g, 1, jace, jaceLoyalty)

			if err := g.ActivateAbility(1, walker, tc.ability, tc.choices); err != nil {
				t.Fatalf("ActivateAbility(1, Jace Beleren, %s) returned unexpected error: %v", tc.name, err)
			}

			if got := g.Counters(walker, engine.CounterKindLoyalty); got != tc.wantLoyalty {
				t.Errorf("loyalty counters on Jace Beleren after activating %s = %d, want %d", tc.name, got, tc.wantLoyalty)
			}
			if got := len(g.Stack()); got != 1 {
				t.Errorf("len(Stack()) = %d, want the ability on it", got)
			}
		})
	}
}

// TestRule606_6_ALoyaltyAbilityWithANegativeCostNeedsThatManyLoyaltyCounters checks 606.6, 118.3: Jace Beleren with three loyalty counters can't activate its −10,
// which neither the activation nor the game's list of actions allows, but its −1, with at least one counter, and its +2.
func TestRule606_6_ALoyaltyAbilityWithANegativeCostNeedsThatManyLoyaltyCounters(t *testing.T) {
	t.Parallel()

	g := newPlayer1Game(t, nil, jaceBeleren())
	walker := putWalker(g, 1, jace, jaceLoyalty)

	err := g.ActivateAbility(1, walker, jaceMinusTen, engine.CastChoices{Targets: oneEach(engine.TargetPlayer(2))})

	if !errors.Is(err, engine.ErrNotEnoughCounters) {
		t.Errorf("ActivateAbility(1, Jace Beleren, -10) with 3 loyalty counters error = %v, want %v", err, engine.ErrNotEnoughCounters)
	}
	if got := g.Counters(walker, engine.CounterKindLoyalty); got != jaceLoyalty {
		t.Errorf("loyalty counters on Jace Beleren = %d, want %d: a refused activation pays nothing", got, jaceLoyalty)
	}
	actions := offered(g, 1, walker)
	for ability, want := range map[int]bool{jacePlusTwo: true, jaceMinusOne: true, jaceMinusTen: false} {
		if got, ok := actions[ability]; !ok || got.Payable != want {
			t.Errorf("Actions(1) for ability %d of Jace Beleren = %+v, listed %t, want it listed, Payable %t", ability, got, ok, want)
		}
	}
}

// TestRule122_6_VorinclexDoublesTheLoyaltyCountersAPlaneswalkerEntersWithAndTheOnesItsCostPuts checks 122.6, 122.6a, 306.5b, 606.4: with Vorinclex, Monstrous Raider under their control,
// player 1 puts twice as many counters on a planeswalker they cast, which enters with six, and on the planeswalker as the cost of its +2, which puts four.
func TestRule122_6_VorinclexDoublesTheLoyaltyCountersAPlaneswalkerEntersWithAndTheOnesItsCostPuts(t *testing.T) {
	t.Parallel()

	g := newPlayer1Game(t, nil, jaceBeleren())
	engine.PutOntoBattlefield(g, 1, "Vorinclex, Monstrous Raider")

	walker := castWalker(t, g, 1, jace, engine.ColorColorless, engine.ColorBlue, engine.ColorBlue)
	if got := g.Counters(walker, engine.CounterKindLoyalty); got != 2*jaceLoyalty {
		t.Fatalf("loyalty counters on Jace Beleren as it entered = %d, want %d", got, 2*jaceLoyalty)
	}
	if err := g.ActivateAbility(1, walker, jacePlusTwo, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(1, Jace Beleren, +2) returned unexpected error: %v", err)
	}

	if got, want := g.Counters(walker, engine.CounterKindLoyalty), 2*jaceLoyalty+2*2; got != want {
		t.Errorf("loyalty counters on Jace Beleren after its +2 = %d, want %d", got, want)
	}
}

// TestRule122_6a_AnOpponentsVorinclexHalvesTheLoyaltyCountersAPlaneswalkerEntersWith checks 122.6a, 306.5b: its controller puts the counters a planeswalker enters with, so with
// Vorinclex under player 0's control, player 1's Jace Beleren enters with half of three, rounded down.
func TestRule122_6a_AnOpponentsVorinclexHalvesTheLoyaltyCountersAPlaneswalkerEntersWith(t *testing.T) {
	t.Parallel()

	g := newPlayer1Game(t, nil, jaceBeleren())
	engine.PutOntoBattlefield(g, 0, "Vorinclex, Monstrous Raider")

	walker := castWalker(t, g, 1, jace, engine.ColorColorless, engine.ColorBlue, engine.ColorBlue)

	if got := g.Counters(walker, engine.CounterKindLoyalty); got != jaceLoyalty/2 {
		t.Errorf("loyalty counters on Jace Beleren as it entered = %d, want %d", got, jaceLoyalty/2)
	}
	if !slices.Contains(g.Permanents(1), walker) {
		t.Errorf("Permanents(1) = %q, want Jace Beleren, which enters with loyalty 1", permanentNames(g, 1))
	}
}
