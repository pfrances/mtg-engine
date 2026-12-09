package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
)

// TestAnEffectWhoseObjectsHaveAllCeasedToExistIsDropped checks #123, 400.7, 111.7: the game keeps no continuous effect about an object that has ceased to exist, as it can no longer
// apply to anything: no answer of the game tells, so the store, which a long game would fill otherwise, is the only vantage point on the claim.
// Player 1's Archmage's Charm gains control of player 0's Sol Ring until the end of the game, and Teferi's −3 returns it to its owner's hand, a new object.
func TestAnEffectWhoseObjectsHaveAllCeasedToExistIsDropped(t *testing.T) {
	t.Parallel()

	g := newPlayerGame(t, 1, nil)
	ring := engine.PutOntoBattlefield(g, 0, "Sol Ring")
	stealWithCharm(t, g, 1, ring)
	resolveStack(t, g)
	if !controls(g, 1, ring) || engine.EffectsAbout(g, ring) != 1 {
		t.Fatalf("Permanents(1) = %q and %d effects about Sol Ring after Archmage's Charm resolved, want Sol Ring player 1's, and one", permanentNames(g, 1), engine.EffectsAbout(g, ring))
	}
	walker := putWalker(g, 1, teferi, 4)

	activateTeferiMinusThree(t, g, walker, engine.CastChoices{Targets: oneEach(engine.TargetObject(ring))})

	if !slices.Contains(names(g, g.Hand(0)), "Sol Ring") {
		t.Fatalf("Hand(0) = %q, want Sol Ring returned to its owner's hand", names(g, g.Hand(0)))
	}
	if got := engine.EffectsAbout(g, ring); got != 0 {
		t.Errorf("effects about the Sol Ring that left the battlefield = %d, want 0: it has ceased to exist", got)
	}
}

// TestAPermissionWhoseCardWasCastIsDropped checks #123, 400.7, 611.2c: the permission Hostage Taker creates to cast the card it exiled is about that card, which ceases to exist
// as it is cast, a new object on the stack, so the game keeps the permission no longer. Player 0 casts player 1's Grizzly Bears with blue mana, as Hostage Taker lets them spend mana as though it were mana of any type (400.7h: the permission is still there as the card moves to the stack and is paid for).
func TestAPermissionWhoseCardWasCastIsDropped(t *testing.T) {
	t.Parallel()

	g := mustNewGameOfThreePlayersInMainPhase(t)
	engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	mustCastID(t, g, 0, engine.PutInHand(g, 0, "Hostage Taker")[0], engine.CastChoices{}, U, B, B, B)
	mustResolveStack(t, g)
	exiled := slices.IndexFunc(g.Exile(), func(id engine.ObjectID) bool { return g.Name(id) == "Grizzly Bears" })
	if exiled < 0 {
		t.Fatalf("Exile() = %q, want the Grizzly Bears Hostage Taker exiled", names(g, g.Exile()))
	}
	bears := g.Exile()[exiled]
	if got := engine.EffectsAbout(g, bears); got != 1 {
		t.Fatalf("effects about the exiled Grizzly Bears = %d, want 1: the permission to cast them", got)
	}

	mustCastID(t, g, 0, bears, engine.CastChoices{}, U, U)

	if got := engine.EffectsAbout(g, bears); got != 0 {
		t.Errorf("effects about the Grizzly Bears that was cast = %d, want 0: it has ceased to exist as a card in exile", got)
	}
}

// TestRule611_2c_HeroicInterventionStillProtectsWhatRemainsOnceOneOfItsPermanentsLeaves checks 611.2c, 702.12b, 400.7: an effect about several objects goes on applying to those
// that remain once one of them leaves: Heroic Intervention's, about player 0's Hill Giant, Grizzly Bears and Teferi, Time Raveler, still gives the Hill Giant indestructible once Teferi's −3
// has returned the Grizzly Bears to their owner's hand, and the Giant survives Rout. (Hexproof doesn't stop the controller's own ability, and indestructible doesn't stop a bounce.)
func TestRule611_2c_HeroicInterventionStillProtectsWhatRemainsOnceOneOfItsPermanentsLeaves(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	giant := engine.PutOntoBattlefield(g, 0, "Hill Giant")
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	walker := putWalker(g, 0, teferi, 4)
	mustCastWithFloatingMana(t, g, 0, "Heroic Intervention", engine.ColorGreen, engine.ColorColorless)
	resolveStack(t, g)

	if err := g.ActivateAbility(0, walker, teferiMinusThree, engine.CastChoices{Targets: oneEach(engine.TargetObject(bears))}); err != nil {
		t.Fatalf("ActivateAbility(0, Teferi, -3) returned unexpected error: %v", err)
	}
	resolveStack(t, g)
	if controls(g, 0, bears) {
		t.Fatalf("Permanents(0) = %q, want the Grizzly Bears returned to their owner's hand", permanentNames(g, 0))
	}
	if !engine.HasKeyword(g, giant, engine.KeywordIndestructible) {
		t.Errorf("Hill Giant lacks indestructible once the Grizzly Bears left, want it still given by Heroic Intervention")
	}

	mustCastWith(t, g, 0, "Rout", engine.CastChoices{}, engine.ColorWhite, engine.ColorWhite, engine.ColorColorless, engine.ColorColorless, engine.ColorColorless)
	resolveStack(t, g)

	if !controls(g, 0, giant) {
		t.Errorf("Permanents(0) = %q after Rout, want the Hill Giant, indestructible, still there", permanentNames(g, 0))
	}
}
