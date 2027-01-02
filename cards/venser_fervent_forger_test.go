package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestVenserCopiesAnOpponentsSpellTwice checks "Copy target instant or sorcery spell an opponent controls twice. You may choose new targets for the copies.".
func TestVenserCopiesAnOpponentsSpellTwice(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Venser, Fervent Forger"}, lands("Mountain", 6)...)
	s.Active = 1
	s.Players[1].Hand = []string{"Lightning Bolt"}
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Mountain", Owner: 1, EnteredUnder: 1})
	g := mustGameChoosingAt(t, aimingAt(1), s)
	if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetPlayer(0)}}}); err != nil {
		t.Fatalf("CastSpell(1, Lightning Bolt) returned unexpected error: %v", err)
	}
	mustPass(t, g, 1)

	mustCast(t, g, "Venser, Fervent Forger")
	mustResolveStack(t, g)

	if got, want := lifeOfEach(g), []int{17, 14}; !slices.Equal(got, want) {
		t.Errorf("life totals = %v, want %v: the two copies aimed at player 1, then the Bolt at player 0", got, want)
	}
}

// TestVenserCopiesAnOpponentsPermanentTwiceForATurn checks "Create two tokens that are copies of target permanent an opponent controls. They gain haste. At the
// beginning of the next end step, sacrifice them.".
func TestVenserCopiesAnOpponentsPermanentTwiceForATurn(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Venser, Fervent Forger"},
		append(lands("Mountain", 6), engine.Permanent{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1})...))

	mustCastAndResolve(t, g, "Venser, Fervent Forger")

	if got := countNamed(g, 0, "Grizzly Bears"); got != 2 {
		t.Fatalf("player 0 controls %q, want two Grizzly Bears tokens", names(g, g.Permanents(0)))
	}
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	bears := mustPermanentNamed(t, g, 0, "Grizzly Bears").ID
	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 1})

	mustPassTo(t, g, 3, model.StepEnd)
	mustResolveStack(t, g)

	if got := countNamed(g, 0, "Grizzly Bears"); got != 0 {
		t.Errorf("player 0 controls %d Grizzly Bears after the end step, want them sacrificed", got)
	}
	if got := countNamed(g, 1, "Grizzly Bears"); got != 1 {
		t.Errorf("player 1 controls %q, want their Grizzly Bears", names(g, g.Permanents(1)))
	}
}

// aimingAt is a Chooser that targets the player where it can, and chooses as [engine.DefaultChooser] does otherwise.
type aimingAt model.PlayerID

func (a aimingAt) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	i := slices.IndexFunc(c.Options, func(o choices.Option) bool {
		return o.Kind == choices.OptionKindPlayer && o.Player == model.PlayerID(a)
	})
	if c.Purpose.Action != model.ActionTarget || i < 0 {
		return engine.DefaultChooser{}.Choose(v, c)
	}
	return []int{i}, true
}
