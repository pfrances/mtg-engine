package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestGarnaDrawsForAnAttackingCreatureThatDies checks "draw a card if it was attacking": what it was as it died (608.2h).
func TestGarnaDrawsForAnAttackingCreatureThatDies(t *testing.T) {
	t.Parallel()

	start := mainPhase(nil, append(permanentsNamed("Typhoid Rats", "Garna, Bloodfist of Keld"), opponents("Serra Angel")...)...)
	g := mustGameAt(t, start)
	rats, garna, angel := g.Permanents(0)[0], g.Permanents(0)[1], g.Permanents(1)[0]
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	mustDeclareAttackers(t, g, model.Attack{Attacker: rats, Defender: 1}, model.Attack{Attacker: garna, Defender: 1})
	mustPassTo(t, g, 3, model.StepDeclareBlockers)
	mustDeclareBlockers(t, g, model.Block{Blocker: angel, Attacker: rats})
	mustPassTo(t, g, 3, model.StepCombatDamage)
	hand := handSize(g)
	mustResolveStack(t, g)

	if got := handSize(g); got != hand+1 {
		t.Errorf("hand = %d cards, want %d", got, hand+1)
	}
	if got := mustPlayer(t, g, 1).Life; got != 16 {
		t.Errorf("Player(1).Life = %d, want 16: Garna's attack alone, no damage from its ability", got)
	}
}

// TestGarnaDealsDamageForACreatureThatDiesWithoutAttacking checks "Otherwise, Garna deals 1 damage to each opponent.".
func TestGarnaDealsDamageForACreatureThatDiesWithoutAttacking(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Lightning Bolt"}, permanentsNamed("Garna, Bloodfist of Keld", "Grizzly Bears", "Mountain")...))

	mustCastAt(t, g, g.Permanents(0)[1])

	if got := mustPlayer(t, g, 1).Life; got != 19 {
		t.Errorf("Player(1).Life = %d, want 19", got)
	}
	if got := g.Hand(0); len(got) != 0 {
		t.Errorf("hand = %v, want none", names(g, got))
	}
}

// TestGarnaDoesNothingAsItDies checks "another creature": Garna's own death neither draws nor deals damage.
func TestGarnaDoesNothingAsItDies(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Lightning Bolt"}, permanentsNamed("Garna, Bloodfist of Keld", "Mountain")...))

	mustCastAt(t, g, g.Permanents(0)[0])

	if got := mustPlayer(t, g, 1).Life; got != 20 {
		t.Errorf("Player(1).Life = %d, want 20", got)
	}
	if got := g.Hand(0); len(got) != 0 {
		t.Errorf("hand = %v, want none", names(g, got))
	}
}

// TestGarnaDoesNothingForAnOpponentsCreatureThatDies checks "you control".
func TestGarnaDoesNothingForAnOpponentsCreatureThatDies(t *testing.T) {
	t.Parallel()

	permanents := append(permanentsNamed("Garna, Bloodfist of Keld", "Mountain"), opponents("Grizzly Bears")...)
	g := mustGameAt(t, mainPhase([]string{"Lightning Bolt"}, permanents...))

	mustCastAt(t, g, g.Permanents(1)[0])

	if got := mustPlayer(t, g, 1).Life; got != 20 {
		t.Errorf("Player(1).Life = %d, want 20", got)
	}
	if got := g.Hand(0); len(got) != 0 {
		t.Errorf("hand = %v, want none", names(g, got))
	}
}

// TestGarnaDealsDamageForACreatureRemovedFromCombatBeforeItDied checks "if it was attacking" of a creature that left combat while it stayed on the battlefield,
// as its controller changed (506.4): player 1 takes the Typhoid Rats that attack them with Archmage's Charm, then kills it, so it wasn't attacking as it died.
func TestGarnaDealsDamageForACreatureRemovedFromCombatBeforeItDied(t *testing.T) {
	t.Parallel()

	start := mainPhase(nil, append(permanentsNamed("Typhoid Rats"), opponents("Garna, Bloodfist of Keld", "Island", "Island", "Island", "Mountain")...)...)
	start.Players[1].Hand = []string{"Archmage's Charm", "Lightning Bolt"}
	g := mustGameAt(t, start)
	rats := g.Permanents(0)[0]
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	mustDeclareAttackers(t, g, model.Attack{Attacker: rats, Defender: 1})
	mustPass(t, g, 0)
	mustOpponentCastAt(t, g, rats, 2)
	mustPass(t, g, 0) // the attacking player passes, so that player 1 has priority again
	mustOpponentCastAt(t, g, rats)

	if got := mustPlayer(t, g, 0).Life; got != 19 {
		t.Errorf("Player(0).Life = %d, want 19", got)
	}
	if got := g.Hand(1); len(got) != 0 {
		t.Errorf("hand of player 1 = %v, want none: the Typhoid Rats wasn't attacking", names(g, got))
	}
}
