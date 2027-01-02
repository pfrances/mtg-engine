package engine_test

// Grim Monolith: "This artifact doesn't untap during your untap step. / {T}: Add {C}{C}{C}. / {4}: Untap this artifact."
// Stop Cold: "Flash / Enchant artifact or creature / When this Aura enters, tap enchanted permanent. / Enchanted permanent loses all abilities and doesn't untap during its controller's untap step."

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const (
	grimMonolith = "Grim Monolith"
	stopCold     = "Stop Cold"
)

// Indexes of Grim Monolith's abilities after its static ability.
const (
	grimMonolithsMana  = 1
	grimMonolithsUntap = 2
)

// TestRule502_3_GrimMonolithDoesntUntapDuringItsControllersUntapStep checks 502.3, 701.26b: tapped for {C}{C}{C}, Grim Monolith is still tapped when player 0's next turn begins,
// though their other permanents untap; its {4} ability untaps it, as an effect may.
func TestRule502_3_GrimMonolithDoesntUntapDuringItsControllersUntapStep(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	monolith := engine.PutOntoBattlefield(g, 0, grimMonolith)
	island := engine.PutOntoBattlefield(g, 0, "Island")
	if err := g.TapForMana(0, monolith, engine.ManaChoice{Ability: grimMonolithsMana}); err != nil {
		t.Fatalf("TapForMana(0, Grim Monolith) returned unexpected error: %v", err)
	}
	mustTapForMana(t, g, 0, island)
	if got := g.ManaInPool(0, model.ColorColorless); got != 3 {
		t.Fatalf("ManaInPool(0, colorless) = %d after tapping Grim Monolith, want 3", got)
	}

	mustPassUntil(t, g, 5, model.StepPrecombatMain)

	if !isTapped(g, monolith) {
		t.Error("Grim Monolith is untapped at player 0's next turn, want tapped: it doesn't untap during their untap step")
	}
	if isTapped(g, island) {
		t.Error("Island is tapped at player 0's next turn, want untapped")
	}
	for range 4 {
		engine.AddMana(g, 0, model.ColorColorless)
	}
	if err := g.ActivateAbility(0, monolith, grimMonolithsUntap, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(0, Grim Monolith, {4}) returned unexpected error: %v", err)
	}
	passAll(t, g)
	if isTapped(g, monolith) {
		t.Error("Grim Monolith is tapped after its {4} ability resolves, want untapped")
	}
}

// TestRule502_3_StopColdKeepsTheEnchantedPermanentTapped checks 502.3, 604.2: a tapped Llanowar Elves enchanted by Stop Cold, cast with flash, stays tapped at its controller's untap step
// though Stop Cold's static ability has it lose all abilities (the rule belongs to the Aura, not to what it enchants); once Hope Charm destroys Stop Cold, it untaps at the next one.
func TestRule502_3_StopColdKeepsTheEnchantedPermanentTapped(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	elves := engine.PutOntoBattlefield(g, 0, "Llanowar Elves")
	engine.Tap(g, elves)
	mustCastWith(t, g, 0, stopCold, engine.CastChoices{Targets: oneEach(model.TargetObject(elves))}, model.ColorColorless, model.ColorColorless, model.ColorColorless, model.ColorBlue)
	passAll(t, g)

	mustPassUntil(t, g, 5, model.StepPrecombatMain)
	if !isTapped(g, elves) {
		t.Error("Llanowar Elves enchanted by Stop Cold is untapped at player 0's next turn, want tapped")
	}

	aura := g.Permanents(0)[len(g.Permanents(0))-1]
	mustCastWith(t, g, 0, "Hope Charm", engine.CastChoices{Modes: []int{2}, Targets: oneEach(model.TargetObject(aura))}, model.ColorWhite)
	passAll(t, g)
	if !isTapped(g, elves) {
		t.Error("Llanowar Elves is untapped once Stop Cold is destroyed, before the next untap step, want tapped")
	}

	mustPassUntil(t, g, 9, model.StepPrecombatMain)
	if isTapped(g, elves) {
		t.Error("Llanowar Elves is tapped at the untap step after Stop Cold is destroyed, want untapped")
	}
}

// TestRule701_26a_StopColdTapsTheEnchantedPermanent checks 701.26a, 603.2: as Stop Cold enters, enchanting an untapped Grizzly Bears, its trigger taps it, so it can't attack.
func TestRule701_26a_StopColdTapsTheEnchantedPermanent(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	mustCastWith(t, g, 0, stopCold, engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}, model.ColorColorless, model.ColorColorless, model.ColorColorless, model.ColorBlue)
	passAll(t, g) // Stop Cold resolves and its trigger goes on the stack
	passAll(t, g) // the trigger resolves

	if !isTapped(g, bears) {
		t.Error("Grizzly Bears enchanted by Stop Cold is untapped once its trigger resolved, want tapped")
	}
	mustReachDeclareAttackers(t, g)
	if err := g.DeclareAttackers(0, []model.Attack{{Attacker: bears, Defender: 1}}); err == nil {
		t.Errorf("DeclareAttackers(0, Grizzly Bears) enchanted by Stop Cold returned no error, want one: it is tapped")
	}
}
