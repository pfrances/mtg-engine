package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestGiftOfImmortalityReturnsTheCreatureThenItself checks "When enchanted creature dies, return that card to the battlefield under its owner's control.
// Return this card to the battlefield attached to that creature at the beginning of the next end step." (303.4i, 603.7).
func TestGiftOfImmortalityReturnsTheCreatureThenItself(t *testing.T) {
	t.Parallel()

	g, bears := giftGame(t, engine.Permanent{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 0}, 1)

	mustBolt(t, g, bears)

	returned := mustPermanentNamed(t, g, 1, "Grizzly Bears")
	if got := names(g, g.Graveyard(0)); !slices.Contains(got, "Gift of Immortality") {
		t.Fatalf("Graveyard(0) = %q before the end step, want Gift of Immortality in it", got)
	}
	mustPassTo(t, g, 3, model.StepEnd)
	mustResolveStack(t, g)

	if got := mustPermanentNamed(t, g, 0, "Gift of Immortality").AttachedTo; got != returned.ID {
		t.Errorf("Gift of Immortality is attached to %d, want the returned Grizzly Bears %d", got, returned.ID)
	}
	if got := countNamed(g, 1, "Hill Giant"); got != 1 {
		t.Errorf("player 1 controls %d Hill Giants, want 1", got)
	}
}

// TestGiftOfImmortalityReturnsAtAnOpponentsEndStep checks "the next end step": that of any player.
func TestGiftOfImmortalityReturnsAtAnOpponentsEndStep(t *testing.T) {
	t.Parallel()

	g, bears := giftGame(t, engine.Permanent{Card: "Grizzly Bears"}, 1)
	mustPassTo(t, g, 4, model.StepPrecombatMain)
	g.PassPriority()

	mustBolt(t, g, bears)
	mustPassTo(t, g, 4, model.StepEnd)
	mustResolveStack(t, g)

	returned := mustPermanentNamed(t, g, 0, "Grizzly Bears")
	if got := mustPermanentNamed(t, g, 0, "Gift of Immortality").AttachedTo; got != returned.ID {
		t.Errorf("Gift of Immortality is attached to %d, want the returned Grizzly Bears %d", got, returned.ID)
	}
}

// TestGiftOfImmortalityStaysInTheGraveyardWithoutThatCreature checks "attached to that creature": with it gone by the end step, or never returned, as a token
// isn't, the card stays where it is, another creature on the battlefield or not (303.4i).
func TestGiftOfImmortalityStaysInTheGraveyardWithoutThatCreature(t *testing.T) {
	t.Parallel()

	for name, tt := range map[string]struct {
		creature    engine.Permanent
		boltedAgain []string // the creatures of player 0 bolted after the enchanted one
	}{
		"it_died_again": {creature: engine.Permanent{Card: "Grizzly Bears"}, boltedAgain: []string{"Grizzly Bears"}},
		"a_token":       {creature: engine.Permanent{TokenCopyOf: "Grizzly Bears"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g, bears := giftGame(t, tt.creature, 1+len(tt.boltedAgain))
			mustBolt(t, g, bears)
			for _, name := range tt.boltedAgain {
				mustBolt(t, g, mustPermanentNamed(t, g, 0, name).ID)
			}
			mustPassTo(t, g, 3, model.StepEnd)
			mustResolveStack(t, g)

			if got := names(g, g.Graveyard(0)); !slices.Contains(got, "Gift of Immortality") {
				t.Errorf("Graveyard(0) = %q, want Gift of Immortality in it", got)
			}
		})
	}
}

// TestGiftOfImmortalityDoesNothingAsAnotherCreatureDies checks "enchanted creature dies".
func TestGiftOfImmortalityDoesNothingAsAnotherCreatureDies(t *testing.T) {
	t.Parallel()

	g, bears := giftGame(t, engine.Permanent{Card: "Grizzly Bears"}, 1)

	mustBolt(t, g, mustPermanentNamed(t, g, 1, "Hill Giant").ID)
	mustPassTo(t, g, 3, model.StepEnd)
	mustResolveStack(t, g)

	if got := mustPermanentNamed(t, g, 0, "Gift of Immortality").AttachedTo; got != bears {
		t.Errorf("Gift of Immortality is attached to %d, want still %d", got, bears)
	}
	if got := countNamed(g, 1, "Hill Giant"); got != 0 {
		t.Errorf("player 1 controls %d Hill Giants, want it still dead", got)
	}
}

// TestGiftOfImmortalityDoesNothingAsItsCreatureIsExiled checks "dies": leaving the battlefield for exile isn't dying (700.4).
func TestGiftOfImmortalityDoesNothingAsItsCreatureIsExiled(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Gift of Immortality", "Swords to Plowshares"}, permanentsNamed("Plains", "Plains", "Plains", "Plains", "Grizzly Bears")...)
	g := mustGameAt(t, s)
	bears := mustPermanentNamed(t, g, 0, "Grizzly Bears").ID
	mustCast(t, g, "Gift of Immortality", model.TargetObject(bears))
	mustResolveStack(t, g)

	mustCast(t, g, "Swords to Plowshares", model.TargetObject(bears))
	mustResolveStack(t, g)
	mustPassTo(t, g, 3, model.StepEnd)
	mustResolveStack(t, g)

	if got := names(g, g.Exile()); !slices.Equal(got, []string{"Grizzly Bears"}) {
		t.Errorf("Exile() = %q, want Grizzly Bears still in it", got)
	}
}

// TestGiftOfImmortalityEnchantsOnlyACreature checks "Enchant creature" (303.4a, 702.5a).
func TestGiftOfImmortalityEnchantsOnlyACreature(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Gift of Immortality"}, permanentsNamed("Plains", "Plains", "Plains")...))
	plains := mustPermanentNamed(t, g, 0, "Plains").ID

	err := g.CastSpell(0, mustInHand(t, g, "Gift of Immortality"), engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(plains)}}})

	if err == nil {
		t.Error("CastSpell(Gift of Immortality on a Plains) = nil, want it refused")
	}
}

// giftGame casts Gift of Immortality on the creature, which player 0 controls, beside a Hill Giant of player 1, player 0 holding the Lightning Bolts besides,
// with the mana for all of it.
func giftGame(t *testing.T, creature engine.Permanent, bolts int) (*engine.Game, model.ObjectID) {
	t.Helper()

	lands := permanentsNamed(slices.Concat(slices.Repeat([]string{"Plains"}, 4), slices.Repeat([]string{"Mountain"}, 6))...)
	hand := append([]string{"Gift of Immortality"}, slices.Repeat([]string{"Lightning Bolt"}, bolts)...)
	s := mainPhase(hand, append(lands, theirs("Hill Giant")[0], creature)...)
	s.Players[1].Library = engine.NewLibrary("Forest", "Forest", "Forest")
	g := mustGameAt(t, s)

	enchanted := g.Permanents(0)[len(g.Permanents(0))-1]
	mustCast(t, g, "Gift of Immortality", model.TargetObject(enchanted))
	mustResolveStack(t, g)
	return g, enchanted
}

// mustBolt has player 0, who has priority, cast Lightning Bolt at the object and everyone pass until the stack is empty.
func mustBolt(t *testing.T, g *engine.Game, id model.ObjectID) {
	t.Helper()

	mustCast(t, g, "Lightning Bolt", model.TargetObject(id))
	mustResolveStack(t, g)
}
