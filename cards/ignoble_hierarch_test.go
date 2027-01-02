package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestIgnobleHierarchHasExaltedAndAddsMana checks "Exalted" (702.83a) and "{T}: Add {B}, {R}, or {G}.".
func TestIgnobleHierarchHasExaltedAndAddsMana(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, permanentsNamed("Ignoble Hierarch", "Grizzly Bears")...))
	bears := mustPermanentNamed(t, g, 0, "Grizzly Bears").ID

	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 1})
	mustResolveStack(t, g)

	if o := mustObject(t, g, bears); o.Power != 3 || o.Toughness != 3 {
		t.Errorf("the lone attacker is %d/%d, want 3/3", o.Power, o.Toughness)
	}
	for ability, color := range map[int]model.Color{1: model.ColorBlack, 2: model.ColorRed, 3: model.ColorGreen} {
		g := mustGameAt(t, mainPhase(nil, permanentsNamed("Ignoble Hierarch")...))
		mustTapAbility(t, g, g.Permanents(0)[0], ability)
		if got := mustPlayer(t, g, 0).ManaPool[color]; got != 1 {
			t.Errorf("after ability %d, Player(0).ManaPool[%v] = %d, want 1", ability, color, got)
		}
	}
}
