package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestMirageMirrorBecomesACopyUntilEndOfTurn checks "{2}: This artifact becomes a copy of target artifact, creature, enchantment, or land until end of
// turn.", of an opponent's permanent too.
func TestMirageMirrorBecomesACopyUntilEndOfTurn(t *testing.T) {
	t.Parallel()

	for _, target := range []string{"Hill Giant", "Everflowing Chalice", "Mountain", "Folk Hero"} {
		t.Run(target, func(t *testing.T) {
			t.Parallel()

			battlefield := append(with(forests(2), "Mirage Mirror"), opponents(target)...)
			g := mustGameAt(t, mainPhase(nil, battlefield...))
			mirror := mustPermanentNamed(t, g, 0, "Mirage Mirror").ID

			mustActivate(t, g, "Mirage Mirror", 0, targetingObject(mustPermanentNamed(t, g, 1, target).ID))
			mustResolveStack(t, g)

			if got := mustObject(t, g, mirror).Name; got != target {
				t.Errorf("Mirage Mirror's name = %q, want %q", got, target)
			}

			mustPassTo(t, g, 4, model.StepUpkeep)

			if got := mustObject(t, g, mirror).Name; got != "Mirage Mirror" {
				t.Errorf("Mirage Mirror's name next turn = %q, want Mirage Mirror", got)
			}
		})
	}
}

// TestMirageMirrorTargetsNoPlaneswalker checks "artifact, creature, enchantment, or land".
func TestMirageMirrorTargetsNoPlaneswalker(t *testing.T) {
	t.Parallel()

	battlefield := append(with(forests(2), "Mirage Mirror"), opponents("Liliana, the Last Hope")...)
	battlefield[len(battlefield)-1].Counters = model.CountersOf(model.CounterKindLoyalty, 3)
	g := mustGameAt(t, mainPhase(nil, battlefield...))

	walker := mustPermanentNamed(t, g, 1, "Liliana, the Last Hope").ID
	mirror := mustPermanentNamed(t, g, 0, "Mirage Mirror").ID

	if err := g.ActivateAbility(0, mirror, 0, targetingObject(walker)); err == nil {
		t.Errorf("ActivateAbility(a planeswalker) returned no error, want it refused")
	}
}
