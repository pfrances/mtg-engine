package engine_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// proliferatingEverything chooses every permanent and player a proliferate offers (701.34a).
func proliferatingEverything() engine.Chooser {
	return picker{pick: func(_ *engine.Game, c engine.Choice) []int {
		if c.Purpose.Action != model.ActionProliferate {
			return nil
		}
		all := make([]int, len(c.Options))
		for i := range all {
			all[i] = i
		}
		return all
	}}
}

// vraskaMana is the mana that pays Vraska, Betrayal's Sting's {4}{B}{B/P}, with the {B/P} paid with {B} if black is true, and with 2 life otherwise.
func vraskaMana(black bool) []engine.Color {
	mana := []engine.Color{engine.ColorColorless, engine.ColorColorless, engine.ColorColorless, engine.ColorColorless, engine.ColorBlack}
	if black {
		mana = append(mana, engine.ColorBlack)
	}
	return mana
}

// TestRule702_150a_VraskaEntersWithTwoFewerLoyaltyCountersIfLifeWasPaidForItsPhyrexianManaSymbol checks 702.150a, 107.4f, 400.7d: Vraska, Betrayal's Sting, printed with loyalty 6, enters with
// six loyalty counters when player 1 pays its {B/P} with {B}, and with four when they pay 2 life for it.
func TestRule702_150a_VraskaEntersWithTwoFewerLoyaltyCountersIfLifeWasPaidForItsPhyrexianManaSymbol(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		chooser     engine.Chooser
		black       bool
		wantLoyalty int
		wantLife    int
	}{
		{name: "paid_with_black_mana", black: true, wantLoyalty: 6, wantLife: 40},
		{name: "paid_with_life", chooser: payWithLife(), wantLoyalty: 4, wantLife: 38},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := newPlayerGame(t, 1, tc.chooser)

			walker := castWalker(t, g, 1, vraska, vraskaMana(tc.black)...)

			if got := g.Counters(walker, engine.CounterKindLoyalty); got != tc.wantLoyalty {
				t.Errorf("loyalty counters on Vraska = %d, want %d", got, tc.wantLoyalty)
			}
			if got := g.Life(1); got != tc.wantLife {
				t.Errorf("Life(1) = %d, want %d", got, tc.wantLife)
			}
		})
	}
}

// TestRule606_4_VraskasZeroAbilityDrawsLosesLifeAndProliferates checks 606.4, 701.34a: Vraska's 0 costs no loyalty counter; player 1 draws a card, loses 1 life, then proliferates, choosing Vraska,
// which gets a loyalty counter, and player 3, who gets a poison counter.
func TestRule606_4_VraskasZeroAbilityDrawsLosesLifeAndProliferates(t *testing.T) {
	t.Parallel()

	g := newPlayerGame(t, 1, proliferatingEverything())
	walker := putWalker(g, 1, vraska, vraskaLoyalty)
	engine.GivePoisonCounters(g, 3, 1)
	handBefore := len(g.Hand(1))

	if err := g.ActivateAbility(1, walker, vraskaZero, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(1, Vraska, 0) returned unexpected error: %v", err)
	}
	if got := g.Counters(walker, engine.CounterKindLoyalty); got != vraskaLoyalty {
		t.Errorf("loyalty counters on Vraska after activating its 0 = %d, want %d: it costs none", got, vraskaLoyalty)
	}
	resolveStack(t, g)

	if got := len(g.Hand(1)); got != handBefore+1 {
		t.Errorf("cards in player 1's hand = %d, want %d", got, handBefore+1)
	}
	if got := g.Life(1); got != 39 {
		t.Errorf("Life(1) = %d, want 39", got)
	}
	if got := g.Counters(walker, engine.CounterKindLoyalty); got != vraskaLoyalty+1 {
		t.Errorf("loyalty counters on Vraska after proliferating = %d, want %d", got, vraskaLoyalty+1)
	}
	if got := g.PoisonCounters(3); got != 2 {
		t.Errorf("PoisonCounters(3) = %d, want 2", got)
	}
}

// TestRule606_4_VraskasMinusNineGivesTheTargetPlayerPoisonCountersUpToNine checks 606.4, 122.1f: Vraska's −9 gives player 2, as player 1 activates it with ten loyalty counters, as many poison counters
// as it takes to have nine, if they have fewer, and none if they have nine already.
func TestRule606_4_VraskasMinusNineGivesTheTargetPlayerPoisonCountersUpToNine(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		poison, want int
	}{
		{name: "none", poison: 0, want: 9},
		{name: "four", poison: 4, want: 9},
		{name: "eight", poison: 8, want: 9},
		{name: "nine", poison: 9, want: 9},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := newPlayerGame(t, 1, nil)
			walker := putWalker(g, 1, vraska, 10)
			engine.GivePoisonCounters(g, 2, tc.poison)

			if err := g.ActivateAbility(1, walker, vraskaMinusNine, engine.CastChoices{Targets: oneEach(engine.TargetPlayer(2))}); err != nil {
				t.Fatalf("ActivateAbility(1, Vraska, -9) returned unexpected error: %v", err)
			}
			resolveStack(t, g)

			if got := g.PoisonCounters(2); got != tc.want {
				t.Errorf("PoisonCounters(2) with %d to start = %d, want %d", tc.poison, got, tc.want)
			}
			if got := g.Counters(walker, engine.CounterKindLoyalty); got != 1 {
				t.Errorf("loyalty counters on Vraska = %d, want 1", got)
			}
		})
	}
}

// TestRule613_1d_VraskasMinusTwoMakesTheCreatureATreasureArtifactThatLostItsOtherTypes checks 613.1d, 205.1a, 111.10a, 605.1a: Vraska's −2, which player 1 activates targeting the Grizzly Bears
// player 0 controls, makes it a Treasure artifact and no longer a creature, with no Bear subtype, which stays so after the turn ends; player 0 taps it and sacrifices it for one mana of any color.
func TestRule613_1d_VraskasMinusTwoMakesTheCreatureATreasureArtifactThatLostItsOtherTypes(t *testing.T) {
	t.Parallel()

	g := newPlayerGame(t, 1, nil)
	walker, bears := putWalker(g, 1, vraska, vraskaLoyalty), engine.PutOntoBattlefield(g, 0, "Grizzly Bears")

	if err := g.ActivateAbility(1, walker, vraskaMinusTwo, engine.CastChoices{Targets: oneEach(engine.TargetObject(bears))}); err != nil {
		t.Fatalf("ActivateAbility(1, Vraska, -2) returned unexpected error: %v", err)
	}
	resolveStack(t, g)
	mustPassUntil(t, g, 5, engine.StepPrecombatMain)

	if !engine.HasType(g, bears, engine.CardTypeArtifact) || engine.HasType(g, bears, engine.CardTypeCreature) {
		t.Errorf("Grizzly Bears is a creature = %t, an artifact = %t, want an artifact that isn't a creature", engine.HasType(g, bears, engine.CardTypeCreature), engine.HasType(g, bears, engine.CardTypeArtifact))
	}
	if !engine.HasSubtype(g, bears, "Treasure") || engine.HasSubtype(g, bears, "Bear") {
		t.Errorf("Grizzly Bears is a Treasure = %t, a Bear = %t, want a Treasure and no longer a Bear", engine.HasSubtype(g, bears, "Treasure"), engine.HasSubtype(g, bears, "Bear"))
	}
	if got := g.Counters(walker, engine.CounterKindLoyalty); got != vraskaLoyalty-2 {
		t.Errorf("loyalty counters on Vraska = %d, want %d", got, vraskaLoyalty-2)
	}
	if err := g.TapForMana(0, bears, engine.ManaChoice{Color: engine.ColorRed}); err != nil {
		t.Fatalf("TapForMana(0, Grizzly Bears, red) returned unexpected error: %v", err)
	}
	if got := g.ManaInPool(0, engine.ColorRed); got != 1 {
		t.Errorf("red mana in player 0's pool = %d, want 1", got)
	}
	if controls(g, 0, bears) {
		t.Errorf("Permanents(0) = %q, want the Treasure sacrificed as the cost of its mana ability", permanentNames(g, 0))
	}
}

// TestRule613_1f_VraskasMinusTwoMakesTheCreatureLoseItsAbilities checks 613.1f, 205.1a: Tekuthal, Inquiry Dominus, which player 1 targets with Vraska's −2, loses flying and its other abilities,
// and its legendary supertype stays.
func TestRule613_1f_VraskasMinusTwoMakesTheCreatureLoseItsAbilities(t *testing.T) {
	t.Parallel()

	g := newPlayerGame(t, 1, nil)
	walker, dominus := putWalker(g, 1, vraska, vraskaLoyalty), engine.PutOntoBattlefield(g, 0, tekuthal)

	if err := g.ActivateAbility(1, walker, vraskaMinusTwo, engine.CastChoices{Targets: oneEach(engine.TargetObject(dominus))}); err != nil {
		t.Fatalf("ActivateAbility(1, Vraska, -2) returned unexpected error: %v", err)
	}
	resolveStack(t, g)

	if engine.HasKeyword(g, dominus, engine.KeywordFlying) {
		t.Errorf("Tekuthal has flying, want it lost with all its abilities")
	}
	if !engine.ObjectAsSeen(g, dominus).Supertypes.Has(model.SupertypeLegendary) {
		t.Errorf("Tekuthal isn't legendary, want its supertype kept: it loses card types, not supertypes")
	}
	if engine.HasType(g, dominus, engine.CardTypeCreature) {
		t.Errorf("Tekuthal is still a creature, want it a Treasure artifact")
	}
}
