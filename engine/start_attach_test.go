package engine_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule303_4b_AStartsAuraEnchantsItsHost checks that a permanent of a start is attached to the permanent listed before it that it says (303.4b): Control Magic to Grizzly Bears.
func TestRule303_4b_AStartsAuraEnchantsItsHost(t *testing.T) {
	t.Parallel()

	const bears, magic = 2, 3
	g := mustStartAt(t, engine.Config{}, startAt(model.StepPrecombatMain,
		engine.Permanent{Card: "Forest", Owner: 1, EnteredUnder: 1},
		engine.Permanent{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1},
		engine.Permanent{Card: "Control Magic", Owner: 0, EnteredUnder: 0, AttachedTo: bears},
	))

	if got := g.AttachedTo(magic); got != bears {
		t.Errorf("AttachedTo(Control Magic) = %d, want %d, Grizzly Bears", got, bears)
	}
}

// TestRule613_1b_AStartsAuraGivesControlOfItsHost checks that the control a static ability of a start gives is layer 2's (110.2, 613.1b): Control Magic attached to player 1's
// Grizzly Bears gives them to player 0, who can attack with them unless the start says they are summoning sick (302.6).
func TestRule613_1b_AStartsAuraGivesControlOfItsHost(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		sick bool
	}{
		{name: "sick", sick: true},
		{name: "not_sick", sick: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			const bears = 1
			g := mustStartAt(t, engine.Config{}, startAt(model.StepBeginningOfCombat,
				engine.Permanent{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1, SummoningSick: tc.sick},
				engine.Permanent{Card: "Control Magic", Owner: 0, EnteredUnder: 0, AttachedTo: bears},
			))

			if !controls(g, 0, bears) {
				t.Fatalf("Permanents(0) = %v, want Grizzly Bears", permanentNames(g, 0))
			}
			if got := g.CanAttack(bears); got == tc.sick {
				t.Errorf("CanAttack(Grizzly Bears) = %t, want %t", got, !tc.sick)
			}
		})
	}
}

// TestRule613_8a_AStartsConfiscateOnControlMagicTakesTheCreatureToo checks that the attachments of a start are the game's, dependencies included (613.8a):
// player 1's Confiscate on player 0's Control Magic, which enchants player 1's Grizzly Bears, has player 1 control both.
func TestRule613_8a_AStartsConfiscateOnControlMagicTakesTheCreatureToo(t *testing.T) {
	t.Parallel()

	const bears, magic = 1, 2
	g := mustStartAt(t, engine.Config{}, startAt(model.StepPrecombatMain,
		engine.Permanent{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1},
		engine.Permanent{Card: "Control Magic", Owner: 0, EnteredUnder: 0, AttachedTo: bears},
		engine.Permanent{Card: "Confiscate", Owner: 1, EnteredUnder: 1, AttachedTo: magic},
	))

	if got := permanentNames(g, 1); !cmp.Equal(got, []string{"Grizzly Bears", "Control Magic", "Confiscate"}) {
		t.Errorf("Permanents(1) = %v, want all three", got)
	}
}

// TestRule704_5m_AStartsIllegalAuraGoesBeforeItsStep checks that an Aura of a start attached to what it can't enchant is put into its owner's graveyard before the step begins
// (704.3, 704.5m): Stop Cold on a tapped Forest at the untap step doesn't keep it tapped (502.3).
func TestRule704_5m_AStartsIllegalAuraGoesBeforeItsStep(t *testing.T) {
	t.Parallel()

	const forest = 1
	g := mustStartAt(t, engine.Config{}, startAt(model.StepUntap,
		engine.Permanent{Card: "Forest", Owner: 0, EnteredUnder: 0, Tapped: true},
		engine.Permanent{Card: "Stop Cold", Owner: 1, EnteredUnder: 1, AttachedTo: forest},
	))

	if got := names(g, g.Graveyard(1)); !cmp.Equal(got, []string{"Stop Cold"}) {
		t.Errorf("Graveyard(1) = %v, want [Stop Cold]", got)
	}
	if tapped, _ := g.IsTapped(forest); tapped {
		t.Errorf("IsTapped(Forest) = true, want it untapped in the untap step")
	}
}

// TestRule704_5n_AStartsIllegalEquipmentBecomesUnattached checks that an Equipment of a start attached to what it can't equip becomes unattached before the step begins (704.5n),
// and stays on the battlefield: Swiftfoot Boots on a Forest.
func TestRule704_5n_AStartsIllegalEquipmentBecomesUnattached(t *testing.T) {
	t.Parallel()

	const forest, boots = 1, 2
	g := mustStartAt(t, engine.Config{}, startAt(model.StepPrecombatMain,
		engine.Permanent{Card: "Forest", Owner: 0, EnteredUnder: 0},
		engine.Permanent{Card: "Swiftfoot Boots", Owner: 0, EnteredUnder: 0, AttachedTo: forest},
	))

	if got := permanentNames(g, 0); !cmp.Equal(got, []string{"Forest", "Swiftfoot Boots"}) {
		t.Errorf("Permanents(0) = %v, want both", got)
	}
	if got := g.AttachedTo(boots); got != 0 {
		t.Errorf("AttachedTo(Swiftfoot Boots) = %d, want 0", got)
	}
}

// TestNewGameAtRefusesAnAttachmentThatCantBe checks that NewGameAt refuses a permanent attached to what isn't nothing or a permanent listed before it (613.7e, #248).
func TestNewGameAtRefusesAnAttachmentThatCantBe(t *testing.T) {
	t.Parallel()

	bears := engine.Permanent{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1}
	attached := func(id model.ObjectID) engine.Permanent {
		return engine.Permanent{Card: "Control Magic", Owner: 0, EnteredUnder: 0, AttachedTo: id}
	}
	tests := []struct {
		name        string
		battlefield []engine.Permanent
	}{
		{name: "negative", battlefield: []engine.Permanent{bears, attached(-1)}},
		{name: "itself", battlefield: []engine.Permanent{bears, attached(2)}},
		{name: "listed_after", battlefield: []engine.Permanent{attached(2), bears}},
		{name: "out_of_range", battlefield: []engine.Permanent{bears, attached(3)}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			start := startAt(model.StepPrecombatMain, tc.battlefield...)
			if _, err := engine.NewGameAt(engine.Config{Format: model.FormatNoCommander, Catalog: mustCatalog(t)}, start); err == nil {
				t.Errorf("NewGameAt(%+v) error = nil, want a refusal", tc.battlefield)
			}
		})
	}
}
