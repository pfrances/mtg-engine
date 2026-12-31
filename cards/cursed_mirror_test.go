package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const cursedMirror = "Cursed Mirror"

// mirrorStart is a start of player 0's main phase with Cursed Mirror in their hand, the mana to cast it and the creature their opponent controls.
func mirrorStart(creature string) engine.Start {
	mountain := engine.Permanent{Card: "Mountain"}
	return engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{cursedMirror}, Library: engine.NewLibrary("Forest", "Forest")},
			{Life: 20, Library: engine.NewLibrary("Forest", "Forest")},
		},
		Battlefield: append([]engine.Permanent{mountain, mountain, mountain}, theirs(creature)...),
	}
}

// TestCursedMirrorEntersAsACopyWithHaste checks "you may have it become a copy of any creature on the battlefield [...], except it has haste": it copies the
// opponent's Grizzly Bears and can attack at once.
func TestCursedMirrorEntersAsACopyWithHaste(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mirrorStart("Grizzly Bears"))

	mustCastFromHandAndResolve(t, g)

	mirror := mustPermanentNamed(t, g, 0, "Grizzly Bears")
	if mirror.Power != 2 || !mirror.Keywords.Has(model.KeywordHaste) || !g.CanAttack(mirror.ID) {
		t.Errorf("Object() = power %d, haste %t, CanAttack() = %t, want a 2/2 with haste that can attack", mirror.Power, mirror.Keywords.Has(model.KeywordHaste), g.CanAttack(mirror.ID))
	}
}

// TestCursedMirrorIsItselfAgainAfterTheTurn checks "until end of turn": on its controller's next turn the same permanent is Cursed Mirror, an artifact without haste that taps for {R}.
func TestCursedMirrorIsItselfAgainAfterTheTurn(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mirrorStart("Grizzly Bears"))
	mustCastFromHandAndResolve(t, g)
	copied := mustPermanentNamed(t, g, 0, "Grizzly Bears").ID

	mustPassTo(t, g, 5, model.StepUpkeep)

	mirror := mustPermanent(t, g, copied)
	if mirror.Name != cursedMirror || mirror.Types.Has(model.CardTypeCreature) || mirror.Keywords.Has(model.KeywordHaste) {
		t.Errorf("Object() = %q, creature %t, haste %t, want Cursed Mirror, an artifact without haste", mirror.Name, mirror.Types.Has(model.CardTypeCreature), mirror.Keywords.Has(model.KeywordHaste))
	}
	if err := g.TapForMana(0, copied, engine.ManaChoice{}); err != nil {
		t.Fatalf("TapForMana(0, Cursed Mirror) returned unexpected error: %v", err)
	}
	if got, want := mustPlayer(t, g, 0).ManaPool, (model.Mana{model.ColorRed: 1}); got != want {
		t.Errorf("ManaPool = %v, want %v", got, want)
	}
}

// TestCursedMirrorTriggersTheEntersAbilityItCopies checks "As this artifact enters, you may have it become a copy": it enters as a Wall of Omens, whose
// "when this creature enters, draw a card" triggers.
func TestCursedMirrorTriggersTheEntersAbilityItCopies(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mirrorStart("Wall of Omens"))

	mustCastFromHandAndResolve(t, g)

	if got := names(g, g.Hand(0)); !slices.Equal(got, []string{"Forest"}) {
		t.Errorf("Hand(0) = %q, want the card drawn", got)
	}
}

// TestCursedMirrorKeepsTheCountersItEnteredWithAsACopy checks "As this artifact enters": it enters as a Servant of the Scale with that creature's +1/+1 counter,
// which stays on the artifact once the copy ends.
func TestCursedMirrorKeepsTheCountersItEnteredWithAsACopy(t *testing.T) {
	t.Parallel()

	s := mirrorStart("Servant of the Scale")
	s.Battlefield[3].Counters = model.CountersOf(model.CounterKindPlusOnePlusOne, 1) // the opponent's Servant, a 0/0 without it
	g := mustGameAt(t, s)
	mustCastFromHandAndResolve(t, g)
	copied := mustPermanentNamed(t, g, 0, "Servant of the Scale")

	mustPassTo(t, g, 4, model.StepUpkeep)

	mirror := mustPermanent(t, g, copied.ID)
	if copied.Power != 1 || mirror.Name != cursedMirror || mirror.Counters.Of(model.CounterKindPlusOnePlusOne) != 1 {
		t.Errorf("it was a %d-power copy, now %q with %d counters, want a 1/1 copy, then Cursed Mirror with its counter", copied.Power, mirror.Name, mirror.Counters.Of(model.CounterKindPlusOnePlusOne))
	}
}

// TestCursedMirrorDeclinedIsAnArtifact checks "you may": declined, it enters as itself.
func TestCursedMirrorDeclinedIsAnArtifact(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, decliner{declined: []model.Action{model.ActionCopy}}, mirrorStart("Grizzly Bears"))

	mustCastFromHandAndResolve(t, g)

	if mirror := mustPermanentNamed(t, g, 0, cursedMirror); mirror.Types.Has(model.CardTypeCreature) {
		t.Errorf("Object() = %+v, want Cursed Mirror, no creature", mirror)
	}
}
