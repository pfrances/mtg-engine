package engine_test

// Training Grounds: "Activated abilities of creatures you control cost {2} less to activate. This effect can't reduce the mana in that cost to less than one mana."
// Suppression Field: "Activated abilities cost {2} more to activate unless they're mana abilities."
// Myr Galvanizer: "Other Myr creatures you control get +1/+1. / {1}, {T}: Untap each other Myr you control."

import (
	"errors"
	"testing"

	"mtg-engine/engine"
)

const (
	trainingGrounds   = "Training Grounds"
	suppressionField  = "Suppression Field"
	myrGalvanizer     = "Myr Galvanizer"
	castleVantress    = "Castle Vantress"
	necrogenRotpriest = "Necrogen Rotpriest"
	dranaBloodchief   = "Drana, Kalastria Bloodchief"
)

// Indexes of the activated abilities of the cards of these tests among their abilities.
const (
	galvanizersAbility    = 1 // after its static ability
	teferisMinusThree     = 2 // after its static ability and its +1
	dranasAbility         = 0 // the keyword it has isn't one of its abilities
	castleVantressScrying = 2 // after its enters-tapped replacement and its mana ability
)

// activationCost returns the cost the actions of player p list for the activated ability of the permanent, which they list once.
func activationCost(t *testing.T, g *engine.Game, p engine.PlayerID, id engine.ObjectID) engine.Cost {
	t.Helper()

	var costs []engine.Cost
	for _, a := range g.Actions(p) {
		if a.Kind == engine.ActionKindActivate && a.Object == id {
			costs = append(costs, a.Cost)
		}
	}
	if len(costs) != 1 {
		t.Fatalf("Actions(%d) lists %d activated abilities of the permanent, want 1", p, len(costs))
	}
	return costs[0]
}

// TestRule602_2b_TrainingGroundsReducesTheActivationCostsOfCreaturesYouControl checks 602.2b, 601.2f, 118.7: with Training Grounds under player 0's control, Necrogen Rotpriest's
// {1}{B}{G} costs {B}{G} to activate, as the game shows and as it takes; the Rotpriest of player 1, a land's ability, Castle Vantress's, and Skrelv's {W/P}, which has no generic mana
// to reduce (118.7a), cost what they did.
func TestRule602_2b_TrainingGroundsReducesTheActivationCostsOfCreaturesYouControl(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		player engine.PlayerID // who is asked what they can do
		setup  func(g *engine.Game) engine.ObjectID
		want   engine.ManaCost
	}{
		{
			name: "a_creature_you_control", setup: func(g *engine.Game) engine.ObjectID { return engine.PutOntoBattlefield(g, 0, necrogenRotpriest) },
			want: engine.ManaCost{Symbols: engine.Mana{B: 1, G: 1}},
		},
		{
			name: "a_creature_an_opponent_controls", player: 1, setup: func(g *engine.Game) engine.ObjectID { return engine.PutOntoBattlefield(g, 1, necrogenRotpriest) },
			want: engine.ManaCost{Generic: 1, Symbols: engine.Mana{B: 1, G: 1}},
		},
		{
			name: "a_land", setup: func(g *engine.Game) engine.ObjectID { return engine.PutOntoBattlefield(g, 0, castleVantress) },
			want: engine.ManaCost{Generic: 2, Symbols: engine.Mana{U: 2}},
		},
		{
			name: "no_generic_mana", setup: func(g *engine.Game) engine.ObjectID { return engine.PutOntoBattlefield(g, 0, skrelv) },
			want: engine.ManaCost{Phyrexian: engine.Mana{W: 1}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			engine.PutOntoBattlefield(g, 0, trainingGrounds)
			id := tc.setup(g)
			if tc.player != 0 {
				g.PassPriority() // player 1 receives priority
			}

			if got := activationCost(t, g, tc.player, id).Mana; got != tc.want {
				t.Errorf("the mana of the cost Actions(%d) lists = %+v, want %+v", tc.player, got, tc.want)
			}
		})
	}

	t.Run("it_takes_the_cost_it_shows", func(t *testing.T) {
		t.Parallel()

		g := mustNewGameInMainPhase(t)
		engine.PutOntoBattlefield(g, 0, trainingGrounds)
		rotpriest := engine.PutOntoBattlefield(g, 0, necrogenRotpriest)
		engine.AddMana(g, 0, B)
		engine.AddMana(g, 0, G)

		if err := g.ActivateAbility(0, rotpriest, necrogenGivesDeathtouch, engine.CastChoices{Targets: oneEach(engine.TargetObject(rotpriest))}); err != nil {
			t.Fatalf("ActivateAbility(0, Necrogen Rotpriest) with {B}{G} returned unexpected error: %v", err)
		}
	})
}

// TestRule601_2f_TrainingGroundsLeavesOneMana checks 601.2f and Training Grounds' "This effect can't reduce the mana in that cost to less than one mana": Myr Galvanizer's {1}
// stays {1} (the cost shows it, and activating it with no mana is refused).
func TestRule601_2f_TrainingGroundsLeavesOneMana(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, trainingGrounds)
	galvanizer := engine.PutOntoBattlefield(g, 0, myrGalvanizer)

	if got, want := activationCost(t, g, 0, galvanizer).Mana, (engine.ManaCost{Generic: 1}); got != want {
		t.Errorf("the mana of the cost Actions(0) lists for Myr Galvanizer = %+v, want %+v", got, want)
	}
	if err := g.ActivateAbility(0, galvanizer, galvanizersAbility, engine.CastChoices{}); !errors.Is(err, engine.ErrNotEnoughMana) {
		t.Errorf("ActivateAbility(0, Myr Galvanizer) with no mana error = %v, want %v", err, engine.ErrNotEnoughMana)
	}
}

// TestRule601_2f_IncreasesApplyBeforeReductions checks 601.2f and the ruling of Training Grounds of 2025-10-02 that a cost is raised first: under Suppression Field alone,
// Myr Galvanizer's {1} is {3}; with Training Grounds too it is {1}, {1} raised to {3} then reduced by {2}, which the floor of one mana allows; Necrogen Rotpriest's {1}{B}{G}
// is {1}{B}{G}, and not {2}{B}{G} as reducing it first, to {B}{G}, would leave it.
func TestRule601_2f_IncreasesApplyBeforeReductions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		grounds        bool
		galvanizerCost engine.ManaCost
		rotpriestCost  engine.ManaCost
	}{
		{name: "suppression_field_alone", galvanizerCost: engine.ManaCost{Generic: 3}, rotpriestCost: engine.ManaCost{Generic: 3, Symbols: engine.Mana{B: 1, G: 1}}},
		{name: "with_training_grounds", grounds: true, galvanizerCost: engine.ManaCost{Generic: 1}, rotpriestCost: engine.ManaCost{Generic: 1, Symbols: engine.Mana{B: 1, G: 1}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			engine.PutOntoBattlefield(g, 0, suppressionField)
			if tc.grounds {
				engine.PutOntoBattlefield(g, 0, trainingGrounds)
			}
			galvanizer := engine.PutOntoBattlefield(g, 0, myrGalvanizer)
			rotpriest := engine.PutOntoBattlefield(g, 0, necrogenRotpriest)

			if got := activationCost(t, g, 0, galvanizer).Mana; got != tc.galvanizerCost {
				t.Errorf("the mana of the cost Actions(0) lists for Myr Galvanizer = %+v, want %+v", got, tc.galvanizerCost)
			}
			if got := activationCost(t, g, 0, rotpriest).Mana; got != tc.rotpriestCost {
				t.Errorf("the mana of the cost Actions(0) lists for Necrogen Rotpriest = %+v, want %+v", got, tc.rotpriestCost)
			}
		})
	}
}

// TestRule602_2b_SuppressionFieldTaxesActivatedAbilities checks 602.2b, 601.2f, 605.1a: Castle Vantress's scry costs {4}{U}{U} under Suppression Field, and a loyalty ability,
// which is an activated ability and no mana ability, costs {2}: Teferi, Time Raveler's −3 is refused with an empty pool and accepted with {2}.
func TestRule602_2b_SuppressionFieldTaxesActivatedAbilities(t *testing.T) {
	t.Parallel()

	t.Run("a_land_ability", func(t *testing.T) {
		t.Parallel()

		g := mustNewGameInMainPhase(t)
		engine.PutOntoBattlefield(g, 1, suppressionField)
		vantress := engine.PutOntoBattlefield(g, 0, castleVantress)

		if got, want := activationCost(t, g, 0, vantress).Mana, (engine.ManaCost{Generic: 4, Symbols: engine.Mana{U: 2}}); got != want {
			t.Errorf("the mana of the cost Actions(0) lists for Castle Vantress's scry = %+v, want %+v", got, want)
		}
		if err := g.ActivateAbility(0, vantress, castleVantressScrying, engine.CastChoices{}); !errors.Is(err, engine.ErrNotEnoughMana) {
			t.Errorf("ActivateAbility(0, Castle Vantress) with no mana error = %v, want %v", err, engine.ErrNotEnoughMana)
		}
	})

	t.Run("a_loyalty_ability", func(t *testing.T) {
		t.Parallel()

		g := mustNewGameInMainPhase(t)
		engine.PutOntoBattlefield(g, 1, suppressionField)
		walker := putWalker(g, 0, teferi, 4)
		bounce := engine.CastChoices{Targets: oneEach(engine.TargetObject(engine.PutOntoBattlefield(g, 0, "Grizzly Bears")))}

		if err := g.ActivateAbility(0, walker, teferisMinusThree, bounce); !errors.Is(err, engine.ErrNotEnoughMana) {
			t.Fatalf("ActivateAbility(0, Teferi, Time Raveler, −3) with no mana error = %v, want %v", err, engine.ErrNotEnoughMana)
		}
		engine.AddMana(g, 0, engine.ColorColorless)
		engine.AddMana(g, 0, engine.ColorColorless)
		if err := g.ActivateAbility(0, walker, teferisMinusThree, bounce); err != nil {
			t.Errorf("ActivateAbility(0, Teferi, Time Raveler, −3) with {2} returned unexpected error: %v", err)
		}
	})
}

// TestRule601_2f_TrainingGroundsReducesTheXOfAnActivationCost checks 601.2f, 107.3 and the ruling of Training Grounds of 2025-10-02, whose example this is: with X equal to 5,
// Drana, Kalastria Bloodchief's {X}{B}{B} costs {3}{B}{B}, so {2}{B}{B} can't pay it and {3}{B}{B} does.
func TestRule601_2f_TrainingGroundsReducesTheXOfAnActivationCost(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, trainingGrounds)
	drana := engine.PutOntoBattlefield(g, 0, dranaBloodchief)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	activation := engine.CastChoices{X: 5, Targets: oneEach(engine.TargetObject(bears))}
	for _, c := range []engine.Color{engine.ColorColorless, engine.ColorColorless, engine.ColorBlack, engine.ColorBlack} {
		engine.AddMana(g, 0, c)
	}

	if err := g.ActivateAbility(0, drana, dranasAbility, activation); !errors.Is(err, engine.ErrNotEnoughMana) {
		t.Fatalf("ActivateAbility(0, Drana, Kalastria Bloodchief) for X = 5 with {2}{B}{B} error = %v, want %v", err, engine.ErrNotEnoughMana)
	}
	engine.AddMana(g, 0, engine.ColorColorless)
	if err := g.ActivateAbility(0, drana, dranasAbility, activation); err != nil {
		t.Fatalf("ActivateAbility(0, Drana, Kalastria Bloodchief) for X = 5 with {3}{B}{B} returned unexpected error: %v", err)
	}
	if got := g.ManaInPool(0, engine.ColorColorless) + g.ManaInPool(0, engine.ColorBlack); got != 0 {
		t.Errorf("mana left in the pool after activating for X = 5 with {3}{B}{B} = %d, want 0: {3}{B}{B} is paid", got)
	}
}

// TestRule609_4b_ChromaticOrreryPaysAnActivationInAnotherPlayersTurn checks 609.4b, 602.2b: player 1's Chromatic Orrery lets player 1 pay the {1}{B}{G} of Necrogen Rotpriest's
// ability with {R}{R}{C} on player 0's turn: the rule is about its controller, whoever's turn it is, both in the actions offered and as they activate it.
func TestRule609_4b_ChromaticOrreryPaysAnActivationInAnotherPlayersTurn(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 1, "Chromatic Orrery")
	rotpriest := engine.PutOntoBattlefield(g, 1, necrogenRotpriest)
	mustPassToPlayer(t, g, 1)
	for _, c := range []engine.Color{R, R, engine.ColorColorless} {
		engine.AddMana(g, 1, c)
	}

	if a := offered(g, 1, rotpriest)[necrogenGivesDeathtouch]; !a.Payable {
		t.Errorf("Actions(1) to activate Necrogen Rotpriest's ability = %+v, want it payable", a)
	}
	if err := g.ActivateAbility(1, rotpriest, necrogenGivesDeathtouch, engine.CastChoices{Targets: oneEach(engine.TargetObject(rotpriest))}); err != nil {
		t.Errorf("ActivateAbility(1, Necrogen Rotpriest) with {R}{R}{C} on player 0's turn returned unexpected error: %v", err)
	}
}
