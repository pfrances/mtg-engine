package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// Teferi's Protection, an instant: "Until your next turn, your life total can't change and you gain protection from everything. ..."

// TestRule702_16j_APlayerWithProtectionFromEverythingCantBeTargeted checks 702.16b and 702.16j: once player 0's Teferi's Protection has resolved, Hope Charm's
// "Target player gains 2 life" can't target them, whether they or an opponent cast it.
func TestRule702_16j_APlayerWithProtectionFromEverythingCantBeTargeted(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	mustResolveTeferisProtection(t, g, 0)

	for _, p := range []model.PlayerID{0, 1} {
		if got, want := mustPlayerCandidates(t, g, p), []model.PlayerID{1, 2, 3}; !slices.Equal(got, want) {
			t.Errorf("players player %d's Hope Charm may target = %v, want %v", p, got, want)
		}
	}
}

// TestRule702_16b_ASpellTargetingAPlayerWhoGainsProtectionDoesNothing checks 702.16b and 608.2b: player 0 answers the Mind Rot that targets them with Teferi's
// Protection, so its only target is illegal as it would resolve, and they discard nothing.
func TestRule702_16b_ASpellTargetingAPlayerWhoGainsProtectionDoesNothing(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, engine.Start{
		Turn: 2, Active: 1, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Teferi's Protection", "Forest", "Forest"}}, {Life: 20, Hand: []string{"Mind Rot"}}},
	})
	addThreeMana(g, 1, model.ColorBlack)
	rot := g.Hand(1)[0]
	if err := g.CastSpell(1, rot, engine.CastChoices{Targets: oneEach(model.TargetPlayer(0))}); err != nil {
		t.Fatalf("CastSpell(1, Mind Rot) returned unexpected error: %v", err)
	}
	mustPass(t, g, 1)
	addThreeMana(g, 0, model.ColorWhite)
	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Teferi's Protection) returned unexpected error: %v", err)
	}
	passAll(t, g)
	passAll(t, g)

	if got := len(g.Hand(0)); got != 2 {
		t.Errorf("len(Hand(0)) after Mind Rot = %d, want 2", got)
	}
}

// TestRule702_16e_DamageToAPlayerWithProtectionFromEverythingIsPrevented checks 702.16e and 702.16j: player 2's commander, Tobias Andrion, attacks player 0,
// who has protection from everything, and their Grizzly Bears attack player 1, who hasn't.
func TestRule702_16e_DamageToAPlayerWithProtectionFromEverythingIsPrevented(t *testing.T) {
	t.Parallel()

	commanders := []engine.Commander{{Card: tobias}}
	g := mustStartAt(t, engine.Config{Format: model.FormatCommander}, engine.Start{
		Turn: 3, Active: 2, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 40, Commanders: commanders}, {Life: 40, Commanders: commanders}, {Life: 40, Commanders: commanders}},
		Battlefield: []engine.Permanent{{Card: tobias, Owner: 2, EnteredUnder: 2}, {Card: "Grizzly Bears", Owner: 2, EnteredUnder: 2}},
	})
	commander, bears := g.Permanents(2)[0], g.Permanents(2)[1]
	mustPass(t, g, 2)
	mustResolveTeferisProtection(t, g, 0)
	mustPassUntil(t, g, 3, model.StepDeclareAttackers)
	mustDeclareAttackers(t, g, model.Attack{Attacker: commander, Defender: 0}, model.Attack{Attacker: bears, Defender: 1})
	mustPassUntil(t, g, 3, model.StepPostcombatMain)

	if got := g.CommanderDamage(0, commanderOf(g, 2)); got != 0 {
		t.Errorf("CommanderDamage(0, player 2's commander) = %d, want 0: the damage is prevented", got)
	}
	if got := g.Life(1); got != 38 {
		t.Errorf("Life(1) = %d, want 38: the Grizzly Bears' damage is dealt", got)
	}
}

// TestRule702_16e_ProtectionOfAPlayerPreventsNoDamageToPermanents checks 702.16e: player 0 is protected, and the damage player 1's and player 2's
// Grizzly Bears deal each other is dealt.
func TestRule702_16e_ProtectionOfAPlayerPreventsNoDamageToPermanents(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, engine.Start{
		Turn: 3, Active: 1, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20}, {Life: 20}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1}, {Card: "Grizzly Bears", Owner: 2, EnteredUnder: 2}},
	})
	attacker, blocker := g.Permanents(1)[0], g.Permanents(2)[0]
	mustPass(t, g, 1)
	mustPass(t, g, 2)
	mustResolveTeferisProtection(t, g, 0)
	mustPassUntil(t, g, 3, model.StepDeclareAttackers)
	mustDeclareAttackers(t, g, model.Attack{Attacker: attacker, Defender: 2})
	mustPassUntil(t, g, 3, model.StepDeclareBlockers)
	if err := g.DeclareBlockers(2, []model.Block{{Blocker: blocker, Attacker: attacker}}); err != nil {
		t.Fatalf("DeclareBlockers(2) returned unexpected error: %v", err)
	}
	mustPassUntil(t, g, 3, model.StepPostcombatMain)

	if got := len(g.Permanents(1)) + len(g.Permanents(2)); got != 0 {
		t.Errorf("creatures left after they blocked each other = %d, want 0", got)
	}
}

// addThreeMana puts three mana of the color in player p's pool.
func addThreeMana(g *engine.Game, p model.PlayerID, c model.Color) {
	for range 3 {
		engine.AddMana(g, p, c)
	}
}

// mustResolveTeferisProtection has player p, who has priority, cast Teferi's Protection, and every player pass until it has resolved.
func mustResolveTeferisProtection(t *testing.T, g *engine.Game, p model.PlayerID) {
	t.Helper()

	id := engine.PutInHand(g, p, "Teferi's Protection")[0]
	addThreeMana(g, p, model.ColorWhite)
	if err := g.CastSpell(p, id, engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(%d, Teferi's Protection) returned unexpected error: %v", p, err)
	}
	passAll(t, g)
}
