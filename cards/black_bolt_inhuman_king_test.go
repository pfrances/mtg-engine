package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const blackBolt = "Black Bolt, Inhuman King"

// TestBlackBoltGrowsForANoncreatureSpell checks "Flying" and "Whenever you cast a noncreature spell, Black Bolt gets +2/+2 until end of turn.".
func TestBlackBoltGrowsForANoncreatureSpell(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		spell string
		want  [2]int
	}{{"Opt", [2]int{5, 5}}, {"Grizzly Bears", [2]int{3, 3}}} {
		g := mustGameAt(t, mainPhase([]string{c.spell}, with(lands("Island", 1), blackBolt, "Forest", "Forest")...))
		mustCastFromHandAndResolve(t, g)

		if got := powerToughness(t, g, blackBolt); got != c.want {
			t.Errorf("after %s: power and toughness = %v, want %v", c.spell, got, c.want)
		}
		if !mustPermanentNamed(t, g, 0, blackBolt).Keywords.Has(model.KeywordFlying) {
			t.Error("Black Bolt doesn't fly")
		}
		mustPassTo(t, g, 4, model.StepPrecombatMain)
		if got := powerToughness(t, g, blackBolt); got != [2]int{3, 3} {
			t.Errorf("after %s, next turn: power and toughness = %v, want [3 3]", c.spell, got)
		}
	}
}

// TestBlackBoltDestroysANonlandPermanentOfTheOpponentTargetingHim checks "Lethal Voice — Whenever Black Bolt becomes the target of a spell or ability an opponent
// controls, destroy target nonland permanent that player controls.".
func TestBlackBoltDestroysANonlandPermanentOfTheOpponentTargetingHim(t *testing.T) {
	t.Parallel()

	s := opponentsTurn("Lightning Bolt", []string{"Mountain", "Hill Giant"}, blackBolt, "Grizzly Bears")
	g := mustGameChoosingAt(t, targeting{"Grizzly Bears", "Mountain", "Hill Giant"}, s)
	target := mustPermanentNamed(t, g, 0, blackBolt).ID

	if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(target)}}}); err != nil {
		t.Fatalf("CastSpell(1, Lightning Bolt) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := countNamed(g, 1, "Hill Giant"); got != 0 {
		t.Error("the opponent's Hill Giant wasn't destroyed")
	}
	if countNamed(g, 0, "Grizzly Bears") != 1 || countNamed(g, 1, "Mountain") != 1 {
		t.Error("your own creature or their land was destroyed")
	}
}

// TestBlackBoltIgnoresYourOwnSpellTargetingHim checks "a spell or ability an opponent controls".
func TestBlackBoltIgnoresYourOwnSpellTargetingHim(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Lightning Bolt"}, with(theirs("Hill Giant"), blackBolt, "Mountain")...))

	mustCast(t, g, "Lightning Bolt", model.TargetObject(mustPermanentNamed(t, g, 0, blackBolt).ID))
	mustResolveStack(t, g)

	if got := countNamed(g, 1, "Hill Giant"); got != 1 {
		t.Error("the opponent's Hill Giant was destroyed")
	}
}

// TestBlackBoltAnswersAnOpponentsAbilityTargetingHim checks "a spell or ability".
func TestBlackBoltAnswersAnOpponentsAbilityTargetingHim(t *testing.T) {
	t.Parallel()

	s := opponentsTurn("Opt", []string{"Island", "Aether Spellbomb", "Hill Giant"}, blackBolt)
	g := mustGameChoosingAt(t, targeting{"Hill Giant"}, s)
	spellbomb := mustPermanentNamed(t, g, 1, "Aether Spellbomb").ID

	if err := g.ActivateAbility(1, spellbomb, 0, targetingObject(mustPermanentNamed(t, g, 0, blackBolt).ID)); err != nil {
		t.Fatalf("ActivateAbility(1, Aether Spellbomb) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := countNamed(g, 1, "Hill Giant"); got != 0 {
		t.Error("the opponent's Hill Giant wasn't destroyed")
	}
}

// TestBlackBoltIgnoresAnOpponentsNoncreatureSpell checks "you cast".
func TestBlackBoltIgnoresAnOpponentsNoncreatureSpell(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, opponentsTurn("Opt", []string{"Island"}, blackBolt))

	mustOpponentCastAndResolve(t, g)

	if got := powerToughness(t, g, blackBolt); got != [2]int{3, 3} {
		t.Errorf("power and toughness = %v, want [3 3]", got)
	}
}
