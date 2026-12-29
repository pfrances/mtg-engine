package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestHeartShapedHerbReturnsTheSacrificedCreatureAndCrownsYou checks "You may sacrifice a creature. If you do, return that card to the battlefield under its owner's control with three
// +1/+1 counters on it and you become the monarch.".
func TestHeartShapedHerbReturnsTheSacrificedCreatureAndCrownsYou(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, monarchStart(nil, permanentsNamed("Heart-Shaped Herb", "Grizzly Bears", "Forest", "Forest")...))
	mustActivateHerb(t, g)

	if o := mustPermanentNamed(t, g, 0, "Grizzly Bears"); o.Power != 5 || o.Toughness != 5 {
		t.Errorf("Grizzly Bears is %d/%d, want 5/5", o.Power, o.Toughness)
	}
	wantMonarch(t, g, 0)
}

// TestHeartShapedHerbCrownsNobodyWithoutACreatureToSacrifice checks "If you do".
func TestHeartShapedHerbCrownsNobodyWithoutACreatureToSacrifice(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, monarchStart(nil, permanentsNamed("Heart-Shaped Herb", "Forest", "Forest")...))
	mustActivateHerb(t, g)

	wantNoMonarch(t, g)
}

func mustActivateHerb(t *testing.T, g *engine.Game) {
	t.Helper()

	herb := mustPermanentNamed(t, g, 0, "Heart-Shaped Herb").ID
	if err := g.ActivateAbility(0, herb, 1, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(Heart-Shaped Herb) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
}

// TestHeartShapedHerbPreventsOneDamageFromAnOpponentsSource checks "If a source an opponent controls would deal damage to you, prevent 1 of that damage.".
func TestHeartShapedHerbPreventsOneDamageFromAnOpponentsSource(t *testing.T) {
	t.Parallel()

	herb := engine.Permanent{Card: "Heart-Shaped Herb", Owner: 1, EnteredUnder: 1}
	g := mustGameAt(t, monarchStart(nil, herb, engine.Permanent{Card: "Hill Giant"}))

	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: mustPermanentNamed(t, g, 0, "Hill Giant").ID, Defender: 1})
	mustPassTo(t, g, 3, model.StepPostcombatMain)

	if got := mustPlayer(t, g, 1).Life; got != 18 {
		t.Errorf("Player(1).Life = %d, want 18", got)
	}
}

// TestHeartShapedHerbDealsYourOwnSourcesDamageWhole checks that the Herb prevents nothing of Ancient Tomb's damage, a source you control.
func TestHeartShapedHerbDealsYourOwnSourcesDamageWhole(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, monarchStart(nil, permanentsNamed("Heart-Shaped Herb", "Ancient Tomb")...))

	if err := g.TapForMana(0, mustPermanentNamed(t, g, 0, "Ancient Tomb").ID, engine.ManaChoice{}); err != nil {
		t.Fatalf("TapForMana(Ancient Tomb) returned unexpected error: %v", err)
	}

	if got := mustPlayer(t, g, 0).Life; got != 18 {
		t.Errorf("Player(0).Life = %d, want 18", got)
	}
}
