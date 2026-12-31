package engine_test

import (
	"slices"
	"testing"

	"github.com/google/go-cmp/cmp"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestRule702_26d_AStartsPhasedOutPermanentPhasesInDuringItsControllersUntapStep checks that a phased-out permanent of a start phases in during the untap step of the player
// it phased out under (502.1, 702.26d), and that another's stays phased out.
func TestRule702_26d_AStartsPhasedOutPermanentPhasesInDuringItsControllersUntapStep(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, startAt(model.StepUntap,
		engine.Permanent{Card: "Grizzly Bears", Owner: 0, EnteredUnder: 0, PhasedOut: true},
		engine.Permanent{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1, PhasedOut: true},
	))

	if g.IsPhasedOut(1) || !g.IsPhasedOut(2) {
		t.Errorf("IsPhasedOut(player 0's Bears) = %t, IsPhasedOut(player 1's Bears) = %t, want false and true", g.IsPhasedOut(1), g.IsPhasedOut(2))
	}
}

// TestRule702_26g_AStartsAuraPhasesOutWithItsHost checks that an Aura attached to a phased-out permanent of a start is phased out with it, indirectly (702.26g),
// and that the host phased out under the player who controlled it as the layers make it (702.26d): Grizzly Bears of player 1 under player 0's Control Magic phase in
// during player 0's untap step, still attached, still player 0's and able to attack.
func TestRule702_26g_AStartsAuraPhasesOutWithItsHost(t *testing.T) {
	t.Parallel()

	const bears, magic = 1, 2
	start := startAt(model.StepEnd,
		engine.Permanent{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1, PhasedOut: true},
		engine.Permanent{Card: "Control Magic", Owner: 0, EnteredUnder: 0, AttachedTo: bears, PhasedOut: true},
	)
	start.Active = 1
	g := mustStartAt(t, engine.Config{}, start)

	if o, _ := g.Object(bears); !o.PhasedOut || o.Controller != 0 {
		t.Fatalf("Object(Grizzly Bears) phased out %t under player %d, want phased out under player 0", o.PhasedOut, o.Controller)
	}
	mustPassUntil(t, g, 4, model.StepPrecombatMain)
	mustReachDeclareAttackers(t, g)

	if g.IsPhasedOut(bears) || g.IsPhasedOut(magic) || g.AttachedTo(magic) != bears {
		t.Errorf("Grizzly Bears phased out %t, Control Magic phased out %t attached to %d, want both phased in, attached", g.IsPhasedOut(bears), g.IsPhasedOut(magic), g.AttachedTo(magic))
	}
	if !g.CanAttack(bears) {
		t.Errorf("CanAttack(Grizzly Bears) = false, want true: player 0 has controlled them since their turn began (702.26d)")
	}
}

// TestRule702_26i_AStartsAuraPhasedOutAlonePhasesInAttached checks that an Aura of a start phased out while its host isn't phased out directly, and phases in attached to it
// (702.26i): player 0's Control Magic, phased out on player 1's Grizzly Bears, gives them to player 0 once it phases in.
func TestRule702_26i_AStartsAuraPhasedOutAlonePhasesInAttached(t *testing.T) {
	t.Parallel()

	const bears, magic = 1, 2
	g := mustStartAt(t, engine.Config{}, startAt(model.StepUntap,
		engine.Permanent{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1},
		engine.Permanent{Card: "Control Magic", Owner: 0, EnteredUnder: 0, AttachedTo: bears, PhasedOut: true},
	))

	if g.IsPhasedOut(magic) || g.AttachedTo(magic) != bears {
		t.Errorf("Control Magic phased out %t, attached to %d, want phased in attached to %d", g.IsPhasedOut(magic), g.AttachedTo(magic), bears)
	}
	if !controls(g, 0, bears) {
		t.Errorf("Permanents(0) = %v, want Grizzly Bears", permanentNames(g, 0))
	}
}

// TestRule702_26i_AnEquipmentPhasesInUnattachedOnceItsCreatureIsGone checks 702.26i: Colossus Hammer phased out directly, and the creature it equipped was exiled meanwhile:
// it phases in unattached. State-based actions would unattach it too (704.5n), so it is read as they are found, when its controller chooses which Tobias Andrion to keep (704.5j).
func TestRule702_26i_AnEquipmentPhasesInUnattachedOnceItsCreatureIsGone(t *testing.T) {
	t.Parallel()

	const bears, hammer = 1, 2
	var hosts []model.ObjectID // what the Hammer is attached to, at each choice of the legend rule
	reading := picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionKeepLegendary {
			hosts = append(hosts, engine.Referee(v).AttachedTo(hammer))
		}
		return nil
	}}
	g := mustStartAt(t, engine.Config{Chooser: reading}, startAt(model.StepPrecombatMain,
		engine.Permanent{Card: "Grizzly Bears", Owner: 0, EnteredUnder: 0},
		engine.Permanent{Card: "Colossus Hammer", Owner: 0, EnteredUnder: 0, AttachedTo: bears, PhasedOut: true},
		engine.Permanent{Card: tobias, Owner: 0, EnteredUnder: 0, PhasedOut: true},
		engine.Permanent{Card: tobias, Owner: 0, EnteredUnder: 0},
	))
	mustCastWith(t, g, 0, "Swords to Plowshares", engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}, model.ColorWhite)
	resolveStack(t, g)

	mustPassUntil(t, g, g.Turn()+2, model.StepUpkeep)

	if g.IsPhasedOut(hammer) {
		t.Fatalf("IsPhasedOut(Colossus Hammer) at player 0's next upkeep = true, want false")
	}
	if len(hosts) == 0 || slices.ContainsFunc(hosts, func(host model.ObjectID) bool { return host != 0 }) {
		t.Errorf("AttachedTo(Colossus Hammer) at each choice of the legend rule = %v, want 0 at least once, and nothing else", hosts)
	}
}

// TestRule302_6_APermanentAStartsAuraLeavesByPhasingOutIsSummoningSickAsItSays checks that a permanent whose controller a phased-out Aura of a start no longer changes
// is summoning sick as the start says (302.6): player 1's Grizzly Bears, which player 0's Control Magic, phased out on them, doesn't give player 0, can attack in player 1's turn.
func TestRule302_6_APermanentAStartsAuraLeavesByPhasingOutIsSummoningSickAsItSays(t *testing.T) {
	t.Parallel()

	const bears = 1
	start := startAt(model.StepBeginningOfCombat,
		engine.Permanent{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1},
		engine.Permanent{Card: "Control Magic", Owner: 0, EnteredUnder: 0, AttachedTo: bears, PhasedOut: true},
	)
	start.Active = 1
	g := mustStartAt(t, engine.Config{}, start)

	if !controls(g, 1, bears) {
		t.Fatalf("Permanents(1) = %v, want Grizzly Bears", permanentNames(g, 1))
	}
	if !g.CanAttack(bears) {
		t.Errorf("CanAttack(Grizzly Bears) = false, want true")
	}
}

// TestNewGameAtRefusesAPhasedInPermanentOnAPhasedOutOne checks that NewGameAt refuses a phased-in permanent attached to a phased-out one, which phased out with it (702.26g, #248).
func TestNewGameAtRefusesAPhasedInPermanentOnAPhasedOutOne(t *testing.T) {
	t.Parallel()

	const bears = 1
	start := startAt(model.StepPrecombatMain,
		engine.Permanent{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1, PhasedOut: true},
		engine.Permanent{Card: "Control Magic", Owner: 0, EnteredUnder: 0, AttachedTo: bears},
	)
	if _, err := engine.NewGameAt(engine.Config{Format: model.FormatNoCommander, Catalog: mustCatalog(t)}, start); err == nil {
		t.Errorf("NewGameAt(%+v) error = nil, want a refusal", start.Battlefield)
	}
}

// TestRule702_26b_APhasedOutPermanentOfAStartRevealsNoCard checks that a phased-out permanent of a start, treated as though it doesn't exist (702.26b),
// has no player see the top card of a library: neither Garruk's Horde, which has its controller play with it revealed, nor Augur of Autumn, which lets its controller look at it.
func TestRule702_26b_APhasedOutPermanentOfAStartRevealsNoCard(t *testing.T) {
	t.Parallel()

	for _, card := range []string{"Garruk's Horde", "Augur of Autumn"} {
		t.Run(card, func(t *testing.T) {
			t.Parallel()

			g := mustStartAt(t, engine.Config{}, engine.Start{Turn: 3, Active: 0, Step: model.StepPrecombatMain,
				Battlefield: []engine.Permanent{{Card: card, PhasedOut: true}},
				Players: []engine.PlayerStart{
					{Life: 20, Library: engine.NewLibrary("Island", "Forest")},
					{Life: 20},
				},
			})

			for viewer := range model.PlayerID(2) {
				if diff := cmp.Diff([]model.ObjectID{0, 0}, g.ViewOf(viewer).Library(0)); diff != "" {
					t.Errorf("ViewOf(%d).Library(0) mismatch (-want +got):\n%s", viewer, diff)
				}
			}
		})
	}
}
