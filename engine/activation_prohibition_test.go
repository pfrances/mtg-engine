package engine_test

// Grand Abolisher: "During your turn, your opponents can't cast spells or activate abilities of artifacts, creatures, or enchantments."
// Linvala, Keeper of Silence: "Flying / Activated abilities of creatures your opponents control can't be activated."

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// listsActivation reports whether the actions of player p list an activated ability of the permanent.
func listsActivation(g *engine.Game, p model.PlayerID, id model.ObjectID) bool {
	for _, a := range g.Actions(p) {
		if a.Kind == engine.ActionKindActivate && a.Object == id {
			return true
		}
	}
	return false
}

// TestRule101_2_GrandAbolisherKeepsOpponentsFromActivatingAbilitiesDuringItsControllersTurn checks 602.5, 605.3, 101.2: during player 0's turn, with Grand Abolisher under their control,
// a player they are an opponent of can't activate an ability of an artifact, a creature or an enchantment, a mana ability included, though the timing lets them (101.2:
// the rule that prohibits wins), and the actions they are offered don't list it. They can activate a land's ability, on their own turn or another player's they can activate any, and player 0 can activate theirs.
func TestRule101_2_GrandAbolisherKeepsOpponentsFromActivatingAbilitiesDuringItsControllersTurn(t *testing.T) {
	t.Parallel()

	newGame := func(t *testing.T) *engine.Game {
		t.Helper()

		g := mustNewGameInMainPhase(t)
		engine.PutOntoBattlefield(g, 0, "Grand Abolisher")
		return g
	}
	scry := func(g *engine.Game, p model.PlayerID, id model.ObjectID) error {
		for _, c := range []model.Color{model.ColorColorless, model.ColorColorless, model.ColorBlue, model.ColorBlue} {
			engine.AddMana(g, p, c)
		}
		return g.ActivateAbility(p, id, castleVantressScrying, engine.CastChoices{})
	}

	t.Run("an_ability_of_a_creature", func(t *testing.T) {
		t.Parallel()

		g := newGame(t)
		rotpriest := engine.PutOntoBattlefield(g, 1, necrogenRotpriest)
		mustPassToPlayer(t, g, 1)
		for _, c := range []model.Color{model.ColorColorless, B, G} {
			engine.AddMana(g, 1, c)
		}

		err := g.ActivateAbility(1, rotpriest, necrogenGivesDeathtouch, engine.CastChoices{Targets: oneEach(model.TargetObject(rotpriest))})
		if !errors.Is(err, engine.ErrCantActivate) {
			t.Errorf("ActivateAbility(1, Necrogen Rotpriest) during player 0's turn error = %v, want %v", err, engine.ErrCantActivate)
		}
		if listsActivation(g, 1, rotpriest) {
			t.Errorf("Actions(1) lists an ability of Necrogen Rotpriest during player 0's turn, want none")
		}
	})
	t.Run("a_mana_ability_of_an_artifact", func(t *testing.T) {
		t.Parallel()

		g := newGame(t)
		ring := engine.PutOntoBattlefield(g, 1, "Sol Ring")
		mustPassToPlayer(t, g, 1)

		if err := g.TapForMana(1, ring, engine.ManaChoice{}); !errors.Is(err, engine.ErrCantActivate) {
			t.Errorf("TapForMana(1, Sol Ring) during player 0's turn error = %v, want %v", err, engine.ErrCantActivate)
		}
	})
	t.Run("an_ability_of_a_land", func(t *testing.T) {
		t.Parallel()

		g := newGame(t)
		vantress := engine.PutOntoBattlefield(g, 1, castleVantress)
		mustPassToPlayer(t, g, 1)

		if err := scry(g, 1, vantress); err != nil {
			t.Errorf("ActivateAbility(1, Castle Vantress) during player 0's turn returned unexpected error: %v", err)
		}
	})
	t.Run("on_the_opponents_own_turn", func(t *testing.T) {
		t.Parallel()

		g := newGame(t)
		rotpriest := engine.PutOntoBattlefield(g, 1, necrogenRotpriest)
		mustPassUntil(t, g, 2, model.StepPrecombatMain)
		for _, c := range []model.Color{model.ColorColorless, B, G} {
			engine.AddMana(g, 1, c)
		}

		err := g.ActivateAbility(1, rotpriest, necrogenGivesDeathtouch, engine.CastChoices{Targets: oneEach(model.TargetObject(rotpriest))})
		if err != nil {
			t.Errorf("ActivateAbility(1, Necrogen Rotpriest) during their own turn returned unexpected error: %v", err)
		}
	})
	t.Run("a_third_player_during_another_opponents_turn", func(t *testing.T) {
		t.Parallel()

		g := newGame(t)
		ring := engine.PutOntoBattlefield(g, 1, "Sol Ring")
		mustPassUntil(t, g, 3, model.StepPrecombatMain)
		mustPassToPlayer(t, g, 1)

		if err := g.TapForMana(1, ring, engine.ManaChoice{}); err != nil {
			t.Errorf("TapForMana(1, Sol Ring) during player 2's turn, with Grand Abolisher under player 0, returned unexpected error: %v", err)
		}
	})
	t.Run("its_controller", func(t *testing.T) {
		t.Parallel()

		g := newGame(t)
		rotpriest := engine.PutOntoBattlefield(g, 0, necrogenRotpriest)
		for _, c := range []model.Color{model.ColorColorless, B, G} {
			engine.AddMana(g, 0, c)
		}

		err := g.ActivateAbility(0, rotpriest, necrogenGivesDeathtouch, engine.CastChoices{Targets: oneEach(model.TargetObject(rotpriest))})
		if err != nil {
			t.Errorf("ActivateAbility(0, Necrogen Rotpriest) during their own turn returned unexpected error: %v", err)
		}
	})
}

// TestRule602_5_AProhibitedManaAbilityCantBeActivated checks 602.5, 605.3: Grand Abolisher keeps player 1 from tapping Llanowar Elves for mana during player 0's turn, and the game
// doesn't tap it for them either (601.2g): with Llanowar Elves and three Islands, they can't pay the {2}{U}{U} of Castle Vantress's scry, which the four sources pay without the rule,
// and the actions they are offered list the scry as one they can't pay.
func TestRule602_5_AProhibitedManaAbilityCantBeActivated(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Grand Abolisher")
	elves := engine.PutOntoBattlefield(g, 1, "Llanowar Elves")
	vantress := engine.PutOntoBattlefield(g, 1, castleVantress)
	for range 3 {
		engine.PutOntoBattlefield(g, 1, "Island")
	}
	mustPassToPlayer(t, g, 1)

	if err := g.TapForMana(1, elves, engine.ManaChoice{}); !errors.Is(err, engine.ErrCantActivate) {
		t.Errorf("TapForMana(1, Llanowar Elves) during player 0's turn error = %v, want %v", err, engine.ErrCantActivate)
	}
	if err := g.ActivateAbility(1, vantress, castleVantressScrying, engine.CastChoices{}); !errors.Is(err, engine.ErrNotEnoughMana) {
		t.Errorf("ActivateAbility(1, Castle Vantress) with Llanowar Elves and three Islands to pay {2}{U}{U} error = %v, want %v", err, engine.ErrNotEnoughMana)
	}
	actions := g.Actions(1)
	i := slices.IndexFunc(actions, func(a engine.Action) bool {
		return a.Kind == engine.ActionKindActivate && a.Object == vantress && engine.AbilityIndex(g, vantress, a.Ability) == castleVantressScrying
	})
	if i < 0 {
		t.Fatal("Actions(1) doesn't list the scry of Castle Vantress, want it listed")
	}
	if actions[i].Payable {
		t.Error("Actions(1) lists the scry of Castle Vantress as payable with Llanowar Elves and three Islands, want it unpayable")
	}
}

// TestRule602_5_CastCostDoesntCountAProhibitedManaAbility checks 602.5, 605.3, 601.2g: with a Forest and Llanowar Elves, player 1 can pay the {1}{G} of Grizzly Bears,
// but not while Linvala, Keeper of Silence, which another player controls, keeps the Elves from being tapped for mana.
func TestRule602_5_CastCostDoesntCountAProhibitedManaAbility(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		linvala bool
		want    bool
	}{
		"prohibited": {linvala: true},
		"allowed":    {want: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			if test.linvala {
				engine.PutOntoBattlefield(g, 0, "Linvala, Keeper of Silence")
			}
			engine.PutOntoBattlefield(g, 1, "Llanowar Elves")
			engine.PutOntoBattlefield(g, 1, "Forest")
			bears := engine.PutInHand(g, 1, "Grizzly Bears")[0]
			mustPassUntil(t, g, 2, model.StepPrecombatMain)

			total, err := g.CastCost(1, bears, engine.CastChoices{})
			if err != nil {
				t.Fatalf("CastCost(1, Grizzly Bears) returned unexpected error: %v", err)
			}

			if total.Payable != test.want {
				t.Errorf("CastCost(1, Grizzly Bears) Payable = %t, want %t", total.Payable, test.want)
			}
		})
	}
}

// TestRule602_5_LinvalaKeepsOpponentsCreaturesAbilitiesFromBeingActivated checks 602.5, 605.3 and Linvala's ruling of 2017-03-14: with Linvala, Keeper of Silence under player 0's control,
// the creatures of players 1 and 2 can't have their activated abilities activated on any turn, their mana abilities included; player 0's can.
func TestRule602_5_LinvalaKeepsOpponentsCreaturesAbilitiesFromBeingActivated(t *testing.T) {
	t.Parallel()

	t.Run("during_their_own_turn", func(t *testing.T) {
		t.Parallel()

		g := mustNewGameInMainPhase(t)
		engine.PutOntoBattlefield(g, 0, "Linvala, Keeper of Silence")
		rotpriest := engine.PutOntoBattlefield(g, 1, necrogenRotpriest)
		elves := engine.PutOntoBattlefield(g, 1, "Llanowar Elves")
		mustPassUntil(t, g, 2, model.StepPrecombatMain)
		for _, c := range []model.Color{model.ColorColorless, B, G} {
			engine.AddMana(g, 1, c)
		}

		err := g.ActivateAbility(1, rotpriest, necrogenGivesDeathtouch, engine.CastChoices{Targets: oneEach(model.TargetObject(rotpriest))})
		if !errors.Is(err, engine.ErrCantActivate) {
			t.Errorf("ActivateAbility(1, Necrogen Rotpriest) during their own turn error = %v, want %v", err, engine.ErrCantActivate)
		}
		if err := g.TapForMana(1, elves, engine.ManaChoice{}); !errors.Is(err, engine.ErrCantActivate) {
			t.Errorf("TapForMana(1, Llanowar Elves) during their own turn error = %v, want %v", err, engine.ErrCantActivate)
		}
	})
	t.Run("another_opponent_during_player_0s_turn", func(t *testing.T) {
		t.Parallel()

		g := mustNewGameInMainPhase(t)
		engine.PutOntoBattlefield(g, 0, "Linvala, Keeper of Silence")
		elves := engine.PutOntoBattlefield(g, 2, "Llanowar Elves")
		mustPassToPlayer(t, g, 2)

		if err := g.TapForMana(2, elves, engine.ManaChoice{}); !errors.Is(err, engine.ErrCantActivate) {
			t.Errorf("TapForMana(2, Llanowar Elves) error = %v, want %v", err, engine.ErrCantActivate)
		}
	})
	t.Run("its_controller", func(t *testing.T) {
		t.Parallel()

		g := mustNewGameInMainPhase(t)
		engine.PutOntoBattlefield(g, 0, "Linvala, Keeper of Silence")
		rotpriest := engine.PutOntoBattlefield(g, 0, necrogenRotpriest)
		elves := engine.PutOntoBattlefield(g, 0, "Llanowar Elves")
		for _, c := range []model.Color{model.ColorColorless, B, G} {
			engine.AddMana(g, 0, c)
		}

		err := g.ActivateAbility(0, rotpriest, necrogenGivesDeathtouch, engine.CastChoices{Targets: oneEach(model.TargetObject(rotpriest))})
		if err != nil {
			t.Errorf("ActivateAbility(0, Necrogen Rotpriest) returned unexpected error: %v", err)
		}
		if err := g.TapForMana(0, elves, engine.ManaChoice{}); err != nil {
			t.Errorf("TapForMana(0, Llanowar Elves) returned unexpected error: %v", err)
		}
	})
}

// TestRule604_2_DressDownEndsGrandAbolishersProhibition checks 604.2, 613.1f: under Dress Down, which has creatures lose all abilities, Grand Abolisher has no ability to prohibit with,
// so player 1 taps Sol Ring, an artifact whose ability the prohibition would cover, for {C}{C} during player 0's turn.
func TestRule604_2_DressDownEndsGrandAbolishersProhibition(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Grand Abolisher")
	engine.PutOntoBattlefield(g, 0, "Dress Down")
	ring := engine.PutOntoBattlefield(g, 1, "Sol Ring")
	mustPassToPlayer(t, g, 1)

	if err := g.TapForMana(1, ring, engine.ManaChoice{}); err != nil {
		t.Fatalf("TapForMana(1, Sol Ring) under Dress Down returned unexpected error: %v", err)
	}
	if got := g.ManaInPool(1, model.ColorColorless); got != 2 {
		t.Errorf("ManaInPool(1, colorless) = %d, want 2", got)
	}
}
