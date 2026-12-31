package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestKindredDiscoveryDrawsAsACreatureOfTheChosenTypeYouControlEnters checks "As this enchantment enters, choose a creature type." and "Whenever a creature
// you control of the chosen type enters ..., draw a card.".
func TestKindredDiscoveryDrawsAsACreatureOfTheChosenTypeYouControlEnters(t *testing.T) {
	t.Parallel()

	for name, drawn := range map[string]int{"Hill Giant": 1, "Grizzly Bears": 0} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			hand := []string{"Kindred Discovery", name}
			g := mustGameChoosingAt(t, choosingType("Giant"), mainPhase(hand, with(lands("Mountain", 4), "Island", "Island", "Island", "Island", "Island", "Forest")...))
			mustCastAndResolve(t, g, "Kindred Discovery")

			mustCastAndResolve(t, g, name)

			if got := len(g.Hand(0)); got != drawn {
				t.Errorf("len(Hand(0)) = %d, want %d", got, drawn)
			}
		})
	}
}

// TestKindredDiscoveryDrawsAsACreatureOfTheChosenTypeAttacks checks "Whenever a creature you control of the chosen type ... attacks, draw a card.".
func TestKindredDiscoveryDrawsAsACreatureOfTheChosenTypeAttacks(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, choosingType("Giant"), mainPhase([]string{"Kindred Discovery"}, with(lands("Island", 5), "Hill Giant", "Grizzly Bears")...))
	mustCastAndResolve(t, g, "Kindred Discovery")

	mustAttackWith(t, g, []string{"Hill Giant", "Grizzly Bears"}, []model.PlayerID{1, 1})

	if got := len(g.Hand(0)); got != 1 {
		t.Errorf("len(Hand(0)) = %d, want 1: the Giant alone", got)
	}
}

// TestKindredDiscoveryIgnoresAnOpponentsCreature checks "you control": an opponent's Giants enter and attack, and nothing is drawn.
func TestKindredDiscoveryIgnoresAnOpponentsCreature(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Kindred Discovery"}, append(append(theirs("Hill Giant"), opponents("Mountain", "Mountain", "Mountain", "Mountain")...), lands("Island", 5)...)...)
	s.Players[1].Hand = []string{"Hill Giant"}
	s.Players[1].Library = engine.NewLibrary("Forest", "Forest")
	g := mustGameChoosingAt(t, choosingType("Giant"), s)
	mustCastAndResolve(t, g, "Kindred Discovery")
	mustPassTo(t, g, 4, model.StepPrecombatMain)

	mustOpponentCastAndResolve(t, g)
	mustPassTo(t, g, 4, model.StepDeclareAttackers)
	mustDeclareAttackersOf(t, g, 1, model.Attack{Attacker: mustPermanentNamed(t, g, 1, "Hill Giant").ID, Defender: 0})
	mustResolveStack(t, g)

	if got := len(g.Hand(0)); got != 0 {
		t.Errorf("len(Hand(0)) = %d, want 0", got)
	}
}
