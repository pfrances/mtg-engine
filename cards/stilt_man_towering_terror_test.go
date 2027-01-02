package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

const stiltMan = "Stilt-Man, Towering Terror"

// stealing records the targets offered each time, and targets the permanent of the name.
type stealing struct {
	engine.DefaultChooser

	name    string
	offered [][]string
}

func (s *stealing) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action != model.ActionTarget {
		return s.DefaultChooser.Choose(v, c)
	}
	var offered []string
	for _, o := range c.Options {
		offered = append(offered, nameOf(v, o.Object))
	}
	s.offered = append(s.offered, offered)
	return targeting{s.name}.Choose(v, c)
}

// stealingThenSacrificing targets as its stealing does, and records the permanents offered to be sacrificed, of which it chooses none.
type stealingThenSacrificing struct {
	stealing  stealing
	sacrifice sacrificeRecorder
}

func (s stealingThenSacrificing) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action == model.ActionSacrifice {
		return s.sacrifice.Choose(v, c)
	}
	return s.stealing.Choose(v, c)
}

// stiltManStart is player 0's main phase with Stilt-Man, Abomination, a Forest, a Sol Ring and the other permanents, among three players, player 1 holding the permanents of theirs.
func stiltManStart(theirs []engine.Permanent, others ...string) engine.Start {
	s := threePlayers(permanentsNamed(append([]string{stiltMan, "Abomination, World Ravager", "Forest", "Sol Ring"}, others...)...)...)
	for _, p := range theirs {
		p.Owner, p.EnteredUnder = 1, 1
		s.Battlefield = append(s.Battlefield, p)
	}
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Sol Ring", Owner: 2, EnteredUnder: 2})
	return s
}

// mustSteal has Stilt-Man and Abomination attack player 1, and resolves the ability their combat damage triggers.
func mustSteal(t *testing.T, g *engine.Game) {
	t.Helper()

	mustAttackWith(t, g, []string{stiltMan, "Abomination, World Ravager"}, []model.PlayerID{1, 1})
	mustResolveStack(t, g)
}

// TestStiltManTakesANoncreatureNonlandPermanent checks that one or more Villains trigger once, that the target is a noncreature, nonland permanent the damaged player
// controls, and that you keep it through your next turn.
func TestStiltManTakesANoncreatureNonlandPermanent(t *testing.T) {
	t.Parallel()

	chooser := &stealing{name: "Mind Stone"}
	g := mustGameChoosingAt(t, chooser, stiltManStart([]engine.Permanent{{Card: "Mind Stone"}, {Card: "Plains"}, {Card: "Grizzly Bears"}, {Card: "Sol Ring"}}))
	stone := mustPermanentNamed(t, g, 1, "Mind Stone").ID

	mustSteal(t, g)

	if want := [][]string{{"Mind Stone", "Sol Ring"}}; !slices.EqualFunc(chooser.offered, want, slices.Equal) {
		t.Errorf("targets offered = %q, want %q", chooser.offered, want)
	}
	for _, step := range []struct {
		turn       int
		controller model.PlayerID
	}{{3, 0}, {6, 0}, {7, 1}} {
		if step.turn != 3 {
			mustPassTo(t, g, step.turn, model.StepPrecombatMain)
		}
		if got := mustObject(t, g, stone).Controller; got != step.controller {
			t.Errorf("Mind Stone controller on turn %d = %d, want %d", step.turn, got, step.controller)
		}
	}
	if err := g.ActivateAbility(1, stone, 1, engine.CastChoices{}); err != nil {
		t.Errorf("ActivateAbility(1, Mind Stone, 1) after the effect ended returned unexpected error: %v", err)
	}
}

// TestStiltManPermanentCantBeSacrificed checks "This permanent can't be sacrificed" against what would sacrifice it: its own cost, on this turn and on your next one,
// another cost, a mana ability and an effect.
func TestStiltManPermanentCantBeSacrificed(t *testing.T) {
	t.Parallel()

	t.Run("its_own_cost", func(t *testing.T) {
		t.Parallel()

		g := mustGameChoosingAt(t, &stealing{name: "Mind Stone"}, stiltManStart([]engine.Permanent{{Card: "Mind Stone"}}))
		mustSteal(t, g)
		assertCantActivate(t, g, "Mind Stone", 1, engine.CastChoices{})
		mustPassTo(t, g, 6, model.StepPrecombatMain)
		assertCantActivate(t, g, "Mind Stone", 1, engine.CastChoices{})
	})
	t.Run("a_cost_that_sacrifices_artifacts", func(t *testing.T) {
		t.Parallel()

		// Sai sacrifices two artifacts: player 0 has their Sol Ring and the stolen Mind Stone.
		g := mustGameChoosingAt(t, &stealing{name: "Mind Stone"}, stiltManStart([]engine.Permanent{{Card: "Mind Stone"}}, "Sai, Master Thopterist", "Island", "Island"))
		mustSteal(t, g)
		paid := []model.ObjectID{mustPermanentNamed(t, g, 0, "Sol Ring").ID, mustPermanentNamed(t, g, 0, "Mind Stone").ID}
		assertCantActivate(t, g, "Sai, Master Thopterist", 1, engine.CastChoices{Paid: paid})
	})
	t.Run("a_mana_ability", func(t *testing.T) {
		t.Parallel()

		s := stiltManStart([]engine.Permanent{{Token: model.TreasureToken()}})
		s.Players[0].Hand = []string{"Lightning Bolt"}
		g := mustGameChoosingAt(t, &stealing{name: "Treasure Token"}, s)
		mustSteal(t, g)
		if got := mustPermanentNamed(t, g, 0, "Treasure Token").Controller; got != 0 {
			t.Fatalf("Treasure controller = %d, want 0", got)
		}
		if err := g.CastSpell(0, mustInHand(t, g, "Lightning Bolt"), engine.CastChoices{Targets: [][]model.Target{{model.TargetPlayer(1)}}}); err == nil {
			t.Error("CastSpell(0, Lightning Bolt) with the stolen Treasure as the only red mana returned no error")
		}
	})
	t.Run("an_effect", func(t *testing.T) {
		t.Parallel()

		s := stiltManStart([]engine.Permanent{{Card: "Leyline of Sanctity"}}, "Plains", "Plains", "Plains", "Plains", "Plains", "Plains")
		s.Players[0].Hand = []string{"All Is Dust"}
		g := mustGameChoosingAt(t, &stealing{name: "Leyline of Sanctity"}, s)
		mustSteal(t, g)
		if err := g.CastSpell(0, mustInHand(t, g, "All Is Dust"), engine.CastChoices{}); err != nil {
			t.Fatalf("CastSpell(0, All Is Dust) returned unexpected error: %v", err)
		}
		mustResolveStack(t, g)

		mustPermanentNamed(t, g, 0, "Leyline of Sanctity")
		if got := countNamed(g, 0, stiltMan); got != 0 {
			t.Errorf("Stilt-Man left after All Is Dust = %d, want 0", got)
		}
	})
}

// mustStealAndLoseStiltMan has Stilt-Man attack player 1 and take the permanent the chooser names, then has player 0 kill him with their Lightning Bolt.
func mustStealAndLoseStiltMan(t *testing.T, g *engine.Game) {
	t.Helper()

	mustAttackWith(t, g, []string{stiltMan}, []model.PlayerID{1})
	mustResolveStack(t, g)
	mustPassTo(t, g, 3, model.StepPostcombatMain)
	bolt := engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(mustPermanentNamed(t, g, 0, stiltMan).ID)}}}
	if err := g.CastSpell(0, mustInHand(t, g, "Lightning Bolt"), bolt); err != nil {
		t.Fatalf("CastSpell(0, Lightning Bolt) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
}

// TestStiltManPermanentIsNoSacrificeToOffer checks that "you may sacrifice [something]. If you do" is neither offered nor rewarded when all you could name can't be
// sacrificed (101.2, 118.3, 608.2d), and that "sacrifice any number" doesn't offer it.
func TestStiltManPermanentIsNoSacrificeToOffer(t *testing.T) {
	t.Parallel()

	stealFrom := func(theirs string, others []string, hand ...string) engine.Start {
		s := threePlayers(permanentsNamed(append([]string{stiltMan}, others...)...)...)
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: theirs, Owner: 1, EnteredUnder: 1})
		s.Players[0].Hand = append([]string{"Lightning Bolt"}, hand...)
		s.Players[0].Library = engine.NewLibrary("Island", "Island", "Island", "Island")
		return s
	}
	t.Run("reactor_raid", func(t *testing.T) {
		t.Parallel()

		s := stealFrom("Mind Stone", []string{"Mountain", "Swamp", "Swamp", "Swamp", "Swamp"}, "Midgar, City of Mako")
		g := mustGameChoosingAt(t, &stealing{name: "Mind Stone"}, s)
		mustStealAndLoseStiltMan(t, g)
		raid := engine.CastChoices{Way: spellcast.Way{Form: model.FormAdventure}}
		if err := g.CastSpell(0, mustInHand(t, g, "Midgar, City of Mako"), raid); err != nil {
			t.Fatalf("CastSpell(0, Reactor Raid) returned unexpected error: %v", err)
		}
		mustResolveStack(t, g)

		mustPermanentNamed(t, g, 0, "Mind Stone")
		if got := handSize(g); got != 0 {
			t.Errorf("player 0 has %d cards in hand, want none drawn", got)
		}
	})
	t.Run("kor", func(t *testing.T) {
		t.Parallel()

		const vehicle, kor = "Thopter Fabricator", "Kor, Cause of Vengeance"
		s := stealFrom(vehicle, []string{"Mountain", "Mountain", "Mountain", "Plains", "Swamp"}, kor)
		g := mustGameChoosingAt(t, &stealing{name: vehicle}, s)
		mustStealAndLoseStiltMan(t, g)
		if err := g.CastSpell(0, mustInHand(t, g, kor), engine.CastChoices{}); err != nil {
			t.Fatalf("CastSpell(0, Kor) returned unexpected error: %v", err)
		}
		mustResolveStack(t, g)
		mustPassTo(t, g, 6, model.StepPrecombatMain)
		crew := engine.CastChoices{Paid: []model.ObjectID{mustPermanentNamed(t, g, 0, kor).ID}}
		mustActivate(t, g, vehicle, 1, crew)
		mustResolveStack(t, g)
		hand := handSize(g)
		mustAttackWith(t, g, []string{vehicle}, []model.PlayerID{1})
		mustResolveStack(t, g)

		mustPermanentNamed(t, g, 0, vehicle)
		if got := handSize(g); got != hand {
			t.Errorf("player 0 has %d cards in hand, want %d", got, hand)
		}
	})
	t.Run("bontu", func(t *testing.T) {
		t.Parallel()

		var offered []model.ObjectID
		s := stealFrom("Mind Stone", []string{"Mountain", "Swamp", "Swamp", "Swamp", "Swamp", "Swamp"}, "God-Eternal Bontu")
		g := mustGameChoosingAt(t, stealingThenSacrificing{stealing{name: "Mind Stone"}, sacrificeRecorder{offered: &offered}}, s)
		mustStealAndLoseStiltMan(t, g)
		mustCastAndResolve(t, g, "God-Eternal Bontu")

		if len(offered) != 6 || slices.Contains(offered, mustPermanentNamed(t, g, 0, "Mind Stone").ID) {
			t.Errorf("permanents offered = %q, want your six lands", names(g, offered))
		}
	})
}

// TestStiltManKeepsACompletedSagaOnTheBattlefield checks that a Saga past its last chapter stays while it can't be sacrificed (704.5s), and that its owner sacrifices
// it once the effect ends.
func TestStiltManKeepsACompletedSagaOnTheBattlefield(t *testing.T) {
	t.Parallel()

	saga := engine.Permanent{Card: "History of Benalia", Counters: model.CountersOf(model.CounterKindLore, 2)}
	g := mustGameChoosingAt(t, &stealing{name: "History of Benalia"}, stiltManStart([]engine.Permanent{saga}))
	mustSteal(t, g)

	mustPassTo(t, g, 6, model.StepPrecombatMain)
	mustResolveStack(t, g)
	mustPermanentNamed(t, g, 0, "History of Benalia")

	mustPassTo(t, g, 7, model.StepPrecombatMain)
	if got := names(g, g.Graveyard(1)); !slices.Equal(got, []string{"History of Benalia"}) {
		t.Errorf("Graveyard(1) = %q, want the Saga", got)
	}
}

// TestStiltManTriggersOnlyForCombatDamageOfYourVillains checks "Villains you control deal combat damage to a player".
func TestStiltManTriggersOnlyForCombatDamageOfYourVillains(t *testing.T) {
	t.Parallel()

	t.Run("not_a_Villain", func(t *testing.T) {
		t.Parallel()

		chooser := &stealing{name: "Mind Stone"}
		g := mustGameChoosingAt(t, chooser, stiltManStart([]engine.Permanent{{Card: "Mind Stone"}}, "Grizzly Bears"))
		mustAttackWith(t, g, []string{"Grizzly Bears"}, []model.PlayerID{1})
		if len(chooser.offered) != 0 {
			t.Errorf("targets offered = %q, want none", chooser.offered)
		}
	})
	t.Run("not_yours", func(t *testing.T) {
		t.Parallel()

		chooser := &stealing{name: "Sol Ring"}
		s := stiltManStart([]engine.Permanent{{Card: "Abomination, World Ravager"}})
		g := mustGameChoosingAt(t, chooser, s)
		abomination := mustPermanentNamed(t, g, 1, "Abomination, World Ravager").ID
		mustPassTo(t, g, 4, model.StepDeclareAttackers)
		mustDeclareAttackersOf(t, g, 1, model.Attack{Attacker: abomination, Defender: 0})
		mustPassTo(t, g, 4, model.StepPostcombatMain)
		if got := mustPlayer(t, g, 0).Life; got == 20 {
			t.Fatalf("Player(0).Life = %d, want them damaged", got)
		}
		if len(chooser.offered) != 0 {
			t.Errorf("targets offered = %q, want none", chooser.offered)
		}
	})
	t.Run("not_combat_damage", func(t *testing.T) {
		t.Parallel()

		chooser := &stealing{}
		s := stiltManStart([]engine.Permanent{{Card: "Mind Stone"}}, "Mountain", "Mountain", "Mountain", "Mountain")
		s.Players[0].Hand = []string{"Batroc the Leaper"}
		g := mustGameChoosingAt(t, chooser, s)
		if err := g.CastSpell(0, mustInHand(t, g, "Batroc the Leaper"), engine.CastChoices{Times: []int{1}}); err != nil {
			t.Fatalf("CastSpell(0, Batroc the Leaper) returned unexpected error: %v", err)
		}
		chooser.name = "Grizzly Bears" // no such permanent: Batroc's ability takes no target but the players'
		mustResolveStack(t, g)
		if len(chooser.offered) != 1 {
			t.Errorf("targets offered = %q, want those of Batroc's ability alone", chooser.offered)
		}
	})
}
