package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// mustSetBattlesphereAttacking is a game in which player 0 cast Myr Battlesphere and, on their next turn, is about to declare attackers, player 1 having a Silver Myr and a Liliana.
func mustSetBattlesphereAttacking(t *testing.T) *engine.Game {
	t.Helper()

	liliana := engine.Permanent{Card: "Liliana, the Last Hope", Owner: 1, EnteredUnder: 1, Counters: model.CountersOf(model.CounterKindLoyalty, 9)}
	battlefield := append(permanentsNamed("Plains", "Plains", "Plains", "Plains", "Plains", "Plains", "Plains", "Grizzly Bears"), theirs("Silver Myr", "Plains")...)
	g := mustGameChoosingAt(t, untappingAll{}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Myr Battlesphere"}, Library: engine.NewLibrary("Forest")}, {Life: 20, Hand: []string{"Swords to Plowshares"}, Library: engine.NewLibrary("Forest")}},
		Battlefield: append(battlefield, liliana),
	})
	mustCastAndResolve(t, g, "Myr Battlesphere")
	mustPassTo(t, g, 5, model.StepDeclareAttackers)
	return g
}

// TestMyrBattlesphereTapsYourMyrToGrowAndToDamageWhatItAttacks checks "When this creature enters, create four 1/1 colorless Myr artifact creature tokens." and
// "Whenever this creature attacks, you may tap X untapped Myr you control. If you do, this creature gets +X/+0 until end of turn and deals X damage to the player or
// planeswalker it's attacking.": another creature of yours and a Myr of your opponent are no Myr you control.
func TestMyrBattlesphereTapsYourMyrToGrowAndToDamageWhatItAttacks(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		planeswalker  bool
		life, loyalty int
	}{
		"the player":       {life: 16, loyalty: 9},
		"the planeswalker": {planeswalker: true, life: 20, loyalty: 5},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustSetBattlesphereAttacking(t)
			sphere, liliana := mustPermanentNamed(t, g, 0, "Myr Battlesphere").ID, mustPermanentNamed(t, g, 1, "Liliana, the Last Hope").ID
			attack := model.Attack{Attacker: sphere, Defender: 1}
			if test.planeswalker {
				attack.Planeswalker = liliana
			}
			if err := g.DeclareAttackers(0, []model.Attack{attack}); err != nil {
				t.Fatalf("DeclareAttackers(0, %+v) returned unexpected error: %v", attack, err)
			}
			mustResolveStack(t, g)

			tapped := 0
			for _, id := range g.Permanents(0) {
				if o := mustObject(t, g, id); o.Name == "Myr Token" && o.Tapped {
					tapped++
				}
			}
			if tapped != 4 {
				t.Errorf("tapped Myr Tokens = %d, want 4", tapped)
			}
			if mustPermanentNamed(t, g, 0, "Grizzly Bears").Tapped || mustPermanentNamed(t, g, 1, "Silver Myr").Tapped {
				t.Error("Grizzly Bears or the opponent's Silver Myr is tapped, want both untapped")
			}
			if got := mustPermanent(t, g, sphere).Power; got != 8 {
				t.Errorf("Power of Myr Battlesphere = %d, want 8", got)
			}
			player, _ := g.Player(1)
			if loyalty := mustPermanent(t, g, liliana).Counters.Of(model.CounterKindLoyalty); player.Life != test.life || loyalty != test.loyalty {
				t.Errorf("life and loyalty = %d and %d, want %d and %d", player.Life, loyalty, test.life, test.loyalty)
			}
		})
	}
}

// TestMyrBattlesphereStillDamagesWhatItWasAttackingAsItLeft checks that the damage is dealt by the creature as it last was, to what it was attacking (608.2h).
func TestMyrBattlesphereStillDamagesWhatItWasAttackingAsItLeft(t *testing.T) {
	t.Parallel()

	g := mustSetBattlesphereAttacking(t)
	sphere := mustPermanentNamed(t, g, 0, "Myr Battlesphere").ID
	if err := g.DeclareAttackers(0, []model.Attack{{Attacker: sphere, Defender: 1}}); err != nil {
		t.Fatalf("DeclareAttackers(0, Myr Battlesphere) returned unexpected error: %v", err)
	}
	mustPass(t, g, 0)
	if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(sphere)}}}); err != nil {
		t.Fatalf("CastSpell(1, Swords to Plowshares) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if player, _ := g.Player(1); player.Life != 16 {
		t.Errorf("Life of player 1 = %d, want 16", player.Life)
	}
}

// TestMyrBattlesphereDealsNoDamageOnceThePlaneswalkerItAttackedIsRemovedFromCombat checks that a creature whose planeswalker changed controllers attacks nothing (506.4c).
func TestMyrBattlesphereDealsNoDamageOnceThePlaneswalkerItAttackedIsRemovedFromCombat(t *testing.T) {
	t.Parallel()

	liliana := engine.Permanent{Card: "Liliana, the Last Hope", Owner: 1, EnteredUnder: 1, Counters: model.CountersOf(model.CounterKindLoyalty, 9)}
	battlefield := append(permanentsNamed("Vedalken Orrery", "Island", "Island", "Island", "Island", "Island", "Island", "Myr Battlesphere", "Silver Myr"), liliana)
	g := mustGameChoosingAt(t, untappingAll{}, engine.Start{
		Turn: 3, Step: model.StepDeclareAttackers,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Confiscate"}}, {Life: 20}},
		Battlefield: battlefield,
	})
	sphere, planeswalker := mustPermanentNamed(t, g, 0, "Myr Battlesphere").ID, mustPermanentNamed(t, g, 1, "Liliana, the Last Hope").ID
	if err := g.DeclareAttackers(0, []model.Attack{{Attacker: sphere, Defender: 1, Planeswalker: planeswalker}}); err != nil {
		t.Fatalf("DeclareAttackers(0, Myr Battlesphere) returned unexpected error: %v", err)
	}
	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(planeswalker)}}}); err != nil {
		t.Fatalf("CastSpell(0, Confiscate) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := mustPermanent(t, g, sphere).Power; got != 5 {
		t.Errorf("Power of Myr Battlesphere = %d, want 5", got)
	}
	if got := mustPermanent(t, g, planeswalker).Counters.Of(model.CounterKindLoyalty); got != 9 {
		t.Errorf("Loyalty of Liliana, the Last Hope = %d, want 9", got)
	}
}
