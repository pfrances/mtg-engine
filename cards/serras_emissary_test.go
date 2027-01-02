package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// emissaryGame casts Serra's Emissary with the card type, player 0 also having Grizzly Bears, and player 1 the permanents.
func emissaryGame(t *testing.T, cardType model.CardType, opposing ...string) *engine.Game {
	t.Helper()

	s := mainPhase([]string{"Serra's Emissary"}, append(permanentsNamed("Grizzly Bears", "Plains", "Plains", "Plains", "Plains", "Plains", "Plains", "Plains"), opponents(opposing...)...)...)
	s.Players[1].Hand = []string{"Lightning Bolt"}
	g := mustGameChoosingAt(t, choosingText{action: model.ActionChooseCardType, text: cardType.String()}, s)
	mustCastFromHandAndResolve(t, g)
	return g
}

// TestSerrasEmissaryProtectsYouAndYourCreaturesFromSpellsOfTheChosenType checks "You and creatures you control have protection from the chosen card type.":
// an instant can't target you, your creatures or the Emissary.
func TestSerrasEmissaryProtectsYouAndYourCreaturesFromSpellsOfTheChosenType(t *testing.T) {
	t.Parallel()

	g := emissaryGame(t, model.CardTypeInstant, "Mountain")
	targets := map[string]model.Target{
		"you":              model.TargetPlayer(0),
		"Grizzly Bears":    model.TargetObject(mustPermanentNamed(t, g, 0, "Grizzly Bears").ID),
		"Serra's Emissary": model.TargetObject(mustPermanentNamed(t, g, 0, "Serra's Emissary").ID),
	}
	mustPass(t, g, 0)

	for name, target := range targets {
		if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{Targets: [][]model.Target{{target}}}); err == nil {
			t.Fatalf("Lightning Bolt can target %s, want protection from instant to forbid it", name)
		}
	}
}

// TestSerrasEmissaryLeavesOpponentsAndTheirCreaturesUnprotected checks "You and creatures you control".
func TestSerrasEmissaryLeavesOpponentsAndTheirCreaturesUnprotected(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		target func(t *testing.T, g *engine.Game) model.Target
	}{
		{name: "the_opponent", target: func(*testing.T, *engine.Game) model.Target { return model.TargetPlayer(1) }},
		{name: "their_creature", target: func(t *testing.T, g *engine.Game) model.Target {
			t.Helper()
			return model.TargetObject(mustPermanentNamed(t, g, 1, "Hill Giant").ID)
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := emissaryGame(t, model.CardTypeInstant, "Mountain", "Hill Giant")
			target := tc.target(t, g)
			mustPass(t, g, 0)

			if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{Targets: [][]model.Target{{target}}}); err != nil {
				t.Errorf("CastSpell(1, Lightning Bolt) returned unexpected error: %v", err)
			}
		})
	}
}

// TestSerrasEmissaryPreventsTheDamageOfTheChosenTypeAlone checks "protection from the chosen card type": an attacking creature's damage to you is prevented
// for creature, and dealt for instant.
func TestSerrasEmissaryPreventsTheDamageOfTheChosenTypeAlone(t *testing.T) {
	t.Parallel()

	tests := []struct {
		cardType model.CardType
		want     int
	}{
		{cardType: model.CardTypeCreature, want: 20},
		{cardType: model.CardTypeInstant, want: 17},
	}
	for _, tc := range tests {
		t.Run(tc.cardType.String(), func(t *testing.T) {
			t.Parallel()

			g := emissaryGame(t, tc.cardType, "Hill Giant")
			mustPassTo(t, g, g.Turn()+1, model.StepDeclareAttackers)
			giant := mustPermanentNamed(t, g, 1, "Hill Giant").ID

			if err := g.DeclareAttackers(1, []model.Attack{{Attacker: giant, Defender: 0}}); err != nil {
				t.Fatalf("DeclareAttackers(1, Hill Giant) returned unexpected error: %v", err)
			}
			mustPassTo(t, g, g.Turn(), model.StepPostcombatMain)

			if got := lifeOfEach(g)[0]; got != tc.want {
				t.Errorf("Life(0) = %d, want %d", got, tc.want)
			}
		})
	}
}

// TestSerrasEmissaryProtectsYourCreaturesFromTheDamageOfTheChosenType checks "creatures you control have protection from the chosen card type" (702.16e):
// Grizzly Bears block Hill Giant and survive.
func TestSerrasEmissaryProtectsYourCreaturesFromTheDamageOfTheChosenType(t *testing.T) {
	t.Parallel()

	g := emissaryGame(t, model.CardTypeCreature, "Hill Giant")
	mustPassTo(t, g, g.Turn()+1, model.StepDeclareAttackers)
	giant := mustPermanentNamed(t, g, 1, "Hill Giant").ID
	bears := mustPermanentNamed(t, g, 0, "Grizzly Bears").ID
	if err := g.DeclareAttackers(1, []model.Attack{{Attacker: giant, Defender: 0}}); err != nil {
		t.Fatalf("DeclareAttackers(1, Hill Giant) returned unexpected error: %v", err)
	}
	mustPassTo(t, g, g.Turn(), model.StepDeclareBlockers)
	if err := g.DeclareBlockers(0, []model.Block{{Blocker: bears, Attacker: giant}}); err != nil {
		t.Fatalf("DeclareBlockers(0, Grizzly Bears blocks Hill Giant) returned unexpected error: %v", err)
	}

	mustPassTo(t, g, g.Turn(), model.StepPostcombatMain)

	if got := countNamed(g, 0, "Grizzly Bears"); got != 1 {
		t.Errorf("Grizzly Bears on the battlefield = %d, want 1", got)
	}
}

// TestSerrasEmissaryLeavesYourCreaturesTargetableByOtherTypes checks "the chosen card type": with creature chosen, an instant can target Grizzly Bears.
func TestSerrasEmissaryLeavesYourCreaturesTargetableByOtherTypes(t *testing.T) {
	t.Parallel()

	g := emissaryGame(t, model.CardTypeCreature, "Mountain")
	bears := mustPermanentNamed(t, g, 0, "Grizzly Bears").ID
	mustPass(t, g, 0)

	if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(bears)}}}); err != nil {
		t.Errorf("CastSpell(1, Lightning Bolt) at Grizzly Bears returned unexpected error: %v", err)
	}
}

// TestSerrasEmissaryThatChoseNoCardTypeGivesNoProtection checks 607.5a: one that didn't choose as it entered protects nobody.
func TestSerrasEmissaryThatChoseNoCardTypeGivesNoProtection(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, append(permanentsNamed("Serra's Emissary"), opponents("Mountain")...)...)
	s.Players[1].Hand = []string{"Lightning Bolt"}
	g := mustGameAt(t, s)
	mustPass(t, g, 0)

	if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetPlayer(0)}}}); err != nil {
		t.Errorf("CastSpell(1, Lightning Bolt) at player 0 returned unexpected error: %v", err)
	}
}
