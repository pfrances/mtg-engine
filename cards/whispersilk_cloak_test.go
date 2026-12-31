package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestWhispersilkCloakGivesShroudAndNoBlocks checks "Equipped creature can't be blocked and has shroud." and "Equip {2}".
func TestWhispersilkCloakGivesShroudAndNoBlocks(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, append(append(permanentsNamed("Grizzly Bears", "Whispersilk Cloak"), lands("Forest", 2)...), opponents("Hill Giant")...)...))
	bears, giant := g.Permanents(0)[0], g.Permanents(1)[0]

	mustActivateAndResolve(t, g, "Whispersilk Cloak", 1, model.TargetObject(bears))

	if !mustObject(t, g, bears).Keywords.Has(model.KeywordShroud) {
		t.Error("the equipped Bears don't have shroud")
	}
	mustAttackWithFirstAndResolve(t, g)
	mustPassTo(t, g, g.Turn(), model.StepDeclareBlockers)
	if err := g.DeclareBlockers(1, []model.Block{{Blocker: giant, Attacker: bears}}); err == nil {
		t.Error("DeclareBlockers on the equipped Bears returned no error, want one")
	}
}
