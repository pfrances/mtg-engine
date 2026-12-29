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
