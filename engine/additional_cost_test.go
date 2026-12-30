package engine_test

// The additional cost a player chooses among several for a spell, "discard a card or pay 3 life" (118.8, 601.2b).

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// The additional costs of Bitter Triumph, in the order printed.
const (
	discardACard = iota
	pay3Life
	noSuchCost
)

// additionalCostGame has player 0, in their main phase, hold Bitter Triumph and the other cards, with its mana in their pool and the test's own cards in the catalog,
// and player 1 control Grizzly Bears.
func additionalCostGame(t *testing.T, chooser engine.Chooser, own []*model.OracleCard, others ...string) (g *engine.Game, triumph, bears model.ObjectID) {
	t.Helper()

	s := startAt(model.StepPrecombatMain)
	s.Players[0].Hand = append([]string{"Bitter Triumph"}, others...)
	g = mustStartAt(t, engine.Config{Catalog: mustCatalog(t, own...), Chooser: chooser}, s)
	engine.AddMana(g, 0, model.ColorBlack)
	engine.AddMana(g, 0, model.ColorColorless)
	bears = engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	return g, g.Hand(0)[0], bears
}

// TestRule601_2b_TheAdditionalCostAnnouncedAsTheSpellIsCastIsTheOnePaid checks 601.2b, 601.2h: of "discard a card or pay 3 life", only the cost announced is paid.
func TestRule601_2b_TheAdditionalCostAnnouncedAsTheSpellIsCastIsTheOnePaid(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		choice    int
		life      int
		handAfter int
	}{
		{name: "discard a card", choice: discardACard, life: 20},
		{name: "pay 3 life", choice: pay3Life, life: 17, handAfter: 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g, triumph, bears := additionalCostGame(t, nil, nil, "Island")
			choices := engine.CastChoices{Targets: oneEach(model.TargetObject(bears)), AdditionalChoice: tc.choice}
			choices.Paid = g.CastOptions(0, triumph, choices).Paid

			if err := g.CastSpell(0, triumph, choices); err != nil {
				t.Fatalf("CastSpell(0, Bitter Triumph, %+v) returned unexpected error: %v", choices, err)
			}

			if got := g.Life(0); got != tc.life {
				t.Errorf("Life(0) = %d, want %d", got, tc.life)
			}
			if got := len(g.Hand(0)); got != tc.handAfter {
				t.Errorf("Hand(0) holds %d cards, want %d", got, tc.handAfter)
			}
		})
	}
}

// TestRule601_2b_ASpellIsCastWithOneOfItsAdditionalCosts checks 601.2b: what a card is named for is that of the cost announced, and announcing neither casts nothing.
func TestRule601_2b_ASpellIsCastWithOneOfItsAdditionalCosts(t *testing.T) {
	t.Parallel()

	g, triumph, bears := additionalCostGame(t, nil, nil, "Island")
	island := g.Hand(0)[1]

	named := map[int][]model.ObjectID{discardACard: {island}}
	for _, choice := range []int{discardACard, pay3Life, noSuchCost} {
		if got := g.CastOptions(0, triumph, engine.CastChoices{AdditionalChoice: choice}).Paid; !slices.Equal(got, named[choice]) {
			t.Errorf("CastOptions(Bitter Triumph, additional cost %d).Paid = %v, want %v", choice, got, named[choice])
		}
	}
	if err := g.CastSpell(0, triumph, engine.CastChoices{Targets: oneEach(model.TargetObject(bears)), AdditionalChoice: noSuchCost}); err == nil {
		t.Errorf("CastSpell(Bitter Triumph, additional cost %d) = nil, want an error", noSuchCost)
	}
}

// TestRule601_2b_EachAdditionalCostIsAWayToCastPayableIfItCanBePaid checks 601.2b, 118.3: with no other card in hand, the discard can't be paid and the 3 life can.
func TestRule601_2b_EachAdditionalCostIsAWayToCastPayableIfItCanBePaid(t *testing.T) {
	t.Parallel()

	g, triumph, bears := additionalCostGame(t, nil, nil)

	payable := map[int]bool{}
	for _, a := range g.Actions(0) {
		if a.Kind == engine.ActionKindCast && a.Object == triumph {
			payable[a.AdditionalChoice] = a.Payable
		}
	}
	if len(payable) != 2 || payable[discardACard] || !payable[pay3Life] {
		t.Errorf("payable by additional cost = %v, want only the 3 life, with no card to discard", payable)
	}
	if err := g.CastSpell(0, triumph, engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}); err == nil {
		t.Error("CastSpell(Bitter Triumph) discarding with no other card = nil, want an error")
	}
}

// recast is a spell that has its caster cast each instant in their hand as it resolves (608.2g).
func recast() *model.OracleCard {
	return instant("Recast", model.Do(func(ctx model.Ctx) {
		for _, id := range ctx.Hand(ctx.You(), model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeInstant)}) {
			ctx.MayCastWithoutPaying(id, model.AtLeast(0))
		}
	}))
}

// TestRule608_2d_ACasterDuringAResolutionChoosesWhichAdditionalCostTheyPay checks 608.2d, 608.2g, 118.9d: the additional cost still applies to a spell cast without paying
// its mana cost, and its caster chooses which.
func TestRule608_2d_ACasterDuringAResolutionChoosesWhichAdditionalCostTheyPay(t *testing.T) {
	t.Parallel()

	paysLife := picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionCast && len(c.Options) == 2 {
			return []int{pay3Life}
		}
		return nil // as the default chooser does
	}}
	g, _, _ := additionalCostGame(t, paysLife, []*model.OracleCard{recast()}, "Island")

	mustCastWith(t, g, 0, "Recast", engine.CastChoices{})
	resolveStack(t, g)

	if got := g.Life(0); got != 17 {
		t.Errorf("Life(0) = %d, want 17", got)
	}
	if got := names(g, g.Hand(0)); !slices.Equal(got, []string{"Island"}) {
		t.Errorf("Hand(0) = %q, want the Island kept", got)
	}
}

// TestRule608_2d_AnAdditionalCostThatCantBePaidIsntOffered checks 608.2d: a caster with no card to discard pays the 3 life as they cast during a resolution,
// though the default chooser would take the discard, being the first.
func TestRule608_2d_AnAdditionalCostThatCantBePaidIsntOffered(t *testing.T) {
	t.Parallel()

	g, _, _ := additionalCostGame(t, nil, []*model.OracleCard{recast()})

	mustCastWith(t, g, 0, "Recast", engine.CastChoices{})
	resolveStack(t, g)

	if got := g.Life(0); got != 17 {
		t.Errorf("Life(0) = %d, want 17", got)
	}
}
