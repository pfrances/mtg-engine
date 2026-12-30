package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestTurnToFrogsFrogIsBlueAlone checks "becomes a blue Frog" (105.3) through what reads the color: Darksteel Myr, colorless until then, is one of the permanents
// All Is Dust, "Each player sacrifices all permanents they control that are one or more colors.", has its controller sacrifice.
func TestTurnToFrogsFrogIsBlueAlone(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name       string
		casts      []string
		sacrificed bool
	}{
		{name: "a Frog", casts: []string{"Turn to Frog"}, sacrificed: true},
		{name: "left as it is"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, mainPhase([]string{"Turn to Frog", "All Is Dust"}, with(lands("Island", 9), "Darksteel Myr")...))
			myr := mustPermanentNamed(t, g, 0, "Darksteel Myr").ID

			for _, spell := range tc.casts {
				mustCast(t, g, spell, model.TargetObject(myr))
				mustResolveStack(t, g)
			}
			mustCastAndResolve(t, g, "All Is Dust")

			if got := permanentsCount(g, "Darksteel Myr") == 0; got != tc.sacrificed {
				t.Errorf("Darksteel Myr sacrificed to All Is Dust = %t, want %t", got, tc.sacrificed)
			}
		})
	}
}

// TestTurnToFrogsBlueFrogCantBlockACreatureWithFear checks that the black a creature had is gone (105.3): Severed Legion, "Fear", can be blocked by artifact
// and black creatures only (702.36b), which the other Severed Legion is until it is a blue Frog.
func TestTurnToFrogsBlueFrogCantBlockACreatureWithFear(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Turn to Frog"},
		append(with(lands("Island", 2), "Severed Legion"), engine.Permanent{Card: "Severed Legion", Owner: 1, EnteredUnder: 1})...))
	attacker, blocker := mustPermanentNamed(t, g, 0, "Severed Legion").ID, mustPermanentNamed(t, g, 1, "Severed Legion").ID

	mustCast(t, g, "Turn to Frog", model.TargetObject(blocker))
	mustResolveStack(t, g)
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	mustDeclareAttackers(t, g, model.Attack{Attacker: attacker, Defender: 1})
	mustPassTo(t, g, 3, model.StepDeclareBlockers)

	if err := g.DeclareBlockers(1, []model.Block{{Blocker: blocker, Attacker: attacker}}); err == nil {
		t.Error("DeclareBlockers(1, the Frog) returned no error, want it refused: it is blue")
	}
}

// TestTurnToFrogsBlueIsNotCopied checks that a copy takes the color the printed card has, not the Frog's blue (707.2): Chameleon enters as a copy of the red Hill Giant.
func TestTurnToFrogsBlueIsNotCopied(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, nil, mainPhase([]string{"Turn to Frog", "Chameleon, Master of Disguise"}, with(lands("Island", 6), "Hill Giant")...))
	giant := mustPermanentNamed(t, g, 0, "Hill Giant").ID

	mustCast(t, g, "Turn to Frog", model.TargetObject(giant))
	mustResolveStack(t, g)
	mustCastAndResolve(t, g, "Chameleon, Master of Disguise")

	permanents := g.Permanents(0)
	copied := mustObject(t, g, permanents[len(permanents)-1])
	if want := model.NewColors(model.ColorRed); copied.Colors != want {
		t.Errorf("colors of the copy of a Hill Giant turned to a frog = %v, want %v", copied.Colors, want)
	}
}

// TestTurnToFrogsBlueIsLastKnownOfAFrogThatDies checks 608.2h: a Frog destroyed by Pongify was blue as it last existed.
func TestTurnToFrogsBlueIsLastKnownOfAFrogThatDies(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Turn to Frog", "Pongify"}, with(lands("Island", 3), "Hill Giant")...))
	giant := mustPermanentNamed(t, g, 0, "Hill Giant").ID

	mustCast(t, g, "Turn to Frog", model.TargetObject(giant))
	mustResolveStack(t, g)
	mustCast(t, g, "Pongify", model.TargetObject(giant))
	mustResolveStack(t, g)

	if got, want := mustObject(t, g, giant).Colors, model.NewColors(model.ColorBlue); got != want {
		t.Errorf("last known colors of the Frog = %v, want %v", got, want)
	}
}

// TestTurnToFrogsBlueFrogGetsNothingFromBadMoon checks that the color is set before power and toughness are modified (613.1e, 613.4c): Severed Legion, black, gets
// +1/+1 from Bad Moon's "Black creatures get +1/+1.", and is a 1/1 once a blue Frog.
func TestTurnToFrogsBlueFrogGetsNothingFromBadMoon(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Turn to Frog"}, with(lands("Island", 2), "Severed Legion", "Bad Moon")...))
	legion := mustPermanentNamed(t, g, 0, "Severed Legion").ID

	mustCast(t, g, "Turn to Frog", model.TargetObject(legion))
	mustResolveStack(t, g)

	if o := mustObject(t, g, legion); o.Power != 1 || o.Toughness != 1 {
		t.Errorf("Severed Legion as a Frog under Bad Moon = %d/%d, want 1/1", o.Power, o.Toughness)
	}
}
