package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// targetRecorder chooses the last of the targets, keeping the names of those it could choose, and does what else it may.
type targetRecorder struct{ offered *[]string }

func (r targetRecorder) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action != model.ActionTarget {
		return []int{0}, true
	}
	for _, o := range c.Options {
		*r.offered = append(*r.offered, nameOf(v, o.Object))
	}
	return []int{len(c.Options) - 1}, true
}

// TestDuelistsHeritageTargetsAnAttackingCreature checks "Whenever one or more creatures attack, you may have target attacking creature gain double strike until end of turn":
// only the attacking creatures can be targeted (508.1k), and the ability triggers once for the two of them (508.3d).
func TestDuelistsHeritageTargetsAnAttackingCreature(t *testing.T) {
	t.Parallel()

	var offered []string
	s := engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20}, {Life: 20}},
		Battlefield: []engine.Permanent{
			{Card: "Grizzly Bears"}, {Card: "Hill Giant"}, {Card: "Colossal Dreadmaw"}, {Card: "Duelist's Heritage"},
		},
	}
	g := mustGameChoosingAt(t, targetRecorder{&offered}, s)
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	creatures := g.Permanents(0)
	attacks := []model.Attack{{Attacker: creatures[0], Defender: 1}, {Attacker: creatures[1], Defender: 1}}
	if err := g.DeclareAttackers(0, attacks); err != nil {
		t.Fatalf("DeclareAttackers(0, %+v) returned unexpected error: %v", attacks, err)
	}
	mustResolveStack(t, g)

	if want := []string{"Grizzly Bears", "Hill Giant"}; !slices.Equal(offered, want) {
		t.Errorf("targets offered = %v, want %v, once", offered, want)
	}
	giant, _ := g.Object(creatures[1])
	if !giant.Keywords.Has(model.KeywordDoubleStrike) {
		t.Errorf("Hill Giant has keywords %v, want double strike", giant.Keywords)
	}
}

func TestDuelistsHeritageMayLeaveTheTargetWithoutDoubleStrike(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, decliner{declined: []model.Action{0}}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Grizzly Bears"}, {Card: "Duelist's Heritage"}},
	})
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	bears := g.Permanents(0)[0]
	if err := g.DeclareAttackers(0, []model.Attack{{Attacker: bears, Defender: 1}}); err != nil {
		t.Fatalf("DeclareAttackers(0, Grizzly Bears) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if o, _ := g.Object(bears); o.Keywords.Has(model.KeywordDoubleStrike) {
		t.Errorf("Grizzly Bears has double strike, want none: its controller declined")
	}
}
