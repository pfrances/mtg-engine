package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule306_5b_PlaneswalkerEntersWithLoyaltyCountersEqualToItsPrintedLoyalty checks 306.5b, 306.5c, 209.1: Teferi, Time Raveler, printed with loyalty 4, enters the battlefield
// with four loyalty counters, which are its loyalty.
func TestRule306_5b_PlaneswalkerEntersWithLoyaltyCountersEqualToItsPrintedLoyalty(t *testing.T) {
	t.Parallel()

	g := newPlayerGame(t, 1, nil)

	walker := castTeferi(t, g, 1)

	if got := g.Counters(walker, model.CounterKindLoyalty); got != 4 {
		t.Errorf("loyalty counters on Teferi = %d, want 4", got)
	}
}

// teferiPlusOne and teferiMinusThree are the indexes of the +1 and the −3 of Teferi, Time Raveler, after the static ability printed before them.
const (
	teferiPlusOne    = 1
	teferiMinusThree = 2
)

// activateTeferiMinusThree has player 1 activate the −3 of Teferi, Time Raveler with the choices and lets it resolve.
func activateTeferiMinusThree(t *testing.T, g *engine.Game, walker model.ObjectID, choices engine.CastChoices) {
	t.Helper()

	if err := g.ActivateAbility(1, walker, teferiMinusThree, choices); err != nil {
		t.Fatalf("ActivateAbility(1, Teferi, -3) returned unexpected error: %v", err)
	}
	resolveStack(t, g)
}

// TestRule606_4_TeferisMinusThreeReturnsATargetPermanentAndDrawsACard checks 606.4, 606.6: Teferi, Time Raveler's −3, activated by player 1 with the four loyalty counters it entered
// with, returns the Grizzly Bears player 0 controls to its owner's hand and has player 1 draw a card. Teferi keeps one loyalty counter.
func TestRule606_4_TeferisMinusThreeReturnsATargetPermanentAndDrawsACard(t *testing.T) {
	t.Parallel()

	g := newPlayerGame(t, 1, nil)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	walker := castTeferi(t, g, 1)
	handBefore, ownerBefore := len(g.Hand(1)), len(g.Hand(0))

	activateTeferiMinusThree(t, g, walker, engine.CastChoices{Targets: oneEach(model.TargetObject(bears))})

	if got := g.Counters(walker, model.CounterKindLoyalty); got != 1 {
		t.Errorf("loyalty counters on Teferi = %d, want 1", got)
	}
	if got := len(g.Hand(1)); got != handBefore+1 {
		t.Errorf("cards in player 1's hand = %d, want %d", got, handBefore+1)
	}
	if controls(g, 0, bears) {
		t.Errorf("Permanents(0) = %q, want the Grizzly Bears returned to its owner's hand", permanentNames(g, 0))
	}
	if got := len(g.Hand(0)); got != ownerBefore+1 {
		t.Errorf("cards in player 0's hand = %d, want %d", got, ownerBefore+1)
	}
}

// TestRule606_4_TeferisMinusThreeWithNoTargetStillDrawsACard checks 606.4, 601.2c: Teferi, Time Raveler's −3 targets up to one permanent, so player 1 activates it with none,
// and the Grizzly Bears player 0 controls stays on the battlefield while player 1 draws a card.
func TestRule606_4_TeferisMinusThreeWithNoTargetStillDrawsACard(t *testing.T) {
	t.Parallel()

	g := newPlayerGame(t, 1, nil)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	walker := castTeferi(t, g, 1)
	handBefore, ownerBefore := len(g.Hand(1)), len(g.Hand(0))

	activateTeferiMinusThree(t, g, walker, engine.CastChoices{Targets: [][]model.Target{{}}}) // up to one target: none is chosen

	if got := len(g.Hand(1)); got != handBefore+1 {
		t.Errorf("cards in player 1's hand = %d, want %d", got, handBefore+1)
	}
	if !controls(g, 0, bears) {
		t.Errorf("Permanents(0) = %q, want the Grizzly Bears still on the battlefield", permanentNames(g, 0))
	}
	if got := len(g.Hand(0)); got != ownerBefore {
		t.Errorf("cards in player 0's hand = %d, want %d", got, ownerBefore)
	}
}

// TestRule704_5i_PlaneswalkerWithZeroLoyaltyIsPutIntoItsOwnersGraveyard checks 704.5i, 108.3: player 1 controls Jace Beleren, which player 0 owns, with one loyalty counter; activating
// its −1 removes it as the cost, so Jace has loyalty 0 and is put into player 0's graveyard, while the ability it activated still resolves.
func TestRule704_5i_PlaneswalkerWithZeroLoyaltyIsPutIntoItsOwnersGraveyard(t *testing.T) {
	t.Parallel()

	g := newPlayerGame(t, 1, nil, jaceBeleren())
	walker := engine.PutOntoBattlefieldOwnedBy(g, 0, 1, jace)
	engine.PutCounters(g, walker, model.CounterKindLoyalty, 1)
	handBefore := len(g.Hand(2))

	if err := g.ActivateAbility(1, walker, jaceMinusOne, engine.CastChoices{Targets: oneEach(model.TargetPlayer(2))}); err != nil {
		t.Fatalf("ActivateAbility(1, Jace Beleren, -1) returned unexpected error: %v", err)
	}
	resolveStack(t, g)

	if got := permanentNames(g, 1); slices.Contains(got, jace) {
		t.Errorf("Permanents(1) = %q, want Jace Beleren put into a graveyard with no loyalty", got)
	}
	if got := names(g, g.Graveyard(0)); !slices.Equal(got, []string{jace}) {
		t.Errorf("Graveyard(0) = %q, want Jace Beleren: its owner's", got)
	}
	if got := names(g, g.Graveyard(1)); len(got) != 0 {
		t.Errorf("Graveyard(1) = %q, want it empty: Jace is player 0's card", got)
	}
	if got := len(g.Hand(2)); got != handBefore+1 {
		t.Errorf("cards in player 2's hand = %d, want %d: the ability resolved without its planeswalker", got, handBefore+1)
	}
}

const triumphantReckoning = "Triumphant Reckoning"

// triumphantReckoningCard is Triumphant Reckoning.
func triumphantReckoningCard() *model.OracleCard {
	return model.Sorcery(model.CopiableValues{
		Name: triumphantReckoning, ManaCost: model.ManaCost{Generic: 6, Symbols: model.Mana{model.ColorWhite: 3}},
		Oracle: "Return all artifact, enchantment, and planeswalker cards from your graveyard to the battlefield.",
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.PutOntoBattlefield(model.Entering{}, ctx.Graveyard(ctx.You(), model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeEnchantment, model.CardTypePlaneswalker)})...)
			})},
		},
	})
}

// TestRule306_5b_APlaneswalkerThatEntersWithoutBeingCastEntersWithLoyaltyCountersEqualToItsPrintedLoyalty checks 306.5b: player 1's Triumphant Reckoning returns the Jace Beleren in their
// graveyard to the battlefield, a planeswalker that enters without being cast, with three loyalty counters.
func TestRule306_5b_APlaneswalkerThatEntersWithoutBeingCastEntersWithLoyaltyCountersEqualToItsPrintedLoyalty(t *testing.T) {
	t.Parallel()

	g := newPlayerGame(t, 1, nil, jaceBeleren(), triumphantReckoningCard())
	engine.PutInGraveyard(g, 1, jace)

	white, generic := model.ColorWhite, model.ColorColorless
	mustCastWith(t, g, 1, triumphantReckoning, engine.CastChoices{}, white, white, white, generic, generic, generic, generic, generic, generic)
	resolveStack(t, g)

	var walker model.ObjectID
	for _, id := range g.Permanents(1) {
		if g.Name(id) == jace {
			walker = id
		}
	}
	if walker == 0 {
		t.Fatalf("Permanents(1) = %q, want Jace Beleren returned from the graveyard", permanentNames(g, 1))
	}
	if got := g.Counters(walker, model.CounterKindLoyalty); got != jaceLoyalty {
		t.Errorf("loyalty counters on Jace Beleren = %d, want %d", got, jaceLoyalty)
	}
}
