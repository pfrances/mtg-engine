package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestShivanDevastatorEntersWithXCounters checks "This creature enters with X +1/+1 counters on it.".
func TestShivanDevastatorEntersWithXCounters(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Shivan Devastator"}, lands("Mountain", 4)...))
	var choices engine.CastChoices
	choices.X = 3
	if err := g.CastSpell(0, g.Hand(0)[0], choices); err != nil {
		t.Fatalf("CastSpell(0, Shivan Devastator) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	o := mustPermanentNamed(t, g, 0, "Shivan Devastator")
	if o.Power != 3 || o.Toughness != 3 || !o.Keywords.Has(model.KeywordFlying) || !o.Keywords.Has(model.KeywordHaste) {
		t.Errorf("Shivan Devastator = %d/%d, flying %t, haste %t, want a 3/3 with both", o.Power, o.Toughness, o.Keywords.Has(model.KeywordFlying), o.Keywords.Has(model.KeywordHaste))
	}
}
