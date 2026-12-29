package cards_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestGingerbruteCantBeBlockedExceptByCreaturesWithHaste checks "{1}: This creature can't be blocked this turn except by creatures with haste.".
func TestGingerbruteCantBeBlockedExceptByCreaturesWithHaste(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, monarchStart(nil, append(permanentsNamed("Gingerbrute", "Forest"), theirs("Grizzly Bears", "Bloodbraid Elf")...)...))
	brute := mustPermanentNamed(t, g, 0, "Gingerbrute").ID
	if err := g.ActivateAbility(0, brute, 0, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(Gingerbrute) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: brute, Defender: 1})
	mustPassTo(t, g, 3, model.StepDeclareBlockers)

	err := g.DeclareBlockers(1, []engine.Block{{Blocker: mustPermanentNamed(t, g, 1, "Grizzly Bears").ID, Attacker: brute}})

	if !errors.Is(err, engine.ErrCantBlock) {
		t.Errorf("DeclareBlockers(1, Grizzly Bears blocking Gingerbrute) returned error %v, want %v", err, engine.ErrCantBlock)
	}
	mustDeclareBlockers(t, g, engine.Block{Blocker: mustPermanentNamed(t, g, 1, "Bloodbraid Elf").ID, Attacker: brute})
}

// TestGingerbruteIsSacrificedForThreeLife checks "{2}, {T}, Sacrifice this creature: You gain 3 life.".
func TestGingerbruteIsSacrificedForThreeLife(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, monarchStart(nil, permanentsNamed("Gingerbrute", "Forest", "Forest")...))
	if err := g.ActivateAbility(0, mustPermanentNamed(t, g, 0, "Gingerbrute").ID, 1, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(Gingerbrute) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := mustPlayer(t, g, 0).Life; got != 23 {
		t.Errorf("Player(0).Life = %d, want 23", got)
	}
}
