package engine_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// testGoblin is a 1/1 Goblin.
func testGoblin(name string, abilities ...model.Ability) *model.OracleCard {
	v := testCreature(name, abilities...).Front()
	v.Subtypes = model.ListOf("Goblin")
	return model.Permanent(v)
}

// enchantment returns an enchantment with the abilities, for a rule no card of package cards has the abilities of.
func enchantment(name string, abilities ...model.Ability) *model.OracleCard {
	return model.Permanent(model.CopiableValues{Name: name, Types: model.NewTypeSet(model.CardTypeEnchantment), Abilities: model.AbilitiesOf(abilities...)})
}

// sorcery returns a free sorcery with the instructions and the targets.
func sorcery(name string, instructions func(model.Ctx), targets ...model.TargetSpec) *model.OracleCard {
	return model.Sorcery(model.CopiableValues{Name: name}, model.NewSpellAbility(instructions).Targeting(targets...))
}

// creatures is "creatures".
func creatures() model.ObjectFilter {
	return model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}
}

// artifacts is "artifacts".
func artifacts() model.ObjectFilter {
	return model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeArtifact)}
}

// noncreatureArtifacts is "noncreature artifacts".
func noncreatureArtifacts() model.ObjectFilter {
	f := artifacts()
	f.ExcludedTypes = model.NewTypeSet(model.CardTypeCreature)
	return f
}

func aTargetCreature() model.TargetSpec {
	return model.TargetSpec{Kind: model.TargetKindPermanent, Filter: creatures()}
}

// affectTarget returns the instructions that make the changes to the target for the duration.
func affectTarget(d model.Duration, changes ...model.Change) func(model.Ctx) {
	return func(ctx model.Ctx) { ctx.Affect(d, []model.ObjectID{ctx.Target(0).Object}, changes...) }
}

// mustStartMain starts a two-player game with the cards and moves it to player 0's first precombat main phase.
func mustStartMain(t *testing.T, cards ...*model.OracleCard) *engine.Game {
	t.Helper()

	g := mustNewGameFrom(t, testConfig(t, cards...))
	mustPassUntil(t, g, 1, engine.StepPrecombatMain)
	return g
}

// mustResolve has player 0 cast the spell with the object as its target, if there is one, and every player pass until it has resolved.
func mustResolve(t *testing.T, g *engine.Game, name string, targets ...engine.ObjectID) {
	t.Helper()

	var choices engine.CastChoices
	for _, id := range targets {
		choices.Targets = append(choices.Targets, engine.TargetObject(id))
	}
	mustCastWith(t, g, 0, name, choices)
	passAll(g)
}

// wantPT checks the power and toughness of the object.
func wantPT(t *testing.T, g *engine.Game, id engine.ObjectID, power, toughness int) {
	t.Helper()

	if p, tough := g.Power(id), g.Toughness(id); p != power || tough != toughness {
		t.Errorf("%s is %d/%d, want %d/%d", g.Name(id), p, tough, power, toughness)
	}
}

// wantKeyword checks whether the object has the keyword ability.
func wantKeyword(t *testing.T, g *engine.Game, id engine.ObjectID, k engine.Keyword, want bool) {
	t.Helper()

	if got := engine.HasKeyword(g, id, k); got != want {
		t.Errorf("%s has keyword %d = %t, want %t", g.Name(id), k, got, want)
	}
}

// TestRule611_3a_StaticAbilityAffectsWhatItsTextIndicatesAtAnyMoment checks 611.3a-c, 604.2: Goblin Chieftain's effect applies to the other Goblins its controller controls,
// to one as soon as it enters, so that a 0/0 survives, and ends as the Chieftain leaves, so that it dies.
func TestRule611_3a_StaticAbilityAffectsWhatItsTextIndicatesAtAnyMoment(t *testing.T) {
	t.Parallel()

	frail := testGoblin("Frail").Front()
	frail.Power, frail.Toughness = 0, 0
	g := mustStartMain(t, testGoblin("Goblin"), model.Permanent(frail))
	mine, theirs := engine.PutOntoBattlefield(g, 0, "Goblin"), engine.PutOntoBattlefield(g, 1, "Goblin")
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	wantPT(t, g, mine, 1, 1)

	chieftain := engine.PutOntoBattlefield(g, 0, "Goblin Chieftain")
	mustCastWith(t, g, 0, "Frail", engine.CastChoices{})
	passAll(g)
	entered := g.Permanents(0)[len(g.Permanents(0))-1]

	wantPT(t, g, mine, 2, 2)
	wantKeyword(t, g, mine, engine.KeywordHaste, true)
	wantPT(t, g, theirs, 1, 1)
	wantPT(t, g, bears, 2, 2)
	wantPT(t, g, chieftain, 2, 2)
	wantPT(t, g, entered, 1, 1)

	engine.ExilePermanent(g, chieftain)
	passAll(g)
	wantPT(t, g, mine, 1, 1)
	wantKeyword(t, g, mine, engine.KeywordHaste, false)
	if controls(g, 0, entered) {
		t.Error("Frail is still on the battlefield without Goblin Chieftain")
	}
}

// TestRule604_2_StaticAbilityAppliesOnlyWhereItFunctions checks 604.2, 113.6, 113.6b: a static ability applies as long as its source is on the battlefield,
// not in a hand or graveyard, or where it states it functions, and as long as what it says holds.
func TestRule604_2_StaticAbilityAppliesOnlyWhereItFunctions(t *testing.T) {
	t.Parallel()

	yours := creatures()
	yours.Controller = model.ControllerYou
	// As long as Wonder is in your graveyard and you control an Island, creatures you control have flying.
	wonder := testCreature("Wonder", model.Continuously(yours, model.Has(model.KeywordFlying)).FunctioningIn(model.ZoneGraveyard).AsLongAs(func(v model.View) bool {
		return len(v.Permanents(model.ObjectFilter{Subtypes: model.ListOf("Island"), Controller: model.ControllerYou})) > 0
	}))
	g := mustStartMain(t, wonder)
	bears, theirs := engine.PutOntoBattlefield(g, 0, "Grizzly Bears"), engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	engine.PutInGraveyard(g, 0, "Goblin Chieftain")
	goblin := engine.PutOntoBattlefield(g, 0, "Boggart Brute")
	wantPT(t, g, goblin, 3, 2)
	engine.PutInGraveyard(g, 0, "Wonder")
	wantKeyword(t, g, bears, engine.KeywordFlying, false)

	engine.PutOntoBattlefield(g, 0, "Island")

	wantKeyword(t, g, bears, engine.KeywordFlying, true)
	wantKeyword(t, g, theirs, engine.KeywordFlying, false)
	on := engine.PutOntoBattlefield(g, 1, "Wonder")
	engine.PutOntoBattlefield(g, 1, "Island")
	wantKeyword(t, g, on, engine.KeywordFlying, false)
}

// TestRule611_2c_EffectOfAResolutionAffectsTheObjectsItBeganWith checks 611.2c, 611.2a, 514.2: Heroic Intervention gives hexproof and indestructible until end of turn
// to the permanents its caster controls as it resolves, not to one that enters later.
func TestRule611_2c_EffectOfAResolutionAffectsTheObjectsItBeganWith(t *testing.T) {
	t.Parallel()

	g := mustStartMain(t)
	bears, theirs := engine.PutOntoBattlefield(g, 0, "Grizzly Bears"), engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	mustCastWith(t, g, 0, "Heroic Intervention", engine.CastChoices{}, engine.ColorGreen, engine.ColorGreen)
	passAll(g)
	later := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")

	for _, k := range []engine.Keyword{engine.KeywordHexproof, engine.KeywordIndestructible} {
		wantKeyword(t, g, bears, k, true)
		wantKeyword(t, g, theirs, k, false)
		wantKeyword(t, g, later, k, false)
	}
	mustPassUntil(t, g, 2, engine.StepUpkeep)
	wantKeyword(t, g, bears, engine.KeywordHexproof, false)
}

// TestRule611_2d_NumberIsWorkedOutOnceOnResolution checks 611.2d: the number an effect of a resolution uses is determined as it resolves, for each object, unlike a static ability's.
func TestRule611_2d_NumberIsWorkedOutOnceOnResolution(t *testing.T) {
	t.Parallel()

	forEachCounter := model.GetsForEach(1, 1, func(v model.View, it model.ObjectID) int {
		return v.Object(it).Counters[model.CounterKindPlusOnePlusOne]
	})
	grow := sorcery("Grow", func(ctx model.Ctx) { ctx.Affect(model.DurationEndOfTurn, ctx.Permanents(creatures()), forEachCounter) })
	g := mustStartMain(t, grow)
	one, two := engine.PutOntoBattlefield(g, 0, "Grizzly Bears"), engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.PutCounters(g, one, engine.CounterKindPlusOnePlusOne, 1)
	engine.PutCounters(g, two, engine.CounterKindPlusOnePlusOne, 2)
	mustResolve(t, g, "Grow")

	engine.PutCounters(g, one, engine.CounterKindPlusOnePlusOne, 1)

	wantPT(t, g, one, 2+2+1, 2+2+1)
	wantPT(t, g, two, 2+2+2, 2+2+2)
}

// TestRule613_1f_LosingAllAbilitiesEndsTheEffectsOfStaticAbilities checks 613.1f, 613.4, 613.8a-b, 604.2: under Humility, a creature with a static ability that applies in layers 6 and 7
// has none, whichever came first: its effect depends on Humility's, which removes it in the same layer; and one that applies in layer 7 only never starts to apply.
// Counters, and effects that apply in layer 7c, still apply to the 1/1.
func TestRule613_1f_LosingAllAbilitiesEndsTheEffectsOfStaticAbilities(t *testing.T) {
	t.Parallel()

	goblins := model.ObjectFilter{Subtypes: model.ListOf("Goblin"), Another: true}
	lords := map[string]string{"layers_6_and_7": "Goblin Chieftain", "layer_7": "Lord"}
	for name, lord := range lords {
		for _, first := range []string{lord, "Humility"} {
			t.Run(name+"/"+first+"_first", func(t *testing.T) {
				t.Parallel()

				g := mustStartMain(t, testCreature("Lord", model.Continuously(goblins, model.Gets(1, 1))))
				brute := engine.PutOntoBattlefield(g, 0, "Boggart Brute")
				engine.PutOntoBattlefield(g, 0, first)
				if first == lord {
					engine.PutOntoBattlefield(g, 1, "Humility")
				} else {
					engine.PutOntoBattlefield(g, 0, lord)
				}

				wantPT(t, g, brute, 1, 1)
				wantKeyword(t, g, brute, engine.KeywordMenace, false)
				wantKeyword(t, g, brute, engine.KeywordHaste, false)
				engine.PutCounters(g, brute, engine.CounterKindPlusOnePlusOne, 1)
				wantPT(t, g, brute, 2, 2)
			})
		}
	}
}

// TestRule613_6_EffectThatStartedToApplyGoesOnWithoutItsAbility checks 613.6: the effect of a creature's static ability that makes artifacts creatures starts to apply in layer 4,
// so that Humility, which removes the ability in layer 6, doesn't keep it from setting their power and toughness in layer 7b, after Humility's as it is later;
// and it applies to the same objects there, though they aren't noncreature artifacts anymore.
func TestRule613_6_EffectThatStartedToApplyGoesOnWithoutItsAbility(t *testing.T) {
	t.Parallel()

	animator := testCreature("Animator", model.Continuously(noncreatureArtifacts(), model.IsAlso(model.NewTypeSet(model.CardTypeCreature)), model.HasBasePT(5, 5)))
	g := mustStartMain(t, animator)
	ring := engine.PutOntoBattlefield(g, 0, "Sol Ring")
	engine.PutOntoBattlefield(g, 0, "Humility")
	engine.PutOntoBattlefield(g, 0, "Animator")

	wantPT(t, g, ring, 5, 5)
	if err := g.TapForMana(0, ring, engine.ManaChoice{}); !errors.Is(err, engine.ErrNoManaAbility) {
		t.Errorf("TapForMana(Sol Ring under Humility) error = %v, want %v", err, engine.ErrNoManaAbility)
	}
}

// TestRule613_7_LaterTimestampPrevails checks 613.7, 613.7a-b, 613.7d, 113.10c: within a layer, effects apply in timestamp order: that of the object a static ability is on,
// or of the resolution, so that what comes last prevails.
func TestRule613_7_LaterTimestampPrevails(t *testing.T) {
	t.Parallel()

	ground := sorcery("Ground", affectTarget(model.DurationEndOfTurn, model.Loses(model.KeywordFlying)), aTargetCreature())
	all := enchantment("Wings", model.Continuously(creatures(), model.Has(model.KeywordFlying)))
	shrink := sorcery("Shrink", affectTarget(model.DurationEndOfTurn, model.HasBasePT(0, 2)), aTargetCreature())
	t.Run("static_then_resolution", func(t *testing.T) {
		t.Parallel()

		g := mustStartMain(t, ground, all, shrink)
		engine.PutOntoBattlefield(g, 0, "Wings")
		bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
		engine.PutOntoBattlefield(g, 0, "Humility")
		mustResolve(t, g, "Ground", bears)
		mustResolve(t, g, "Shrink", bears)

		wantKeyword(t, g, bears, engine.KeywordFlying, false)
		wantPT(t, g, bears, 0, 2)
	})
	t.Run("resolution_then_static", func(t *testing.T) {
		t.Parallel()

		g := mustStartMain(t, ground, all, shrink)
		bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
		mustResolve(t, g, "Ground", bears)
		mustResolve(t, g, "Shrink", bears)
		engine.PutOntoBattlefield(g, 0, "Humility")
		engine.PutOntoBattlefield(g, 0, "Wings")

		wantKeyword(t, g, bears, engine.KeywordFlying, true)
		wantPT(t, g, bears, 1, 1)
	})
}

// TestRule613_8_EffectWaitsForThoseItDependsOn checks 613.8a-b: the effect that gives flying to artifact creatures depends on no other, but one that makes creatures of Goblin artifacts
// depends on the one that makes artifacts Goblins, so applies after it though it has an earlier timestamp.
func TestRule613_8_EffectWaitsForThoseItDependsOn(t *testing.T) {
	t.Parallel()

	goblinArtifacts := artifacts()
	goblinArtifacts.Subtypes = model.ListOf("Goblin")
	animator := enchantment("Animator", model.Continuously(goblinArtifacts, model.IsAlso(model.NewTypeSet(model.CardTypeCreature)), model.HasBasePT(3, 3)))
	goblins := enchantment("Goblins", model.Continuously(artifacts(), model.IsAlso(0, "Goblin")))
	g := mustStartMain(t, animator, goblins)
	ring := engine.PutOntoBattlefield(g, 0, "Sol Ring")
	engine.PutOntoBattlefield(g, 0, "Animator")
	engine.PutOntoBattlefield(g, 0, "Goblins")

	wantPT(t, g, ring, 3, 3)
}

// TestRule613_1_WhatAStaticAbilityReadsIsAsTheLayersAppliedSoFarLeaveIt checks 613.1, 613.1f-g: what a filter's Where reads, of the object or of others, has the layers before applied,
// and not those after: in layer 6, power is still the printed one, and in layer 7c, a keyword given in layer 6 is there.
func TestRule613_1_WhatAStaticAbilityReadsIsAsTheLayersAppliedSoFarLeaveIt(t *testing.T) {
	t.Parallel()

	power := func(n int) func(model.View, model.Object) bool {
		return func(v model.View, o model.Object) bool { return v.Object(o.ID).Power() >= n && o.Power() >= n }
	}
	strong, flyers := creatures(), creatures()
	strong.Where = power(3)
	flyers.Keywords = model.NewKeywordSet(model.KeywordFlying)
	anthem := enchantment("Anthem", model.Continuously(creatures(), model.Gets(1, 1)))
	wings := enchantment("Wings", model.Continuously(strong, model.Has(model.KeywordFlying)))
	wind := enchantment("Wind", model.Continuously(flyers, model.Gets(2, 0)))
	g := mustStartMain(t, anthem, wings, wind)
	engine.PutOntoBattlefield(g, 0, "Anthem")
	engine.PutOntoBattlefield(g, 0, "Wind")
	engine.PutOntoBattlefield(g, 0, "Wings")
	bears, giant := engine.PutOntoBattlefield(g, 0, "Grizzly Bears"), engine.PutOntoBattlefield(g, 0, "Hill Giant")

	wantKeyword(t, g, bears, engine.KeywordFlying, false) // 3 power once layer 7 has applied, 2 in layer 6
	wantPT(t, g, bears, 3, 3)
	wantKeyword(t, g, giant, engine.KeywordFlying, true)
	wantPT(t, g, giant, 6, 4)
}

// TestRule613_1_WhatAKeptViewReadsDuringLayersCantRecurse checks that a Where that reads the game through a view it kept, which isn't the one it is given, reads what the layers applied so far leave.
func TestRule613_1_WhatAKeptViewReadsDuringLayersCantRecurse(t *testing.T) {
	t.Parallel()

	var kept model.View
	f := creatures()
	f.Where = func(v model.View, o model.Object) bool {
		if kept == nil {
			kept = v
		}
		return kept.Object(o.ID).Power() == 2 && len(kept.Permanents(creatures())) == 1
	}
	g := mustStartMain(t, enchantment("Anthem", model.Continuously(f, model.Gets(1, 1))))
	engine.PutOntoBattlefield(g, 0, "Anthem")
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")

	wantPT(t, g, bears, 3, 3)
	engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	wantPT(t, g, bears, 2, 2)
}

// TestRule702_1_KeywordGivenIsReadByCombatAndTriggers checks 702.1d, 613.1f on Necrogen Rotpriest: the trigger's filter "with toxic" reads the keyword printed and given;
// the deathtouch its activated ability gives a creature destroys what it deals damage to.
func TestRule702_1_KeywordGivenIsReadByCombatAndTriggers(t *testing.T) {
	t.Parallel()

	venom := enchantment("Venom", model.Continuously(model.ObjectFilter{Subtypes: model.ListOf("Bear")}, model.Has(model.Toxic(2))))
	g := mustStartMain(t, venom)
	rotpriest, bears, elf := engine.PutOntoBattlefield(g, 0, "Necrogen Rotpriest"), engine.PutOntoBattlefield(g, 0, "Grizzly Bears"), engine.PutOntoBattlefield(g, 0, "Llanowar Elves")
	engine.PutOntoBattlefield(g, 0, "Venom")
	for _, c := range []engine.Color{engine.ColorBlack, engine.ColorGreen, engine.ColorColorless} {
		engine.AddMana(g, 0, c)
	}
	if err := g.ActivateAbility(0, rotpriest, 2, engine.CastChoices{Targets: []engine.Target{engine.TargetObject(elf)}}); !errors.Is(err, engine.ErrIllegalTarget) {
		t.Errorf("ActivateAbility targeting a creature without toxic error = %v, want %v", err, engine.ErrIllegalTarget)
	}
	if err := g.ActivateAbility(0, rotpriest, 2, engine.CastChoices{Targets: []engine.Target{engine.TargetObject(bears)}}); err != nil {
		t.Fatalf("ActivateAbility(0, Necrogen Rotpriest, 2) returned unexpected error: %v", err)
	}
	passAll(g)
	wantKeyword(t, g, bears, engine.KeywordDeathtouch, true)

	mustAttackUnblocked(t, g, engine.Attack{Attacker: bears, Defender: 1}, engine.Attack{Attacker: elf, Defender: 1})
	mustDealCombatDamage(t, g)
	passAll(g)

	if got := g.PoisonCounters(1); got != 3 {
		t.Errorf("PoisonCounters(1) = %d, want 3: toxic 2, and one from the ability, which Llanowar Elves doesn't trigger", got)
	}
}

// TestRule613_4c_VishgrazCountsPoisonAndItsTokensCantBlock checks Vishgraz, the Doomhive: 613.4c, its +1/+1 for each poison counter its controller's opponents have, as they get them;
// 111.3, 113.3d, the abilities of its tokens, among them "This creature can't block" (613.11), which Humility has them lose; and 704.5d, the end of a token off the battlefield.
func TestRule613_4c_VishgrazCountsPoisonAndItsTokensCantBlock(t *testing.T) {
	t.Parallel()

	g := mustStartMain(t)
	mustCastWith(t, g, 0, "Vishgraz, the Doomhive", engine.CastChoices{}, engine.ColorWhite, engine.ColorBlack, engine.ColorGreen, engine.ColorColorless, engine.ColorColorless)
	passAll(g)
	passAll(g)
	mites := g.Permanents(0)[1:]
	if len(mites) != 3 {
		t.Fatalf("permanents = %q, want Vishgraz and three Mites", permanentNames(g, 0))
	}
	vishgraz := g.Permanents(0)[0]
	engine.GivePoisonCounters(g, 0, 4)
	wantPT(t, g, vishgraz, 3, 3)
	engine.GivePoisonCounters(g, 1, 2)
	wantPT(t, g, vishgraz, 5, 5)
	if engine.CanBlock(g, mites[0]) {
		t.Error("a Mite can block")
	}
	engine.ExilePermanent(g, mites[0])
	passAll(g)
	if len(g.Exile()) != 0 {
		t.Errorf("Exile() = %q, want no token", names(g, g.Exile()))
	}

	engine.PutOntoBattlefield(g, 1, "Humility")
	wantPT(t, g, vishgraz, 1, 1)
	if !engine.CanBlock(g, mites[1]) {
		t.Error("a Mite without abilities can't block")
	}
}

// TestChromaticLanternGivesLandsAManaAbility checks 613.1f, 605.1a on Chromatic Lantern: a land its controller controls has both its own mana ability and the one given.
func TestChromaticLanternGivesLandsAManaAbility(t *testing.T) {
	t.Parallel()

	g := mustStartMain(t)
	engine.PutOntoBattlefield(g, 0, "Chromatic Lantern")
	first, second := engine.PutOntoBattlefield(g, 0, "Island"), engine.PutOntoBattlefield(g, 0, "Island")
	theirs := engine.PutOntoBattlefield(g, 1, "Island")

	if err := g.TapForMana(0, first, engine.ManaChoice{Ability: 1, Color: engine.ColorRed}); err != nil {
		t.Errorf("TapForMana with the ability given returned unexpected error: %v", err)
	}
	mustTapForMana(t, g, 0, second)
	if red, blue := g.ManaInPool(0, engine.ColorRed), g.ManaInPool(0, engine.ColorBlue); red != 1 || blue != 1 {
		t.Errorf("mana in pool: %d red and %d blue, want 1 and 1", red, blue)
	}
	g.PassPriority()
	if err := g.TapForMana(1, theirs, engine.ManaChoice{Ability: 1, Color: engine.ColorRed}); !errors.Is(err, engine.ErrNoManaAbility) {
		t.Errorf("TapForMana by an opponent error = %v, want %v", err, engine.ErrNoManaAbility)
	}
}

// TestRule205_1a_BecomingAnArtifactLosesTheRest checks 205.1a, 613.1d, 613.1f, 613.7, 611.2a on the effect of Vraska, Betrayal's Sting's -2: target creature becomes a Treasure artifact with
// "{T}, Sacrifice this artifact: Add one mana of any color" and loses all other card types and abilities, for the rest of the game. So a lord's effect ends, and what comes later still applies.
func TestRule205_1a_BecomingAnArtifactLosesTheRest(t *testing.T) {
	t.Parallel()

	betray := sorcery("Betray", affectTarget(model.DurationEndOfGame,
		model.Becomes(model.NewTypeSet(model.CardTypeArtifact), "Treasure"), model.Has(model.ManaAbility{Sacrifice: true}), model.LosesAllAbilities()), aTargetCreature())
	g := mustStartMain(t, betray)
	chieftain, brute := engine.PutOntoBattlefield(g, 0, "Goblin Chieftain"), engine.PutOntoBattlefield(g, 0, "Boggart Brute")
	wantPT(t, g, brute, 4, 3)

	mustResolve(t, g, "Betray", chieftain)
	mustPassUntil(t, g, 3, engine.StepPrecombatMain)

	wantPT(t, g, brute, 3, 2)
	wantKeyword(t, g, chieftain, engine.KeywordHaste, false)
	if err := g.TapForMana(0, chieftain, engine.ManaChoice{Color: engine.ColorBlack}); err != nil {
		t.Errorf("TapForMana(the Treasure) returned unexpected error: %v", err)
	}
	if controls(g, 0, chieftain) {
		t.Error("the Treasure is still on the battlefield")
	}
	if got := g.ManaInPool(0, engine.ColorBlack); got != 1 {
		t.Errorf("ManaInPool(black) = %d, want 1", got)
	}
}

// TestRule613_1f_TriggeredAbilityGivenTriggers checks 613.1f, 603.2, 603.10a: a triggered ability given by a static ability triggers, for its source's controller, also as its source dies,
// even at the same time as what gives it, and not once Humility has had it lost.
func TestRule613_1f_TriggeredAbilityGivenTriggers(t *testing.T) {
	t.Parallel()

	gain := func(ctx model.Ctx) { ctx.GainLife(1, ctx.You()) }
	rites := enchantment("Rites", model.Continuously(creatures(), model.Has(model.Whenever(model.Dies(model.ObjectFilter{This: true}), gain))))
	destroy := func(g *engine.Game, ids ...engine.ObjectID) {
		engine.Simultaneously(g, func() {
			for _, id := range ids {
				engine.PutIntoGraveyard(g, id)
			}
		})
		passAll(g)
		passAll(g)
	}
	t.Run("dies", func(t *testing.T) {
		t.Parallel()

		g := mustStartMain(t, rites)
		engine.PutOntoBattlefield(g, 0, "Rites")
		bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
		destroy(g, bears)
		if got := g.Life(1); got != 41 {
			t.Errorf("Life(1) = %d, want 41", got)
		}
	})
	t.Run("dies_with_what_gives_it", func(t *testing.T) {
		t.Parallel()

		g := mustStartMain(t, rites)
		source := engine.PutOntoBattlefield(g, 0, "Rites")
		bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
		destroy(g, source, bears)
		if got := g.Life(1); got != 41 {
			t.Errorf("Life(1) = %d, want 41", got)
		}
	})
	t.Run("lost", func(t *testing.T) {
		t.Parallel()

		g := mustStartMain(t, rites)
		engine.PutOntoBattlefield(g, 0, "Rites")
		bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
		engine.PutOntoBattlefield(g, 1, "Humility")
		destroy(g, bears)
		if got := g.Life(1); got != 40 {
			t.Errorf("Life(1) = %d, want 40", got)
		}
	})
}

// TestRule608_2h_WhatDiesWithALordDiesAsItMadeIt checks 608.2h: the last known information of a creature that leaves the battlefield at the same time as a lord has the lord's effect,
// whichever is moved first.
func TestRule608_2h_WhatDiesWithALordDiesAsItMadeIt(t *testing.T) {
	t.Parallel()

	g := mustStartMain(t)
	chieftain, brute := engine.PutOntoBattlefield(g, 0, "Goblin Chieftain"), engine.PutOntoBattlefield(g, 0, "Boggart Brute")
	engine.Simultaneously(g, func() {
		engine.PutIntoGraveyard(g, chieftain)
		engine.PutIntoGraveyard(g, brute)
	})

	wantPT(t, g, brute, 4, 3)
}

// TestRule613_7a_StaticAbilityGivenApplies checks 613.6, 613.7a: a static ability an effect gives in layer 6 applies in layer 7, for the controller of the object it is given to.
func TestRule613_7a_StaticAbilityGivenApplies(t *testing.T) {
	t.Parallel()

	others := creatures()
	others.Another, others.Controller = true, model.ControllerYou
	lead := sorcery("Lead", affectTarget(model.DurationEndOfTurn, model.Has(model.Continuously(others, model.Gets(1, 1)))), aTargetCreature())
	g := mustStartMain(t, lead)
	leader, follower := engine.PutOntoBattlefield(g, 1, "Grizzly Bears"), engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	mine := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	mustResolve(t, g, "Lead", leader)

	wantPT(t, g, leader, 2, 2)
	wantPT(t, g, follower, 3, 3)
	wantPT(t, g, mine, 2, 2)
	engine.PutOntoBattlefield(g, 0, "Humility")
	wantPT(t, g, follower, 1, 1)
}

// TestRule613_5_ChangesAreInstantaneous checks 613.5, 611.3a: a static ability that counts something, read before and after each thing it can read changes, is as it is now.
func TestRule613_5_ChangesAreInstantaneous(t *testing.T) {
	t.Parallel()

	you := func(v model.View) model.PlayerID { return v.You() }
	life := func(v model.View, _ model.ObjectID) int { return v.Life(you(v)) }
	poison := func(v model.View, _ model.ObjectID) int { return v.PoisonCounters(you(v)) }
	opponents := func(v model.View, _ model.ObjectID) int { return len(v.Opponents()) }
	hand := func(v model.View, _ model.ObjectID) int { return len(v.Hand(you(v), model.ObjectFilter{})) }
	creatureCount := func(v model.View, _ model.ObjectID) int { return len(v.Permanents(creatures())) }
	power := func(v model.View, _ model.ObjectID) int {
		total := 0
		for _, id := range v.Permanents(model.ObjectFilter{Subtypes: model.ListOf("Bear")}) {
			total += v.Object(id).Power()
		}
		return total
	}
	tests := map[string]struct {
		count  func(model.View, model.ObjectID) int
		change func(g *engine.Game, bears engine.ObjectID)
		want   int // the change
	}{
		"life_gained":         {life, func(g *engine.Game, _ engine.ObjectID) { engine.SetLife(g, 0, 45) }, 5},
		"life_lost":           {life, func(g *engine.Game, _ engine.ObjectID) { engine.SetLife(g, 0, 38) }, -2},
		"poison":              {poison, func(g *engine.Game, _ engine.ObjectID) { engine.GivePoisonCounters(g, 0, 3) }, 3},
		"opponent_left":       {opponents, func(g *engine.Game, _ engine.ObjectID) { engine.Leave(g, 1) }, -1},
		"card_in_hand":        {hand, func(g *engine.Game, _ engine.ObjectID) { engine.PutInHand(g, 0, "Island") }, 1},
		"creature_entered":    {creatureCount, func(g *engine.Game, _ engine.ObjectID) { engine.PutOntoBattlefield(g, 1, "Hill Giant") }, 1},
		"creature_left":       {creatureCount, func(g *engine.Game, id engine.ObjectID) { engine.ExilePermanent(g, id) }, -1},
		"player_takes_theirs": {creatureCount, func(g *engine.Game, _ engine.ObjectID) { engine.Leave(g, 2) }, -1},
		"counter": {power, func(g *engine.Game, id engine.ObjectID) {
			engine.PutCounters(g, id, engine.CounterKindPlusOnePlusOne, 2)
		}, 2},
		"effect": {power, func(g *engine.Game, id engine.ObjectID) {
			engine.Affect(g, id, model.DurationEndOfTurn, model.HasBasePT(6, 6))
		}, 4},
		"effect_ended": {power, func(g *engine.Game, _ engine.ObjectID) { engine.EndOfTurn(g) }, -3},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			// Base power and toughness 0/0, and a toughness no count changes: what is counted is the power.
			counter := testCreature("Counter", model.Continuously(model.ObjectFilter{This: true}, model.GetsForEach(1, 0, tc.count)))
			cfg := engine.Config{Players: make([]engine.PlayerConfig, 4), Catalog: mustCatalog(t, counter)}
			g := mustNewGameFrom(t, cfg)
			id, bears := engine.PutOntoBattlefield(g, 0, "Counter"), engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
			engine.PutOntoBattlefield(g, 2, "Hill Giant")
			engine.Affect(g, bears, model.DurationEndOfTurn, model.Gets(3, 0))
			before := g.Power(id)

			tc.change(g, bears)

			if got := g.Power(id) - before; got != tc.want {
				t.Errorf("power changed by %d, want %d", got, tc.want)
			}
		})
	}
}

// TestRule205_1_TypesSetOrAdded checks 205.1a-b, 613.1d: "becomes" replaces the card types and the subtypes, and "in addition" keeps them.
func TestRule205_1_TypesSetOrAdded(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		change               model.Change
		creature, goblinLord int // the number of creatures, and the power the Chieftain leaves Boggart Brute with
	}{
		"set":   {model.Becomes(model.NewTypeSet(model.CardTypeArtifact), "Treasure"), 1, 3},
		"added": {model.IsAlso(model.NewTypeSet(model.CardTypeArtifact), "Treasure"), 2, 4},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustStartMain(t)
			engine.PutOntoBattlefield(g, 0, "Goblin Chieftain")
			brute := engine.PutOntoBattlefield(g, 0, "Boggart Brute")
			wantPT(t, g, brute, 4, 3)
			engine.Affect(g, brute, model.DurationEndOfTurn, tc.change)

			if got := engine.CountMatching(g, 0, creatures()); got != tc.creature {
				t.Errorf("creatures = %d, want %d", got, tc.creature)
			}
			if got := engine.CountMatching(g, 0, model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeArtifact), Subtypes: model.ListOf("Treasure")}); got != 1 {
				t.Errorf("Treasure artifacts = %d, want 1", got)
			}
			if got := g.Power(brute); got != tc.goblinLord {
				t.Errorf("Power(Boggart Brute) = %d, want %d", got, tc.goblinLord)
			}
		})
	}
}

// TestRule613_8a_DependencyOnWhatEachPartReads checks 613.8a: an effect with an earlier timestamp waits for another if what it applies to, by a keyword, a card type or a function,
// or what it counts, is changed by the other in the same layer; an effect that only reads what the other doesn't change applies first.
func TestRule613_8a_DependencyOnWhatEachPartReads(t *testing.T) {
	t.Parallel()

	creature := model.NewTypeSet(model.CardTypeCreature)
	flyers, strong := creatures(), creatures()
	flyers.Keywords = model.NewKeywordSet(model.KeywordFlying)
	flying := creatures()
	flying.Where = func(_ model.View, o model.Object) bool { return o.Abilities().Has(model.KeywordFlying) }
	strong.Where = func(_ model.View, o model.Object) bool { return o.Power() >= 4 }
	total := func(v model.View, _ model.ObjectID) int {
		n := 0
		for _, id := range v.Permanents(model.ObjectFilter{Subtypes: model.ListOf("Bear")}) {
			n += v.Object(id).Power()
		}
		return n
	}
	wings := model.Continuously(creatures(), model.Has(model.KeywordFlying))
	tests := map[string]struct {
		first, second model.StaticAbility
		power         int
	}{
		"keyword":              {model.Continuously(flyers, model.Has(model.KeywordTrample), model.Gets(1, 0)), wings, 3},
		"function":             {model.Continuously(flying, model.Has(model.KeywordTrample), model.Gets(1, 0)), wings, 3},
		"power_in_7c":          {model.Continuously(strong, model.Gets(10, 0)), model.Continuously(creatures(), model.Gets(2, 0)), 14},
		"count":                {model.Continuously(creatures(), model.GetsForEach(1, 0, total)), model.Continuously(model.ObjectFilter{Subtypes: model.ListOf("Bear")}, model.Gets(2, 0)), 8},
		"card_type":            {model.Continuously(noncreatureArtifacts(), model.IsAlso(creature), model.HasBasePT(5, 5)), model.Continuously(artifacts(), model.IsAlso(creature)), 2},
		"nothing_of_the_other": {model.Continuously(flyers, model.Gets(1, 0)), model.Continuously(creatures(), model.Gets(1, 0)), 3},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustStartMain(t, enchantment("First", tc.first), enchantment("Second", tc.second))
			engine.PutOntoBattlefield(g, 0, "First")
			engine.PutOntoBattlefield(g, 0, "Second")
			bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")

			if got := g.Power(bears); got != tc.power {
				t.Errorf("Power(Grizzly Bears) = %d, want %d", got, tc.power)
			}
			if name == "card_type" {
				ring := engine.PutOntoBattlefield(g, 0, "Sol Ring")
				wantPT(t, g, ring, 0, 0) // a creature already, by the effect it waits for
			}
		})
	}
}

// TestRule613_7a_TimestampOfAStaticAbilityGiven checks 613.7a: the effect of a static ability an effect gave has the later timestamp of the two, be it that of the effect or of the object.
func TestRule613_7a_TimestampOfAStaticAbilityGiven(t *testing.T) {
	t.Parallel()

	setting := func(n int) model.StaticAbility { return model.Continuously(creatures(), model.HasBasePT(n, n)) }
	g := mustStartMain(t, enchantment("Two", setting(2)), enchantment("Three", setting(3)),
		enchantment("Granter", model.Continuously(model.ObjectFilter{Subtypes: model.ListOf("Bear")}, model.Has(setting(5)))))
	engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	giant := engine.PutOntoBattlefield(g, 0, "Hill Giant")
	engine.PutOntoBattlefield(g, 0, "Two")
	engine.PutOntoBattlefield(g, 0, "Granter")
	wantPT(t, g, giant, 5, 5) // the giving is later than Two

	engine.PutOntoBattlefield(g, 0, "Three")
	wantPT(t, g, giant, 3, 3)
	engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	wantPT(t, g, giant, 5, 5) // given to a Bear that is later than Three
}

// TestRule613_1f_TriggeredAbilityAResolutionGivesTriggers checks 613.1f, 603.2: a triggered ability a resolution gives triggers on an event its source takes no part in, directly or through
// a static ability given.
func TestRule613_1f_TriggeredAbilityAResolutionGivesTriggers(t *testing.T) {
	t.Parallel()

	upkeep := model.Whenever(model.BeginningOfYour(model.StepUpkeep), func(ctx model.Ctx) { ctx.GainLife(1, ctx.You()) })
	for name, given := range map[string]model.Ability{
		"directly":         upkeep,
		"through_a_static": model.Continuously(model.ObjectFilter{This: true}, model.Has(upkeep)),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustStartMain(t)
			giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
			engine.Affect(g, giant, model.DurationEndOfGame, model.Has(given))
			mustPassUntil(t, g, 2, engine.StepUpkeep)
			passAll(g)

			if got := g.Life(1); got != 41 {
				t.Errorf("Life(1) = %d, want 41", got)
			}
		})
	}
}

// TestRule608_2h_LastKnownInformationIsOfItsOwnBatch checks 608.2h: what leaves in a batch of events is known as it was before that batch, not an earlier one.
func TestRule608_2h_LastKnownInformationIsOfItsOwnBatch(t *testing.T) {
	t.Parallel()

	g := mustStartMain(t)
	chieftain, brute, giant := engine.PutOntoBattlefield(g, 0, "Goblin Chieftain"), engine.PutOntoBattlefield(g, 0, "Boggart Brute"), engine.PutOntoBattlefield(g, 0, "Hill Giant")
	engine.Simultaneously(g, func() { engine.PutIntoGraveyard(g, chieftain) })
	engine.PutCounters(g, giant, engine.CounterKindPlusOnePlusOne, 1)
	engine.Simultaneously(g, func() {
		engine.PutIntoGraveyard(g, brute)
		engine.PutIntoGraveyard(g, giant)
	})

	wantPT(t, g, brute, 3, 2)
	wantPT(t, g, giant, 4, 4)
}

// TestAffectWithWhatIsNoChangeDoesNothing checks that an effect of changes that aren't ones, among them a spell ability given (113.3a), does nothing,
// and that one keeps no hold on the list of objects it was given.
func TestAffectWithWhatIsNoChangeDoesNothing(t *testing.T) {
	t.Parallel()

	for name, change := range map[string]model.Change{
		"nil":           nil,
		"spell_ability": model.Has(model.NewSpellAbility(func(model.Ctx) {})),
		"no_count":      model.GetsForEach(1, 1, nil),
		"no_keyword":    model.Loses(0),
		"no_type":       model.Becomes(0),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustStartMain(t)
			bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
			engine.Affect(g, bears, model.DurationEndOfTurn, model.Gets(1, 1), change)
			wantPT(t, g, bears, 2, 2)
		})
	}

	grow := sorcery("Grow", func(ctx model.Ctx) {
		ids := ctx.Permanents(creatures())
		ctx.Affect(model.DurationEndOfTurn, ids, model.Gets(1, 1))
		ids[0] = 0
	})
	g := mustStartMain(t, grow)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	mustResolve(t, g, "Grow")
	wantPT(t, g, bears, 3, 3)
}

// TestRule613_8a_AbilityEndsOnlyIfItsSourceIsAffected checks 613.8a, 613.1f: a static ability stays if what removes abilities applies to others, or doesn't apply as what it applies as long as doesn't hold.
func TestRule613_8a_AbilityEndsOnlyIfItsSourceIsAffected(t *testing.T) {
	t.Parallel()

	never := func(model.View) bool { return false }
	g := mustStartMain(t, enchantment("Idle", model.Continuously(creatures(), model.LosesAllAbilities()).AsLongAs(never)))
	engine.PutOntoBattlefield(g, 0, "Goblin Chieftain")
	brute := engine.PutOntoBattlefield(g, 0, "Boggart Brute")
	engine.PutOntoBattlefield(g, 0, "Idle")
	wantPT(t, g, brute, 4, 3)

	engine.Affect(g, brute, model.DurationEndOfTurn, model.LosesAllAbilities(), model.Has(model.KeywordFlying))

	wantPT(t, g, brute, 4, 3)
	wantKeyword(t, g, brute, engine.KeywordMenace, false)
	wantKeyword(t, g, brute, engine.KeywordFlying, true)
}

// TestRule611_3a_ThisFulfillsTheRestOfTheFilter checks 611.3a: "this" affects its source only if it is what the rest of the filter says.
func TestRule611_3a_ThisFulfillsTheRestOfTheFilter(t *testing.T) {
	t.Parallel()

	flyer := model.ObjectFilter{This: true, Keywords: model.NewKeywordSet(model.KeywordFlying)}
	g := mustStartMain(t, testCreature("Glider", model.Continuously(flyer, model.Gets(2, 2))))
	glider := engine.PutOntoBattlefield(g, 0, "Glider")
	wantPT(t, g, glider, 1, 1)

	engine.Affect(g, glider, model.DurationEndOfTurn, model.Has(model.KeywordFlying))
	wantPT(t, g, glider, 3, 3)
}

// TestRule113_6b_StaticAbilityGivenThatFunctionsElsewhereDoesNothing checks 113.6b: a static ability given to a permanent that functions in a graveyard only does nothing on the battlefield.
func TestRule113_6b_StaticAbilityGivenThatFunctionsElsewhereDoesNothing(t *testing.T) {
	t.Parallel()

	g := mustStartMain(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.Affect(g, bears, model.DurationEndOfTurn, model.Has(model.Continuously(creatures(), model.Gets(1, 1)).FunctioningIn(model.ZoneGraveyard)))
	wantPT(t, g, bears, 2, 2)
}

// TestRule611_2c_EffectThatModifiesNoCharacteristicAffectsWhatComesLater checks 611.2c, 611.2a on "creatures can't block this turn": it also affects a creature that enters later that turn,
// whatever creature "you" control if it says so, or given creatures only; and no restriction of it outlasts its duration.
func TestRule611_2c_EffectThatModifiesNoCharacteristicAffectsWhatComesLater(t *testing.T) {
	t.Parallel()

	falter := sorcery("Falter", func(ctx model.Ctx) { ctx.Restrict(model.DurationEndOfTurn, creatures(), model.RestrictionCantBlock) })
	opponents := creatures()
	opponents.Controller = model.ControllerOpponent
	fear := sorcery("Fear", func(ctx model.Ctx) { ctx.Restrict(model.DurationEndOfTurn, opponents, model.RestrictionCantBlock) })
	pin := sorcery("Pin", func(ctx model.Ctx) {
		ctx.Restrict(model.DurationEndOfTurn, model.These(ctx.Target(0).Object), model.RestrictionCantBlock)
	}, aTargetCreature())
	tests := map[string]struct {
		targets             bool
		early, later, yours bool // whether an opponent's creature there as it resolves, one that enters later and a creature of the caster's can block
	}{
		"Falter": {},
		"Fear":   {yours: true},
		"Pin":    {targets: true, later: true, yours: true},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustStartMain(t, falter, fear, pin)
			early, yours := engine.PutOntoBattlefield(g, 1, "Grizzly Bears"), engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
			if tc.targets {
				mustResolve(t, g, name, early)
			} else {
				mustResolve(t, g, name)
			}
			later := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")

			for id, want := range map[engine.ObjectID]bool{early: tc.early, later: tc.later, yours: tc.yours} {
				if got := engine.CanBlock(g, id); got != want {
					t.Errorf("CanBlock(%d) = %t, want %t", id, got, want)
				}
			}
			engine.EndOfTurn(g)
			if !engine.CanBlock(g, early) {
				t.Error("CanBlock() = false once the turn has ended, want true")
			}
		})
	}
	t.Run("for_the_game", func(t *testing.T) {
		t.Parallel()

		g := mustStartMain(t, sorcery("Pacify", func(ctx model.Ctx) { ctx.Restrict(model.DurationEndOfGame, creatures(), model.RestrictionCantBlock) }))
		bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
		mustResolve(t, g, "Pacify")
		engine.EndOfTurn(g)
		if engine.CanBlock(g, bears) {
			t.Error("CanBlock() = true once the turn has ended, want false")
		}
	})
}

// TestRule613_8b_EffectsOfADependencyLoopApplyInTimestampOrder checks 613.8b: the effects of a dependency loop ("creatures with flying have reach and vigilance", "creatures with reach have flying")
// apply in timestamp order, so before an independent one with a later timestamp; and one that depends on an effect of the loop, without being in it, waits for that effect,
// though its timestamp is the earliest.
func TestRule613_8b_EffectsOfADependencyLoopApplyInTimestampOrder(t *testing.T) {
	t.Parallel()

	flyers, reachers := creatures(), creatures()
	flyers.Keywords, reachers.Keywords = model.NewKeywordSet(model.KeywordFlying), model.NewKeywordSet(model.KeywordReach)
	game := func(t *testing.T, names ...string) (g *engine.Game, flyer engine.ObjectID) {
		t.Helper()

		g = mustStartMain(t,
			enchantment("Reach", model.Continuously(flyers, model.Has(model.KeywordReach, model.KeywordVigilance))),
			enchantment("Wings", model.Continuously(reachers, model.Has(model.KeywordFlying))),
			enchantment("Fatigue", model.Continuously(creatures(), model.Loses(model.KeywordVigilance))),
			enchantment("Strength", model.Continuously(reachers, model.Has(model.KeywordTrample))),
			testCreature("Flyer", model.KeywordFlying), testCreature("Reacher", model.KeywordReach))
		flyer = engine.PutOntoBattlefield(g, 0, "Flyer")
		engine.PutOntoBattlefield(g, 0, "Reacher")
		for _, name := range names {
			engine.PutOntoBattlefield(g, 0, name)
		}
		return g, flyer
	}
	t.Run("independent", func(t *testing.T) {
		t.Parallel()

		g, flyer := game(t, "Reach", "Wings", "Fatigue")
		wantKeyword(t, g, flyer, model.KeywordReach, true)
		wantKeyword(t, g, flyer, model.KeywordVigilance, false)
	})
	t.Run("loop_of_three", func(t *testing.T) {
		t.Parallel()

		vigilant := creatures()
		vigilant.Keywords = model.NewKeywordSet(model.KeywordVigilance)
		g := mustStartMain(t,
			enchantment("Reach", model.Continuously(flyers, model.Has(model.KeywordReach, model.KeywordTrample))),
			enchantment("Vigilance", model.Continuously(reachers, model.Has(model.KeywordVigilance))),
			enchantment("Wings", model.Continuously(vigilant, model.Has(model.KeywordFlying))),
			enchantment("Fatigue", model.Continuously(creatures(), model.Loses(model.KeywordTrample))),
			testCreature("Flyer", model.KeywordFlying), testCreature("Reacher", model.KeywordReach), testCreature("Vigilant", model.KeywordVigilance))
		flyer := engine.PutOntoBattlefield(g, 0, "Flyer")
		for _, name := range []string{"Reacher", "Vigilant", "Reach", "Vigilance", "Wings", "Fatigue"} {
			engine.PutOntoBattlefield(g, 0, name)
		}
		wantKeyword(t, g, flyer, model.KeywordReach, true)
		wantKeyword(t, g, flyer, model.KeywordTrample, false)
	})
	t.Run("depends_on_the_loop", func(t *testing.T) {
		t.Parallel()

		g, flyer := game(t, "Strength", "Reach", "Wings")
		wantKeyword(t, g, flyer, model.KeywordTrample, true)
	})
	t.Run("each_removes_the_ability_of_the_other", func(t *testing.T) {
		t.Parallel()

		enchantments := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeEnchantment), Another: true}
		opalescence := enchantment("Opalescence", model.Continuously(enchantments, model.IsAlso(model.NewTypeSet(model.CardTypeCreature)), model.HasBasePT(4, 4)))
		g := mustStartMain(t, opalescence)
		first := engine.PutOntoBattlefield(g, 0, "Humility")
		engine.PutOntoBattlefield(g, 0, "Opalescence")
		second, bears := engine.PutOntoBattlefield(g, 0, "Humility"), engine.PutOntoBattlefield(g, 0, "Grizzly Bears")

		wantPT(t, g, first, 4, 4) // in 7b after the first one's 1/1, whose timestamp is earlier
		wantPT(t, g, second, 4, 4)
		wantPT(t, g, bears, 1, 1)
	})
}

// TestRule707_2_ACopyHasTheCopiableValuesOnly checks 707.2, 613.2c, 111.3 on "create a token that's a copy of target creature": it has what is printed, abilities among them, or what defines a token,
// and neither the counters on the creature nor what other effects make of it, such as its power, its types and the abilities it lost or was given.
func TestRule707_2_ACopyHasTheCopiableValuesOnly(t *testing.T) {
	t.Parallel()

	double := sorcery("Double", func(ctx model.Ctx) { ctx.CreateTokens(1, ctx.CopiableValues(ctx.Target(0).Object)) }, aTargetCreature())
	lord := model.Continuously(model.ObjectFilter{Subtypes: model.ListOf("Elf")}, model.Gets(1, 1))
	gain := model.Whenever(model.Enters(model.ObjectFilter{This: true}), func(ctx model.Ctx) { ctx.GainLife(1, ctx.You()) })
	g := mustStartMain(t, double, testCreature("Original", model.KeywordMenace, gain, lord))
	elf := engine.PutOntoBattlefield(g, 0, "Llanowar Elves")
	original := engine.PutOntoBattlefield(g, 0, "Original")
	engine.PutCounters(g, original, engine.CounterKindPlusOnePlusOne, 1)
	engine.Affect(g, original, model.DurationEndOfTurn, model.LosesAllAbilities(), model.Has(model.KeywordFlying), model.Gets(2, 2), model.IsAlso(0, "Goblin"))
	wantPT(t, g, elf, 1, 1)

	for n, of := 1, original; n <= 2; n++ { // then a copy of the copy
		mustResolve(t, g, "Double", of)
		passAll(g)
		if len(g.Permanents(0)) != 2+n {
			t.Fatalf("permanents = %q, want %d copies of Original", permanentNames(g, 0), n)
		}
		of = g.Permanents(0)[1+n]

		wantPT(t, g, of, 1, 1)
		wantKeyword(t, g, of, engine.KeywordMenace, true)
		wantKeyword(t, g, of, engine.KeywordFlying, false)
		wantPT(t, g, elf, 1+n, 1+n)
		if got := g.Life(0); got != 40+n {
			t.Errorf("Life(0) = %d, want %d", got, 40+n)
		}
	}
	if got := engine.CountMatching(g, 0, model.ObjectFilter{Subtypes: model.ListOf("Goblin")}); got != 1 {
		t.Errorf("Goblins = %d, want 1", got)
	}
	wantPT(t, g, original, 1+1+2, 1+1+2)
}

// TestRule707_2_WhatIsNoCardHasNoCopiableValues checks that an ability on the stack (113.1c) and what isn't an object have no copiable values, of which no token is created.
func TestRule707_2_WhatIsNoCardHasNoCopiableValues(t *testing.T) {
	t.Parallel()

	copyOf := func(id func(model.Ctx) model.ObjectID) func(model.Ctx) {
		return func(ctx model.Ctx) { ctx.CreateTokens(1, ctx.CopiableValues(id(ctx))) }
	}
	var ability engine.ObjectID
	g := mustStartMain(t,
		sorcery("Nothing", copyOf(func(model.Ctx) model.ObjectID { return 0 })),
		testCreature("Trigger", model.Whenever(model.Enters(model.ObjectFilter{This: true}), func(model.Ctx) {})),
		sorcery("Ability", copyOf(func(model.Ctx) model.ObjectID { return ability })))
	mustResolve(t, g, "Nothing")
	mustCastWith(t, g, 0, "Trigger", engine.CastChoices{})
	passAll(g)
	ability = g.Stack()[0]
	passAll(g)
	mustResolve(t, g, "Ability")

	if got := len(g.Permanents(0)); got != 1 {
		t.Errorf("permanents = %q, want Trigger only", permanentNames(g, 0))
	}
}
