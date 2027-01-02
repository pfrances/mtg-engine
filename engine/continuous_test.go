package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// getsUntilEndOfTurn has the objects get +power/+toughness until end of turn, as a card that creates the effect would (611.2a, 613.4c).
func getsUntilEndOfTurn(ctx model.Ctx, power, toughness int, ids ...model.ObjectID) {
	ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(ids), Mods: []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: power, Toughness: toughness})}}})
}

// targetGetsMinusOne is the effect of a test-only spell: "Target creature gets -n/-n until end of turn".
func targetGetsMinusOne(n int) model.Effect {
	return model.On(aCreature(), func(ctx model.Ctx, targets []model.ObjectID) { getsUntilEndOfTurn(ctx, -n, -n, targets...) })
}

// TestRule613_4c_EffectModifiesTargetsPowerAndToughness checks 611.2a, 613.4c: a spell that gives its target creature -1/-1 until end of turn
// subtracts 1 from that creature's power and toughness once it has resolved, and from no other creature's.
func TestRule613_4c_EffectModifiesTargetsPowerAndToughness(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	other := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	mustCastTestSpell(t, g, targetGetsMinusOne(1), giant)

	passAll(t, g)

	if got, want := [2]int{g.Power(giant), g.Toughness(giant)}, [2]int{2, 2}; got != want {
		t.Errorf("Power, Toughness of the targeted Hill Giant = %v, want %v", got, want)
	}
	if got, want := [2]int{g.Power(other), g.Toughness(other)}, [2]int{3, 3}; got != want {
		t.Errorf("Power, Toughness of the other Hill Giant = %v, want %v", got, want)
	}
}

// TestRule514_2_UntilEndOfTurnEffectEndsAsDamageIsRemoved checks 514.2, 611.2a: in the cleanup step, the damage marked on permanents is removed
// and the effects that last until end of turn end, both at once. Grizzly Bears given +2/+2 and dealt 3 damage is still 4/4 in the end step,
// and survives the cleanup step, going back to 2/2 without damage.
func TestRule514_2_UntilEndOfTurnEffectEndsAsDamageIsRemoved(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	mustCastTestSpell(t, g, model.On(aCreature(), func(ctx model.Ctx, targets []model.ObjectID) {
		getsUntilEndOfTurn(ctx, 2, 2, targets...)
		for _, target := range targets {
			ctx.Damage(ctx.Source(), 3, model.RecipientObject(target))
		}
	}), bears)
	passAll(t, g)

	mustPassUntil(t, g, 1, model.StepEnd)
	if got, want := [2]int{g.Power(bears), g.Toughness(bears)}, [2]int{4, 4}; got != want {
		t.Errorf("Power, Toughness of Grizzly Bears in the end step = %v, want %v", got, want)
	}
	mustPassUntil(t, g, 2, model.StepUpkeep)

	if !controls(g, 1, bears) {
		t.Fatalf("Permanents(1) = %q, want Grizzly Bears, which survived the cleanup step", permanentNames(g, 1))
	}
	if got, want := [2]int{g.Power(bears), g.Toughness(bears)}, [2]int{2, 2}; got != want {
		t.Errorf("Power, Toughness of Grizzly Bears on the next turn = %v, want %v", got, want)
	}
	if got := g.Damage(bears); got != 0 {
		t.Errorf("Damage(Grizzly Bears) on the next turn = %d, want 0", got)
	}
}

// TestRule704_5f_EffectReducingToughnessToZeroKillsCreature checks 704.5f, 613.4c: a creature whose toughness an effect reduces to 0 is put into its owner's graveyard
// as a state-based action, though no damage is marked on it.
func TestRule704_5f_EffectReducingToughnessToZeroKillsCreature(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	mustCastTestSpell(t, g, targetGetsMinusOne(2), bears)

	passAll(t, g)

	if got, want := names(g, g.Graveyard(1)), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(1) = %q, want %q", got, want)
	}
}

// TestRule613_4c_CountersAndEffectsAddUp checks 613.4c: counters and effects that modify power and toughness apply in the same layer, so their changes add up.
// Hill Giant, 3/3 with two +1/+1 counters, given -4/-4 is 1/1 and survives.
func TestRule613_4c_CountersAndEffectsAddUp(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	engine.PutCounters(g, giant, model.CounterKindPlusOnePlusOne, 2)
	mustCastTestSpell(t, g, targetGetsMinusOne(4), giant)

	passAll(t, g)

	if !controls(g, 1, giant) {
		t.Fatalf("Permanents(1) = %q, want Hill Giant, at 1/1", permanentNames(g, 1))
	}
	if got, want := [2]int{g.Power(giant), g.Toughness(giant)}, [2]int{1, 1}; got != want {
		t.Errorf("Power, Toughness of Hill Giant = %v, want %v", got, want)
	}
}

// TestRule611_2c_EffectAffectsOnlyTheObjectsItDeterminedAsItBegan checks 611.2c, 400.7: an effect from a resolved spell that modifies the power and toughness
// of all creatures affects only those on the battlefield as it resolved: neither a creature that enters later, nor one that leaves and comes back, a new object.
func TestRule611_2c_EffectAffectsOnlyTheObjectsItDeterminedAsItBegan(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	flickered := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	mustCastTestSpell(t, g, model.Do(func(ctx model.Ctx) {
		getsUntilEndOfTurn(ctx, -1, -1, ctx.Permanents(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)})...)
	}))
	passAll(t, g)

	later := engine.PutOntoBattlefield(g, 2, "Hill Giant")
	engine.ExilePermanent(g, flickered)
	returned := engine.ReturnFromExile(g, g.Exile()[0])

	creatures := []struct {
		name string
		id   model.ObjectID
		want [2]int
	}{
		{name: "Hill Giant on the battlefield as the spell resolved", id: giant, want: [2]int{2, 2}},
		{name: "Hill Giant that entered later", id: later, want: [2]int{3, 3}},
		{name: "Hill Giant that left and came back", id: returned, want: [2]int{3, 3}},
	}
	for _, c := range creatures {
		if got := [2]int{g.Power(c.id), g.Toughness(c.id)}; got != c.want {
			t.Errorf("Power, Toughness of the %s = %v, want %v", c.name, got, c.want)
		}
	}
}

// TestRule608_2h_CreatureThatLeftKeepsTheCharacteristicsItLastHad checks 608.2h, 113.7a: a creature that has left the battlefield keeps the power and toughness
// it last had there, as modified by an effect, even once that effect has ended. Hill Giant given -1/-1, then destroyed, stays 2/2 on the next turn.
func TestRule608_2h_CreatureThatLeftKeepsTheCharacteristicsItLastHad(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	mustCastTestSpell(t, g, model.On(aCreature(), func(ctx model.Ctx, targets []model.ObjectID) {
		getsUntilEndOfTurn(ctx, -1, -1, targets...)
		ctx.Destroy(targets...)
	}), giant)
	passAll(t, g)

	mustPassUntil(t, g, 2, model.StepUpkeep)

	if got, want := [2]int{g.Power(giant), g.Toughness(giant)}, [2]int{2, 2}; got != want {
		t.Errorf("Power, Toughness of the destroyed Hill Giant = %v, want %v", got, want)
	}
}

// TestCloneKeepsContinuousEffectsOfItsOwn checks that the continuous effects of a game's clone are its own: one ending in the clone still applies in the game,
// and one created in the clone doesn't apply in the game.
func TestCloneKeepsContinuousEffectsOfItsOwn(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	mustCastTestSpell(t, g, targetGetsMinusOne(1), giant)
	passAll(t, g)
	clone := g.Clone()

	mustCastTestSpell(t, clone, targetGetsMinusOne(1), giant)
	passAll(t, clone)
	if got, want := [2]int{g.Power(giant), g.Toughness(giant)}, [2]int{2, 2}; got != want {
		t.Errorf("Power, Toughness of Hill Giant in the original, once the clone gave it -1/-1 = %v, want %v", got, want)
	}
	mustPassUntil(t, clone, 2, model.StepUpkeep)

	if got, want := [2]int{g.Power(giant), g.Toughness(giant)}, [2]int{2, 2}; got != want {
		t.Errorf("Power, Toughness of Hill Giant in the original = %v, want %v", got, want)
	}
	if got, want := [2]int{clone.Power(giant), clone.Toughness(giant)}, [2]int{3, 3}; got != want {
		t.Errorf("Power, Toughness of Hill Giant in the clone, on the next turn = %v, want %v", got, want)
	}
}

// TestRule608_2h_TargetGetsMinusOneForEachPoisonCounterItsControllerHas checks 608.2h: an amount that reads the creature an effect modifies,
// as in "target creature gets -1/-1 until end of turn for each poison counter its controller has", is worked out for that creature.
func TestRule608_2h_TargetGetsMinusOneForEachPoisonCounterItsControllerHas(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	engine.GivePoisonCounters(g, 1, 2)
	mustCastTestSpell(t, g, model.On(aCreature(), func(ctx model.Ctx, targets []model.ObjectID) {
		for _, target := range targets {
			n := ctx.PoisonCounters(ctx.Object(target).Controller)
			getsUntilEndOfTurn(ctx, -n, -n, target)
		}
	}), giant)

	passAll(t, g)

	if got, want := [2]int{g.Power(giant), g.Toughness(giant)}, [2]int{1, 1}; got != want {
		t.Errorf("Power, Toughness of Hill Giant, its controller having 2 poison counters = %v, want %v", got, want)
	}
}
