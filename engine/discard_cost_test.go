package engine_test

// Thrill of Possibility: "As an additional cost to cast this spell, discard a card. Draw two cards."
// Seismic Assault: "Discard a land card: Seismic Assault deals 2 damage to any target."

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const (
	thrill  = "Thrill of Possibility"
	seismic = "Seismic Assault"
)

// discardCostStart is a game in player 0's main phase, where player 0 has the cards in hand, two cards to draw, lands to cast them with and the permanents, and player 1 nothing.
func discardCostStart(hand []string, permanents ...string) engine.Start {
	s := engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: hand, Library: engine.NewLibrary("Island", "Forest")}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Mountain"}, {Card: "Mountain"}},
	}
	for _, p := range permanents {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: p})
	}
	return s
}

// TestRule118_8_ASpellWithADiscardAsAnAdditionalCostHasItsCasterDiscardACardTheyName checks 118.8, 601.2b, 601.2h: Thrill of Possibility's caster names one card
// of their hand as they cast it, which is in their graveyard before the spell resolves.
func TestRule118_8_ASpellWithADiscardAsAnAdditionalCostHasItsCasterDiscardACardTheyName(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, discardCostStart([]string{thrill, "Grizzly Bears", "Hill Giant"}))
	spell, giant := inHand(t, g, 0, thrill), inHand(t, g, 0, "Hill Giant")

	if got, want := names(g, g.CastOptions(0, spell, engine.CastChoices{}).Paid), []string{"Grizzly Bears", "Hill Giant"}; !slices.Equal(got, want) {
		t.Errorf("CastOptions(0, Thrill).Paid = %q, want %q: the spell isn't in the hand as it is paid for", got, want)
	}
	if err := g.CastSpell(0, spell, naming(giant)); err != nil {
		t.Fatalf("CastSpell(0, Thrill) returned unexpected error: %v", err)
	}
	if got, want := names(g, g.Graveyard(0)), []string{"Hill Giant"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(0) = %q with the spell on the stack, want %q", got, want)
	}
	resolveStack(t, g)

	if got, want := sorted(g, g.Hand(0)), []string{"Forest", "Grizzly Bears", "Island"}; !slices.Equal(got, want) {
		t.Errorf("Hand(0) = %q, want %q", got, want)
	}
}

// TestRule118_3_ADiscardThatCantBePaidKeepsTheSpellFromBeingCast checks 118.3, 601.2h: with no other card in hand, Thrill of Possibility can't be cast, and naming itself
// or no card for the cost is refused.
func TestRule118_3_ADiscardThatCantBePaidKeepsTheSpellFromBeingCast(t *testing.T) {
	t.Parallel()

	alone := mustStartAt(t, engine.Config{}, discardCostStart([]string{thrill}))
	spell := inHand(t, alone, 0, thrill)
	if mustPayable(t, alone, spell) {
		t.Error("Actions(0) lists Thrill alone in hand as payable, want not")
	}
	for _, choices := range []engine.CastChoices{{}, naming(spell)} {
		if err := alone.CastSpell(0, spell, choices); !errors.Is(err, engine.ErrIllegalPaid) {
			t.Errorf("CastSpell(0, Thrill) naming %v = %v, want %v", choices.Paid, err, engine.ErrIllegalPaid)
		}
	}

	held := mustStartAt(t, engine.Config{}, discardCostStart([]string{thrill, "Hill Giant"}))
	if !mustPayable(t, held, inHand(t, held, 0, thrill)) {
		t.Error("Actions(0) lists Thrill with a card to discard as not payable, want payable")
	}
}

// TestRule602_2b_AnAbilityDiscardsACardOfTheKindItsCostNames checks 602.2b, 601.2b: Seismic Assault discards a land card, which is in the graveyard as its ability goes on
// the stack; a card that isn't a land can't be named, and with none in hand the ability can't be activated.
func TestRule602_2b_AnAbilityDiscardsACardOfTheKindItsCostNames(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, discardCostStart([]string{"Grizzly Bears", "Forest"}, seismic))
	assault := g.Permanents(0)[2]
	bear, forest := inHand(t, g, 0, "Grizzly Bears"), inHand(t, g, 0, "Forest")
	face := func(c model.ObjectID) engine.CastChoices {
		return engine.CastChoices{Targets: oneEach(model.TargetPlayer(1)), Paid: []model.ObjectID{c}}
	}

	if got, want := names(g, g.ActivationOptions(0, assault, engine.AbilityAt(g, assault, 0), engine.CastChoices{}).Paid), []string{"Forest"}; !slices.Equal(got, want) {
		t.Errorf("ActivationOptions(0, Seismic Assault).Paid = %q, want %q", got, want)
	}
	if err := g.ActivateAbility(0, assault, 0, face(bear)); !errors.Is(err, engine.ErrIllegalPaid) {
		t.Errorf("ActivateAbility(0, Seismic Assault) discarding a creature card = %v, want %v", err, engine.ErrIllegalPaid)
	}
	if err := g.ActivateAbility(0, assault, 0, face(forest)); err != nil {
		t.Fatalf("ActivateAbility(0, Seismic Assault) returned unexpected error: %v", err)
	}
	if got, want := names(g, g.Graveyard(0)), []string{"Forest"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(0) = %q with the ability on the stack, want %q", got, want)
	}
	resolveStack(t, g)

	if got := g.Life(1); got != 18 {
		t.Errorf("Life(1) = %d, want 18", got)
	}
	if a := offered(g, 0, assault); len(a) != 1 || a[0].Payable {
		t.Errorf("Actions(0) offers %+v with no land card left, want the ability listed as not payable", a)
	}
}
