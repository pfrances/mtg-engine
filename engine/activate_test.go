package engine_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// contagionEngineProliferate is the index of Contagion Engine's activated ability "{4}, {T}: Proliferate twice", after its enters ability: the abilities of a card are in the order printed.
const contagionEngineProliferate = 1

// mustActivate puts the mana in the pool of the permanent's controller, then has them activate its first ability, which has no target.
func mustActivate(t *testing.T, g *engine.Game, id model.ObjectID, mana ...model.Color) {
	t.Helper()

	mustActivateAbility(t, g, id, 0, mana...)
}

// mustActivateAbility puts the mana in the pool of the permanent's controller, then has them activate its ability of the index, which has no target.
func mustActivateAbility(t *testing.T, g *engine.Game, id model.ObjectID, ability int, mana ...model.Color) {
	t.Helper()

	p, _ := g.Controller(id)
	for _, c := range mana {
		engine.AddMana(g, p, c)
	}
	if err := g.ActivateAbility(p, id, ability, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(%d, %s, %d) returned unexpected error: %v", p, g.Name(id), ability, err)
	}
}

// fourColorless returns the mana that pays {4}.
func fourColorless() []model.Color {
	return []model.Color{model.ColorColorless, model.ColorColorless, model.ColorColorless, model.ColorColorless}
}

// TestRule602_2a_ActivatedAbilityGoesOnTheStackAndResolves checks 602.2a, 602.2b, 601.2h, 608.2c: activating Contagion Engine's "{4}, {T}: Proliferate twice"
// creates the ability on the stack as an object that isn't a card, its controller pays its cost, mana and tapping, and keeps priority (117.3c);
// once every player passes, the ability resolves: an opponent with a poison counter gets two more.
func TestRule602_2a_ActivatedAbilityGoesOnTheStackAndResolves(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	contagion := engine.PutOntoBattlefield(g, 0, "Contagion Engine")
	engine.GivePoisonCounters(g, 1, 1)

	mustActivateAbility(t, g, contagion, contagionEngineProliferate, fourColorless()...)

	stack := g.Stack()
	if len(stack) != 1 || g.Source(stack[0]) != contagion {
		t.Fatalf("Stack() = %q, want Contagion Engine's ability", names(g, stack))
	}
	if tapped, _ := g.IsTapped(contagion); !tapped {
		t.Errorf("IsTapped(Contagion Engine) = false, want true: {T} is paid")
	}
	if got := g.ManaInPool(0, model.ColorColorless); got != 0 {
		t.Errorf("ManaInPool(0, C) = %d, want 0: {4} is paid", got)
	}
	if got, ok := engine.PriorityPlayer(g); !ok || got != 0 {
		t.Errorf("PriorityPlayer() = %d, %t, want 0, true", got, ok)
	}
	passAll(t, g)
	if got := g.PoisonCounters(1); got != 3 {
		t.Errorf("PoisonCounters(1) after the ability resolved = %d, want 3", got)
	}
}

// TestRule602_2_IllegalActivationIsUndone checks 602.2, 117.1b, 601.2h, 107.5, 602.1: a player activates an ability of a permanent they control, with priority,
// paying its whole cost; an activation that breaks one of these is illegal and undone (734): nothing goes on the stack, the mana stays in the pool and nothing is tapped.
// A mana ability is activated by [engine.Game.TapForMana] instead (605.3a).
func TestRule602_2_IllegalActivationIsUndone(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		setup   func(t *testing.T, g *engine.Game) (model.ObjectID, int) // returns the permanent and the index of the ability player 0 activates
		mana    int                                                      // the colorless mana in player 0's pool
		wantErr error
	}{
		{name: "not_enough_mana", mana: 3, wantErr: engine.ErrNotEnoughMana, setup: func(_ *testing.T, g *engine.Game) (model.ObjectID, int) {
			return engine.PutOntoBattlefield(g, 0, "Contagion Engine"), contagionEngineProliferate
		}},
		{name: "already_tapped", mana: 4, wantErr: engine.ErrTapped, setup: func(_ *testing.T, g *engine.Game) (model.ObjectID, int) {
			contagion := engine.PutOntoBattlefield(g, 0, "Contagion Engine")
			engine.Tap(g, contagion)
			return contagion, contagionEngineProliferate
		}},
		{name: "opponents_permanent", mana: 4, wantErr: engine.ErrNoSuchPermanent, setup: func(_ *testing.T, g *engine.Game) (model.ObjectID, int) {
			return engine.PutOntoBattlefield(g, 1, "Contagion Engine"), contagionEngineProliferate
		}},
		{name: "triggered_ability", mana: 4, wantErr: engine.ErrNoActivatedAbility, setup: func(_ *testing.T, g *engine.Game) (model.ObjectID, int) {
			return engine.PutOntoBattlefield(g, 0, "Contagion Engine"), 0
		}},
		{name: "beyond_its_abilities", mana: 4, wantErr: engine.ErrNoActivatedAbility, setup: func(_ *testing.T, g *engine.Game) (model.ObjectID, int) {
			return engine.PutOntoBattlefield(g, 0, "Contagion Engine"), 2
		}},
		{name: "mana_ability", mana: 4, wantErr: engine.ErrNoActivatedAbility, setup: func(_ *testing.T, g *engine.Game) (model.ObjectID, int) {
			return engine.PutOntoBattlefield(g, 0, "Sol Ring"), 0
		}},
		{name: "without_priority", mana: 4, wantErr: engine.ErrNoPriority, setup: func(t *testing.T, g *engine.Game) (model.ObjectID, int) {
			t.Helper()
			contagion := engine.PutOntoBattlefield(g, 0, "Contagion Engine")
			mustPass(t, g, 0)
			return contagion, contagionEngineProliferate
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			id, ability := tc.setup(t, g)
			for range tc.mana {
				engine.AddMana(g, 0, model.ColorColorless)
			}
			tappedBefore, _ := g.IsTapped(id)

			if err := g.ActivateAbility(0, id, ability, engine.CastChoices{}); !errors.Is(err, tc.wantErr) {
				t.Errorf("ActivateAbility(0, %s, %d) error = %v, want %v", g.Name(id), ability, err, tc.wantErr)
			}
			if got := names(g, g.Stack()); len(got) != 0 {
				t.Errorf("Stack() = %q, want empty", got)
			}
			if got := g.ManaInPool(0, model.ColorColorless); got != tc.mana {
				t.Errorf("ManaInPool(0, C) = %d, want %d", got, tc.mana)
			}
			if tapped, _ := g.IsTapped(id); tapped != tappedBefore {
				t.Errorf("IsTapped(%s) = %t, want %t", g.Name(id), tapped, tappedBefore)
			}
		})
	}
}

// healerDef returns the definition of a creature, outside the catalog, with the activated ability "{T}: You gain 1 life".
func healerDef() *model.OracleCard { return healerWith(0) }

// healerWith is healerDef with the keywords.
func healerWith(keywords model.KeywordSet) *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Test Healer", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorGreen: 1}}, Types: model.NewTypeSet(model.CardTypeCreature),
		Keywords: keywords, Power: 1, Toughness: 1,
		Abilities: []model.Ability{
			model.ActivatedAbility{Cost: model.Cost{Tap: true}, Effect: gainLife(1)},
		},
	})
}

// gainLife is the effect "You gain [n] life".
func gainLife(n int) model.Effect {
	return model.Do(func(ctx model.Ctx) { ctx.GainLife(n, ctx.You()) })
}

// drawACard is the effect "Draw a card".
func drawACard() model.Effect {
	return model.Do(func(ctx model.Ctx) { ctx.Draw(1, ctx.You()) })
}

// mustCastDef has the active player cast a new card of the definition with the mana, and every player pass so that it resolves; it returns the permanent it becomes.
func mustCastDef(t *testing.T, g *engine.Game, card *model.OracleCard, mana ...model.Color) model.ObjectID {
	t.Helper()

	p := g.ActivePlayer()
	for _, c := range mana {
		engine.AddMana(g, p, c)
	}
	if err := g.CastSpell(p, engine.PutCardInHand(g, p, card), engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(%d, %s) returned unexpected error: %v", p, card.Front().Name, err)
	}
	passAll(t, g)
	permanents := g.Permanents(p)
	return permanents[len(permanents)-1]
}

// loseLifeOfTargetOpponent is the effect "Target opponent loses 1 life".
func loseLifeOfTargetOpponent() model.Effect {
	return model.On(model.TargetOpponent(), func(ctx model.Ctx, players []model.PlayerID) { ctx.LoseLife(1, players...) })
}

// TestRule302_6_SummoningSickCreatureCantActivateItsTapAbility checks 302.6, 602.5a: a creature's ability with {T} in its cost can't be activated
// unless its controller has controlled it continuously since their most recent turn began, as they have on their next turn;
// a noncreature permanent's can, such as Contagion Engine's.
func TestRule302_6_SummoningSickCreatureCantActivateItsTapAbility(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	healer := mustCastDef(t, g, healerDef(), model.ColorGreen)
	mustCastWithManaInPool(t, g, 0, "Contagion Engine", slices.Repeat([]model.Color{model.ColorColorless}, 6)...)
	passAll(t, g)
	contagion := mustFindPermanent(t, g, 0, "Contagion Engine")

	if err := g.ActivateAbility(0, healer, 0, engine.CastChoices{}); !errors.Is(err, engine.ErrSummoningSick) {
		t.Errorf("ActivateAbility(0, Test Healer) on the turn it entered error = %v, want %v", err, engine.ErrSummoningSick)
	}
	mustActivateAbility(t, g, contagion, contagionEngineProliferate, fourColorless()...)

	mustPassUntil(t, g, 5, model.StepPrecombatMain) // player 0's next turn
	mustActivate(t, g, healer)
}

// TestRule602_5d_ActivateOnlyAsASorcery checks 602.5d, 307.1: an ability that reads "Activate only as a sorcery" follows the timing of a sorcery,
// activated only in a main phase of its controller's turn with an empty stack.
func TestRule602_5d_ActivateOnlyAsASorcery(t *testing.T) {
	t.Parallel()

	def := model.Permanent(model.CopiableValues{
		Name: "Test Totem", Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{
			model.ActivatedAbility{Cost: model.Cost{Mana: model.ManaCost{Generic: 1}}, SorcerySpeed: true, Effect: gainLife(1)},
		},
	})
	g := mustNewGameInMainPhase(t)
	totem := mustCastDef(t, g, def)

	mustActivate(t, g, totem, model.ColorColorless) // in their main phase, with an empty stack
	engine.AddMana(g, 0, model.ColorColorless)
	if err := g.ActivateAbility(0, totem, 0, engine.CastChoices{}); !errors.Is(err, engine.ErrCantActivateNow) {
		t.Errorf("ActivateAbility(0, Test Totem) with the stack not empty error = %v, want %v", err, engine.ErrCantActivateNow)
	}
	passAll(t, g) // the ability resolves
	passAll(t, g) // the main phase ends
	if err := g.ActivateAbility(0, totem, 0, engine.CastChoices{}); !errors.Is(err, engine.ErrCantActivateNow) {
		t.Errorf("ActivateAbility(0, Test Totem) in the beginning of combat step error = %v, want %v", err, engine.ErrCantActivateNow)
	}
}

// artifactWithCost returns the definition of an artifact, outside the catalog, with the activated ability "[cost]: Draw a card".
func artifactWithCost(c model.Cost) *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Test Relic", Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{
			model.ActivatedAbility{Cost: c, Effect: drawACard()},
		},
	})
}

// TestRule119_4_PayingLifeNeedsThatMuchLife checks 119.4, 118.3b, 601.2h: paying life as a cost subtracts it from the player's life total,
// and a player can pay it only with a life total at least as large.
func TestRule119_4_PayingLifeNeedsThatMuchLife(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	relic := mustCastDef(t, g, artifactWithCost(model.Cost{Life: 2}))

	mustActivate(t, g, relic)
	if got := g.Life(0); got != 38 {
		t.Errorf("Life(0) after paying 2 life = %d, want 38", got)
	}
	engine.SetLife(g, 0, 1)
	if err := g.ActivateAbility(0, relic, 0, engine.CastChoices{}); !errors.Is(err, engine.ErrNotEnoughLife) {
		t.Errorf("ActivateAbility(0, Test Relic) with 1 life error = %v, want %v", err, engine.ErrNotEnoughLife)
	}
	if got := g.Life(0); got != 1 {
		t.Errorf("Life(0) after a refused activation = %d, want 1", got)
	}
}

// TestRule107_3a_PayingXLifeAsAnActivationCost checks 107.3a, 119.4: an ability whose cost reads "Pay X life" has its controller pay the value they announce for X,
// which may be greater than 0 though no {X} is in its mana cost.
func TestRule107_3a_PayingXLifeAsAnActivationCost(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	relic := mustCastDef(t, g, artifactWithCost(model.Cost{XLife: 1}))

	if err := g.ActivateAbility(0, relic, 0, engine.CastChoices{X: 3}); err != nil {
		t.Fatalf("ActivateAbility(0, Test Relic, X=3) returned unexpected error: %v", err)
	}
	if got := g.Life(0); got != 37 {
		t.Errorf("Life(0) after paying X=3 life = %d, want 37", got)
	}
}

// TestRule602_2b_ActivatedAbilityTargetsWhatItsControllerChooses checks 602.2b, 601.2c, 115.1: the player activating an ability chooses its targets as they activate it,
// one legal target for each instance of the word "target"; an activation without them is illegal and undone, its cost unpaid.
func TestRule602_2b_ActivatedAbilityTargetsWhatItsControllerChooses(t *testing.T) {
	t.Parallel()

	def := model.Permanent(model.CopiableValues{
		Name: "Test Wand", Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{
			model.ActivatedAbility{Cost: model.Cost{Tap: true}, Effect: loseLifeOfTargetOpponent()},
		},
	})
	g := mustNewGameInMainPhase(t)
	wand := mustCastDef(t, g, def)

	for _, tc := range []struct {
		targets []model.Target
		wantErr error
	}{
		{targets: nil, wantErr: engine.ErrWrongNumberOfTargets},
		{targets: []model.Target{model.TargetPlayer(0)}, wantErr: engine.ErrIllegalTarget},
	} {
		if err := g.ActivateAbility(0, wand, 0, engine.CastChoices{Targets: oneEach(tc.targets...)}); !errors.Is(err, tc.wantErr) {
			t.Errorf("ActivateAbility(0, Test Wand, targets %v) error = %v, want %v", tc.targets, err, tc.wantErr)
		}
	}
	if tapped, _ := g.IsTapped(wand); tapped {
		t.Fatalf("IsTapped(Test Wand) after refused activations = true, want false")
	}
	if err := g.ActivateAbility(0, wand, 0, engine.CastChoices{Targets: oneEach(model.TargetPlayer(2))}); err != nil {
		t.Fatalf("ActivateAbility(0, Test Wand, targeting player 2) returned unexpected error: %v", err)
	}
	passAll(t, g)
	if got := g.Life(2); got != 39 {
		t.Errorf("Life(2) = %d, want 39", got)
	}
}

// TestRule602_2b_TargetsAreAnnouncedBeforeTheCostIsChecked checks 602.2b, 601.2c, 601.2f-h: the player announces an ability's targets before its total cost
// is determined and paid, so an activation with an illegal target and a cost they can't pay is refused for the target; with a legal target, for the cost.
// Either way it is undone: nothing goes on the stack and nothing is tapped.
func TestRule602_2b_TargetsAreAnnouncedBeforeTheCostIsChecked(t *testing.T) {
	t.Parallel()

	def := model.Permanent(model.CopiableValues{
		Name: "Test Rod", Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{
			model.ActivatedAbility{Cost: model.Cost{Mana: model.ManaCost{Generic: 4}, Tap: true}, Effect: loseLifeOfTargetOpponent()},
		},
	})
	for _, tc := range []struct {
		name    string
		target  model.PlayerID
		wantErr error
	}{
		{name: "illegal_target", target: 0, wantErr: engine.ErrIllegalTarget},
		{name: "legal_target", target: 1, wantErr: engine.ErrNotEnoughMana},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			rod := mustCastDef(t, g, def)
			err := g.ActivateAbility(0, rod, 0, engine.CastChoices{Targets: oneEach(model.TargetPlayer(tc.target))})
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("ActivateAbility(0, Test Rod, targeting player %d) without mana error = %v, want %v", tc.target, err, tc.wantErr)
			}
			if got := names(g, g.Stack()); len(got) != 0 {
				t.Errorf("Stack() = %q, want empty", got)
			}
			if tapped, _ := g.IsTapped(rod); tapped {
				t.Errorf("IsTapped(Test Rod) = true, want false")
			}
		})
	}
}

// TestRule701_21a_SacrificingTheSourceAsACost checks 701.21a, 601.2h, 608.2h: a cost "Sacrifice [this]" moves the permanent from the battlefield to its owner's graveyard
// as the ability is activated; the ability, independent of its source (113.7a), still resolves.
func TestRule701_21a_SacrificingTheSourceAsACost(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	relic := mustCastDef(t, g, artifactWithCost(model.Cost{SacrificeSelf: true}))
	hand := len(g.Hand(0))

	mustActivate(t, g, relic)

	if got, want := names(g, g.Graveyard(0)), []string{"Test Relic"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(0) = %q, want %q", got, want)
	}
	passAll(t, g)
	if got, want := len(g.Hand(0)), hand+1; got != want {
		t.Errorf("len(Hand(0)) after the ability resolved = %d, want %d", got, want)
	}
}

// TestRule118_3_RemovingCountersAsACost checks 118.1, 118.3, 601.2h: a cost "Remove N [kind] counters from [this]" removes them as the ability is activated,
// and can't be paid unless the permanent has that many.
func TestRule118_3_RemovingCountersAsACost(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	relic := mustCastDef(t, g, artifactWithCost(model.Cost{RemoveCounters: model.CounterCost{Kind: model.CounterKindPlusOnePlusOne, N: 2}}))
	engine.PutCounters(g, relic, model.CounterKindPlusOnePlusOne, 3)

	mustActivate(t, g, relic)
	if got := g.Counters(relic, model.CounterKindPlusOnePlusOne); got != 1 {
		t.Errorf("Counters(Test Relic, +1/+1) after the activation = %d, want 1", got)
	}
	if err := g.ActivateAbility(0, relic, 0, engine.CastChoices{}); !errors.Is(err, engine.ErrNotEnoughCounters) {
		t.Errorf("ActivateAbility(0, Test Relic) with 1 counter error = %v, want %v", err, engine.ErrNotEnoughCounters)
	}
}

// TestRule107_3a_ActivatedAbilityWithX checks 107.3a, 602.2b, 601.2b: the player activating an ability with {X} in its cost, here "{X}{1}: You gain X life",
// announces the value of X and pays it as generic mana on top of the rest of the cost, and the ability uses that value as it resolves; a negative X is illegal.
func TestRule107_3a_ActivatedAbilityWithX(t *testing.T) {
	t.Parallel()

	def := model.Permanent(model.CopiableValues{
		Name: "Test Font", Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{
			model.ActivatedAbility{
				Cost:   model.Cost{Mana: model.ManaCost{Generic: 1, X: 1}},
				Effect: model.Do(func(ctx model.Ctx) { ctx.GainLife(ctx.X(), ctx.You()) }),
			},
		},
	})
	g := mustNewGameInMainPhase(t)
	font := mustCastDef(t, g, def)
	for range 4 {
		engine.AddMana(g, 0, model.ColorColorless)
	}

	if err := g.ActivateAbility(0, font, 0, engine.CastChoices{X: -1}); !errors.Is(err, engine.ErrIllegalX) {
		t.Errorf("ActivateAbility(0, Test Font, X=-1) error = %v, want %v", err, engine.ErrIllegalX)
	}
	if err := g.ActivateAbility(0, font, 0, engine.CastChoices{X: 4}); !errors.Is(err, engine.ErrNotEnoughMana) {
		t.Errorf("ActivateAbility(0, Test Font, X=4) with 4 mana error = %v, want %v", err, engine.ErrNotEnoughMana)
	}
	if err := g.ActivateAbility(0, font, 0, engine.CastChoices{X: 2}); err != nil {
		t.Fatalf("ActivateAbility(0, Test Font, X=2) returned unexpected error: %v", err)
	}
	if got := g.ManaInPool(0, model.ColorColorless); got != 1 {
		t.Errorf("ManaInPool(0, C) after paying {2}{1} = %d, want 1", got)
	}
	passAll(t, g)
	if got := g.Life(0); got != 42 {
		t.Errorf("Life(0) = %d, want 42", got)
	}
}

// TestRule602_1a_AbilityWithAZeroCostIsActivated checks 602.1a, 118.5: an activated ability's cost is everything before the colon, and may be {0},
// which its controller pays by doing nothing; the ability still goes on the stack and resolves.
func TestRule602_1a_AbilityWithAZeroCostIsActivated(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	relic := mustCastDef(t, g, artifactWithCost(model.Cost{}))
	hand := len(g.Hand(0))

	mustActivate(t, g, relic)
	passAll(t, g)

	if got, want := len(g.Hand(0)), hand+1; got != want {
		t.Errorf("len(Hand(0)) after the {0} ability resolved = %d, want %d", got, want)
	}
}

// TestRule605_3b_ManaAbilityIsntActivatedAsOtherAbilities checks 605.3a-b: a mana ability, even one whose cost is {T}, doesn't use the stack,
// so [engine.Game.ActivateAbility] refuses it, leaving the permanent untapped; [engine.Game.TapForMana] activates it instead.
func TestRule605_3b_ManaAbilityIsntActivatedAsOtherAbilities(t *testing.T) {
	t.Parallel()

	def := model.Permanent(model.CopiableValues{
		Name: "Test Talisman", Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{
			model.AddsMana(model.Mana{model.ColorGreen: 1}),
		},
	})
	g := mustNewGameInMainPhase(t)
	talisman := mustCastDef(t, g, def)

	if err := g.ActivateAbility(0, talisman, 0, engine.CastChoices{}); !errors.Is(err, engine.ErrNoActivatedAbility) {
		t.Errorf("ActivateAbility(0, Test Talisman, its mana ability) error = %v, want %v", err, engine.ErrNoActivatedAbility)
	}
	if got := names(g, g.Stack()); len(got) != 0 {
		t.Errorf("Stack() = %q, want empty", got)
	}
	if tapped, _ := g.IsTapped(talisman); tapped {
		t.Errorf("IsTapped(Test Talisman) = true, want false")
	}
}

// TestRule107_3_NoXForAnAbilityWithoutX checks 107.3, 602.2b: a player announces a value for X only for an ability with {X} in its cost,
// so activating "{1}: Draw a card" with an X other than 0 is illegal, even with the mana it would cost.
func TestRule107_3_NoXForAnAbilityWithoutX(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	relic := mustCastDef(t, g, artifactWithCost(model.Cost{Mana: model.ManaCost{Generic: 1}}))
	for range 3 {
		engine.AddMana(g, 0, model.ColorColorless)
	}

	if err := g.ActivateAbility(0, relic, 0, engine.CastChoices{X: 2}); !errors.Is(err, engine.ErrIllegalX) {
		t.Errorf("ActivateAbility(0, Test Relic, X=2) error = %v, want %v", err, engine.ErrIllegalX)
	}
	if got := names(g, g.Stack()); len(got) != 0 {
		t.Errorf("Stack() = %q, want empty", got)
	}
}

// TestRule702_33c_NoNumberOfTimesForAnAbility checks 702.33c, 602.2b: a number of times is announced only for a spell's cost paid any number of times,
// so activating "{1}: Draw a card" with one is illegal.
func TestRule702_33c_NoNumberOfTimesForAnAbility(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	relic := mustCastDef(t, g, artifactWithCost(model.Cost{Mana: model.ManaCost{Generic: 1}}))
	engine.AddMana(g, 0, model.ColorColorless)

	if err := g.ActivateAbility(0, relic, 0, engine.CastChoices{Times: []int{1}}); !errors.Is(err, engine.ErrIllegalTimes) {
		t.Errorf("ActivateAbility(0, Test Relic, 1 time) error = %v, want %v", err, engine.ErrIllegalTimes)
	}
}

// TestRule608_2b_ActivatedAbilityWithItsTargetIllegalDoesNothing checks 608.2b, 601.2h: an activated ability whose only target is illegal as it tries to resolve
// doesn't resolve, so its effects do nothing, and its cost stays paid: the mana spent and its source tapped.
func TestRule608_2b_ActivatedAbilityWithItsTargetIllegalDoesNothing(t *testing.T) {
	t.Parallel()

	def := model.Permanent(model.CopiableValues{
		Name: "Test Rod", Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{
			model.ActivatedAbility{
				Cost: model.Cost{Mana: model.ManaCost{Generic: 1}, Tap: true},
				Effect: model.On(model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}), func(ctx model.Ctx, targets []model.ObjectID) {
					ctx.Destroy(targets...)
					ctx.GainLife(3, ctx.You())
				}),
			},
		},
	})
	g := mustNewGameInMainPhase(t)
	rod := mustCastDef(t, g, def)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	engine.AddMana(g, 0, model.ColorColorless)
	if err := g.ActivateAbility(0, rod, 0, engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}); err != nil {
		t.Fatalf("ActivateAbility(0, Test Rod, targeting Grizzly Bears) returned unexpected error: %v", err)
	}

	engine.ExilePermanent(g, bears)
	passAll(t, g)

	if got := names(g, g.Stack()); len(got) != 0 {
		t.Errorf("Stack() = %q, want empty: the ability left it", got)
	}
	if got := g.Life(0); got != 40 {
		t.Errorf("Life(0) = %d, want 40: the ability didn't resolve", got)
	}
	if got := g.ManaInPool(0, model.ColorColorless); got != 0 {
		t.Errorf("ManaInPool(0, C) = %d, want 0: the mana stays spent", got)
	}
	if tapped, _ := g.IsTapped(rod); !tapped {
		t.Errorf("IsTapped(Test Rod) = false, want true: it stays tapped")
	}
}

// TestRule603_3_SacrificedCreatureDiesTriggerGoesAboveTheAbility checks 701.21a, 603.10a, 603.3, 602.2: a creature sacrificed to pay the cost of its own ability dies,
// which triggers its "When this creature dies" ability; that ability is put on the stack the next time a player would receive priority, after the activation,
// so above the activated ability, and resolves first.
func TestRule603_3_SacrificedCreatureDiesTriggerGoesAboveTheAbility(t *testing.T) {
	t.Parallel()

	def := model.Permanent(model.CopiableValues{
		Name: "Test Martyr", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlack: 1}}, Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1,
		Abilities: []model.Ability{
			model.ActivatedAbility{Cost: model.Cost{SacrificeSelf: true}, Effect: drawACard()},
			model.Whenever(model.Dies(model.A(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.You()})), gainLife(2)),
		},
	})
	g := mustNewGameInMainPhase(t)
	martyr := mustCastDef(t, g, def, model.ColorBlack)
	hand := len(g.Hand(0))

	mustActivate(t, g, martyr)

	stack := g.Stack()
	if len(stack) != 2 || g.Source(stack[0]) != martyr || g.Source(stack[1]) != martyr {
		t.Fatalf("Stack() = %q, want Test Martyr's activated ability under its dies trigger", names(g, stack))
	}
	passAll(t, g) // the dies trigger resolves
	if got, want := len(g.Hand(0)), hand; got != want || g.Life(0) != 42 {
		t.Errorf("after the top of the stack resolved, len(Hand(0)) = %d, Life(0) = %d, want %d, 42: the trigger resolves first", got, g.Life(0), want)
	}
	passAll(t, g) // the activated ability resolves
	if got, want := len(g.Hand(0)), hand+1; got != want {
		t.Errorf("len(Hand(0)) after both resolved = %d, want %d", got, want)
	}
}

// TestRule113_6_NecrogenRotpriestsAbilityDoesntFunctionInAHand checks 113.6: Necrogen Rotpriest's ability, which functions on the battlefield alone, can't be activated from player 0's hand.
func TestRule113_6_NecrogenRotpriestsAbilityDoesntFunctionInAHand(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	rotpriest := engine.PutInHand(g, 0, necrogenRotpriest)[0]
	for _, c := range []model.Color{model.ColorGreen, model.ColorBlack, model.ColorColorless} {
		engine.AddMana(g, 0, c)
	}

	if err := g.ActivateAbility(0, rotpriest, necrogenGivesDeathtouch, engine.CastChoices{Targets: oneEach(model.TargetObject(rotpriest))}); !errors.Is(err, engine.ErrNotFunctioning) {
		t.Errorf("ActivateAbility(0, Necrogen Rotpriest in hand) = %v, want %v", err, engine.ErrNotFunctioning)
	}
}

// TestRule601_2b_AnActivationAnnouncesNoXForACostWithoutOne checks 107.3, 601.2b-c, 602.2b: Necrogen Rotpriest's {1}{B}{G} has no X, so announcing X = 2 is refused,
// before the targets are: with Grizzly Bears, which has no toxic, as the target, the error is still the X.
func TestRule601_2b_AnActivationAnnouncesNoXForACostWithoutOne(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	rotpriest := engine.PutOntoBattlefield(g, 0, necrogenRotpriest)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	for _, c := range []model.Color{model.ColorGreen, model.ColorBlack, model.ColorColorless, model.ColorColorless, model.ColorColorless} {
		engine.AddMana(g, 0, c)
	}

	if err := g.ActivateAbility(0, rotpriest, necrogenGivesDeathtouch, engine.CastChoices{X: 2, Targets: oneEach(model.TargetObject(rotpriest))}); !errors.Is(err, engine.ErrIllegalX) {
		t.Errorf("ActivateAbility(0, Necrogen Rotpriest, X = 2) = %v, want %v", err, engine.ErrIllegalX)
	}
	if err := g.ActivateAbility(0, rotpriest, necrogenGivesDeathtouch, engine.CastChoices{X: 2, Targets: oneEach(model.TargetObject(bears))}); !errors.Is(err, engine.ErrIllegalX) {
		t.Errorf("ActivateAbility(0, Necrogen Rotpriest, X = 2, Grizzly Bears) = %v, want %v", err, engine.ErrIllegalX)
	}
}
