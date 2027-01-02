package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// lightAndShadowStart has the Sword, a Bear and two lands on player 0's battlefield, and a creature card and a land card in their graveyard.
func lightAndShadowStart() engine.Start {
	return engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 10, Graveyard: []string{"Island", "Hill Giant"}}, {Life: 20}},
		Battlefield: permanentsNamed("Sword of Light and Shadow", "Grizzly Bears", "Forest", "Forest"),
	}
}

// TestSwordOfLightAndShadowPumpsAndProtects checks "Equipped creature gets +2/+2 and has protection from white and from black.": an opponent can't target it
// with a white spell or a black one.
func TestSwordOfLightAndShadowPumpsAndProtects(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		spell string
		lands []string
	}{
		{spell: "Swords to Plowshares", lands: []string{"Plains"}},
		{spell: "Terminate", lands: []string{"Swamp", "Mountain"}},
	} {
		s := lightAndShadowStart()
		s.Players[1].Hand = []string{tc.spell}
		for _, land := range tc.lands {
			s.Battlefield = append(s.Battlefield, engine.Permanent{Card: land, Owner: 1, EnteredUnder: 1})
		}
		g := mustGameAt(t, s)
		equipment, bears := g.Permanents(0)[0], g.Permanents(0)[1]
		if err := g.ActivateAbility(0, equipment, 2, engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(bears)}}}); err != nil {
			t.Fatalf("ActivateAbility(0, Sword of Light and Shadow) returned unexpected error: %v", err)
		}
		mustResolveStack(t, g)
		if got, want := powerToughness(t, g, "Grizzly Bears"), [2]int{4, 4}; got != want {
			t.Errorf("Grizzly Bears is %v, want %v", got, want)
		}
		mustPass(t, g, 0)

		var choices engine.CastChoices
		choices.Targets = [][]model.Target{{model.TargetObject(bears)}}
		if err := g.CastSpell(1, g.Hand(1)[0], choices); err == nil {
			t.Errorf("CastSpell(1, %s, equipped creature) returned no error", tc.spell)
		}
	}
}

// TestSwordOfLightAndShadowGainsLifeAndMayReturnACreatureCardAsItsCreatureHits checks "Whenever equipped creature deals combat damage to a player, you gain 3 life
// and you may return up to one target creature card from your graveyard to your hand.".
func TestSwordOfLightAndShadowGainsLifeAndMayReturnACreatureCardAsItsCreatureHits(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		declined []model.Action
		hand     []string
	}{
		"returns":  {hand: []string{"Hill Giant"}},
		"declines": {declined: []model.Action{model.ActionReturnToHand}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustGameChoosingAt(t, decliner{declined: tc.declined}, lightAndShadowStart())

			mustEquipAndAttack(t, g, 2)

			if got := lifeOfEach(g); got[0] != 13 || got[1] != 16 {
				t.Errorf("life = %v, want [13 16]", got)
			}
			if got := names(g, g.Hand(0)); !slices.Equal(got, tc.hand) {
				t.Errorf("Hand(0) = %q, want %q", got, tc.hand)
			}
		})
	}
}

// TestSwordOfLightAndShadowGainsLifeWithNoCreatureCardToReturn checks "up to one target": with none, you still gain 3 life.
func TestSwordOfLightAndShadowGainsLifeWithNoCreatureCardToReturn(t *testing.T) {
	t.Parallel()

	s := lightAndShadowStart()
	s.Players[0].Graveyard = []string{"Island"}
	g := mustGameAt(t, s)

	mustEquipAndAttack(t, g, 2)

	if got := lifeOfEach(g); got[0] != 13 {
		t.Errorf("life = %v, want 13 for player 0", got)
	}
}
