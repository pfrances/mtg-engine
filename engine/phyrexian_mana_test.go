package engine_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const tezzeretsGambit = "Tezzeret's Gambit"

// payWithLife chooses to pay every Phyrexian mana symbol with 2 life when it can, and the DefaultChooser's choices otherwise.
func payWithLife() engine.Chooser {
	return picker{pick: func(_ *engine.Game, c engine.Choice) []int {
		if c.Purpose.Action != model.ActionPayPhyrexian {
			return nil
		}
		return []int{slices.IndexFunc(c.Options, func(o engine.Option) bool { return o.Kind == engine.OptionKindNumber })}
	}}
}

// gambitSpell puts Tezzeret's Gambit in player 0's hand, with the mana in their pool and the life total.
func gambitSpell(g *engine.Game, life int, mana ...engine.Color) engine.ObjectID {
	id := engine.PutInHand(g, 0, tezzeretsGambit)[0]
	for _, c := range mana {
		engine.AddMana(g, 0, c)
	}
	engine.SetLife(g, 0, life)
	return id
}

// TestRule107_4f_PhyrexianManaSymbolIsPaidWithManaOfItsColor checks 107.4f, 118.3: Tezzeret's Gambit's {U/P} is paid with {U} when the player pays that way; no life is paid.
func TestRule107_4f_PhyrexianManaSymbolIsPaidWithManaOfItsColor(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	spell := gambitSpell(g, 20, engine.ColorColorless, engine.ColorColorless, engine.ColorColorless, engine.ColorBlue)

	if err := g.CastSpell(0, spell, engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, %s) with {3}{U} returned unexpected error: %v", tezzeretsGambit, err)
	}
	if got := g.Life(0); got != 20 {
		t.Errorf("Life(0) = %d, want 20: {U/P} was paid with {U}", got)
	}
	for _, c := range []engine.Color{engine.ColorColorless, engine.ColorBlue} {
		if got := g.ManaInPool(0, c); got != 0 {
			t.Errorf("ManaInPool(0, %v) = %d, want 0: all the mana was spent", c, got)
		}
	}
}

// TestRule107_4f_PhyrexianManaSymbolIsPaidWithTwoLife checks 107.4f, 119.4: with no {U} to spend, {U/P} is paid with 2 life, which the player loses (119.3).
func TestRule107_4f_PhyrexianManaSymbolIsPaidWithTwoLife(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	spell := gambitSpell(g, 20, engine.ColorColorless, engine.ColorColorless, engine.ColorColorless)

	if err := g.CastSpell(0, spell, engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, %s) with {3} and 20 life returned unexpected error: %v", tezzeretsGambit, err)
	}
	if got := g.Life(0); got != 18 {
		t.Errorf("Life(0) = %d, want 18: {U/P} was paid with 2 life", got)
	}
	if got := g.ManaInPool(0, engine.ColorColorless); got != 0 {
		t.Errorf("ManaInPool(0, C) = %d, want 0: {3} was paid", got)
	}
}

// TestRule107_4f_PlayerChoosesHowToPayAPhyrexianManaSymbol checks 107.4f, 601.2h: a player who has {U} and the life may still pay {U/P} with 2 life, and keeps the {U}.
func TestRule107_4f_PlayerChoosesHowToPayAPhyrexianManaSymbol(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhaseWith(t, payWithLife())
	spell := gambitSpell(g, 20, engine.ColorColorless, engine.ColorColorless, engine.ColorColorless, engine.ColorBlue)

	if err := g.CastSpell(0, spell, engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, %s) returned unexpected error: %v", tezzeretsGambit, err)
	}
	if got := g.Life(0); got != 18 {
		t.Errorf("Life(0) = %d, want 18: the player chose to pay 2 life", got)
	}
	if got := g.ManaInPool(0, engine.ColorBlue); got != 1 {
		t.Errorf("ManaInPool(0, U) = %d, want 1: {U} wasn't spent", got)
	}
}

// payWithMana announces that every Phyrexian mana symbol is paid with mana, whatever the player has, and leaves the other choices to the DefaultChooser.
func payWithMana() engine.Chooser {
	return picker{pick: func(_ *engine.Game, c engine.Choice) []int {
		if c.Purpose.Action != model.ActionPayPhyrexian {
			return nil
		}
		return []int{slices.IndexFunc(c.Options, func(o engine.Option) bool { return o.Kind == engine.OptionKindMana })}
	}}
}

// TestRule601_2b_PlayerAnnouncesHowEachPhyrexianManaSymbolIsPaid checks 601.2b, 107.4f: Dismember's two {B/P} are announced one after the other, as mana or 2 life, and each time both ways are offered,
// though the player has no {B}.
func TestRule601_2b_PlayerAnnouncesHowEachPhyrexianManaSymbolIsPaid(t *testing.T) {
	t.Parallel()

	var asked [][]engine.Option
	g := mustNewGameInMainPhaseWith(t, picker{pick: func(_ *engine.Game, c engine.Choice) []int {
		if c.Purpose.Action == model.ActionPayPhyrexian {
			asked = append(asked, c.Options)
		}
		return nil
	}})
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	spell := engine.PutInHand(g, 0, "Dismember")[0]
	engine.AddMana(g, 0, engine.ColorColorless)
	engine.SetLife(g, 0, 20)

	if err := g.CastSpell(0, spell, engine.CastChoices{Targets: oneEach(engine.TargetObject(bears))}); err != nil {
		t.Fatalf("CastSpell(0, Dismember) with 20 life and no {B} returned unexpected error: %v", err)
	}
	want := []engine.Option{{Kind: engine.OptionKindMana, Color: B}, {Kind: engine.OptionKindNumber, Number: 2}}
	if len(asked) != 2 {
		t.Fatalf("the player announced %d times how to pay, want 2: one for each {B/P}", len(asked))
	}
	for i, options := range asked {
		if len(options) != 2 || !slices.Contains(options, want[0]) || !slices.Contains(options, want[1]) {
			t.Errorf("announcement %d offered %v, want %v", i, options, want)
		}
	}
}

// TestRule601_2b_SpellWithPhyrexianManaAnnouncedAsManaNeedsThatMana checks 601.2b, 601.2h, 107.4f: a player who announces {U} for Tezzeret's Gambit's {U/P} without having it can't cast it,
// though 2 life would have paid; nothing is paid.
func TestRule601_2b_SpellWithPhyrexianManaAnnouncedAsManaNeedsThatMana(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhaseWith(t, payWithMana())
	spell := gambitSpell(g, 20, engine.ColorColorless, engine.ColorColorless, engine.ColorColorless)

	err := g.CastSpell(0, spell, engine.CastChoices{})
	if !errors.Is(err, engine.ErrNotEnoughMana) {
		t.Errorf("CastSpell(0, %s) announcing {U} without it error = %v, want %v", tezzeretsGambit, err, engine.ErrNotEnoughMana)
	}
	if got := g.Life(0); got != 20 {
		t.Errorf("Life(0) = %d, want 20: nothing was paid", got)
	}
	if got := g.ManaInPool(0, engine.ColorColorless); got != 3 {
		t.Errorf("ManaInPool(0, C) = %d, want 3: nothing was paid", got)
	}
	if got := g.Stack(); len(got) != 0 {
		t.Errorf("Stack() = %q, want empty", names(g, got))
	}
}

// TestRule602_2b_AbilityWithPhyrexianManaAnnouncedAsLifeNeedsThatLife checks 602.2b, 601.2b, 107.4f, 119.4: a player with 1 life and {W} who announces 2 life for Skrelv's {W/P} can't activate it;
// Skrelv stays untapped and the {W} stays in the pool.
func TestRule602_2b_AbilityWithPhyrexianManaAnnouncedAsLifeNeedsThatLife(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhaseWith(t, payWithLife())
	id, choices := skrelvWithBears(g, 1)
	engine.AddMana(g, 0, W)

	if err := g.ActivateAbility(0, id, 0, choices); !errors.Is(err, engine.ErrNotEnoughLife) {
		t.Errorf("ActivateAbility(0, %s) announcing 2 life with 1 life error = %v, want %v", skrelv, err, engine.ErrNotEnoughLife)
	}
	if tapped, _ := g.IsTapped(id); tapped {
		t.Errorf("IsTapped(%s) = true, want false: nothing was paid", skrelv)
	}
	if got := g.ManaInPool(0, W); got != 1 {
		t.Errorf("ManaInPool(0, W) = %d, want 1: nothing was paid", got)
	}
}

// TestRule119_4_PhyrexianManaSymbolIsPaidWithExactlyTwoLife checks 119.4, 107.4f: a player with exactly 2 life and no {U} pays {U/P} with 2 life, and is left with 0.
func TestRule119_4_PhyrexianManaSymbolIsPaidWithExactlyTwoLife(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	spell := gambitSpell(g, 2, engine.ColorColorless, engine.ColorColorless, engine.ColorColorless)

	if err := g.CastSpell(0, spell, engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, %s) with 2 life returned unexpected error: %v", tezzeretsGambit, err)
	}
	if got := g.Life(0); got != 0 {
		t.Errorf("Life(0) = %d, want 0", got)
	}
}

// TestRule119_4_PhyrexianManaSymbolCantBePaidWithTooLittleLife checks 119.4, 107.4f: a player can't pay 2 life with 1 life, 0 or less, and what they couldn't pay is left as it was.
func TestRule119_4_PhyrexianManaSymbolCantBePaidWithTooLittleLife(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		life int
	}{
		{name: "one_life", life: 1},
		{name: "zero_life", life: 0},
		{name: "negative_life", life: -3},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			spell := gambitSpell(g, tc.life, engine.ColorColorless, engine.ColorColorless, engine.ColorColorless)

			if err := g.CastSpell(0, spell, engine.CastChoices{}); !errors.Is(err, engine.ErrNotEnoughLife) {
				t.Errorf("CastSpell(0, %s) with %d life error = %v, want %v", tezzeretsGambit, tc.life, err, engine.ErrNotEnoughLife)
			}
			if got := g.Life(0); got != tc.life {
				t.Errorf("Life(0) = %d, want %d: nothing was paid", got, tc.life)
			}
			if got := g.ManaInPool(0, engine.ColorColorless); got != 3 {
				t.Errorf("ManaInPool(0, C) = %d, want 3: nothing was paid", got)
			}
			if got := g.Stack(); len(got) != 0 {
				t.Errorf("Stack() = %q, want empty", names(g, got))
			}
		})
	}
}

// TestRule119_4_PlayerWithNegativeLifeCanPayAPhyrexianManaSymbolWithMana checks 119.4, 107.4f: a cost that has the player pay no life can be paid at a negative life total:
// Tezzeret's Gambit paid with {U} at -3 life is cast, and the life total is left as it was.
func TestRule119_4_PlayerWithNegativeLifeCanPayAPhyrexianManaSymbolWithMana(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	spell := gambitSpell(g, -3, engine.ColorColorless, engine.ColorColorless, engine.ColorColorless, engine.ColorBlue)

	if err := g.CastSpell(0, spell, engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, %s) paid with {U} at -3 life returned unexpected error: %v", tezzeretsGambit, err)
	}
	if got := g.Life(0); got != -3 {
		t.Errorf("Life(0) = %d, want -3: no life was paid", got)
	}
}

// TestRule118_3_NotEnoughManaForTheRestOfAPhyrexianCostIsNotALifeProblem checks 118.3, 107.4f: life can't pay the generic part of the cost, so with {2} and plenty of life
// the player lacks mana, not life.
func TestRule118_3_NotEnoughManaForTheRestOfAPhyrexianCostIsNotALifeProblem(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	spell := gambitSpell(g, 20, engine.ColorColorless, engine.ColorColorless)

	if err := g.CastSpell(0, spell, engine.CastChoices{}); !errors.Is(err, engine.ErrNotEnoughMana) {
		t.Errorf("CastSpell(0, %s) with {2} error = %v, want %v", tezzeretsGambit, err, engine.ErrNotEnoughMana)
	}
}

// TestRule601_2g_PayabilitySearchSeesLifeAsAWayToPay checks 601.2g, 107.4f, 119.4: Actions offers Tezzeret's Gambit as payable with four lands, or with three lands and 2 life,
// and not with three lands and 1 life, or with two lands whatever the life.
func TestRule601_2g_PayabilitySearchSeesLifeAsAWayToPay(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		lands   int
		life    int
		payable bool
	}{
		{name: "four_lands", lands: 4, life: 1, payable: true},
		{name: "three_lands_and_two_life", lands: 3, life: 2, payable: true},
		{name: "three_lands_and_one_life", lands: 3, life: 1},
		{name: "two_lands_and_plenty_of_life", lands: 2, life: 20},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			for range tc.lands {
				engine.PutOntoBattlefield(g, 0, "Island")
			}
			gambitSpell(g, tc.life)

			offers := castOffers(g, 0, tezzeretsGambit)
			if len(offers) != 1 || offers[0].Payable != tc.payable {
				t.Errorf("Actions(0) to cast %s = %v, want one, Payable %t", tezzeretsGambit, offers, tc.payable)
			}
		})
	}
}

// TestRule107_4f_ActionShowsThePhyrexianManaSymbolInTheCost checks 107.4f, 601.2f: the cost Actions offers has the Phyrexian mana symbol in it, not as {U} or as life.
func TestRule107_4f_ActionShowsThePhyrexianManaSymbolInTheCost(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	gambitSpell(g, 20)
	want := engine.Cost{Mana: engine.ManaCost{Generic: 3, Phyrexian: engine.Mana{engine.ColorBlue: 1}}}

	wantOffers(t, g, tezzeretsGambit, castOffer{Way: engine.CastWay{From: model.ZoneHand}, Cost: want})
}

// TestRule202_3_PhyrexianManaSymbolCountsInTheManaValueOfTheSpell checks 202.3, 107.4f: Tezzeret's Gambit, {3}{U/P}, has mana value 4 in the hand and on the stack.
func TestRule202_3_PhyrexianManaSymbolCountsInTheManaValueOfTheSpell(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	spell := gambitSpell(g, 20, engine.ColorColorless, engine.ColorColorless, engine.ColorColorless)
	if got := engine.ManaValue(g, spell); got != 4 {
		t.Errorf("ManaValue(%s in hand) = %d, want 4", tezzeretsGambit, got)
	}
	if err := g.CastSpell(0, spell, engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, %s) returned unexpected error: %v", tezzeretsGambit, err)
	}
	if got := engine.ManaValue(g, spell); got != 4 {
		t.Errorf("ManaValue(%s on the stack) = %d, want 4", tezzeretsGambit, got)
	}
}

// TestRule202_2_PhyrexianManaSymbolGivesTheSpellItsColor checks 202.2, 105.2, 107.4f: Tezzeret's Gambit is blue, though it was paid with life.
func TestRule202_2_PhyrexianManaSymbolGivesTheSpellItsColor(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	spell := gambitSpell(g, 20, engine.ColorColorless, engine.ColorColorless, engine.ColorColorless)
	blue := model.NewColors(model.ColorBlue)
	if got := engine.Colors(g, spell); got != blue {
		t.Errorf("Colors(%s in hand) = %v, want %v", tezzeretsGambit, got, blue)
	}
	if err := g.CastSpell(0, spell, engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, %s) returned unexpected error: %v", tezzeretsGambit, err)
	}
	if got := engine.Colors(g, spell); got != blue {
		t.Errorf("Colors(%s paid with life) = %v, want %v", tezzeretsGambit, got, blue)
	}
}

// TestRule903_4_PhyrexianManaSymbolIsInTheColorIdentity checks 903.4, 107.4f: the color identity of a card has the color of the Phyrexian mana symbols in its mana cost, and no other.
func TestRule903_4_PhyrexianManaSymbolIsInTheColorIdentity(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	if got, want := engine.ColorIdentity(g, tezzeretsGambit), model.NewColors(model.ColorBlue); got != want {
		t.Errorf("ColorIdentity(%s) = %v, want %v", tezzeretsGambit, got, want)
	}
	if got, want := engine.ColorIdentity(g, "Dismember"), model.NewColors(model.ColorBlack); got != want {
		t.Errorf("ColorIdentity(Dismember) = %v, want %v", got, want)
	}
}

// TestRule107_4f_EachPhyrexianManaSymbolIsPaidOnItsOwn checks 107.4f, 118.3, 119.4: Dismember's {1}{B/P}{B/P} is paid with each symbol on its own, one with {B} and one with 2 life
// when the player has a single {B}, both with 4 life when they have none.
func TestRule107_4f_EachPhyrexianManaSymbolIsPaidOnItsOwn(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		life     int
		mana     []engine.Color
		wantLife int
	}{
		{name: "both_with_mana", life: 20, mana: []engine.Color{engine.ColorColorless, B, B}, wantLife: 20},
		{name: "one_with_each", life: 20, mana: []engine.Color{engine.ColorColorless, B}, wantLife: 18},
		{name: "both_with_life", life: 20, mana: []engine.Color{engine.ColorColorless}, wantLife: 16},
		{name: "both_with_exactly_four_life", life: 4, mana: []engine.Color{engine.ColorColorless}, wantLife: 0},
		{name: "three_life_and_one_black", life: 3, mana: []engine.Color{engine.ColorColorless, B}, wantLife: 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
			spell := engine.PutInHand(g, 0, "Dismember")[0]
			for _, c := range tc.mana {
				engine.AddMana(g, 0, c)
			}
			engine.SetLife(g, 0, tc.life)

			if err := g.CastSpell(0, spell, engine.CastChoices{Targets: oneEach(engine.TargetObject(bears))}); err != nil {
				t.Fatalf("CastSpell(0, Dismember) with %d life and %v returned unexpected error: %v", tc.life, tc.mana, err)
			}
			if got := g.Life(0); got != tc.wantLife {
				t.Errorf("Life(0) = %d, want %d", got, tc.wantLife)
			}
		})
	}
}

// TestRule119_4_TwoPhyrexianManaSymbolsCantBePaidWithThreeLife checks 119.4, 107.4f: with 3 life and no {B}, Dismember's two {B/P} need 4 life: it isn't cast, and nothing is paid.
func TestRule119_4_TwoPhyrexianManaSymbolsCantBePaidWithThreeLife(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	spell := engine.PutInHand(g, 0, "Dismember")[0]
	engine.AddMana(g, 0, engine.ColorColorless)
	engine.SetLife(g, 0, 3)

	if err := g.CastSpell(0, spell, engine.CastChoices{Targets: oneEach(engine.TargetObject(bears))}); !errors.Is(err, engine.ErrNotEnoughLife) {
		t.Errorf("CastSpell(0, Dismember) with 3 life and no {B} error = %v, want %v", err, engine.ErrNotEnoughLife)
	}
	if got := g.Life(0); got != 3 {
		t.Errorf("Life(0) = %d, want 3: nothing was paid", got)
	}
}

// TestRule613_4c_DismemberGivesMinusFiveMinusFive checks 613.4c, 107.4f: Dismember, paid with 4 life, makes Colossal Dreadmaw, 6/6, a 1/1 until end of turn.
func TestRule613_4c_DismemberGivesMinusFiveMinusFive(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	dreadmaw := engine.PutOntoBattlefield(g, 1, "Colossal Dreadmaw")
	spell := engine.PutInHand(g, 0, "Dismember")[0]
	engine.AddMana(g, 0, engine.ColorColorless)

	if err := g.CastSpell(0, spell, engine.CastChoices{Targets: oneEach(engine.TargetObject(dreadmaw))}); err != nil {
		t.Fatalf("CastSpell(0, Dismember) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	wantPower(t, g, dreadmaw, 1, 1, "Colossal Dreadmaw after Dismember")
}

// TestRule704_5f_DismemberKillsACreatureWithToughnessFive checks 704.5f, 613.4c: Dismember's -5/-5 leaves Necrogen Rotpriest, 1/5, with toughness 0, so it dies.
func TestRule704_5f_DismemberKillsACreatureWithToughnessFive(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	rotpriest := engine.PutOntoBattlefield(g, 1, "Necrogen Rotpriest")
	spell := engine.PutInHand(g, 0, "Dismember")[0]
	engine.AddMana(g, 0, engine.ColorColorless)

	if err := g.CastSpell(0, spell, engine.CastChoices{Targets: oneEach(engine.TargetObject(rotpriest))}); err != nil {
		t.Fatalf("CastSpell(0, Dismember) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := g.Graveyard(1); !slices.Contains(names(g, got), "Necrogen Rotpriest") {
		t.Errorf("Graveyard(1) = %q, want Necrogen Rotpriest in it", names(g, got))
	}
}

// TestRule701_34a_TezzeretsGambitDrawsTwoCardsThenProliferates checks 701.34a, 121.1: Tezzeret's Gambit, paid with 2 life, resolves by drawing two cards, then proliferating:
// the poison counter of an opponent becomes two.
func TestRule701_34a_TezzeretsGambitDrawsTwoCardsThenProliferates(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.GivePoisonCounters(g, 1, 1)
	spell := gambitSpell(g, 20, engine.ColorColorless, engine.ColorColorless, engine.ColorColorless)
	if err := g.CastSpell(0, spell, engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, %s) returned unexpected error: %v", tezzeretsGambit, err)
	}
	handBefore := len(g.Hand(0))

	mustResolveStack(t, g)

	if got := len(g.Hand(0)) - handBefore; got != 2 {
		t.Errorf("cards drawn = %d, want 2", got)
	}
	if got := g.PoisonCounters(1); got != 2 {
		t.Errorf("PoisonCounters(1) = %d, want 2: proliferate adds one", got)
	}
}

const skrelv = "Skrelv, Defector Mite"

// skrelvWithBears puts Skrelv, Defector Mite and Grizzly Bears under player 0's control, and returns Skrelv and the choices to activate its ability, targeting the Bears.
func skrelvWithBears(g *engine.Game, life int) (engine.ObjectID, engine.CastChoices) {
	id := engine.PutOntoBattlefield(g, 0, skrelv)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.SetLife(g, 0, life)
	return id, engine.CastChoices{Targets: oneEach(engine.TargetObject(bears))}
}

// TestRule602_2b_PhyrexianManaSymbolOfAnActivatedAbilityIsPaidWithManaOrLife checks 602.2b, 107.4f, 119.4: Skrelv's "{W/P}, {T}: ..." is paid with {W} or with 2 life, and taps it either way.
func TestRule602_2b_PhyrexianManaSymbolOfAnActivatedAbilityIsPaidWithManaOrLife(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		life     int
		mana     []engine.Color
		wantLife int
	}{
		{name: "with_mana", life: 20, mana: []engine.Color{W}, wantLife: 20},
		{name: "with_life", life: 20, wantLife: 18},
		{name: "one_life_but_mana", life: 1, mana: []engine.Color{W}, wantLife: 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			id, choices := skrelvWithBears(g, tc.life)
			for _, c := range tc.mana {
				engine.AddMana(g, 0, c)
			}

			if err := g.ActivateAbility(0, id, 0, choices); err != nil {
				t.Fatalf("ActivateAbility(0, %s) with %d life and %v returned unexpected error: %v", skrelv, tc.life, tc.mana, err)
			}
			if got := g.Life(0); got != tc.wantLife {
				t.Errorf("Life(0) = %d, want %d", got, tc.wantLife)
			}
			if tapped, _ := g.IsTapped(id); !tapped {
				t.Errorf("IsTapped(%s) = false, want true", skrelv)
			}
			if got := g.ManaInPool(0, W); got != 0 {
				t.Errorf("ManaInPool(0, W) = %d, want 0", got)
			}
		})
	}
}

// TestRule602_2b_AbilityWithPhyrexianManaSymbolCantBeActivatedWithoutManaOrLife checks 602.2b, 107.4f, 119.4: with 1 life and no {W}, Skrelv's ability can't be activated, and Skrelv stays untapped.
func TestRule602_2b_AbilityWithPhyrexianManaSymbolCantBeActivatedWithoutManaOrLife(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	id, choices := skrelvWithBears(g, 1)

	if err := g.ActivateAbility(0, id, 0, choices); !errors.Is(err, engine.ErrNotEnoughLife) {
		t.Errorf("ActivateAbility(0, %s) with 1 life and no {W} error = %v, want %v", skrelv, err, engine.ErrNotEnoughLife)
	}
	if got := g.Life(0); got != 1 {
		t.Errorf("Life(0) = %d, want 1: nothing was paid", got)
	}
	if tapped, _ := g.IsTapped(id); tapped {
		t.Errorf("IsTapped(%s) = true, want false: nothing was paid", skrelv)
	}
}

// TestRule601_2g_PayabilitySearchSeesLifeAsAWayToPayAnAbility checks 601.2g, 602.2b, 107.4f, 119.4: Actions lists Skrelv's ability as payable with a Plains to tap for {W} or with 2 life,
// and not with 1 life and no Plains.
func TestRule601_2g_PayabilitySearchSeesLifeAsAWayToPayAnAbility(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		plains  bool
		life    int
		payable bool
	}{
		{name: "plains_and_one_life", plains: true, life: 1, payable: true},
		{name: "two_life", life: 2, payable: true},
		{name: "one_life", life: 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			id, _ := skrelvWithBears(g, tc.life)
			if tc.plains {
				engine.PutOntoBattlefield(g, 0, "Plains")
			}

			for _, a := range g.Actions(0) {
				if a.Kind == engine.ActionKindActivate && a.Object == id {
					if a.Payable != tc.payable {
						t.Errorf("Actions(0) to activate %s: Payable = %t, want %t", skrelv, a.Payable, tc.payable)
					}
					return
				}
			}
			t.Errorf("Actions(0) offers no activation of %s", skrelv)
		})
	}
}

// TestRule609_4b_PhyrexianManaSymbolIsPaidWithManaOfAnyType checks 609.4b, 107.4f: Hostage Taker lets mana of any type be spent to cast the exiled Porcelain Legionnaire, {2}{W/P},
// so three {B} pay it all, the {W/P} included, without 2 life.
func TestRule609_4b_PhyrexianManaSymbolIsPaidWithManaOfAnyType(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 1, "Porcelain Legionnaire")
	mustCastID(t, g, 0, engine.PutInHand(g, 0, "Hostage Taker")[0], engine.CastChoices{}, U, B, B, B)
	mustResolveStack(t, g) // the creature, then its trigger: Porcelain Legionnaire is the only legal target
	engine.SetLife(g, 0, 20)
	for range 3 {
		engine.AddMana(g, 0, B)
	}

	var cast engine.Action
	for _, a := range g.Actions(0) {
		if a.Kind == engine.ActionKindCast && g.Name(a.Object) == "Porcelain Legionnaire" {
			cast = a
		}
	}
	if !cast.Payable {
		t.Fatalf("Actions(0) to cast Porcelain Legionnaire with three {B}: Payable = false, want true")
	}
	if err := g.CastSpell(0, cast.Object, engine.CastChoices{Proposal: cast.Proposal}); err != nil {
		t.Fatalf("CastSpell(0, Porcelain Legionnaire) with three {B} returned unexpected error: %v", err)
	}
	if got := g.Life(0); got != 20 {
		t.Errorf("Life(0) = %d, want 20: {W/P} was paid with {B}", got)
	}
	if got := g.ManaInPool(0, B); got != 0 {
		t.Errorf("ManaInPool(0, B) = %d, want 0: all of it was spent", got)
	}
}

// TestRule115_1_SkrelvsAbilityCantTargetSkrelv checks 115.1, 602.2b: "Another target creature you control": Skrelv, Defector Mite is a creature its controller controls, but not another one,
// so activating its ability with Skrelv as the target is illegal and costs nothing.
func TestRule115_1_SkrelvsAbilityCantTargetSkrelv(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	id, _ := skrelvWithBears(g, 20)
	engine.AddMana(g, 0, W)

	err := g.ActivateAbility(0, id, 0, engine.CastChoices{Targets: oneEach(engine.TargetObject(id))})
	if !errors.Is(err, engine.ErrIllegalTarget) {
		t.Errorf("ActivateAbility(0, %s) targeting itself error = %v, want %v", skrelv, err, engine.ErrIllegalTarget)
	}
	if tapped, _ := g.IsTapped(id); tapped {
		t.Errorf("IsTapped(%s) = true, want false: nothing was paid", skrelv)
	}
	if got := g.ManaInPool(0, W); got != 1 {
		t.Errorf("ManaInPool(0, W) = %d, want 1: nothing was paid", got)
	}
}

// TestRule601_2b_CastRefusedForManaIsRefusedBeforeAnyChoiceIsWaitedFor checks 601.2b, 601.2f, 118.3, and #133: Porcelain Legionnaire, {2}{W/P}, with no mana in the pool is refused for it
// whether the chooser waits or not, and the game is not left waiting on how to pay the {W/P}.
func TestRule601_2b_CastRefusedForManaIsRefusedBeforeAnyChoiceIsWaitedFor(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		chooser engine.Chooser
	}{
		{name: "immediate_chooser", chooser: engine.DefaultChooser{}},
		{name: "waiting_chooser", chooser: waiter{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhaseWith(t, tc.chooser)
			legionnaire := engine.PutInHand(g, 0, "Porcelain Legionnaire")[0]

			if err := g.CastSpell(0, legionnaire, engine.CastChoices{}); !errors.Is(err, engine.ErrNotEnoughMana) {
				t.Errorf("CastSpell(0, Porcelain Legionnaire) with no mana error = %v, want %v", err, engine.ErrNotEnoughMana)
			}
			if c, ok := g.Waiting(); ok {
				t.Errorf("Waiting() = %+v, want no choice: the cast was refused", c)
			}
			if got := g.Hand(0); !slices.Contains(got, legionnaire) {
				t.Errorf("Hand(0) = %v, want it to hold Porcelain Legionnaire: the cast was refused", got)
			}
		})
	}
}

// TestRule601_2b_CastRefusedAfterAChoiceWaitedForIsRefusedAsIfItWasMadeAtOnce checks 601.2b, 119.4, and #133: with 3 life, {1} and {B}, a player who has the game wait and pays both of Dismember's {B/P} with life
// is refused for the life, which the answer to the second choice shows: Answer returns the refusal the immediate chooser's CastSpell does, not [engine.ErrNotDeterministic], the game doesn't wait on,
// and nothing was paid.
func TestRule601_2b_CastRefusedAfterAChoiceWaitedForIsRefusedAsIfItWasMadeAtOnce(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhaseWith(t, waiter{})
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	spell := engine.PutInHand(g, 0, "Dismember")[0]
	engine.AddMana(g, 0, engine.ColorColorless)
	engine.AddMana(g, 0, B)
	engine.SetLife(g, 0, 3)
	answerWithLife := func() error {
		c, ok := g.Waiting()
		if !ok {
			t.Fatalf("Waiting() = none, want the choice of how to pay a {B/P}")
		}
		return g.Answer([]int{slices.IndexFunc(c.Options, func(o engine.Option) bool { return o.Kind == engine.OptionKindNumber })})
	}

	if err := g.CastSpell(0, spell, engine.CastChoices{Targets: oneEach(engine.TargetObject(bears))}); err != nil {
		t.Fatalf("CastSpell(0, Dismember) returned unexpected error: %v", err)
	}
	if err := answerWithLife(); err != nil {
		t.Fatalf("Answer(life) the first time returned unexpected error: %v", err)
	}
	err := answerWithLife()
	if !errors.Is(err, engine.ErrNotEnoughLife) || errors.Is(err, engine.ErrNotDeterministic) {
		t.Errorf("Answer(life) the second time error = %v, want %v and not %v", err, engine.ErrNotEnoughLife, engine.ErrNotDeterministic)
	}
	if c, ok := g.Waiting(); ok {
		t.Errorf("Waiting() = %+v, want no choice: the cast was refused", c)
	}
	if got := g.Hand(0); !slices.Contains(got, spell) {
		t.Errorf("Hand(0) = %v, want it to hold Dismember: the cast was refused", got)
	}
	if got, want := g.Life(0), 3; got != want {
		t.Errorf("Life(0) = %d, want %d: nothing was paid", got, want)
	}
	if got := g.ManaInPool(0, B); got != 1 {
		t.Errorf("ManaInPool(0, B) = %d, want 1: nothing was paid", got)
	}
}

// waitingForHowToPay has the game wait for the choices of how to pay a Phyrexian mana symbol, and pay generic mana with the colorless mana first, as the options are in order.
func waitingForHowToPay() engine.Chooser {
	return waiter{pick: func(_ *engine.Game, c engine.Choice) []int {
		if c.Purpose.Action != model.ActionPayMana {
			return nil
		}
		return slices.Collect(func(yield func(int) bool) {
			for i := range c.Least {
				if !yield(i) {
					return
				}
			}
		})
	}}
}

// answerPhyrexianWithLife answers the choice the game waits for of how to pay a Phyrexian mana symbol, with 2 life, and returns the error of Answer.
func answerPhyrexianWithLife(t *testing.T, g *engine.Game) error {
	t.Helper()

	c, ok := g.Waiting()
	if !ok || c.Purpose.Action != model.ActionPayPhyrexian {
		t.Fatalf("Waiting() = %+v, %t, want the choice of how to pay a Phyrexian mana symbol", c, ok)
	}
	return g.Answer([]int{slices.IndexFunc(c.Options, func(o engine.Option) bool { return o.Kind == engine.OptionKindNumber })})
}

// castLegionnaireWithLife has player 0 cast the Porcelain Legionnaire, whose {W/P} the game waits for, and pay the {W/P} with 2 life.
func castLegionnaireWithLife(t *testing.T, g *engine.Game, legionnaire engine.ObjectID) {
	t.Helper()

	if err := g.CastSpell(0, legionnaire, engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Porcelain Legionnaire) returned unexpected error: %v", err)
	}
	if err := answerPhyrexianWithLife(t, g); err != nil {
		t.Fatalf("Answer(life) for Porcelain Legionnaire returned unexpected error: %v", err)
	}
}

// castDismemberRefusedForLife has player 0, with 3 life and a {B}, cast Dismember on the target and pay both {B/P} with life, which the answer to the second choice shows to be refused for it (119.4).
func castDismemberRefusedForLife(t *testing.T, g *engine.Game, dismember engine.ObjectID, target engine.ObjectID) {
	t.Helper()

	if err := g.CastSpell(0, dismember, engine.CastChoices{Targets: oneEach(engine.TargetObject(target))}); err != nil {
		t.Fatalf("CastSpell(0, Dismember) returned unexpected error: %v", err)
	}
	if err := answerPhyrexianWithLife(t, g); err != nil {
		t.Fatalf("Answer(life) the first time returned unexpected error: %v", err)
	}
	if err := answerPhyrexianWithLife(t, g); !errors.Is(err, engine.ErrNotEnoughLife) {
		t.Fatalf("Answer(life) the second time error = %v, want %v", err, engine.ErrNotEnoughLife)
	}
	if c, ok := g.Waiting(); ok {
		t.Fatalf("Waiting() = %+v, want no choice: the cast was refused", c)
	}
}

// TestRule601_2b_AnActAfterARefusedAnswerIsDoneWithoutTheRefusedOne checks 601.2b, 119.4, and #133: once the answer to Dismember's second {B/P} is refused for life, the cast is out of the game's journal,
// so that the answer to the choice of the next act, casting the Porcelain Legionnaire, is not an attempt to do the refused cast again, which would be [engine.ErrNotDeterministic].
func TestRule601_2b_AnActAfterARefusedAnswerIsDoneWithoutTheRefusedOne(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhaseWith(t, waitingForHowToPay())
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	dismember := engine.PutInHand(g, 0, "Dismember")[0]
	legionnaire := engine.PutInHand(g, 0, "Porcelain Legionnaire")[0]
	engine.AddMana(g, 0, engine.ColorColorless)
	engine.AddMana(g, 0, B)
	engine.SetLife(g, 0, 3)

	castDismemberRefusedForLife(t, g, dismember, bears)
	castLegionnaireWithLife(t, g, legionnaire)

	if got := names(g, g.Stack()); !slices.Contains(got, "Porcelain Legionnaire") {
		t.Errorf("Stack() = %q, want it to hold Porcelain Legionnaire", got)
	}
	if got := g.Life(0); got != 1 {
		t.Errorf("Life(0) = %d, want 1: the Legionnaire's {W/P} was paid with 2 life, and Dismember's cast was refused", got)
	}
}

// TestRule601_2b_AnswersOfEarlierActsSurviveARefusedAnswer checks 601.2b, 119.4, and #133: with the Porcelain Legionnaire cast with a choice answered, then Dismember refused after the answers to its choices,
// the answer to the choice of a third act, a second Legionnaire, doesn't lose the answer to the first: its cast is done again with it, as the game keeps the answers of the acts before the refused one.
func TestRule601_2b_AnswersOfEarlierActsSurviveARefusedAnswer(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhaseWith(t, waitingForHowToPay())
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	first, second := engine.PutInHand(g, 0, "Porcelain Legionnaire")[0], engine.PutInHand(g, 0, "Porcelain Legionnaire")[0]
	dismember := engine.PutInHand(g, 0, "Dismember")[0]
	for range 3 {
		engine.AddMana(g, 0, engine.ColorColorless)
	}
	engine.AddMana(g, 0, B)
	engine.SetLife(g, 0, 5)

	castLegionnaireWithLife(t, g, first)
	passAll(g) // it resolves
	castDismemberRefusedForLife(t, g, dismember, bears)
	castLegionnaireWithLife(t, g, second)

	if got := names(g, g.Stack()); !slices.Contains(got, "Porcelain Legionnaire") {
		t.Errorf("Stack() = %q, want it to hold the second Porcelain Legionnaire", got)
	}
	if got := permanentNames(g, 0); !slices.Contains(got, "Porcelain Legionnaire") {
		t.Errorf("Permanents(0) = %q, want them to hold the first Porcelain Legionnaire, cast again with its answer", got)
	}
	if got := g.Life(0); got != 1 {
		t.Errorf("Life(0) = %d, want 1: each Legionnaire's {W/P} was paid with 2 life, and Dismember's cast was refused", got)
	}
}

// TestRule601_2f_CostRefusedAtTheStageItFailsAt checks 601.2f, 601.2h, 107.3: a cost the cast can't pay is refused at the stage of payment, as with no mana for Porcelain Legionnaire's {2},
// and a value of X for a total cost without X, as a card that replaces its cost by one without X (118.9d) has, at the stage of the cost.
func TestRule601_2f_CostRefusedAtTheStageItFailsAt(t *testing.T) {
	t.Parallel()

	noX := xSorceryWith(model.CopiableValues{Cast: func(model.View, model.Casting, model.Cost) model.Cost {
		return model.Cost{Mana: model.ManaCost{Symbols: model.Mana{model.ColorBlue: 1}}}
	}})
	tests := []struct {
		name      string
		setup     func(g *engine.Game) (engine.ObjectID, engine.CastChoices)
		wantStage engine.CastStage
		wantErr   error
	}{
		{
			name: "no_mana_for_the_cost",
			setup: func(g *engine.Game) (engine.ObjectID, engine.CastChoices) {
				return engine.PutInHand(g, 0, "Porcelain Legionnaire")[0], engine.CastChoices{}
			},
			wantStage: engine.CastStagePayment, wantErr: engine.ErrNotEnoughMana,
		},
		{
			name: "x_for_a_total_cost_without_x",
			setup: func(g *engine.Game) (engine.ObjectID, engine.CastChoices) {
				engine.AddMana(g, 0, engine.ColorBlue)
				return engine.PutCardInHand(g, 0, noX), engine.CastChoices{X: 2}
			},
			wantStage: engine.CastStageCost, wantErr: engine.ErrIllegalX,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			id, choices := tc.setup(g)

			wantStage(t, g.CastSpell(0, id, choices), tc.wantStage, tc.wantErr)
		})
	}
}

// TestRule602_2b_ActivationRefusedForLifeIsRefusedBeforeAnyChoiceIsWaitedFor checks 602.2b, 119.4, and #133: Skrelv, Defector Mite's {W/P}, {T} with no {W} and 1 life is refused for the life
// whether the chooser waits or not, and the game is not left waiting on how to pay the {W/P}.
func TestRule602_2b_ActivationRefusedForLifeIsRefusedBeforeAnyChoiceIsWaitedFor(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		chooser engine.Chooser
	}{
		{name: "immediate_chooser", chooser: engine.DefaultChooser{}},
		{name: "waiting_chooser", chooser: waiter{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhaseWith(t, tc.chooser)
			skrelv := engine.PutOntoBattlefield(g, 0, "Skrelv, Defector Mite")
			bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
			engine.SetLife(g, 0, 1)

			err := g.ActivateAbility(0, skrelv, 0, engine.CastChoices{Targets: oneEach(engine.TargetObject(bears))})
			wantStage(t, err, engine.CastStagePayment, engine.ErrNotEnoughLife)
			if c, ok := g.Waiting(); ok {
				t.Errorf("Waiting() = %+v, want no choice: the activation was refused", c)
			}
			if tapped, _ := g.IsTapped(skrelv); tapped {
				t.Errorf("IsTapped(Skrelv) = true, want false: the activation was refused")
			}
		})
	}
}
