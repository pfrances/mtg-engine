package engine_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestRule119_9_GainingLifeTriggersForEachLifeGainEventOfThatPlayerOnly checks 119.9 and 702.15e: two creatures with lifelink dealing combat damage at once
// are two life gain events for their controller, and none for any other player.
func TestRule119_9_GainingLifeTriggersForEachLifeGainEventOfThatPlayerOnly(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	mine := engine.PutCardOntoBattlefield(g, 0, pridemate())
	theirs := engine.PutCardOntoBattlefield(g, 1, pridemate())
	attackers := []model.Attack{
		{Attacker: engine.PutOntoBattlefield(g, 0, "Relentless Drednok"), Defender: 1},
		{Attacker: engine.PutOntoBattlefield(g, 0, "Relentless Drednok"), Defender: 1},
	}
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, attackers...)
	mustPassUntil(t, g, 1, model.StepEndOfCombat)

	if got := g.Counters(mine, model.CounterKindPlusOnePlusOne); got != 2 {
		t.Errorf("the gaining player's Pridemate has %d counters, want 2", got)
	}
	if got := g.Counters(theirs, model.CounterKindPlusOnePlusOne); got != 0 {
		t.Errorf("an opponent's Pridemate has %d counters, want 0", got)
	}
}

// TestRule119_9_OneLifelinkSourceDealingDamageToSeveralAtOnceIsOneLifeGainEvent checks 119.9 and 702.15e: a Hill Giant with lifelink, blocked by two Giant Spiders,
// deals damage to both at once, which is one life gain event of all of it.
func TestRule119_9_OneLifelinkSourceDealingDamageToSeveralAtOnceIsOneLifeGainEvent(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhaseWith(t, picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionAssignDamage {
			return nil
		}
		return []int{0, 1, 1}
	}})
	mine := engine.PutCardOntoBattlefield(g, 0, pridemate())
	attacker := engine.PutOntoBattlefield(g, 0, "Hill Giant")
	engine.GiveUntilEndOfTurn(g, attacker, model.NewKeywordSet(model.KeywordLifelink))
	blockers := []model.ObjectID{engine.PutOntoBattlefield(g, 1, "Giant Spider"), engine.PutOntoBattlefield(g, 1, "Giant Spider")}
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: attacker, Defender: 1})
	passAll(t, g)
	mustDeclareBlockers(t, g, 1, model.Block{Blocker: blockers[0], Attacker: attacker}, model.Block{Blocker: blockers[1], Attacker: attacker})
	mustPassUntil(t, g, 1, model.StepEndOfCombat)

	if got := g.Life(0); got != 43 {
		t.Errorf("Life(0) = %d, want 43", got)
	}
	if got := g.Counters(mine, model.CounterKindPlusOnePlusOne); got != 1 {
		t.Errorf("Pridemate has %d counters, want 1", got)
	}
}

// TestRule120_8_DamageLeftBelowZeroTakesNothingFromTheLifeGainedWithLifelink checks 120.8 and 702.15b: a Hill Giant with lifelink and trample deals 2 damage
// to the Grizzly Bears blocking it and 1 to a player with Sphere of Law, which prevents 2 of it, so that its controller gains 2 life.
func TestRule120_8_DamageLeftBelowZeroTakesNothingFromTheLifeGainedWithLifelink(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutCardOntoBattlefield(g, 1, sphereOfLaw())
	attacker := engine.PutOntoBattlefield(g, 0, "Hill Giant")
	engine.GiveUntilEndOfTurn(g, attacker, model.NewKeywordSet(model.KeywordLifelink, model.KeywordTrample))
	blocker := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: attacker, Defender: 1})
	passAll(t, g)
	mustDeclareBlockers(t, g, 1, model.Block{Blocker: blocker, Attacker: attacker})
	mustPassUntil(t, g, 1, model.StepEndOfCombat)

	if got := g.Life(1); got != 40 {
		t.Errorf("Life(1) = %d, want 40", got)
	}
	if got := g.Life(0); got != 42 {
		t.Errorf("Life(0) = %d, want 42", got)
	}
}

// TestRule119_9_GainingZeroLifeTriggersNothing checks 119.9: Exsanguinate with X = 0 has its controller gain 0 life, which is no life gain event.
func TestRule119_9_GainingZeroLifeTriggersNothing(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	mine := engine.PutCardOntoBattlefield(g, 0, pridemate())
	mustCastWith(t, g, 0, "Exsanguinate", engine.CastChoices{X: 0}, model.ColorBlack, model.ColorBlack)
	mustResolveStack(t, g)

	if got := g.Counters(mine, model.CounterKindPlusOnePlusOne); got != 0 {
		t.Errorf("Pridemate has %d counters, want 0", got)
	}
}

// TestRule119_7_APlayerWhoCantGainLifeHasNoLifeGainEvent checks 119.7 and 119.9: Platinum Emperion keeps its controller from gaining life with Exsanguinate.
func TestRule119_7_APlayerWhoCantGainLifeHasNoLifeGainEvent(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	mine := engine.PutCardOntoBattlefield(g, 0, pridemate())
	engine.PutCardOntoBattlefield(g, 0, platinumEmperion())
	black, colorless := model.ColorBlack, model.ColorColorless
	mustCastWith(t, g, 0, "Exsanguinate", engine.CastChoices{X: 2}, black, black, colorless, colorless)
	mustResolveStack(t, g)

	if got := g.Counters(mine, model.CounterKindPlusOnePlusOne); got != 0 {
		t.Errorf("Pridemate has %d counters, want 0", got)
	}
}

// TestRule119_9_AnAbilityThatTriggersOnALifeGainReadsTheLifeGained checks 119.9: Exsanguinate with X = 3 against three opponents is one event of 9 life.
func TestRule119_9_AnAbilityThatTriggersOnALifeGainReadsTheLifeGained(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	entity := engine.PutCardOntoBattlefield(g, 0, agelessEntity())
	black, colorless := model.ColorBlack, model.ColorColorless
	mustCastWith(t, g, 0, "Exsanguinate", engine.CastChoices{X: 3}, black, black, colorless, colorless, colorless)
	mustResolveStack(t, g)

	if got := g.Counters(entity, model.CounterKindPlusOnePlusOne); got != 9 {
		t.Errorf("Ageless Entity has %d counters after its controller gained 9 life, want 9", got)
	}
}

// pridemate is Ajani's Pridemate: "Whenever you gain life, put a +1/+1 counter on this creature.".
func pridemate() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Ajani's Pridemate", ManaCost: model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorWhite: 1}},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Cat", "Soldier"), Power: 2, Toughness: 2,
		Abilities: []model.Ability{model.Whenever(model.GainsLife(model.You()), model.Do(func(ctx model.Ctx) {
			ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, ctx.Source())
		}))},
	})
}

// platinumEmperion is Platinum Emperion: "Your life total can't change.".
func platinumEmperion() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Platinum Emperion", ManaCost: model.ManaCost{Generic: 8},
		Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature), Subtypes: model.ListOf("Golem"), Power: 8, Toughness: 8,
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{Rules: model.LifeTotalCantChange(model.You())}}},
	})
}

// agelessEntity is Ageless Entity: "Whenever you gain life, put that many +1/+1 counters on this creature.".
func agelessEntity() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Ageless Entity", ManaCost: model.ManaCost{Generic: 3, Symbols: model.Mana{model.ColorGreen: 2}},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Elemental"), Power: 4, Toughness: 4,
		Abilities: []model.Ability{model.WheneverThat(model.GainsLife(model.You()), func(gain model.GainedLife) model.Effect {
			return model.Do(func(ctx model.Ctx) { ctx.PutCounters(model.CounterKindPlusOnePlusOne, gain.Amount, ctx.Source()) })
		})},
	})
}

// sphereOfLaw is Sphere of Law: "If a red source would deal damage to you, prevent 2 of that damage.".
func sphereOfLaw() *model.OracleCard {
	const text = "If a red source would deal damage to you, prevent 2 of that damage."
	return model.Permanent(model.CopiableValues{
		Name: "Sphere of Law", ManaCost: model.ManaCost{Generic: 3, Symbols: model.Mana{model.ColorWhite: 1}},
		Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedDamage]{
			Text: text, Kind: model.ReplacementKindPrevention,
			Applies: func(v model.View, d model.ProposedDamage) bool {
				p, ok := d.To.Player()
				return ok && p == v.You() && v.Object(d.Source).Colors.Has(model.ColorRed)
			},
			Modify: func(_ model.Replacing, d model.ProposedDamage) model.ProposedDamage {
				d.Amount -= 2
				return d
			},
		}}}}}},
	})
}

// TestRule614_1a_AReplacedLifeGainGainsWhatTheReplacementSays checks 614.1a: with Alhammarret's Archive, the 3 life Exsanguinate has its controller gain,
// 1 lost by each of three opponents, is 6.
func TestRule614_1a_AReplacedLifeGainGainsWhatTheReplacementSays(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Alhammarret's Archive")
	before := g.Life(0)
	mustCastWith(t, g, 0, "Exsanguinate", engine.CastChoices{X: 1}, model.ColorBlack, model.ColorBlack, model.ColorBlack)
	mustResolveStack(t, g)

	if got, want := g.Life(0), before+6; got != want {
		t.Errorf("Life(0) = %d, want %d", got, want)
	}
}
