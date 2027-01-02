package engine_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

// TestRule601_2a_CastingPutsTheCardOnTheStack checks 601.2a, 117.3c: casting a spell moves the card from the caster's hand to the top of the stack,
// and the caster receives priority afterward.
func TestRule601_2a_CastingPutsTheCardOnTheStack(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutInHand(g, 0, "Sol Ring")
	mustTapForMana(t, g, 0, mustPlayIsland(t, g))

	if err := g.CastSpell(0, inHand(t, g, 0, "Sol Ring"), engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Sol Ring) returned unexpected error: %v", err)
	}

	if got, want := names(g, g.Stack()), []string{"Sol Ring"}; !slices.Equal(got, want) {
		t.Errorf("Stack() = %v, want %v", got, want)
	}
	if got := names(g, g.Hand(0)); len(got) != 0 {
		t.Errorf("Hand(0) = %v, want empty", got)
	}
	if got, ok := engine.PriorityPlayer(g); !ok || got != 0 {
		t.Errorf("PriorityPlayer() = %d, %t, want 0, true", got, ok)
	}
}

// TestRule117_4_CastingASpellRestartsThePasses checks 117.3c, 117.4: casting a spell is an action, so the passes made before it don't count toward all players passing in succession.
func TestRule117_4_CastingASpellRestartsThePasses(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutInHand(g, 3, "Opt")
	engine.AddMana(g, 3, model.ColorBlue) // floating, so player 3 takes no action before casting
	mustPass(t, g, 0)                     // player 0
	mustPass(t, g, 1)                     // player 1
	mustPass(t, g, 2)                     // player 2

	if err := g.CastSpell(3, inHand(t, g, 3, "Opt"), engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(3, Opt) returned unexpected error: %v", err)
	}
	mustPass(t, g, 3) // player 3
	mustPass(t, g, 0) // player 0
	mustPass(t, g, 1) // player 1

	if got := g.Step(); got != model.StepPrecombatMain {
		t.Errorf("Step() = %v, want %v", got, model.StepPrecombatMain)
	}
	if got, ok := engine.PriorityPlayer(g); !ok || got != 2 {
		t.Errorf("PriorityPlayer() = %d, %t, want 2, true: player 2 hasn't passed since player 3 cast Opt", got, ok)
	}
	if got, want := names(g, g.Stack()), []string{"Opt"}; !slices.Equal(got, want) {
		t.Errorf("Stack() = %v, want %v", got, want)
	}
}

// TestRule601_2h_CastingPaysTheManaCost checks 601.2h, 118.3a, 202.1a: the caster pays the spell's mana cost by removing that mana from their mana pool.
func TestRule601_2h_CastingPaysTheManaCost(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutInHand(g, 0, "Opt")
	engine.AddMana(g, 0, model.ColorBlue)
	engine.AddMana(g, 0, model.ColorBlue)

	if err := g.CastSpell(0, inHand(t, g, 0, "Opt"), engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Opt) returned unexpected error: %v", err)
	}

	if got := g.ManaInPool(0, model.ColorBlue); got != 1 {
		t.Errorf("ManaInPool(0, %v) after paying {U} out of two blue = %d, want 1", model.ColorBlue, got)
	}
}

// TestRule118_3_CantCastWithoutTheMana checks 118.3, 601.2h, 107.4a: a player can't pay a cost without the mana to pay it fully, and colored mana in a cost is paid only with mana of that color.
// The casting is then illegal and the game returns to the moment before it (601.2, 734): the card stays in hand and no mana is spent.
func TestRule118_3_CantCastWithoutTheMana(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		card string
		pool []model.Color
	}{
		{name: "empty_pool", card: "Opt"},
		{name: "wrong_color", card: "Opt", pool: []model.Color{model.ColorGreen, model.ColorGreen}},
		{name: "colored_mana_cant_pay_generic_twice", card: "Impulse", pool: []model.Color{model.ColorBlue}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			engine.PutInHand(g, 0, tc.card)
			for _, c := range tc.pool {
				engine.AddMana(g, 0, c)
			}

			if err := g.CastSpell(0, inHand(t, g, 0, tc.card), engine.CastChoices{}); !errors.Is(err, engine.ErrNotEnoughMana) {
				t.Errorf("CastSpell(0, %s) with %v in pool error = %v, want %v", tc.card, tc.pool, err, engine.ErrNotEnoughMana)
			}
			if got := names(g, g.Hand(0)); !slices.Contains(got, tc.card) {
				t.Errorf("Hand(0) = %v, want it to hold %s", got, tc.card)
			}
			if got := names(g, g.Stack()); len(got) != 0 {
				t.Errorf("Stack() = %v, want empty", got)
			}
			for _, c := range allColors() {
				if got, want := g.ManaInPool(0, c), countOf(tc.pool, c); got != want {
					t.Errorf("ManaInPool(0, %v) = %d, want %d", c, got, want)
				}
			}
		})
	}
}

// TestRule107_4b_GenericManaIsPaidWithAnyType checks 107.4b, 202.1a: generic mana in a cost can be paid with any type of mana, once the colored symbols are matched.
func TestRule107_4b_GenericManaIsPaidWithAnyType(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		card string
		pool []model.Color
	}{
		{name: "colored_pays_generic", card: "Sol Ring", pool: []model.Color{model.ColorBlue}},
		{name: "colored_symbol_keeps_its_color", card: "Impulse", pool: []model.Color{model.ColorGreen, model.ColorBlue}},
		{name: "colorless_pays_generic", card: "Impulse", pool: []model.Color{model.ColorBlue, model.ColorColorless}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			engine.PutInHand(g, 0, tc.card)
			for _, c := range tc.pool {
				engine.AddMana(g, 0, c)
			}

			if err := g.CastSpell(0, inHand(t, g, 0, tc.card), engine.CastChoices{}); err != nil {
				t.Fatalf("CastSpell(0, %s) with %v in pool returned unexpected error: %v", tc.card, tc.pool, err)
			}
			for _, c := range allColors() {
				if got := g.ManaInPool(0, c); got != 0 {
					t.Errorf("ManaInPool(0, %v) = %d, want 0", c, got)
				}
			}
		})
	}
}

// TestRule307_1_SorcerySpeedOnlyInYourMainPhaseWithAnEmptyStack checks 117.1a, 301.1, 307.1: a player may cast an artifact or a sorcery only during a main phase of their turn,
// while they have priority and the stack is empty.
func TestRule307_1_SorcerySpeedOnlyInYourMainPhaseWithAnEmptyStack(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		card   string
		player model.PlayerID
		setup  func(t *testing.T, g *engine.Game)
	}{
		{name: "sorcery_in_upkeep", card: "Ponder", player: 0, setup: func(*testing.T, *engine.Game) {}},
		{name: "artifact_in_upkeep", card: "Sol Ring", player: 0, setup: func(*testing.T, *engine.Game) {}},
		{name: "sorcery_on_another_players_turn", card: "Ponder", player: 1, setup: func(t *testing.T, g *engine.Game) {
			t.Helper()
			passAll(t, g)
			passAll(t, g)
			mustPass(t, g, 0) // player 1 has priority in player 0's main phase
		}},
		{name: "artifact_with_a_spell_on_the_stack", card: "Sol Ring", player: 0, setup: func(t *testing.T, g *engine.Game) {
			t.Helper()
			passAll(t, g)
			passAll(t, g)
			mustCastWithManaInPool(t, g, 0, "Opt", model.ColorBlue)
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := newStockedGame(t)
			tc.setup(t, g)
			engine.PutInHand(g, tc.player, tc.card)
			engine.AddMana(g, tc.player, model.ColorBlue)

			if err := g.CastSpell(tc.player, inHand(t, g, tc.player, tc.card), engine.CastChoices{}); !errors.Is(err, engine.ErrCantCastNow) {
				t.Errorf("CastSpell(%d, %s) error = %v, want %v", tc.player, tc.card, err, engine.ErrCantCastNow)
			}
			if got := names(g, g.Hand(tc.player)); !slices.Contains(got, tc.card) {
				t.Errorf("Hand(%d) = %v, want it to hold %s", tc.player, got, tc.card)
			}
			if got := g.ManaInPool(tc.player, model.ColorBlue); got != 1 {
				t.Errorf("ManaInPool(%d, %v) = %d, want 1", tc.player, model.ColorBlue, got)
			}
		})
	}
}

// TestRule117_1_SpellsNeedPriority checks 117.1, 304.1: only the player with priority may cast a spell, even an instant.
func TestRule117_1_SpellsNeedPriority(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutInHand(g, 0, "Opt")
	engine.AddMana(g, 0, model.ColorBlue)
	mustPass(t, g, 0) // player 1 has priority

	if err := g.CastSpell(0, inHand(t, g, 0, "Opt"), engine.CastChoices{}); !errors.Is(err, engine.ErrNoPriority) {
		t.Errorf("CastSpell(0, Opt) without priority error = %v, want %v", err, engine.ErrNoPriority)
	}
	if got := names(g, g.Stack()); len(got) != 0 {
		t.Errorf("Stack() = %v, want empty", got)
	}
}

// TestRule304_1_InstantsWheneverYouHavePriority checks 117.1a, 304.1: a player may cast an instant any time they have priority, on any player's turn, in any step, over other spells.
func TestRule304_1_InstantsWheneverYouHavePriority(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		player model.PlayerID
		setup  func(t *testing.T, g *engine.Game)
	}{
		{name: "in_upkeep", player: 0, setup: func(*testing.T, *engine.Game) {}},
		{name: "on_another_players_turn", player: 1, setup: func(t *testing.T, g *engine.Game) {
			t.Helper()
			mustPass(t, g, 0) // player 1 has priority in player 0's upkeep
		}},
		{name: "with_a_spell_on_the_stack", player: 0, setup: func(t *testing.T, g *engine.Game) {
			t.Helper()
			passAll(t, g)
			passAll(t, g)
			mustCastWithManaInPool(t, g, 0, "Sol Ring", model.ColorColorless)
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := newStockedGame(t)
			tc.setup(t, g)
			engine.PutInHand(g, tc.player, "Opt")
			engine.AddMana(g, tc.player, model.ColorBlue)

			if err := g.CastSpell(tc.player, inHand(t, g, tc.player, "Opt"), engine.CastChoices{}); err != nil {
				t.Errorf("CastSpell(%d, Opt) returned unexpected error: %v", tc.player, err)
			}
		})
	}
}

// TestRule305_1_LandsArePlayedNotCast checks 305.1, 305.9: playing a land is a special action that doesn't use the stack, so a land card can't be cast as a spell.
func TestRule305_1_LandsArePlayedNotCast(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t) // player 0 holds the Island they drew

	if err := g.CastSpell(0, inHand(t, g, 0, "Island"), engine.CastChoices{}); !errors.Is(err, engine.ErrCantCastLand) {
		t.Errorf("CastSpell(0, Island) error = %v, want %v", err, engine.ErrCantCastLand)
	}
	if got := names(g, g.Stack()); len(got) != 0 {
		t.Errorf("Stack() = %v, want empty", got)
	}
}

// countOf counts the mana of color c in pool.
func countOf(pool []model.Color, c model.Color) int {
	n := 0
	for _, m := range pool {
		if m == c {
			n++
		}
	}
	return n
}

// TestRule118_8_SpellsAdditionalCostIsPaidAsItIsCast checks 118.8, 601.2f-h, 119.4: a spell reading "As an additional cost to cast this spell, pay 2 life"
// has its caster pay 2 life as they cast it, and can't be cast by a player with less life, the card staying in their hand.
func TestRule118_8_SpellsAdditionalCostIsPaidAsItIsCast(t *testing.T) {
	t.Parallel()

	def := model.Instant(model.CopiableValues{Name: "Test Spell", AdditionalCost: model.Cost{Life: 2},
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(model.Ctx) {})},
		},
	})
	g := mustNewGameInMainPhase(t)

	if err := g.CastSpell(0, engine.PutCardInHand(g, 0, def), engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Test Spell) returned unexpected error: %v", err)
	}
	if got := g.Life(0); got != 38 {
		t.Errorf("Life(0) once Test Spell is cast = %d, want 38", got)
	}
	engine.SetLife(g, 0, 1)
	spell := engine.PutCardInHand(g, 0, def)
	if err := g.CastSpell(0, spell, engine.CastChoices{}); !errors.Is(err, engine.ErrNotEnoughLife) {
		t.Errorf("CastSpell(0, Test Spell) with 1 life error = %v, want %v", err, engine.ErrNotEnoughLife)
	}
	if !slices.Contains(g.Hand(0), spell) || g.Life(0) != 1 {
		t.Errorf("Hand(0), Life(0) = %q, %d, want Test Spell still in hand and 1 life", names(g, g.Hand(0)), g.Life(0))
	}
}

// TestRule601_3_PermissionDuringEachOfYourTurnsOnly checks 601.3: Lurrus of the Dream-Den's "During each of your turns, you may cast one permanent spell
// with mana value 2 or less from your graveyard." and Kess, Dissident Mage's "During each of your turns, you may cast an instant or sorcery spell
// from your graveyard. If a spell cast this way would be put into your graveyard, exile it instead." allow nothing on another player's turn,
// though Vedalken Orrery lets its controller cast spells at any time.
func TestRule601_3_PermissionDuringEachOfYourTurnsOnly(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		permits, card string
		cost          model.Cost
	}{
		{"Lurrus of the Dream-Den", "Grizzly Bears", manaCost(1, G)},
		{"Kess, Dissident Mage", "Opt", manaCost(0, U)},
	} {
		t.Run(tc.permits, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			engine.PutOntoBattlefield(g, 0, tc.permits)
			engine.PutOntoBattlefield(g, 0, "Vedalken Orrery")
			engine.PutInGraveyard(g, 0, tc.card)
			wantOffers(t, g, tc.card, castOffer{Way: spellcast.Way{From: model.ZoneGraveyard}, Via: tc.permits, Cost: tc.cost}) // on its controller's turn
			mustPassUntil(t, g, 2, model.StepUpkeep)
			priorityToPlayer0(t, g)
			wantOffers(t, g, tc.card) // on another player's turn
		})
	}
}

// What a player may begin to cast a card as is a [spellcast.Proposal] (601.2a-b, 601.3): the way, the permission and the optional costs,
// which an action lists and the player hands back as their choices.
func TestRule601_2b_AnActionsProposalIsCastAsListed(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Omniscience")
	rout := engine.PutInHand(g, 0, "Rout")[0]
	free := spellcast.Way{From: model.ZoneHand, AlternativeCost: model.AlternativeCostKindWithoutPayingManaCost}
	var listed []engine.Action
	for _, a := range g.Actions(0) {
		if a.Kind == engine.ActionKindCast && a.Object == rout && a.Way == free && len(a.Optional) == 0 {
			listed = append(listed, a)
		}
	}
	if len(listed) != 1 {
		t.Fatalf("Actions(0) lists %d ways to cast Rout without paying its mana cost, want 1", len(listed))
	}

	if err := g.CastSpell(0, rout, engine.CastChoices{Proposal: listed[0].Proposal}); err != nil {
		t.Fatalf("CastSpell(Rout, %+v) = %v", listed[0].Proposal, err)
	}

	if got := names(g, g.Stack()); !slices.Equal(got, []string{"Rout"}) {
		t.Errorf("Stack() = %q, want Rout, cast for {0} with no mana", got)
	}
}

// A proposal's way names the zone the card is cast from (601.2a): a card in the hand isn't cast from the graveyard, and the zero zone is
// the one it is in.
func TestRule601_2a_ProposalFromAnotherZone(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	opt := engine.PutInHand(g, 0, "Opt")[0]
	engine.AddMana(g, 0, model.ColorBlue)

	err := g.CastSpell(0, opt, engine.CastChoices{Way: spellcast.Way{From: model.ZoneGraveyard}})
	if ce, ok := errors.AsType[*spellcast.Error](err); !ok || ce.Stage != spellcast.StagePermission || !errors.Is(err, engine.ErrNoSuchWay) {
		t.Errorf("CastSpell(Opt from the graveyard, in hand) = %v, want %v at stage %v", err, engine.ErrNoSuchWay, spellcast.StagePermission)
	}
	if err := g.CastSpell(0, opt, engine.CastChoices{}); err != nil {
		t.Errorf("CastSpell(Opt) = %v, want it cast from the hand", err)
	}
}
