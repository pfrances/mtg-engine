package engine_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// drainReplicated is a spell for {X} or {0} that has "Replicate {R}": target opponent loses 1 life.
func drainReplicated(name string, cost model.ManaCost, replicate ...model.ManaCost) *model.OracleCard {
	abilities := []model.Ability{model.SpellAbility{Effect: model.On(model.TargetOpponent(), func(ctx model.Ctx, players []model.PlayerID) { ctx.LoseLife(1, players...) })}}
	for _, r := range replicate {
		abilities = append(abilities, model.Replicate(r))
	}
	return model.Instant(model.CopiableValues{Name: name, ManaCost: cost, Types: model.NewTypeSet(model.CardTypeInstant), Abilities: abilities})
}

// redMana is the mana cost {R}.
func redMana() model.ManaCost { return model.ManaCost{Symbols: model.Mana{R: 1}} }

func TestRule702_56a_TheSpellIsCopiedForEachTimeItsReplicateCostWasPaid(t *testing.T) {
	t.Parallel()

	for _, times := range []int{0, 1, 2} {
		g := mustCopyGame(t, drainReplicated("Drain", model.ManaCost{}, redMana()))
		life := g.Life(1)
		mana := make([]model.Color, times)
		for i := range mana {
			mana[i] = model.ColorRed
		}

		mustCastWith(t, g, 0, "Drain", engine.CastChoices{Times: []int{times}, Targets: oneEach(model.TargetPlayer(1))}, mana...)
		if got, want := len(g.Stack()), 1+min(times, 1); got != want {
			t.Errorf("paid %d times: %d objects on the stack, want %d, replicate triggering only for a cost paid", times, got, want)
		}
		mustResolveStack(t, g)

		if got, want := g.Life(1), life-1-times; got != want {
			t.Errorf("paid %d times: Life(1) = %d, want %d, the spell and %d copies", times, got, want, times)
		}
		if got := g.ManaInPool(0, model.ColorRed); got != 0 {
			t.Errorf("paid %d times: %d {R} left in the pool, want 0", times, got)
		}
	}
}

func TestRule702_56a_TheReplicateCostIsAnAdditionalCostThatMustBePaid(t *testing.T) {
	t.Parallel()

	g := mustCopyGame(t, drainReplicated("Drain", model.ManaCost{}, redMana()), drainReplicated("Plain", model.ManaCost{}))
	err := g.CastSpell(0, engine.PutInHand(g, 0, "Drain")[0], engine.CastChoices{Times: []int{1}, Targets: oneEach(model.TargetPlayer(1))})
	if !errors.Is(err, engine.ErrNotEnoughMana) {
		t.Errorf("CastSpell(Drain, 1 time) with no mana returned %v, want ErrNotEnoughMana", err)
	}
	err = g.CastSpell(0, engine.PutInHand(g, 0, "Plain")[0], engine.CastChoices{Times: []int{1}, Targets: oneEach(model.TargetPlayer(1))})
	if !errors.Is(err, engine.ErrIllegalTimes) {
		t.Errorf("CastSpell(Plain, 1 time) returned %v, want ErrIllegalTimes", err)
	}
	err = g.CastSpell(0, engine.PutInHand(g, 0, "Drain")[0], engine.CastChoices{Times: []int{-1}, Targets: oneEach(model.TargetPlayer(1))})
	if !errors.Is(err, engine.ErrIllegalTimes) {
		t.Errorf("CastSpell(Drain, -1 times) returned %v, want ErrIllegalTimes", err)
	}
}

// replicating is an artifact "Instant spells you cast have replicate {R}", once for each cost given.
func replicating(costs ...model.ManaCost) *model.OracleCard {
	var abilities []model.Ability
	for _, c := range costs {
		abilities = append(abilities, model.Static{Effect: model.Continuous{
			Objects: model.Matching{Zones: model.NewZoneSet(model.ZoneStack), Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeInstant), Controller: model.You()}},
			Mods:    []model.Mod{model.GrantAbility{Ability: model.Replicate(c)}},
		}})
	}
	return model.Permanent(model.CopiableValues{Name: "Replicator", Types: model.NewTypeSet(model.CardTypeArtifact), Abilities: abilities})
}

func TestRule702_56a_AReplicateASpellGainsOnTheStackIsPaidAndCopiesIt(t *testing.T) {
	t.Parallel()

	g := mustCopyGame(t, replicating(redMana()), drainReplicated("Drain", model.ManaCost{}))
	engine.PutOntoBattlefield(g, 0, "Replicator")
	life := g.Life(1)

	mustCastWith(t, g, 0, "Drain", engine.CastChoices{Times: []int{2}, Targets: oneEach(model.TargetPlayer(1))}, model.ColorRed, model.ColorRed)
	mustResolveStack(t, g)

	if got, want := g.Life(1), life-3; got != want {
		t.Errorf("Life(1) = %d, want %d, the spell and 2 copies", got, want)
	}
}

func TestRule702_56b_ASpellWithTwoInstancesOfReplicateTriggersOnlyThePaidOne(t *testing.T) {
	t.Parallel()

	for name, cards := range map[string][]*model.OracleCard{
		"two granted":              {replicating(redMana(), redMana()), drainReplicated("Drain", model.ManaCost{})},
		"one printed, one granted": {replicating(redMana()), drainReplicated("Drain", model.ManaCost{}, redMana())},
	} {
		g := mustCopyGame(t, cards...)
		engine.PutOntoBattlefield(g, 0, "Replicator")
		life := g.Life(1)

		mustCastWith(t, g, 0, "Drain", engine.CastChoices{Times: []int{2}, Targets: oneEach(model.TargetPlayer(1))}, model.ColorRed, model.ColorRed)
		mustResolveStack(t, g)

		if got, want := g.Life(1), life-3; got != want {
			t.Errorf("%s: Life(1) = %d, want %d, the spell and 2 copies of the paid instance alone", name, got, want)
		}
	}
}

func TestRule702_56b_EachInstanceOfReplicateIsPaidAndCopiesTheSpellForItsOwnPayments(t *testing.T) {
	t.Parallel()

	g := mustCopyGame(t, replicating(redMana()), drainReplicated("Drain", model.ManaCost{}, redMana()))
	engine.PutOntoBattlefield(g, 0, "Replicator")
	life := g.Life(1)

	mustCastWith(t, g, 0, "Drain", engine.CastChoices{Times: []int{2, 1}, Targets: oneEach(model.TargetPlayer(1))}, model.ColorRed, model.ColorRed, model.ColorRed)
	if got, want := len(g.Stack()), 3; got != want {
		t.Errorf("%d objects on the stack, want %d, the spell and a trigger for each instance", got, want)
	}
	mustResolveStack(t, g)

	if got, want := g.Life(1), life-4; got != want {
		t.Errorf("Life(1) = %d, want %d, the spell, 2 copies for one instance and 1 for the other", got, want)
	}
}

func TestRule702_56a_ACounteredSpellIsStillCopied(t *testing.T) {
	t.Parallel()

	stifle := instant("Counter It", model.On(model.TargetSpell(model.ObjectFilter{}), func(ctx model.Ctx, spells []model.ObjectID) { ctx.Counter(spells...) }))
	g := mustCopyGame(t, drainReplicated("Drain", model.ManaCost{}, redMana()), stifle)
	life := g.Life(1)

	mustCastWith(t, g, 0, "Drain", engine.CastChoices{Times: []int{2}, Targets: oneEach(model.TargetPlayer(1))}, model.ColorRed, model.ColorRed)
	drain := g.Stack()[0]
	mustCastWith(t, g, 0, "Counter It", engine.CastChoices{Targets: oneEach(model.TargetObject(drain))})
	mustResolveStack(t, g)

	if got, want := g.Life(1), life-2; got != want {
		t.Errorf("Life(1) = %d, want %d, the 2 copies alone draining", got, want)
	}
}

func TestRule702_56a_NewTargetsMayBeChosenForTheCopies(t *testing.T) {
	t.Parallel()

	zap := model.Instant(model.CopiableValues{Name: "Zap", Types: model.NewTypeSet(model.CardTypeInstant), Abilities: []model.Ability{
		model.SpellAbility{Effect: model.On(model.AsRecipient(model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)})),
			func(ctx model.Ctx, targets []model.Recipient) { ctx.Damage(ctx.Source(), 1, targets...) })},
		model.Replicate(redMana()),
	}})
	r := retargeting{to: map[model.ObjectID]model.ObjectID{}, offered: map[model.ObjectID][]model.ObjectID{}}
	g, ids := mustRetargetingGame(t, r, []*model.OracleCard{sturdy("Ox"), sturdy("Elk")}, zap)
	r.to[ids[0]] = ids[1]

	mustCastWith(t, g, 0, "Zap", engine.CastChoices{Times: []int{1}, Targets: oneEach(model.TargetObject(ids[0]))}, model.ColorRed)
	mustResolveStack(t, g)

	if got, want := damages(g, ids), []int{1, 1}; !slices.Equal(got, want) {
		t.Errorf("damage of the Ox and the Elk = %v, want %v: the copy's target is changed to the Elk", got, want)
	}
}

// TestRule702_56b_TheTimesOfEachInstanceOfReplicateAreAskedInTurn checks that the player announces the payments of each instance for itself (601.2b),
// told the cost asked about, among the numbers they can still pay with those announced (608.2d).
func TestRule702_56b_TheTimesOfEachInstanceOfReplicateAreAskedInTurn(t *testing.T) {
	t.Parallel()

	var costs []model.ManaCost
	var offered [][]int
	cfg, decks := testConfig(t, replicating(redMana()), drainReplicated("Drain", model.ManaCost{}, model.ManaCost{Generic: 1}))
	cfg.Chooser = picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionChooseTimes {
			return nil
		}
		costs = append(costs, c.Cost.Extra)
		var numbers []int
		for _, o := range c.Options {
			numbers = append(numbers, o.Number)
		}
		offered = append(offered, numbers)
		return []int{1}
	}}
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	engine.PutOntoBattlefield(g, 0, "Replicator")
	drain := engine.PutInHand(g, 0, "Drain")[0]
	engine.AddMana(g, 0, model.ColorRed)
	engine.AddMana(g, 0, model.ColorRed)
	life := g.Life(1)

	if err := g.Perform(0, mustActionOn(t, g, engine.ActionKindCast, drain)); err != nil {
		t.Fatalf("Perform(cast Drain) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if want := []model.ManaCost{{Generic: 1}, redMana()}; !slices.Equal(costs, want) {
		t.Errorf("costs asked about = %v, want %v, the printed replicate then the granted one", costs, want)
	}
	if want := [][]int{{0, 1, 2}, {0, 1}}; !slices.EqualFunc(offered, want, slices.Equal) {
		t.Errorf("numbers of times offered = %v, want %v", offered, want)
	}
	if got, want := g.Life(1), life-3; got != want {
		t.Errorf("Life(1) = %d, want %d, the spell and a copy for each instance", got, want)
	}
}

func TestRule702_56b_TheNumbersOfTimesGivenAreTheCallersToReuse(t *testing.T) {
	t.Parallel()

	g := mustCopyGame(t, drainReplicated("Drain", model.ManaCost{}, redMana()))
	life := g.Life(1)
	times := []int{1}
	mustCastWith(t, g, 0, "Drain", engine.CastChoices{Times: times, Targets: oneEach(model.TargetPlayer(1))}, model.ColorRed)
	times[0] = 0

	again := g.Clone() // does the cast again with the choices it kept
	mustResolveStack(t, again)

	if got, want := again.Life(1), life-2; got != want {
		t.Errorf("Life(1) = %d in the clone, want %d, the spell and its copy", got, want)
	}
}

// drainForX returns an instant of cost {X} with that replicate, whose controller has an opponent lose X life.
func drainForX(replicate model.ManaCost) *model.OracleCard {
	drain := model.On(model.TargetOpponent(), func(ctx model.Ctx, players []model.PlayerID) { ctx.LoseLife(ctx.X(), players...) })
	abilities := []model.Ability{model.SpellAbility{Effect: drain}, model.Replicate(replicate)}
	return model.Instant(model.CopiableValues{Name: "Drain for X", ManaCost: model.ManaCost{X: 1}, Types: model.NewTypeSet(model.CardTypeInstant), Abilities: abilities})
}

func TestRule702_56a_ASpellWithXIsReplicatedAndItsCopiesHaveItsX(t *testing.T) {
	t.Parallel()

	g := mustCopyGame(t, drainForX(redMana()))
	life := g.Life(1)

	mustCastWith(t, g, 0, "Drain for X", engine.CastChoices{X: 2, Times: []int{1}, Targets: oneEach(model.TargetPlayer(1))}, model.ColorRed, model.ColorRed, model.ColorRed)
	mustResolveStack(t, g)

	if got, want := g.Life(1), life-4; got != want {
		t.Errorf("Life(1) = %d, want %d, 2 for the spell and 2 for its copy (707.10)", got, want)
	}
}

// TestRule601_2b_TheTimesOfACostAreOfferedWithXAtTheLeastAllowed checks that the numbers of times offered before X is chosen are those the player can pay
// with the least X they may announce: 1 under Void Winnower for a spell of mana value X+2.
func TestRule601_2b_TheTimesOfACostAreOfferedWithXAtTheLeastAllowed(t *testing.T) {
	t.Parallel()

	var offered []int
	cfg, decks := testConfig(t, drainReplicated("Drain", model.ManaCost{X: 1, Symbols: model.Mana{R: 2}}, model.ManaCost{Generic: 1}))
	cfg.Chooser = picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionChooseTimes {
			return nil
		}
		for _, o := range c.Options {
			offered = append(offered, o.Number)
		}
		return []int{0}
	}}
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	engine.PutOntoBattlefield(g, 1, "Void Winnower")
	drain := engine.PutInHand(g, 0, "Drain")[0]
	for range 4 {
		engine.AddMana(g, 0, model.ColorRed)
	}

	// The default choice of X, 0, gives an even mana value, which is refused once announced.
	_ = g.Perform(0, mustActionOn(t, g, engine.ActionKindCast, drain))

	if want := []int{0, 1}; !slices.Equal(offered, want) {
		t.Errorf("numbers of times offered = %v, want %v, {1}{R}{R} and one replicate from 4 mana", offered, want)
	}
}

// TestRule702_56a_TheTimesAreAskedUpToWhatCanBePaid checks that the player who casts the spell by an action announces how many times they replicate it, among the numbers they can pay (601.2b).
func TestRule702_56a_TheTimesAreAskedUpToWhatCanBePaid(t *testing.T) {
	t.Parallel()

	var offered []int
	cfg, decks := testConfig(t, replicating(redMana()), drainReplicated("Drain", model.ManaCost{}))
	cfg.Chooser = picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionChooseTimes {
			return nil
		}
		for _, o := range c.Options {
			offered = append(offered, o.Number)
		}
		return []int{len(c.Options) - 1}
	}}
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	engine.PutOntoBattlefield(g, 0, "Replicator")
	drain := engine.PutInHand(g, 0, "Drain")[0]
	engine.AddMana(g, 0, model.ColorRed)
	engine.AddMana(g, 0, model.ColorRed)
	life := g.Life(1)

	if err := g.Perform(0, mustActionOn(t, g, engine.ActionKindCast, drain)); err != nil {
		t.Fatalf("Perform(cast Drain) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if want := []int{0, 1, 2}; !slices.Equal(offered, want) {
		t.Errorf("numbers of times offered = %v, want %v", offered, want)
	}
	if got, want := g.Life(1), life-3; got != want {
		t.Errorf("Life(1) = %d, want %d, the spell and 2 copies", got, want)
	}
}
