package cards_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestGeordiLaForgeCantBeBlockedWithASpacecraft checks "Geordi La Forge can't be blocked if you control a Spacecraft.".
func TestGeordiLaForgeCantBeBlockedWithASpacecraft(t *testing.T) {
	t.Parallel()

	for spacecraft, want := range map[string]error{"U.S.S. Prometheus, Prototype": engine.ErrCantBlock, "Sol Ring": nil} {
		g, attacking, defending := mustGeordiAttack(t, spacecraft)

		err := g.DeclareBlockers(1, []model.Block{{Blocker: defending, Attacker: attacking}})

		if !errors.Is(err, want) {
			t.Errorf("with %s, DeclareBlockers(1, Grizzly Bears) returned error %v, want %v", spacecraft, err, want)
		}
	}
}

// TestGeordiLaForgeDrawsOnDealingCombatDamageToAPlayer checks "Whenever Geordi La Forge deals combat damage to a player, draw a card.".
func TestGeordiLaForgeDrawsOnDealingCombatDamageToAPlayer(t *testing.T) {
	t.Parallel()

	g := mustHitWith(t, nil, "Geordi La Forge, Innovator")

	if got, want := names(g, g.Hand(0)), []string{"Island"}; !slices.Equal(got, want) {
		t.Errorf("Hand(0) = %q, want %q", got, want)
	}
}

// mustGeordiAttack is a game in which Geordi La Forge, with the other permanent beside them, attacks player 1, who has a creature to block with; another creature attacks too, so that blocks are declared.
func mustGeordiAttack(t *testing.T, other string) (g *engine.Game, geordi, blocker model.ObjectID) {
	t.Helper()

	g = mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20}, {Life: 20}},
		Battlefield: []engine.Permanent{
			{Card: "Geordi La Forge, Innovator"}, {Card: "Grizzly Bears"}, {Card: other},
			{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1},
		},
	})
	geordi, blocker = mustPermanentNamed(t, g, 0, "Geordi La Forge, Innovator").ID, mustPermanentNamed(t, g, 1, "Grizzly Bears").ID
	passRound(t, g) // precombat main
	passRound(t, g) // beginning of combat
	attacks := []model.Attack{{Attacker: geordi, Defender: 1}, {Attacker: mustPermanentNamed(t, g, 0, "Grizzly Bears").ID, Defender: 1}}
	if err := g.DeclareAttackers(0, attacks); err != nil {
		t.Fatalf("DeclareAttackers(0, Geordi La Forge) returned unexpected error: %v", err)
	}
	passRound(t, g)
	return g, geordi, blocker
}
