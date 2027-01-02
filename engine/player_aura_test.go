package engine_test

// An Aura on a player (303.4): it enchants them while it may, and is put into its owner's graveyard once it can't.

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const curse = "Test Curse"

// TestRule303_4c_AnAuraOnAPlayerWhoLeavesIsPutIntoTheGraveyard checks 303.4c and 704.5m: the enchanted player having left the game, the Aura is attached to
// nobody who is in it.
func TestRule303_4c_AnAuraOnAPlayerWhoLeavesIsPutIntoTheGraveyard(t *testing.T) {
	t.Parallel()

	g, _ := mustStartCursed(t, 1)

	if err := g.Concede(1); err != nil {
		t.Fatalf("Concede(1) returned unexpected error: %v", err)
	}
	passAll(g)

	if got := names(g, g.Graveyard(0)); !slices.Contains(got, curse) {
		t.Errorf("Graveyard(0) = %q, want %s", got, curse)
	}
}

// TestRule702_16c_AnAuraOnAPlayerWhoGainsProtectionIsPutIntoTheGraveyard checks 702.16c and 704.5m: Teferi's Protection gives the enchanted player protection
// from everything.
func TestRule702_16c_AnAuraOnAPlayerWhoGainsProtectionIsPutIntoTheGraveyard(t *testing.T) {
	t.Parallel()

	g, _ := mustStartCursed(t, 1)

	g.PassPriority()
	mustResolveTeferisProtection(t, g, 1)

	if got := names(g, g.Graveyard(0)); !slices.Contains(got, curse) {
		t.Errorf("Graveyard(0) = %q, want %s", got, curse)
	}
}

// TestRule701_3b_AnAuraIsNotMovedToAPlayerWithProtectionFromIt checks 701.3b and 702.16c: told to attach the Aura to player 2, who has protection from
// everything, the game leaves it on player 1.
func TestRule701_3b_AnAuraIsNotMovedToAPlayerWithProtectionFromIt(t *testing.T) {
	t.Parallel()

	var aura model.ObjectID
	move := instant("Test Move", model.Do(func(ctx model.Ctx) { ctx.AttachToPlayer(aura, 2) }))
	g, aura := mustStartCursed(t, 1, move)
	g.PassPriority()
	g.PassPriority()
	mustResolveTeferisProtection(t, g, 2)

	mustCast(t, g, 0, "Test Move")
	passAll(g)

	if p, ok := mustObject(t, g, aura).AttachedPlayer.Player(); !ok || p != 1 {
		t.Errorf("enchanted player = %d, %t, want 1, true", p, ok)
	}
}

// TestRule303_4f_AnAuraPutOntoTheBattlefieldEnchantsAPlayerItsControllerChooses checks 303.4f: put there from the graveyard without being cast, an Aura that
// enchants an opponent enters attached to one.
func TestRule303_4f_AnAuraPutOntoTheBattlefieldEnchantsAPlayerItsControllerChooses(t *testing.T) {
	t.Parallel()

	var aura model.ObjectID
	back := instant("Test Back", model.Do(func(ctx model.Ctx) {
		cards := ctx.Graveyard(ctx.You(), model.ObjectFilter{})
		aura = ctx.PutOntoBattlefield(model.Entering{}, cards...)[0].Became
	}))
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, curseCard(), back)}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Test Back"}, Graveyard: []string{curse}}, {Life: 20}},
	})

	mustCast(t, g, 0, "Test Back")
	passAll(g)

	if p, ok := mustObject(t, g, aura).AttachedPlayer.Player(); !ok || p != 1 {
		t.Errorf("enchanted player = %d, %t, want 1, true", p, ok)
	}
}

// mustStartCursed has player 0, in their main phase of a game of three, cast an Aura that enchants an opponent on player p, with the other cards in hand too.
// It returns the game and the Aura.
func mustStartCursed(t *testing.T, p model.PlayerID, others ...*model.OracleCard) (*engine.Game, model.ObjectID) {
	t.Helper()

	hand := []string{curse}
	for _, card := range others {
		hand = append(hand, card.Front().Name)
	}
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, append(others, curseCard())...)}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Hand: hand}, {Life: 20}, {Life: 20}},
	})
	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: oneEach(model.TargetPlayer(p))}); err != nil {
		t.Fatalf("CastSpell(0, %s, targeting player %d) returned unexpected error: %v", curse, p, err)
	}
	passAll(g)
	return g, permanentNamed(g, 0, curse)
}

// curseCard returns an Aura that costs nothing and enchants an opponent.
func curseCard() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: curse, Types: model.NewTypeSet(model.CardTypeEnchantment), Subtypes: model.ListOf(model.SubtypeAura), EnchantPlayer: model.EnchantOpponent(),
	})
}
