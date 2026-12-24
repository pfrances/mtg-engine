package cards_test

import (
	"testing"

	"mtg-engine/model"
)

func TestCommandSubadjunctGivesArtifactCreaturesVigilance(t *testing.T) {
	t.Parallel()

	g, attackers, _ := mustAttackedGame(t, []string{"Command Subadjunct", "Grizzly Bears"}, nil)

	for i, tapped := range []bool{false, true} {
		if o, _ := g.Object(attackers[i]); o.Tapped != tapped || o.Keywords.Has(model.KeywordVigilance) == tapped {
			t.Errorf("%s attacking has Tapped %v and vigilance %v, want %v and %v", o.Name, o.Tapped, o.Keywords.Has(model.KeywordVigilance), tapped, !tapped)
		}
	}
}
