package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

const redGhost = "Red Ghost, Intangible Genius"

// TestRedGhostWardsOffAnOpponentsSpell checks "Ward {2}".
func TestRedGhostWardsOffAnOpponentsSpell(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, opponentsTurn("Lightning Bolt", []string{"Mountain"}, redGhost))
	target := mustPermanentNamed(t, g, 0, redGhost).ID

	if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(target)}}}); err != nil {
		t.Fatalf("CastSpell(1, Lightning Bolt) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := countNamed(g, 0, redGhost); got != 1 {
		t.Error("Red Ghost was destroyed by a Bolt nothing more was paid for")
	}
}

// TestRedGhostCantBeBlocked checks "Red Ghost can't be blocked.".
func TestRedGhostCantBeBlocked(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, with(theirs("Grizzly Bears"), redGhost)...))
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	attacker := mustPermanentNamed(t, g, 0, redGhost).ID
	mustDeclareAttackers(t, g, model.Attack{Attacker: attacker, Defender: 1})
	mustPassTo(t, g, 3, model.StepDeclareBlockers)

	if err := g.DeclareBlockers(1, []model.Block{{Blocker: mustPermanentNamed(t, g, 1, "Grizzly Bears").ID, Attacker: attacker}}); err == nil {
		t.Error("DeclareBlockers() returned no error")
	}
}

// TestRedGhostCreatesAnApeAsYouDrawYourSecondCard checks "Whenever you draw your second card each turn, create a 3/3 red Ape Villain creature token with haste.".
func TestRedGhostCreatesAnApeAsYouDrawYourSecondCard(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Careful Study"}, with(lands("Island", 1), redGhost)...))

	mustCast(t, g, "Careful Study")
	mustResolveStack(t, g)

	if got := countNamed(g, 0, "Ape Villain Token"); got != 1 {
		t.Fatalf("Apes = %d, want 1", got)
	}
	ape := mustPermanentNamed(t, g, 0, "Ape Villain Token")
	if ape.Power != 3 || ape.Toughness != 3 || !ape.Keywords.Has(model.KeywordHaste) || !ape.Subtypes.Has("Villain") || !ape.Colors.Has(model.ColorRed) {
		t.Errorf("token = %d/%d %v %v, want a 3/3 red Ape Villain with haste", ape.Power, ape.Toughness, ape.Subtypes, ape.Keywords)
	}
}

// TestRedGhostIgnoresAnOpponentsSecondDraw checks "you draw your second card".
func TestRedGhostIgnoresAnOpponentsSecondDraw(t *testing.T) {
	t.Parallel()

	s := opponentsTurn("Careful Study", []string{"Island"}, redGhost)
	s.Players[1].Library = engine.NewLibrary("Forest", "Forest")
	g := mustGameAt(t, s)

	mustOpponentCastAndResolve(t, g)

	if got := countNamed(g, 0, "Ape Villain Token"); got != 0 {
		t.Errorf("Apes = %d, want 0", got)
	}
}

// TestRedGhostsApeSharesNoNameWithAnApe checks that its token, whose effect gives it no name, is named "Ape Villain Token" (111.4): an opponent's, copied,
// shares no name with the "Ape Token" Pongify gave, so Guardian Project draws.
func TestRedGhostsApeSharesNoNameWithAnApe(t *testing.T) {
	t.Parallel()

	s := opponentsTurn("Careful Study", []string{"Island"})
	s.Players[0].Hand = []string{"Pongify", "Colossal Clone Master"}
	s.Players[1].Library = engine.NewLibrary("Forest", "Forest")
	s.Battlefield = append(s.Battlefield, theirs(redGhost)...)
	s.Battlefield = append(s.Battlefield, with(append(lands("Island", 4), lands("Forest", 4)...), "Guardian Project", "Hill Giant")...)
	var copied model.ObjectID
	g := mustGameChoosingAt(t, copyingThe{&copied}, s)

	mustOpponentCastAndResolve(t, g)
	mustPassTo(t, g, 4, model.StepPrecombatMain)
	mustCast(t, g, "Pongify", model.TargetObject(mustPermanentNamed(t, g, 0, "Hill Giant").ID))
	mustResolveStack(t, g)
	for _, id := range g.Permanents(1) {
		if o := mustObject(t, g, id); o.Token {
			copied = id
		}
	}
	held := len(g.Hand(0))
	mustCast(t, g, "Colossal Clone Master")
	mustResolveStack(t, g)

	if got := len(g.Hand(0)); got != held {
		t.Errorf("Hand(0) = %q after the Clone Master entered, want %d cards: it was cast and one was drawn", names(g, g.Hand(0)), held)
	}
}

// copyingThe chooses to copy the permanent, and as [engine.DefaultChooser] does otherwise.
type copyingThe struct{ permanent *model.ObjectID }

func (c copyingThe) Choose(v engine.PlayerView, choice choices.Choice) ([]int, bool) {
	if choice.Purpose.Action != model.ActionCopy {
		return engine.DefaultChooser{}.Choose(v, choice)
	}
	return []int{slices.IndexFunc(choice.Options, func(o choices.Option) bool { return o.Object == *c.permanent })}, true
}
