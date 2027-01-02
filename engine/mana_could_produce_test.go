package engine_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule106_7_ColorsAnOpponentsLandCouldProduceThroughALandThatLooksBack checks 106.7: an opponent's Exotic Orchard "could produce" what the lands its own controller's
// opponents control could, so player 0's Exotic Orchard adds {G} for the Forest beside it, seen through player 1's; Orchards that only look at one another add no mana.
// Only lands the player's opponents control are looked at first: not their own, and no other permanent.
func TestRule106_7_ColorsAnOpponentsLandCouldProduceThroughALandThatLooksBack(t *testing.T) {
	t.Parallel()

	orchard := engine.Permanent{Card: "Exotic Orchard"}
	opposingOrchard := engine.Permanent{Card: "Exotic Orchard", Owner: 1, EnteredUnder: 1}
	for _, tc := range []struct {
		name        string
		tapper      model.PlayerID
		battlefield []engine.Permanent // the tapper's Exotic Orchard first
		want        int
	}{
		{name: "your_forest_through_their_orchard", battlefield: []engine.Permanent{orchard, opposingOrchard, {Card: "Forest"}}, want: 1},
		{name: "orchards_alone", battlefield: []engine.Permanent{orchard, opposingOrchard}},
		{name: "your_own_forest", tapper: 1, battlefield: []engine.Permanent{opposingOrchard, {Card: "Forest", Owner: 1, EnteredUnder: 1}}},
		{name: "their_creature", battlefield: []engine.Permanent{orchard, {Card: "Birds of Paradise", Owner: 1, EnteredUnder: 1}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustStartAt(t, engine.Config{}, engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players:     []engine.PlayerStart{{Life: 20}, {Life: 20}},
				Battlefield: tc.battlefield,
			})
			mustPassToPlayer(t, g, tc.tapper)

			if err := g.TapForMana(tc.tapper, g.Permanents(tc.tapper)[0], engine.ManaChoice{Color: model.ColorGreen}); err != nil {
				t.Fatalf("TapForMana(%d, Exotic Orchard, {Color: %v}) returned unexpected error: %v", tc.tapper, model.ColorGreen, err)
			}

			if got := g.ManaInPool(tc.tapper, model.ColorGreen); got != tc.want {
				t.Errorf("ManaInPool(%d, %v) = %d, want %d", tc.tapper, model.ColorGreen, got, tc.want)
			}
		})
	}
}

// TestRule106_7_ALandThatWouldAddNoManaCouldProduceNone checks 106.7, 107.1b: a land that adds mana for each charge counter on it could produce no color while it has none,
// so an opponent's Exotic Orchard adds no mana.
func TestRule106_7_ALandThatWouldAddNoManaCouldProduceNone(t *testing.T) {
	t.Parallel()

	def := model.Permanent(model.CopiableValues{
		Name: "Test Cistern", Types: model.NewTypeSet(model.CardTypeLand),
		Abilities: []model.Ability{model.ManaAbility{
			Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindAnyColor,
			Amount: func(v model.View) int { return v.Object(v.Source()).Counters.Of(model.CounterKindCharge) },
		}},
	})
	g := mustNewGameInMainPhase(t)
	if _, err := g.PlayLand(0, engine.PutCardInHand(g, 0, def)); err != nil {
		t.Fatalf("PlayLand(0, Test Cistern) returned unexpected error: %v", err)
	}
	orchard := engine.PutOntoBattlefield(g, 1, "Exotic Orchard")
	mustPass(t, g, 0)

	if err := g.TapForMana(1, orchard, engine.ManaChoice{Color: model.ColorBlack}); err != nil {
		t.Fatalf("TapForMana(1, Exotic Orchard, {Color: %v}) returned unexpected error: %v", model.ColorBlack, err)
	}
	if got := g.ManaInPool(1, model.ColorBlack); got != 0 {
		t.Errorf("ManaInPool(1, %v) = %d, want 0", model.ColorBlack, got)
	}
}

// TestRule107_1b_AManaAbilityWhoseAmountIsBelowZeroAddsNoMana checks 107.1b: an ability that would add a negative number of mana adds none.
func TestRule107_1b_AManaAbilityWhoseAmountIsBelowZeroAddsNoMana(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	sink := engine.PutCardOntoBattlefield(g, 0, model.Permanent(model.CopiableValues{
		Name: "Test Sink", Types: model.NewTypeSet(model.CardTypeLand),
		Abilities: []model.Ability{model.ManaAbility{
			Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindFixed, Mana: model.Mana{model.ColorColorless: 1},
			Amount: func(model.View) int { return -1 },
		}},
	}))

	if err := g.TapForMana(0, sink, engine.ManaChoice{}); err != nil {
		t.Fatalf("TapForMana(0, Test Sink) returned unexpected error: %v", err)
	}

	if got := g.ManaInPool(0, model.ColorColorless); got != 0 {
		t.Errorf("ManaInPool(0, Colorless) = %d, want 0", got)
	}
}
