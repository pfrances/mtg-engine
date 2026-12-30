package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// valkyrieStart is player 0's main phase with that much life, a Righteous Valkyrie and a Grizzly Bears, the card in hand and the lands to cast it.
func valkyrieStart(life int, card string, permanents ...string) engine.Start {
	s := mainPhase([]string{card}, permanentsNamed(append([]string{"Righteous Valkyrie", "Grizzly Bears"}, permanents...)...)...)
	s.Players[0].Life = life
	return s
}

// TestRighteousValkyrieRaisesYourCreaturesOnceYourLifeIsSevenAboveTheStartingTotal checks "As long as you have at least 7 life more than your starting life total,
// creatures you control get +2/+2.": the answer changes with the life gained (611.3a).
func TestRighteousValkyrieRaisesYourCreaturesOnceYourLifeIsSevenAboveTheStartingTotal(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, valkyrieStart(25, "Radiant Fountain"))
	if got := powerToughness(t, g, "Grizzly Bears"); got != [2]int{2, 2} {
		t.Fatalf("Grizzly Bears at 25 life = %v, want 2/2", got)
	}

	mustPlayLandAndResolve(t, g)

	if got := powerToughness(t, g, "Grizzly Bears"); got != [2]int{4, 4} {
		t.Errorf("Grizzly Bears at 27 life = %v, want 4/4", got)
	}
}

// TestRighteousValkyrieLosesItsBonusWithTheLifeLost checks that the bonus ends as life is lost, and state-based actions then see the toughness without it
// (704.5g): the Bears that three damage didn't destroy at 4/4 die.
func TestRighteousValkyrieLosesItsBonusWithTheLifeLost(t *testing.T) {
	t.Parallel()

	start := valkyrieStart(27, "Scorching Dragonfire", "Mountain", "Swamp", "Swamp", "Swamp")
	start.Players[0].Hand = append(start.Players[0].Hand, "Sign in Blood")
	g := mustGameAt(t, start)
	mustCast(t, g, "Scorching Dragonfire", model.TargetObject(mustPermanentNamed(t, g, 0, "Grizzly Bears").ID))
	mustResolveStack(t, g)
	if got := powerToughness(t, g, "Grizzly Bears"); got != [2]int{4, 4} {
		t.Fatalf("Grizzly Bears after 3 damage at 27 life = %v, want 4/4", got)
	}

	mustCast(t, g, "Sign in Blood", model.TargetPlayer(0))
	mustResolveStack(t, g)

	if got := countNamed(g, 0, "Grizzly Bears"); got != 0 {
		t.Errorf("Grizzly Bears with 3 damage at 25 life = %d, want none", got)
	}
}

// TestRighteousValkyrieReadsYourLifeAlone checks "you have": an opponent far ahead raises nothing.
func TestRighteousValkyrieReadsYourLifeAlone(t *testing.T) {
	t.Parallel()

	start := valkyrieStart(20, "Radiant Fountain")
	start.Players[1].Life = 40
	g := mustGameAt(t, start)

	mustPlayLandAndResolve(t, g)

	if got := powerToughness(t, g, "Grizzly Bears"); got != [2]int{2, 2} {
		t.Errorf("Grizzly Bears at 22 life, the opponent at 40 = %v, want 2/2", got)
	}
}

// TestRighteousValkyrieGainsTheToughnessOfAnotherAngelOrClericOfYoursEntering checks "Whenever another Angel or Cleric you control enters, you gain life equal to
// that creature's toughness.".
func TestRighteousValkyrieGainsTheToughnessOfAnotherAngelOrClericOfYoursEntering(t *testing.T) {
	t.Parallel()

	for card, want := range map[string]int{
		"Serra Angel":     24, // an Angel, 4/4
		"Bishop of Wings": 24, // a Cleric, 1/4
		"Grizzly Bears":   20,
	} {
		t.Run(card, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, mainPhase([]string{card}, permanentsNamed("Righteous Valkyrie", "Plains", "Plains", "Plains", "Plains", "Forest")...))

			mustCastAndResolve(t, g, card)

			if got := mustPlayer(t, g, 0).Life; got != want {
				t.Errorf("life after %s entered = %d, want %d", card, got, want)
			}
		})
	}
}

// TestRighteousValkyrieGainsNothingForItselfOrAnOpponentsAngel checks "another" and "you control".
func TestRighteousValkyrieGainsNothingForItselfOrAnOpponentsAngel(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Righteous Valkyrie"}, permanentsNamed("Plains", "Plains", "Plains")...))
	mustCastAndResolve(t, g, "Righteous Valkyrie")
	if got := mustPlayer(t, g, 0).Life; got != 20 {
		t.Errorf("life after the Valkyrie entered = %d, want 20", got)
	}

	g = mustGameAt(t, opponentsTurn("Segovian Angel", []string{"Plains"}, "Righteous Valkyrie"))
	mustOpponentCastAndResolve(t, g)
	if got := mustPlayer(t, g, 0).Life; got != 20 {
		t.Errorf("life after an opponent's Angel entered = %d, want 20", got)
	}
}

// TestRighteousValkyrieLosesItsBonusWithTheLifePaidForMana checks a payment of life (119.4) that nothing else happens after: Spire of Industry's "{T}, Pay 1 life".
func TestRighteousValkyrieLosesItsBonusWithTheLifePaidForMana(t *testing.T) {
	t.Parallel()

	start := mainPhase(nil, permanentsNamed("Righteous Valkyrie", "Grizzly Bears", "Spire of Industry", "Sol Ring")...)
	start.Players[0].Life = 27
	g := mustGameAt(t, start)

	if err := g.TapForMana(0, mustPermanentNamed(t, g, 0, "Spire of Industry").ID, engine.ManaChoice{Ability: 1, Color: model.ColorWhite}); err != nil {
		t.Fatalf("TapForMana(0, Spire of Industry) returned unexpected error: %v", err)
	}

	if got := mustPlayer(t, g, 0).Life; got != 26 {
		t.Fatalf("life = %d, want 26", got)
	}
	if got := powerToughness(t, g, "Grizzly Bears"); got != [2]int{2, 2} {
		t.Errorf("Grizzly Bears at 26 life = %v, want 2/2", got)
	}
}

// TestRighteousValkyrieLosesItsBonusWithTheLifePaidAsAnAbilityResolves checks a payment of life that is the last thing a resolution does: Zul Ashur's "Ward—Pay 2 life.".
func TestRighteousValkyrieLosesItsBonusWithTheLifePaidAsAnAbilityResolves(t *testing.T) {
	t.Parallel()

	start := opponentsTurn("Go for the Throat", []string{"Swamp", "Swamp"}, "Zul Ashur, Lich Lord")
	start.Battlefield = append(start.Battlefield, opponents("Righteous Valkyrie", "Grizzly Bears")...)
	start.Players[1].Life = 27
	g := mustGameAt(t, start)

	if err := g.CastSpell(1, g.Hand(1)[0], targetingObject(mustPermanentNamed(t, g, 0, "Zul Ashur, Lich Lord").ID)); err != nil {
		t.Fatalf("CastSpell(1, Go for the Throat) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	bears := mustPermanentNamed(t, g, 1, "Grizzly Bears")
	if got := [2]int{bears.Power, bears.Toughness}; got != [2]int{2, 2} {
		t.Errorf("Grizzly Bears at 25 life = %v, want 2/2", got)
	}
}
