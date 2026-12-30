package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestThopterSpyNetworkDrawsOnceForEachPlayerDealtCombatDamage checks "Whenever one or more artifact creatures you control deal combat damage to a player, draw a card.".
func TestThopterSpyNetworkDrawsOnceForEachPlayerDealtCombatDamage(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name      string
		attackers []string
		defenders []model.PlayerID
		want      int
	}{
		{name: "two artifact creatures on one player", attackers: []string{"Silver Myr", "Silver Myr"}, defenders: []model.PlayerID{1, 1}, want: 1},
		{name: "on two players", attackers: []string{"Silver Myr", "Silver Myr"}, defenders: []model.PlayerID{1, 2}, want: 2},
		{name: "a creature that is no artifact", attackers: []string{"Grizzly Bears"}, defenders: []model.PlayerID{1}, want: 0},
	} {
		if got := cardsDrawnByAttacking(t, "Thopter Spy Network", test.attackers, test.defenders); got != test.want {
			t.Errorf("%s: cards drawn = %d, want %d", test.name, got, test.want)
		}
	}
}

// TestThopterSpyNetworkDrawsNothingForAnOpponentsCreature checks "you control".
func TestThopterSpyNetworkDrawsNothingForAnOpponentsCreature(t *testing.T) {
	t.Parallel()

	theirAttackDrawsNothing(t, "Thopter Spy Network")
}

// TestThopterSpyNetworkCreatesAThopterAtTheUpkeepOfItsControllerWithAnArtifact checks "At the beginning of your upkeep, if you control an artifact, create a 1/1
// colorless Thopter artifact creature token with flying.".
func TestThopterSpyNetworkCreatesAThopterAtTheUpkeepOfItsControllerWithAnArtifact(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name     string
		active   model.PlayerID
		artifact model.PlayerID
		want     int
	}{
		{name: "your artifact, your upkeep", active: 0, artifact: 0, want: 1},
		{name: "an opponent's artifact", active: 0, artifact: 1, want: 0},
		{name: "an opponent's upkeep", active: 1, artifact: 0, want: 0},
	} {
		g := mustGameAt(t, engine.Start{
			Turn: 3, Active: test.active, Step: model.StepUntap,
			Players:     []engine.PlayerStart{{Life: 20}, {Life: 20}},
			Battlefield: []engine.Permanent{{Card: "Thopter Spy Network"}, {Card: "Sol Ring", Owner: test.artifact, EnteredUnder: test.artifact}},
		})
		mustPassTo(t, g, 3, model.StepUpkeep)
		mustResolveStack(t, g)

		if got := permanentsCount(g, "Thopter Token"); got != test.want {
			t.Errorf("%s: %d Thopters, want %d", test.name, got, test.want)
		}
	}
}

// TestThopterSpyNetworkCreatesNothingOnceTheArtifactIsGone checks "if you control an artifact" again as the ability resolves (603.4).
func TestThopterSpyNetworkCreatesNothingOnceTheArtifactIsGone(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepUntap,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Anguished Unmaking"}}, {Life: 20}},
		Battlefield: permanentsNamed("Thopter Spy Network", "Sol Ring", "Plains", "Swamp", "Plains"),
	})
	mustPassTo(t, g, 3, model.StepUpkeep)

	mustCast(t, g, "Anguished Unmaking", model.TargetObject(mustPermanentNamed(t, g, 0, "Sol Ring").ID))
	mustResolveStack(t, g)

	if got := permanentsCount(g, "Thopter Token"); got != 0 {
		t.Errorf("%d Thopters, want 0", got)
	}
}
