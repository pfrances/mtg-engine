package engine_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// crown is the card of "{0}: You become the monarch.".
func crown() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Test Crown", Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{model.ActivatedAbility{Effect: model.Do(func(ctx model.Ctx) { ctx.BecomeMonarch(ctx.You()) })}},
	})
}

// crownStart is player 0's main phase, among players who each have a crown and a library to draw from, with the rest of the battlefield.
func crownStart(players int, battlefield ...engine.Permanent) engine.Start {
	s := goadStart(players, battlefield...)
	for p := range players {
		s.Battlefield = append(s.Battlefield, permanentOfPlayer(model.PlayerID(p), "Test Crown"))
	}
	return s
}

func mustCrownGame(t *testing.T, s engine.Start) *engine.Game {
	t.Helper()

	return mustStartAt(t, engine.Config{Catalog: mustCatalog(t, crown())}, s)
}

// mustCrown has the player, who has priority or receives it as the others pass, activate their crown and everyone let it resolve.
func mustCrown(t *testing.T, g *engine.Game, p model.PlayerID) {
	t.Helper()

	for q, ok := g.PriorityPlayer(); ok && q != p; q, ok = g.PriorityPlayer() {
		g.PassPriority()
	}
	for _, id := range g.Permanents(p) {
		if g.Name(id) == "Test Crown" {
			if err := g.ActivateAbility(p, id, 0, engine.CastChoices{}); err != nil {
				t.Fatalf("ActivateAbility(%d, Test Crown) returned unexpected error: %v", p, err)
			}
			passRound(g)
			return
		}
	}
	t.Fatalf("player %d has no Test Crown", p)
}

func wantMonarch(t *testing.T, g *engine.Game, want model.PlayerID) {
	t.Helper()

	if got, ok := g.Monarch(); !ok || got != want {
		t.Errorf("Monarch() = %d, %t, want %d, true", got, ok, want)
	}
}

// TestRule726_1_AGameHasNoMonarchUntilAnEffectMakesAPlayerOne checks 726.1.
func TestRule726_1_AGameHasNoMonarchUntilAnEffectMakesAPlayerOne(t *testing.T) {
	t.Parallel()

	g := mustCrownGame(t, crownStart(2))
	if got, ok := g.Monarch(); ok {
		t.Fatalf("Monarch() = %d, true as the game starts, want none", got)
	}
	mustCrown(t, g, 0)

	wantMonarch(t, g, 0) // player 0, the zero PlayerID, is the monarch and not nobody
}

// TestRule726_3_OnlyOnePlayerIsTheMonarch checks 726.3.
func TestRule726_3_OnlyOnePlayerIsTheMonarch(t *testing.T) {
	t.Parallel()

	g := mustCrownGame(t, crownStart(2))
	mustCrown(t, g, 0)
	mustCrown(t, g, 1)

	wantMonarch(t, g, 1)
}

// TestRule800_4a_APlayerWhoHasLeftDoesntBecomeTheMonarch checks 800.4a.
func TestRule800_4a_APlayerWhoHasLeftDoesntBecomeTheMonarch(t *testing.T) {
	t.Parallel()

	tribute := model.Permanent(model.CopiableValues{
		Name: "Test Tribute", Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{model.ActivatedAbility{Effect: model.Do(func(ctx model.Ctx) { ctx.BecomeMonarch(1) })}},
	})
	s := crownStart(3, permanentOfPlayer(0, "Test Tribute"))
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, crown(), tribute)}, s)
	mustCrown(t, g, 0)
	mustConcede(t, g, 1)
	if err := g.ActivateAbility(0, mustPermanentNamed(t, g, "Test Tribute"), 0, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(0, Test Tribute) returned unexpected error: %v", err)
	}
	passAll(g)

	wantMonarch(t, g, 0)
}

// TestRule726_2_TheMonarchDrawsACardAtTheBeginningOfTheirEndStep checks 726.2: the ability is nobody's card, and its controller is the player who is the monarch.
func TestRule726_2_TheMonarchDrawsACardAtTheBeginningOfTheirEndStep(t *testing.T) {
	t.Parallel()

	g := mustCrownGame(t, crownStart(2))
	mustCrown(t, g, 0)
	hand := len(g.Hand(0))
	mustPassUntil(t, g, g.Turn(), model.StepEnd)
	passAll(g)

	if got := len(g.Hand(0)); got != hand+1 {
		t.Errorf("len(Hand(0)) after the monarch's end step = %d, want %d", got, hand+1)
	}
}

// TestRule726_2_TheMonarchDrawsNothingAtAnotherPlayersEndStep checks 726.2.
func TestRule726_2_TheMonarchDrawsNothingAtAnotherPlayersEndStep(t *testing.T) {
	t.Parallel()

	g := mustCrownGame(t, crownStart(2))
	mustCrown(t, g, 1)
	hand := len(g.Hand(1))
	mustPassUntil(t, g, g.Turn(), model.StepEnd)

	if got := g.Stack(); len(got) != 0 {
		t.Errorf("Stack() at the end step of the other player = %v, want nothing", got)
	}
	passAll(g)
	if got := len(g.Hand(1)); got != hand {
		t.Errorf("len(Hand(1)) after another player's end step = %d, want %d", got, hand)
	}
}

// TestRule726_2_TheCardIsDrawnByWhoWasTheMonarchAsTheAbilityTriggered checks 726.2: another player becomes the monarch while the ability is on the stack.
func TestRule726_2_TheCardIsDrawnByWhoWasTheMonarchAsTheAbilityTriggered(t *testing.T) {
	t.Parallel()

	g := mustCrownGame(t, crownStart(2))
	mustCrown(t, g, 0)
	first, second := len(g.Hand(0)), len(g.Hand(1))
	mustPassUntil(t, g, g.Turn(), model.StepEnd)
	mustCrown(t, g, 1)
	passAll(g)

	if got, other := len(g.Hand(0)), len(g.Hand(1)); got != first+1 || other != second {
		t.Errorf("len(Hand(0)), len(Hand(1)) = %d, %d, want %d, %d", got, other, first+1, second)
	}
	wantMonarch(t, g, 1)
}
