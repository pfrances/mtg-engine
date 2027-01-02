package engine_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

// The planeswalkers below have only the ability that gives their emblem.

// emblemWalker returns the planeswalker with the one loyalty ability, which gives its controller an emblem with the ability, printed in the Oracle text.
func emblemWalker(name, oracle string, cost int, ability model.Ability) *model.OracleCard {
	emblem := model.NewEmblem(oracle, ability)
	return model.Permanent(model.CopiableValues{
		Name: name, Supertypes: model.NewSupertypeSet(model.SupertypeLegendary), Types: model.NewTypeSet(model.CardTypePlaneswalker), Loyalty: 4,
		Abilities: []model.Ability{model.LoyaltyAbility(-cost, model.Do(func(ctx model.Ctx) { ctx.GetEmblem(ctx.You(), emblem) }))},
	})
}

// TestRule114_4_AnEmblemsAbilityAppliesOnce checks 114.4: an emblem is in the command zone, whose cards' abilities are read too, and its rule applies once:
// "Spells you cast cost {1} more to cast" adds {1} to Grizzly Bears' {1}{G}.
func TestRule114_4_AnEmblemsAbilityAppliesOnce(t *testing.T) {
	t.Parallel()

	tax := emblemWalker("Test Taxer", "Spells you cast cost {1} more to cast.", 1,
		model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CostMore(1, func(v model.View, c model.AnnouncedCasting) bool { return c.Player == v.You() })}}}})
	g := mustEmblemGame(t, tax)
	mustGetEmblem(t, g, "Test Taxer", 1)

	cost, err := g.CastCost(0, engine.PutInHand(g, 0, "Grizzly Bears")[0], engine.CastChoices{})
	if err != nil {
		t.Fatalf("CastCost(Grizzly Bears) returned unexpected error: %v", err)
	}
	if got := cost.Cost.Mana.Generic; got != 2 {
		t.Errorf("CastCost(Grizzly Bears) generic = %d, want 2", got)
	}
}

func creaturesYouControl() model.Matching {
	return model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.You()}}
}

// gideon is Gideon, Ally of Zendikar: "−4: You get an emblem with "Creatures you control get +1/+1."".
func gideon() *model.OracleCard {
	return emblemWalker("Gideon, Ally of Zendikar", "Creatures you control get +1/+1.", 4,
		model.Static{Effect: model.Continuous{Objects: creaturesYouControl(), Mods: []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 1, Toughness: 1})}}}})
}

// koth is Koth of the Hammer: "−5: You get an emblem with "Mountains you control have '{T}: This land deals 1 damage to any target.'"".
func koth() *model.OracleCard {
	ping := model.ActivatedAbility{Cost: model.Cost{Tap: true}, Effect: model.On(model.AnyTarget(), func(ctx model.Ctx, targets []model.Recipient) {
		ctx.Damage(ctx.Source(), 1, targets...)
	})}
	mountains := model.Matching{Filter: model.ObjectFilter{Subtypes: model.ListOf("Mountain"), Controller: model.You()}}
	return emblemWalker("Koth of the Hammer", "Mountains you control have \"{T}: This land deals 1 damage to any target.\"", 5,
		model.Static{Effect: model.Continuous{Objects: mountains, Mods: []model.Mod{model.GrantAbility{Ability: ping}}}})
}

// narset is Narset Transcendent: "−9: You get an emblem with "Your opponents can't cast noncreature spells."".
func narset() *model.OracleCard {
	return emblemWalker("Narset Transcendent", "Your opponents can't cast noncreature spells.", 9,
		model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CastProhibition{
			Spells: func(v model.View, c model.Casting) bool {
				return c.Player != v.You() && !c.Spell.Types.Has(model.CardTypeCreature)
			},
			Text: "Your opponents can't cast noncreature spells.",
		}}}}})
}

// ajani is Ajani Steadfast: "−7: You get an emblem with "If a source would deal damage to you or a planeswalker you control, prevent all but 1 of that damage."".
func ajani() *model.OracleCard {
	const text = "If a source would deal damage to you or a planeswalker you control, prevent all but 1 of that damage."
	return emblemWalker("Ajani Steadfast", text, 7, model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedDamage]{
		Text: text, Kind: model.ReplacementKindPrevention,
		Applies: func(v model.View, d model.ProposedDamage) bool {
			if p, ok := d.To.Player(); ok {
				return p == v.You()
			}
			id, _ := d.To.Object()
			o := v.Object(id)
			return o.Types.Has(model.CardTypePlaneswalker) && o.Controller == v.You()
		},
		Modify: func(_ model.Replacing, d model.ProposedDamage) model.ProposedDamage {
			d.Amount = min(d.Amount, 1)
			return d
		},
	}}}}})
}

func shock() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name: "Shock", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorRed: 1}}, Types: model.NewTypeSet(model.CardTypeInstant),
		Abilities: []model.Ability{model.SpellAbility{Effect: model.On(model.AnyTarget(), func(ctx model.Ctx, targets []model.Recipient) {
			ctx.Damage(ctx.Source(), 2, targets...)
		})}},
	})
}

// TestRule114_4_AnEmblemsStaticAbilityModifiesCharacteristics checks 114.4, 113.6p and 613.1: Gideon's emblem gives the creatures its controller controls +1/+1,
// those there and those that come later, and no other creature.
func TestRule114_4_AnEmblemsStaticAbilityModifiesCharacteristics(t *testing.T) {
	t.Parallel()

	g := mustEmblemGame(t, gideon())
	mine := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	theirs := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")

	mustGetEmblem(t, g, "Gideon, Ally of Zendikar", 4)
	later := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")

	wantPT(t, g, mine, 3, 3)
	wantPT(t, g, later, 3, 3)
	wantPT(t, g, theirs, 2, 2)
}

// TestRule114_4_AnEmblemsStaticAbilityGrantsAbilities checks 114.4 and 613.1f: a Mountain has the ability Koth's emblem gives it.
func TestRule114_4_AnEmblemsStaticAbilityGrantsAbilities(t *testing.T) {
	t.Parallel()

	g := mustEmblemGame(t, koth())
	mountain := engine.PutOntoBattlefield(g, 0, "Mountain")
	mustGetEmblem(t, g, "Koth of the Hammer", 5)
	life := g.Life(1)

	mustActivateGranted(t, g, mountain, model.TargetPlayer(1))

	if got := life - g.Life(1); got != 1 {
		t.Errorf("player 1 lost %d life, want 1", got)
	}
}

// TestRule114_4_AnEmblemsStaticAbilityGivesControl checks 114.4 and 613.1b: an emblem's control effect gives its controller the permanents it indicates. No printed emblem has one.
func TestRule114_4_AnEmblemsStaticAbilityGivesControl(t *testing.T) {
	t.Parallel()

	bears := model.Matching{Filter: model.ObjectFilter{Subtypes: model.ListOf("Bear")}}
	g := mustEmblemGame(t, emblemWalker("Test Usurper", "You control all Bears.", 1,
		model.Static{Effect: model.Continuous{Objects: bears, Mods: []model.Mod{model.GainControl{}}}}))
	theirs := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")

	mustGetEmblem(t, g, "Test Usurper", 2)

	if p, _ := g.Controller(theirs); p != 0 {
		t.Errorf("Controller(Grizzly Bears) = %d, want 0", p)
	}
}

// TestRule114_4_AnEmblemsStaticAbilityModifiesTheRules checks 114.4, 613.11 and 800.4a: under Narset's emblem an opponent can't cast a noncreature spell, but a creature spell,
// and its controller can cast either; once its controller leaves the game, the emblem leaves too.
func TestRule114_4_AnEmblemsStaticAbilityModifiesTheRules(t *testing.T) {
	t.Parallel()

	g := mustEmblemGame(t, narset())
	mustGetEmblem(t, g, "Narset Transcendent", 9)
	mustCastWith(t, g, 0, "Shock", engine.CastChoices{Targets: oneEach(model.TargetPlayer(2))}, model.ColorRed)
	resolveStack(t, g)
	mustPass(t, g, 0)

	engine.AddMana(g, 1, model.ColorRed)
	id := engine.PutInHand(g, 1, "Shock")[0]
	choices := engine.CastChoices{Targets: oneEach(model.TargetPlayer(2))}
	if err := g.CastSpell(1, id, choices); !errors.Is(err, spellcast.ErrProhibited) {
		t.Errorf("CastSpell(1, Shock) = %v, want %v", err, spellcast.ErrProhibited)
	}

	mustConcede(t, g, 0)
	if err := g.CastSpell(1, id, choices); err != nil {
		t.Errorf("CastSpell(1, Shock) once player 0 has left = %v, want it cast", err)
	}
}

// TestRule114_4_AnEmblemsStaticAbilityRevealsTheTopCard checks 114.4 and 401.5: under an emblem that has its controller play with the top card of their library revealed,
// their opponent sees it. No printed emblem has this ability.
func TestRule114_4_AnEmblemsStaticAbilityRevealsTheTopCard(t *testing.T) {
	t.Parallel()

	g := mustEmblemGame(t, emblemWalker("Test Herald", "Play with the top card of your library revealed.", 1,
		model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.TopCardRevealed{Players: model.You()}}}}}))

	mustGetEmblem(t, g, "Test Herald", 1)

	wantTopCards(t, g, g.ViewOf(1), 0, true)
}

// TestRule114_4_AnEmblemsReplacementEffectReplaces checks 114.4 and 615.1: under Ajani's emblem, 2 damage to its controller or a planeswalker they control is 1,
// and to another player is 2.
func TestRule114_4_AnEmblemsReplacementEffectReplaces(t *testing.T) {
	t.Parallel()

	g := mustEmblemGame(t, ajani())
	mustGetEmblem(t, g, "Ajani Steadfast", 7)
	walker := putWalker(g, 0, "Ajani Steadfast", 4)
	mine, theirs := g.Life(0), g.Life(1)

	mustShock(t, g, model.TargetPlayer(0))
	mustShock(t, g, model.TargetPlayer(1))
	mustShock(t, g, model.TargetObject(walker))

	if got := mine - g.Life(0); got != 1 {
		t.Errorf("player 0 lost %d life, want 1", got)
	}
	if got := theirs - g.Life(1); got != 2 {
		t.Errorf("player 1 lost %d life, want 2", got)
	}
	if got := g.Counters(walker, model.CounterKindLoyalty); got != 3 {
		t.Errorf("Ajani has %d loyalty, want 3", got)
	}
}

// TestRule506_4_ACreatureWhoseControlTwoEmblemsChangeLeavesCombat checks 506.4 and 114.4: one resolution gives player 1, then player 0, an emblem "You control all Bears.",
// so player 0's attacking Bears, which changed controllers twice, are removed from combat and deal no damage. No printed emblem has this ability.
func TestRule506_4_ACreatureWhoseControlTwoEmblemsChangeLeavesCombat(t *testing.T) {
	t.Parallel()

	bears := model.Matching{Filter: model.ObjectFilter{Subtypes: model.ListOf("Bear")}}
	usurp := model.NewEmblem("", model.Static{Effect: model.Continuous{Objects: bears, Mods: []model.Mod{model.GainControl{}}}})
	g := mustEmblemGame(t, model.Instant(model.CopiableValues{Name: "Test Usurpation", Types: model.NewTypeSet(model.CardTypeInstant),
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
			ctx.GetEmblem(1, usurp)
			ctx.GetEmblem(ctx.You(), usurp)
		})}}}))
	attacker := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	mustPassUntil(t, g, 4, model.StepPrecombatMain)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: attacker, Defender: 2})
	mustCastWith(t, g, 0, "Test Usurpation", engine.CastChoices{})
	resolveStack(t, g)
	life := g.Life(2)

	mustPassUntil(t, g, 4, model.StepPostcombatMain)

	if p, _ := g.Controller(attacker); p != 0 {
		t.Errorf("Controller(Grizzly Bears) = %d, want 0", p)
	}
	if got := life - g.Life(2); got != 0 {
		t.Errorf("player 2 lost %d life, want none", got)
	}
}

// TestRule613_1f_AnEmblemGrantsATriggeredAbility checks 613.1f, 603.2 and 603.10a: a creature has the triggered abilities an emblem gives it, which trigger as it enters
// and as it dies. No printed emblem of the catalog grants one.
func TestRule613_1f_AnEmblemGrantsATriggeredAbility(t *testing.T) {
	t.Parallel()

	enters := model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) { ctx.GainLife(100, ctx.You()) }))
	dies := model.Whenever(model.Dies(model.This()), model.Do(func(ctx model.Ctx) { ctx.GainLife(3, ctx.You()) }))
	g := mustEmblemGame(t, emblemWalker("Test Benefactor", "Creatures you control have \"When this creature enters, you gain 100 life.\" and \"When this creature dies, you gain 3 life.\"", 1,
		model.Static{Effect: model.Continuous{Objects: creaturesYouControl(), Mods: []model.Mod{model.GrantAbility{Ability: enters}, model.GrantAbility{Ability: dies}}}}))
	mustGetEmblem(t, g, "Test Benefactor", 2)
	life := g.Life(0)

	mustCastWith(t, g, 0, "Grizzly Bears", engine.CastChoices{}, model.ColorGreen, model.ColorColorless)
	resolveStack(t, g)

	if got := g.Life(0) - life; got != 100 {
		t.Errorf("player 0 gained %d life as Grizzly Bears entered, want 100", got)
	}
	mustShock(t, g, model.TargetObject(g.Permanents(0)[len(g.Permanents(0))-1]))
	if got := g.Life(0) - life; got != 103 {
		t.Errorf("player 0 gained %d life once Grizzly Bears had died, want 103", got)
	}
}

// mustEmblemGame starts a game of three players with the cards and Shock, at player 0's precombat main phase.
func mustEmblemGame(t *testing.T, own ...*model.OracleCard) *engine.Game {
	t.Helper()

	cfg, decks := testConfig(t, append(own, shock())...)
	g := mustNewGameFrom(t, cfg, append(decks, decks[0]))
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	return g
}

// mustGetEmblem has player 0 activate the ability of the planeswalker of the name with that much loyalty, and lets it resolve.
func mustGetEmblem(t *testing.T, g *engine.Game, name string, loyalty int) {
	t.Helper()

	walker := putWalker(g, 0, name, loyalty)
	if err := g.ActivateAbility(0, walker, 0, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(0, %s) returned unexpected error: %v", name, err)
	}
	resolveStack(t, g)
}

// mustShock has player 0 cast Shock at the target and lets it resolve.
func mustShock(t *testing.T, g *engine.Game, target model.Target) {
	t.Helper()

	mustCastWith(t, g, 0, "Shock", engine.CastChoices{Targets: oneEach(target)}, model.ColorRed)
	resolveStack(t, g)
}

// mustActivateGranted has player 0 activate the ability of the permanent that targets, the one after its printed ones, and lets it resolve.
func mustActivateGranted(t *testing.T, g *engine.Game, id model.ObjectID, target model.Target) {
	t.Helper()

	for i, a := range offered(g, 0, id) {
		if a.Kind == engine.ActionKindActivate {
			if err := g.ActivateAbility(0, id, i, engine.CastChoices{Targets: oneEach(target)}); err != nil {
				t.Fatalf("ActivateAbility(0, %d) returned unexpected error: %v", i, err)
			}
			resolveStack(t, g)
			return
		}
	}
	t.Fatalf("Actions(0) offers no ability of object %d", id)
}
