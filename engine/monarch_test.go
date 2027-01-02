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

	for q, ok := engine.PriorityPlayer(g); ok && q != p; q, ok = engine.PriorityPlayer(g) {
		mustPass(t, g, g.WaitsOn().Player)
	}
	for _, id := range g.Permanents(p) {
		if g.Name(id) == "Test Crown" {
			if err := g.ActivateAbility(p, id, 0, engine.CastChoices{}); err != nil {
				t.Fatalf("ActivateAbility(%d, Test Crown) returned unexpected error: %v", p, err)
			}
			passRound(t, g)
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
	passAll(t, g)

	wantMonarch(t, g, 0)
}

// TestRule726_2_TheMonarchDrawsACardAtTheBeginningOfTheirEndStep checks 726.2: the ability is nobody's card, and its controller is the player who is the monarch.
func TestRule726_2_TheMonarchDrawsACardAtTheBeginningOfTheirEndStep(t *testing.T) {
	t.Parallel()

	g := mustCrownGame(t, crownStart(2))
	mustCrown(t, g, 0)
	hand := len(g.Hand(0))
	mustPassUntil(t, g, g.Turn(), model.StepEnd)
	passAll(t, g)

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
	passAll(t, g)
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
	passAll(t, g)

	if got, other := len(g.Hand(0)), len(g.Hand(1)); got != first+1 || other != second {
		t.Errorf("len(Hand(0)), len(Hand(1)) = %d, %d, want %d, %d", got, other, first+1, second)
	}
	wantMonarch(t, g, 1)
}

// TestRule726_2_CombatDamageToTheMonarchMakesTheAttackersControllerTheMonarch checks 726.2.
func TestRule726_2_CombatDamageToTheMonarchMakesTheAttackersControllerTheMonarch(t *testing.T) {
	t.Parallel()

	g := mustCrownGame(t, crownStart(2, permanentOfPlayer(0, "Grizzly Bears")))
	mustCrown(t, g, 1)
	mustAttackUnblocked(t, g, model.Attack{Attacker: mustPermanentNamed(t, g, "Grizzly Bears"), Defender: 1})
	mustDealCombatDamage(t, g)
	passAll(t, g)

	wantMonarch(t, g, 0)
}

// thief is the card of "{0}: Gain control of target creature." and "{0}: Destroy target creature.".
func thief() *model.OracleCard {
	target := func() model.Targets[model.ObjectID] {
		return model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)})
	}
	return model.Permanent(model.CopiableValues{
		Name: "Test Thief", Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{
			model.ActivatedAbility{Effect: model.On(target(), func(ctx model.Ctx, ids []model.ObjectID) {
				ctx.Create(model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects(ids), Mods: []model.Mod{model.GainControl{}}})
			})},
			model.ActivatedAbility{Effect: model.On(target(), func(ctx model.Ctx, ids []model.ObjectID) { ctx.Destroy(ids...) })},
		},
	})
}

// mustHaveTheCrownAbilityWaiting has player 0's Grizzly Bears deal combat damage to player 1, the monarch, among three players, player 2 having a Test Thief;
// it returns the Bears, with the monarch's ability on the stack.
func mustHaveTheCrownAbilityWaiting(t *testing.T) (*engine.Game, model.ObjectID) {
	t.Helper()

	s := crownStart(3, permanentOfPlayer(0, "Grizzly Bears"), permanentOfPlayer(2, "Test Thief"))
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, crown(), thief())}, s)
	mustCrown(t, g, 1)
	bears := mustPermanentNamed(t, g, "Grizzly Bears")
	mustAttackUnblocked(t, g, model.Attack{Attacker: bears, Defender: 1})
	mustDealCombatDamage(t, g)
	return g, bears
}

// mustThieve has player 2 activate the ability of their Test Thief on the creature, and everyone let it resolve.
func mustThieve(t *testing.T, g *engine.Game, ability int, creature model.ObjectID) {
	t.Helper()

	mustPassToPlayer(t, g, 2)
	choices := engine.CastChoices{Targets: oneEach(model.TargetObject(creature))}
	if err := g.ActivateAbility(2, mustPermanentNamed(t, g, "Test Thief"), ability, choices); err != nil {
		t.Fatalf("ActivateAbility(2, Test Thief, %d) returned unexpected error: %v", ability, err)
	}
	passRound(t, g)
}

// TestRule726_2_TheCreaturesControllerAsTheAbilityResolvesBecomesTheMonarch checks 726.2 and 608.2h: the creature changes controllers with the ability on the stack.
func TestRule726_2_TheCreaturesControllerAsTheAbilityResolvesBecomesTheMonarch(t *testing.T) {
	t.Parallel()

	g, bears := mustHaveTheCrownAbilityWaiting(t)
	mustThieve(t, g, 0, bears)
	wantMonarch(t, g, 1)
	passAll(t, g)

	wantMonarch(t, g, 2)
}

// TestRule726_2_ACreatureThatHasLeftCrownsTheControllerItLastHad checks 726.2 and 608.2h: the creature changes controllers, then dies, with the ability on the stack.
func TestRule726_2_ACreatureThatHasLeftCrownsTheControllerItLastHad(t *testing.T) {
	t.Parallel()

	g, bears := mustHaveTheCrownAbilityWaiting(t)
	mustThieve(t, g, 0, bears)
	mustThieve(t, g, 1, bears)
	wantMonarch(t, g, 1)
	passAll(t, g)

	wantMonarch(t, g, 2)
}

// TestRule726_2_CombatDamageToAnotherPlayerLeavesTheMonarchAsTheyAre checks 726.2.
func TestRule726_2_CombatDamageToAnotherPlayerLeavesTheMonarchAsTheyAre(t *testing.T) {
	t.Parallel()

	g := mustCrownGame(t, crownStart(3, permanentOfPlayer(0, "Grizzly Bears")))
	mustCrown(t, g, 1)
	mustAttackUnblocked(t, g, model.Attack{Attacker: mustPermanentNamed(t, g, "Grizzly Bears"), Defender: 2})
	mustDealCombatDamage(t, g)

	if got := g.Stack(); len(got) != 0 {
		t.Errorf("Stack() after combat damage to another player = %v, want nothing", got)
	}
}

// TestRule726_2_DamageThatIsNotCombatDamageLeavesTheMonarchAsTheyAre checks 726.2.
func TestRule726_2_DamageThatIsNotCombatDamageLeavesTheMonarchAsTheyAre(t *testing.T) {
	t.Parallel()

	pinger := model.Permanent(model.CopiableValues{
		Name: "Test Pinger", Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1,
		Abilities: []model.Ability{model.ActivatedAbility{Effect: model.Do(func(ctx model.Ctx) { ctx.Damage(ctx.Source(), 1, model.RecipientPlayers(1)...) })}},
	})
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, crown(), pinger)}, crownStart(2, permanentOfPlayer(0, "Test Pinger")))
	mustCrown(t, g, 1)
	mustPassToPlayer(t, g, 0)
	if err := g.ActivateAbility(0, mustPermanentNamed(t, g, "Test Pinger"), 0, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(0, Test Pinger) returned unexpected error: %v", err)
	}
	passRound(t, g)

	if got := g.Life(1); got != 19 || len(g.Stack()) != 0 {
		t.Fatalf("Life(1) = %d and Stack() = %v, want 19 and nothing", got, g.Stack())
	}
	wantMonarch(t, g, 1)
}

// TestRule800_4a_AnAttackersControllerWhoHasLeftDoesntBecomeTheMonarch checks 800.4a: they concede with the monarch's ability on the stack.
func TestRule800_4a_AnAttackersControllerWhoHasLeftDoesntBecomeTheMonarch(t *testing.T) {
	t.Parallel()

	g := mustCrownGame(t, crownStart(3, permanentOfPlayer(0, "Grizzly Bears")))
	mustCrown(t, g, 1)
	mustAttackUnblocked(t, g, model.Attack{Attacker: mustPermanentNamed(t, g, "Grizzly Bears"), Defender: 1})
	mustDealCombatDamage(t, g)
	mustConcede(t, g, 0)
	passAll(t, g)

	wantMonarch(t, g, 1)
}

// TestRule726_4_TheActivePlayerBecomesTheMonarchAsTheMonarchLeaves checks 726.4.
func TestRule726_4_TheActivePlayerBecomesTheMonarchAsTheMonarchLeaves(t *testing.T) {
	t.Parallel()

	g := mustCrownGame(t, crownStart(3))
	mustCrown(t, g, 2)
	mustConcede(t, g, 2)

	wantMonarch(t, g, 0)
}

// TestRule726_4_TheNextPlayerBecomesTheMonarchAsTheActivePlayerLeaves checks 726.4: the active player is the monarch.
func TestRule726_4_TheNextPlayerBecomesTheMonarchAsTheActivePlayerLeaves(t *testing.T) {
	t.Parallel()

	g := mustCrownGame(t, crownStart(3))
	mustCrown(t, g, 0)
	mustConcede(t, g, 0)

	wantMonarch(t, g, 1)
}

// TestRule726_4_TheNextPlayerInTurnOrderBecomesTheMonarchIfTheActivePlayerHasLeft checks 726.4: the turn goes on without an active player (800.4j).
func TestRule726_4_TheNextPlayerInTurnOrderBecomesTheMonarchIfTheActivePlayerHasLeft(t *testing.T) {
	t.Parallel()

	g := mustCrownGame(t, crownStart(4))
	mustCrown(t, g, 3)
	mustConcede(t, g, 0)
	mustConcede(t, g, 3)

	wantMonarch(t, g, 1)
}

// TestRule726_4_APlayerWhoIsntTheMonarchLeavingPassesNothing checks 726.4.
func TestRule726_4_APlayerWhoIsntTheMonarchLeavingPassesNothing(t *testing.T) {
	t.Parallel()

	g := mustCrownGame(t, crownStart(3))
	mustConcede(t, g, 2)
	if got, ok := g.Monarch(); ok {
		t.Errorf("Monarch() = %d, true after a player left a game with no monarch, want none", got)
	}

	mustCrown(t, g, 1)
	mustConcede(t, g, 0)

	wantMonarch(t, g, 1)
}

// TestRule726_5_WhatATextSaysOfTheMonarchHoldsOfNoPlayerWhileThereIsNone checks 726.5: "at the beginning of the monarch's end step" is nobody's, player 0 included.
func TestRule726_5_WhatATextSaysOfTheMonarchHoldsOfNoPlayerWhileThereIsNone(t *testing.T) {
	t.Parallel()

	herald := model.Permanent(model.CopiableValues{
		Name: "Test Herald", Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{model.Whenever(model.BeginningOf(model.TheMonarch(), model.StepEnd),
			model.Do(func(ctx model.Ctx) { ctx.GainLife(1, ctx.You()) }))},
	})
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, crown(), herald)}, crownStart(2, permanentOfPlayer(0, "Test Herald")))
	mustPassUntil(t, g, g.Turn(), model.StepEnd)

	if got := g.Stack(); len(got) != 0 {
		t.Errorf("Stack() at an end step with no monarch = %v, want nothing", got)
	}
}
