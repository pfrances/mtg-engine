package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// carStart is player 0's main phase with The Fantasticar, Forests and the hand given.
func carStart(hand ...string) engine.Start {
	return mainPhase(hand, with(lands("Forest", 6), "The Fantasticar")...)
}

func mustCastChalice(t *testing.T, g *engine.Game) {
	t.Helper()

	if err := g.CastSpell(0, mustInHand(t, g, "Everflowing Chalice"), engine.CastChoices{Times: []int{0}}); err != nil {
		t.Fatalf("CastSpell(0, Everflowing Chalice) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
}

// TestTheFantasticarMayBecomeAnArtifactCreature checks "Whenever you cast a noncreature spell, you may have The Fantasticar become an artifact creature until
// end of turn.".
func TestTheFantasticarMayBecomeAnArtifactCreature(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		spell   string
		chooser engine.Chooser
		want    bool
	}{
		{"a noncreature spell", "Everflowing Chalice", engine.DefaultChooser{}, true},
		{"a creature spell", "Grizzly Bears", engine.DefaultChooser{}, false},
		{"declined", "Everflowing Chalice", decliner{declined: []model.Action{0}}, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameChoosingAt(t, test.chooser, carStart(test.spell))

			if test.spell == "Everflowing Chalice" {
				mustCastChalice(t, g)
			} else {
				mustCastAndResolve(t, g, test.spell)
			}

			car := mustPermanentNamed(t, g, 0, "The Fantasticar")
			if got := car.Types.Has(model.CardTypeCreature); got != test.want {
				t.Errorf("The Fantasticar is a creature = %t, want %t", got, test.want)
			}
			if !car.Types.Has(model.CardTypeArtifact) {
				t.Errorf("The Fantasticar isn't an artifact")
			}
			mustPassTo(t, g, 4, model.StepUpkeep)
			if mustPermanentNamed(t, g, 0, "The Fantasticar").Types.Has(model.CardTypeCreature) {
				t.Errorf("The Fantasticar is still a creature on the next turn")
			}
		})
	}
}

// TestTheFantasticarIgnoresOpponentsSpells checks "you cast".
func TestTheFantasticarIgnoresOpponentsSpells(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, opponentsTurn("Lightning Bolt", []string{"Mountain"}, "The Fantasticar"))

	mustOpponentBolt(t, g)

	if mustPermanentNamed(t, g, 0, "The Fantasticar").Types.Has(model.CardTypeCreature) {
		t.Errorf("The Fantasticar is a creature, want not")
	}
}

// TestTheFantasticarMayBeSacrificedForConstructs checks "Whenever you cast your fourth noncreature spell each turn, you may sacrifice The Fantasticar. If you
// do, create four 4/4 colorless Construct artifact creature tokens with flying and haste.".
func TestTheFantasticarMayBeSacrificedForConstructs(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		spells  int
		chooser engine.Chooser
		tokens  int
		cars    int
	}{
		{"third", 3, engine.DefaultChooser{}, 0, 1},
		{"fourth", 4, engine.DefaultChooser{}, 4, 0},
		{"declined", 4, decliner{declined: []model.Action{model.ActionSacrifice}}, 0, 1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			hand := []string{"Everflowing Chalice", "Everflowing Chalice", "Everflowing Chalice", "Everflowing Chalice"}
			g := mustGameChoosingAt(t, test.chooser, carStart(hand...))

			for range test.spells {
				mustCastChalice(t, g)
			}

			if got := countNamed(g, 0, "Construct Token"); got != test.tokens {
				t.Errorf("Construct tokens = %d, want %d", got, test.tokens)
			}
			if got := countNamed(g, 0, "The Fantasticar"); got != test.cars {
				t.Errorf("The Fantasticar permanents = %d, want %d", got, test.cars)
			}
			if test.tokens == 0 {
				return
			}
			token := mustPermanentNamed(t, g, 0, "Construct Token")
			if token.Power != 4 || token.Toughness != 4 || token.Colors != 0 || !token.Types.Has(model.CardTypeArtifact) ||
				!token.Keywords.Has(model.KeywordFlying) || !token.Keywords.Has(model.KeywordHaste) {
				t.Errorf("Construct = %+v, want a 4/4 colorless artifact creature with flying and haste", token)
			}
		})
	}
}

// TestTheFantasticarMakesNoConstructsIfItCannotBeSacrificed checks "If you do": Beast Within destroys it in response.
func TestTheFantasticarMakesNoConstructsIfItCannotBeSacrificed(t *testing.T) {
	t.Parallel()

	s := carStart("Everflowing Chalice", "Everflowing Chalice", "Everflowing Chalice", "Everflowing Chalice", "Beast Within")
	g := mustGameAt(t, s)
	for range 3 {
		mustCastChalice(t, g)
	}

	if err := g.CastSpell(0, mustInHand(t, g, "Everflowing Chalice"), engine.CastChoices{Times: []int{0}}); err != nil {
		t.Fatalf("CastSpell(0, Everflowing Chalice) returned unexpected error: %v", err)
	}
	mustCast(t, g, "Beast Within", model.TargetObject(mustPermanentNamed(t, g, 0, "The Fantasticar").ID))
	mustResolveStack(t, g)

	if got := countNamed(g, 0, "Construct Token"); got != 0 {
		t.Errorf("Construct tokens = %d, want 0", got)
	}
}
