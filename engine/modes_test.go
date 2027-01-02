package engine_test

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// mustNewMainPhaseWith starts a two-player game with the cards and the chooser, in player 0's first precombat main phase.
func mustNewMainPhaseWith(t *testing.T, chooser engine.Chooser, cards ...*model.OracleCard) *engine.Game {
	t.Helper()

	cfg, decks := testConfig(t, cards...)
	cfg.Chooser = chooser
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	return g
}

// instant returns an instant that costs nothing and has the effect.
func instant(name string, effect model.Effect) *model.OracleCard {
	return model.Instant(model.CopiableValues{Name: name,
		Abilities: []model.Ability{
			model.SpellAbility{Effect: effect},
		},
	})
}

// castError puts the card in player 0's hand and returns why they can't cast it with the choices.
func castError(g *engine.Game, name string, choices engine.CastChoices) error {
	return g.CastSpell(0, engine.PutInHand(g, 0, name)[0], choices)
}

func anyPermanent() model.Targets[model.ObjectID] { return model.TargetPermanent(model.ObjectFilter{}) }

// destroyOrGain returns the effect "choose one — destroy target creature; or you gain 1 life".
func destroyOrGain() model.Effect {
	return model.ChooseOne(
		model.NewMode("Destroy target creature.", model.On(model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}),
			func(ctx model.Ctx, ids []model.ObjectID) { ctx.Destroy(ids...) })),
		model.NewMode("You gain 1 life.", model.Do(func(ctx model.Ctx) { ctx.GainLife(1, ctx.You()) })),
	)
}

// doAndWhenYouDo returns the effect that does what the instructions say, with the effect of its reflexive triggered ability, "when you do".
func doAndWhenYouDo(instructions func(ctx model.Ctx, whenYouDo func(model.Ctx)), effect model.Effect) model.Effect {
	return model.Reflexive(func(whenYouDo func(model.Ctx)) model.Effect {
		return model.Do(func(ctx model.Ctx) { instructions(ctx, whenYouDo) })
	}, "when you do", effect)
}

// TestRule601_2b_ModeIsChosenAsTheSpellIsCast checks 601.2b, 700.2a, 700.2d: the modes of a modal spell are chosen as it is cast, as many as it says, each once,
// and it has the effects of those only.
func TestRule601_2b_ModeIsChosenAsTheSpellIsCast(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		modes []int
		want  error
	}{
		"one": {modes: []int{1}}, "none": {want: engine.ErrIllegalModes}, "two": {modes: []int{0, 1}, want: engine.ErrIllegalModes},
		"not_a_mode": {modes: []int{2}, want: engine.ErrIllegalModes}, "negative": {modes: []int{-1}, want: engine.ErrIllegalModes},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustNewMainPhaseWith(t, nil, instant("Charm", destroyOrGain()))
			bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")

			err := castError(g, "Charm", engine.CastChoices{Modes: test.modes})

			if !errors.Is(err, test.want) {
				t.Fatalf("CastSpell() error = %v, want %v", err, test.want)
			}
			if err != nil {
				return
			}
			if got := g.Modes(g.Stack()[0]); !slices.Equal(got, test.modes) {
				t.Errorf("Modes() = %v, want %v", got, test.modes)
			}
			passAll(t, g)
			if got := g.Life(0); got != 41 || !controls(g, 1, bears) {
				t.Errorf("Life(0) = %d, creature still there %t, want 41, true", got, controls(g, 1, bears))
			}
		})
	}
}

// choosingNoMode is a Chooser that chooses no mode wherever it may.
func choosingNoMode() picker {
	return picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionChooseMode {
			return []int{}
		}
		return nil
	}}
}

// upToOneGain returns the effect "choose up to one — you gain 1 life".
func upToOneGain() model.Effect {
	return model.ChooseUpToOne(model.NewMode("You gain 1 life.", model.Do(func(ctx model.Ctx) { ctx.GainLife(1, ctx.You()) })))
}

// castingFromGraveyard starts a game with "Test Caster", which has its controller cast without paying its mana cost the card returned, a Charm with the effect in player 0's graveyard.
func castingFromGraveyard(t *testing.T, chooser engine.Chooser, effect model.Effect) (g *engine.Game, id model.ObjectID) {
	t.Helper()

	cast := instant("Test Caster", model.Do(func(ctx model.Ctx) { ctx.MayCastWithoutPaying(id, model.AtLeast(0)) }))
	g = newPlayerGame(t, 0, chooser, cast, instant("Charm", effect))
	engine.PutInGraveyard(g, 0, "Charm")
	id = g.Graveyard(0)[0]
	return g, id
}

// TestRule608_2g_ASpellIsCastWithNoModeChosenDuringAResolution checks 601.2b, 608.2g: a "choose up to one" spell is cast with no mode chosen
// while another spell resolves, as with priority, and does nothing.
func TestRule608_2g_ASpellIsCastWithNoModeChosenDuringAResolution(t *testing.T) {
	t.Parallel()

	g, card := castingFromGraveyard(t, choosingNoMode(), upToOneGain())
	mustCastWith(t, g, 0, "Test Caster", engine.CastChoices{})
	passAll(t, g) // the Test Caster resolves

	if got := names(g, g.Stack()); !slices.Equal(got, []string{"Charm"}) || slices.Contains(g.Graveyard(0), card) {
		t.Fatalf("Stack() = %q, want the Charm, out of the graveyard", got)
	}
	if got := g.Modes(g.Stack()[0]); len(got) != 0 {
		t.Errorf("Modes() = %v, want none", got)
	}
	passAll(t, g)
	if got := g.Life(0); got != 40 {
		t.Errorf("Life(0) = %d, want 40", got)
	}
}

// TestRule601_2h_WhatACostNamesIsChosenWithNoModeChosen checks 601.2b, 601.2h, 602.2b: with no mode chosen, the player still chooses what the cost names,
// for a spell cast or an ability activated.
func TestRule601_2h_WhatACostNamesIsChosenWithNoModeChosen(t *testing.T) {
	t.Parallel()

	sacrifice := model.Cost{SacrificeN: model.NamedCost{N: 1, Filter: &model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}}}
	rite := model.Instant(model.CopiableValues{Name: "Rite", AdditionalCost: sacrifice, Abilities: []model.Ability{model.SpellAbility{Effect: upToOneGain()}}})
	altar := model.Permanent(model.CopiableValues{Name: "Altar", Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{model.ActivatedAbility{Cost: sacrifice, Effect: upToOneGain()}},
	})
	for name, kind := range map[string]engine.ActionKind{"a spell": engine.ActionKindCast, "an ability": engine.ActionKindActivate} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var named model.ObjectID
			g := mustNewMainPhaseWith(t, picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
				if c.Purpose.Action == model.ActionSacrifice {
					return indexes(c, named)
				}
				return choosingNoMode().pick(v, c)
			}}, rite, altar)
			kept := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
			named = engine.PutOntoBattlefield(g, 0, "Hill Giant")
			var source model.ObjectID
			if kind == engine.ActionKindCast {
				source = engine.PutInHand(g, 0, "Rite")[0]
			} else {
				source = engine.PutOntoBattlefield(g, 0, "Altar")
			}

			mustPerform(t, g, mustListed(t, g, kind, source))

			if !controls(g, 0, kept) || controls(g, 0, named) {
				t.Errorf("Bears still there %t, Giant still there %t, want true, false", controls(g, 0, kept), controls(g, 0, named))
			}
		})
	}
}

// TestRule700_2a_NoModeThatCanBeChosen checks 700.2a, 601.2b, 601.2e: with no mode that can be chosen, a "choose up to one" spell is cast with none,
// with priority or during a resolution, and a spell that requires some, repeated or not, isn't cast; no one is asked a mode.
func TestRule700_2a_NoModeThatCanBeChosen(t *testing.T) {
	t.Parallel()

	destroy := model.NewMode("Destroy target artifact.", model.On(model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeArtifact)}), func(model.Ctx, []model.ObjectID) {}))
	for name, test := range map[string]struct {
		effect model.Effect
		cast   bool
	}{
		"choose up to one":      {effect: model.ChooseUpToOne(destroy), cast: true},
		"choose one":            {effect: model.ChooseOne(destroy)},
		"choose two, repeating": {effect: model.Choose(2, 2, destroy).MoreThanOnce()},
	} {
		for way, during := range map[string]bool{"with priority": false, "during a resolution": true} {
			t.Run(name+" "+way, func(t *testing.T) {
				t.Parallel()

				rec := &asked{}
				g, _ := castingFromGraveyard(t, rec, test.effect)
				if during {
					mustCastWith(t, g, 0, "Test Caster", engine.CastChoices{})
					passAll(t, g) // the Test Caster resolves
				} else {
					err := g.Perform(0, mustListed(t, g, engine.ActionKindCast, engine.PutInHand(g, 0, "Charm")[0]))
					if test.cast != (err == nil) {
						t.Fatalf("Perform() error = %v, want cast %t", err, test.cast)
					}
				}

				if got := slices.Contains(names(g, g.Stack()), "Charm"); got != test.cast {
					t.Errorf("Charm on the stack = %t, want %t", got, test.cast)
				}
				if slices.ContainsFunc(rec.choices, func(c choices.Choice) bool { return c.Purpose.Action == model.ActionChooseMode }) {
					t.Error("a mode was asked, want none")
				}
			})
		}
	}
}

// TestRule700_2a_NothingIsChosenForASpellWithTooFewModes checks 700.2a, 608.2g: a spell that lets a mode be repeated but has none that can be chosen
// isn't begun during a resolution, so nothing its cost names is asked.
func TestRule700_2a_NothingIsChosenForASpellWithTooFewModes(t *testing.T) {
	t.Parallel()

	var card model.ObjectID
	cast := instant("Test Caster", model.Do(func(ctx model.Ctx) { ctx.MayCastWithoutPaying(card, model.AtLeast(0)) }))
	destroy := model.NewMode("Destroy target artifact.", model.On(model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeArtifact)}), func(model.Ctx, []model.ObjectID) {}))
	rite := model.Instant(model.CopiableValues{Name: "Rite",
		AdditionalCost: model.Cost{SacrificeN: model.NamedCost{N: 1, Filter: &model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}}},
		Abilities:      []model.Ability{model.SpellAbility{Effect: model.Choose(2, 2, destroy).MoreThanOnce()}},
	})
	rec := &asked{}
	g := newPlayerGame(t, 0, rec, cast, rite)
	engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.PutOntoBattlefield(g, 0, "Hill Giant")
	engine.PutInGraveyard(g, 0, "Rite")
	card = g.Graveyard(0)[0]

	mustCastWith(t, g, 0, "Test Caster", engine.CastChoices{})
	passAll(t, g) // the Test Caster resolves

	if slices.ContainsFunc(rec.choices, func(c choices.Choice) bool { return c.Purpose.Action == model.ActionSacrifice }) {
		t.Error("a sacrifice was asked, want none")
	}
	if !slices.Contains(g.Graveyard(0), card) {
		t.Errorf("Graveyard(0) = %q, want the Rite", names(g, g.Graveyard(0)))
	}
}

// TestRule700_2d_ModesChosenMoreThanOnce checks 700.2d: without "You may choose the same mode more than once" a mode is chosen once; with it,
// the spell is as if the mode appeared that many times in sequence, in the order printed, with the same target or others.
func TestRule700_2d_ModesChosenMoreThanOnce(t *testing.T) {
	t.Parallel()

	put := model.NewMode("Put a +1/+1 counter on target permanent.", model.On(anyPermanent(), func(ctx model.Ctx, ids []model.ObjectID) {
		ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, ids...)
	}))
	double := model.NewMode("Proliferate.", model.Do(model.Ctx.Proliferate))
	g := mustNewMainPhaseWith(t, nil, instant("Once", model.Choose(2, 2, put, double)), instant("Again", model.Choose(3, 3, put, double).MoreThanOnce()))
	bears, giant := model.TargetObject(engine.PutOntoBattlefield(g, 0, "Grizzly Bears")), model.TargetObject(engine.PutOntoBattlefield(g, 0, "Hill Giant"))

	if err := castError(g, "Once", engine.CastChoices{Modes: []int{0, 0}, Targets: oneEach(bears, bears)}); !errors.Is(err, engine.ErrIllegalModes) {
		t.Errorf("CastSpell(Once) with a mode twice: error = %v, want %v", err, engine.ErrIllegalModes)
	}
	if err := castError(g, "Again", engine.CastChoices{Modes: []int{0, 1, 0}, Targets: oneEach(bears, bears)}); !errors.Is(err, engine.ErrIllegalModes) {
		t.Errorf("CastSpell(Again) with modes out of order: error = %v, want %v", err, engine.ErrIllegalModes)
	}
	mustCastWith(t, g, 0, "Again", engine.CastChoices{Modes: []int{0, 0, 1}, Targets: oneEach(bears, bears)})
	passAll(t, g)
	mustCastWith(t, g, 0, "Again", engine.CastChoices{Modes: []int{0, 0, 0}, Targets: oneEach(bears, giant, giant)})
	passAll(t, g)

	if got := g.Counters(bears.Object, model.CounterKindPlusOnePlusOne); got != 4 {
		t.Errorf("counters on the Bears = %d, want 4: two put, then one more by proliferating, then one put", got)
	}
	if got := g.Counters(giant.Object, model.CounterKindPlusOnePlusOne); got != 2 {
		t.Errorf("counters on the Giant = %d, want 2", got)
	}
}

// TestRule603_3c_ModeOfATriggeredAbility checks 603.3c, 700.2b: the modes of a triggered ability are chosen as it is put on the stack, among those with a legal choice of targets;
// it is removed from the stack if none is chosen.
func TestRule603_3c_ModeOfATriggeredAbility(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		effect   model.Effect
		creature bool
		pick     []int
		offered  []string
		stack    int
	}{
		"both can be chosen":     {effect: destroyOrGain(), creature: true, pick: []int{1}, offered: []string{"Destroy target creature.", "You gain 1 life."}, stack: 1},
		"one must be chosen":     {effect: destroyOrGain(), creature: true, pick: []int{}, offered: []string{"Destroy target creature.", "You gain 1 life."}, stack: 1},
		"only one can be":        {effect: destroyOrGain(), stack: 1},
		"up to one, none":        {effect: model.ChooseUpToOne(model.NewMode("You gain 1 life.", model.Do(func(ctx model.Ctx) { ctx.GainLife(1, ctx.You()) }))), pick: []int{}, offered: []string{"You gain 1 life."}},
		"up to one, none can be": {effect: model.ChooseUpToOne(model.NewMode("Destroy target artifact.", model.On(model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeArtifact)}), func(model.Ctx, []model.ObjectID) {})))},
		"none can be":            {effect: model.ChooseOne(model.NewMode("Destroy target artifact.", model.On(model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeArtifact)}), func(model.Ctx, []model.ObjectID) {})))},
		"no target for its own":  {effect: model.On(model.TargetSpell(model.ObjectFilter{}), func(model.Ctx, []model.ObjectID) {})},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var offered []string
			bell := model.Permanent(model.CopiableValues{
				Name: "Bell", Types: model.NewTypeSet(model.CardTypeEnchantment),
				Abilities: []model.Ability{
					model.Whenever(model.BeginningOf(model.You(), model.StepPostcombatMain), test.effect),
				},
			})
			g := mustNewMainPhaseWith(t, picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
				if c.Purpose.Action != model.ActionChooseMode {
					return nil
				}
				for _, o := range c.Options {
					offered = append(offered, o.Text)
				}
				return test.pick
			}}, bell)
			engine.PutOntoBattlefield(g, 0, "Bell")
			if test.creature {
				engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
			}

			mustPassUntil(t, g, 1, model.StepPostcombatMain)

			if !slices.Equal(offered, test.offered) {
				t.Errorf("modes offered = %q, want %q", offered, test.offered)
			}
			if got := len(g.Stack()); got != test.stack {
				t.Errorf("len(Stack()) = %d, want %d", got, test.stack)
			}
		})
	}
}

// TestRule115_3_UpToSoManyTargets checks 115.3, 115.6, 601.2c: an instance of the word "target" with a variable number of targets has any legal number of them, each once;
// the effect is given those still legal (608.2b).
func TestRule115_3_UpToSoManyTargets(t *testing.T) {
	t.Parallel()

	shrink := instant("Shrink", model.On(model.UpTo(2, anyPermanent()), func(ctx model.Ctx, ids []model.ObjectID) {
		ctx.PutCounters(model.CounterKindMinusOneMinusOne, 1, ids...)
		ctx.GainLife(len(ids), ctx.You())
	}))
	for name, test := range map[string]struct {
		targets []int // the permanents, by index
		leaves  bool  // the first one leaves before the spell resolves
		want    error
		life    int
	}{
		"none": {life: 40}, "one": {targets: []int{0}, life: 41}, "two": {targets: []int{0, 1}, life: 42},
		"three": {targets: []int{0, 1, 2}, want: engine.ErrWrongNumberOfTargets}, "one twice": {targets: []int{1, 1}, want: engine.ErrIllegalTarget},
		"one leaves": {targets: []int{0, 1}, leaves: true, life: 41}, "all leave": {targets: []int{0}, leaves: true, life: 40},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustNewMainPhaseWith(t, nil, shrink)
			var permanents []model.ObjectID
			for range 3 {
				permanents = append(permanents, engine.PutOntoBattlefield(g, 1, "Hill Giant"))
			}
			var targets []model.Target
			for _, i := range test.targets {
				targets = append(targets, model.TargetObject(permanents[i]))
			}

			err := castError(g, "Shrink", engine.CastChoices{Targets: [][]model.Target{targets}})

			if !errors.Is(err, test.want) {
				t.Fatalf("CastSpell() error = %v, want %v", err, test.want)
			}
			if err != nil {
				return
			}
			if test.leaves {
				engine.ExilePermanent(g, permanents[0])
			}
			passAll(t, g)
			if got := g.Life(0); got != test.life {
				t.Errorf("Life(0) = %d, want %d", got, test.life)
			}
		})
	}
}

// TestRule608_2b_PartsAboutAnIllegalTargetDontHappen checks 608.2b: an effect gets no information about an illegal target, and what it says of it doesn't happen;
// the parts that don't need it do, in the same mode and in others, whether a part is about a player or an object, or two targets, one of which may be legal.
func TestRule608_2b_PartsAboutAnIllegalTargetDontHappen(t *testing.T) {
	t.Parallel()

	var first, second []model.ObjectID
	drain := instant("Drain", model.Choose(3, 3,
		model.NewMode("Destroy target permanent.", model.On(anyPermanent(), func(ctx model.Ctx, targets []model.ObjectID) { ctx.Destroy(targets...) })),
		model.NewMode("Target opponent loses 2 life and you gain 2 life.", model.On(model.TargetOpponent(), func(ctx model.Ctx, opponents []model.PlayerID) {
			ctx.LoseLife(2, opponents...)
			ctx.GainLife(2, ctx.You())
		})),
		model.NewMode("Target permanent fights target permanent.", model.OnTwo(anyPermanent(), anyPermanent(), func(_ model.Ctx, one, other []model.ObjectID) {
			first, second = one, other
		})),
	))
	cfg, decks := testConfig(t, drain)
	decks = append(decks, decks[0])
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	leaving, staying := model.TargetObject(engine.PutOntoBattlefield(g, 1, "Hill Giant")), model.TargetObject(engine.PutOntoBattlefield(g, 1, "Hill Giant"))
	mustCastWith(t, g, 0, "Drain", engine.CastChoices{Modes: []int{0, 1, 2}, Targets: oneEach(leaving, model.TargetPlayer(2), leaving, staying)})
	engine.ExilePermanent(g, leaving.Object)
	engine.SetLife(g, 2, 0) // they leave the game

	for len(g.Stack()) > 0 {
		mustPass(t, g, g.WaitsOn().Player)
	}

	if got := g.Life(0); got != 42 {
		t.Errorf("Life(0) = %d, want 42: they gain 2 life, whether or not the opponent is there to lose any", got)
	}
	if len(first) != 0 || !slices.Equal(second, []model.ObjectID{staying.Object}) {
		t.Errorf("targets known = %v, %v, want none, %d", first, second, staying.Object)
	}
}

// TestRule115_1_WhatATargetCanBe checks 115.1, 115.2, 115.5: a target is of the kind the text says, or one of those it says: player or permanent, spell or permanent,
// activated or triggered ability, card in a graveyard; the ability itself is never one.
func TestRule115_1_WhatATargetCanBe(t *testing.T) {
	t.Parallel()

	var hit []model.Recipient
	bolt := instant("Bolt", model.On(model.PlayerOr(model.TargetAPlayer(), anyPermanent()), func(_ model.Ctx, legal []model.Recipient) { hit = legal }))
	taunt := instant("Taunt", model.On(model.TargetOpponent(), func(model.Ctx, []model.PlayerID) {}))
	raise := instant("Raise", model.On(model.TargetCardIn(model.ZoneGraveyard, model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}),
		func(ctx model.Ctx, ids []model.ObjectID) { ctx.PutOntoBattlefield(model.Entering{}, ids...) }))
	stifler := testCreature("Stifler", model.Whenever(model.Proliferate(model.You()), model.On(model.TargetAbility(model.ObjectFilter{}), func(model.Ctx, []model.ObjectID) {})))
	proliferate := instant("Progress", model.Do(model.Ctx.Proliferate))
	g := mustNewMainPhaseWith(t, nil, bolt, taunt, raise, stifler, proliferate)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.PutInGraveyard(g, 1, "Hill Giant")
	engine.PutInGraveyard(g, 1, "Sol Ring")
	ring := model.TargetObject(g.Graveyard(1)[1])

	for target, want := range map[model.Target]model.Recipient{model.TargetObject(bears): model.RecipientObject(bears), model.TargetPlayer(1): model.RecipientPlayer(1)} {
		mustCastWith(t, g, 0, "Bolt", engine.CastChoices{Targets: oneEach(target)})
		passAll(t, g)
		if !slices.Equal(hit, []model.Recipient{want}) {
			t.Errorf("targets = %v, want %v", hit, want)
		}
	}
	if err := castError(g, "Raise", engine.CastChoices{Targets: oneEach(ring)}); !errors.Is(err, engine.ErrIllegalTarget) {
		t.Errorf("CastSpell(Raise, Sol Ring) error = %v, want %v", err, engine.ErrIllegalTarget)
	}
	if err := castError(g, "Taunt", engine.CastChoices{Targets: oneEach(model.TargetPlayer(0))}); !errors.Is(err, engine.ErrIllegalTarget) {
		t.Errorf("CastSpell(Taunt, its caster as the target opponent) error = %v, want %v", err, engine.ErrIllegalTarget)
	}
	inExile := model.TargetObject(exiled(g, 1, "Hill Giant"))
	if err := castError(g, "Raise", engine.CastChoices{Targets: oneEach(inExile)}); !errors.Is(err, engine.ErrIllegalTarget) {
		t.Errorf("CastSpell(Raise, a card in exile) error = %v, want %v", err, engine.ErrIllegalTarget)
	}
	mustCastWith(t, g, 0, "Raise", engine.CastChoices{Targets: oneEach(model.TargetObject(g.Graveyard(1)[0]))})
	passAll(t, g)
	if got, want := permanentNames(g, 0), []string{"Grizzly Bears", "Hill Giant"}; !slices.Equal(got, want) {
		t.Errorf("Permanents(0) = %q, want %q", got, want)
	}

	engine.PutOntoBattlefield(g, 0, "Stifler")
	mustCastWith(t, g, 0, "Progress", engine.CastChoices{})
	passAll(t, g)
	if got := len(g.Stack()); got != 0 {
		t.Errorf("len(Stack()) = %d, want 0: the ability can't target itself", got)
	}
}

// TestRule107_3a_WhatCanBeTargetedDependsOnX checks 107.3a, 601.2b-c: X is announced before the targets are chosen, so what can be one can depend on it, then and on resolution.
func TestRule107_3a_WhatCanBeTargetedDependsOnX(t *testing.T) {
	t.Parallel()

	small := model.ObjectFilter{Where: func(v model.View, o model.Object) bool { return o.Power <= v.X() }}
	zap := model.Instant(model.CopiableValues{Name: "Zap", ManaCost: model.ManaCost{X: 1},
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(small), func(ctx model.Ctx, ids []model.ObjectID) { ctx.Destroy(ids...) })},
		},
	})
	g := mustNewMainPhaseWith(t, nil, zap)
	giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	for range 5 {
		engine.AddMana(g, 0, model.ColorRed)
	}
	card := engine.PutInHand(g, 0, "Zap")[0]
	if got := len(g.CastOptions(0, card, engine.CastChoices{X: 2}).Modes); got != 0 {
		t.Errorf("modes that can be chosen with X = 2: %d, want 0", got)
	}

	if err := g.CastSpell(0, card, engine.CastChoices{X: 2, Targets: oneEach(model.TargetObject(giant))}); !errors.Is(err, engine.ErrIllegalTarget) {
		t.Errorf("CastSpell() with X = 2: error = %v, want %v", err, engine.ErrIllegalTarget)
	}
	mustCastWith(t, g, 0, "Zap", engine.CastChoices{X: 3, Targets: oneEach(model.TargetObject(giant))})
	passAll(t, g)

	if controls(g, 1, giant) {
		t.Error("the Hill Giant is still there, want it destroyed")
	}
}

// TestRule608_2c_WhatHappenedThisWay checks 608.2c, 608.2f: an action returns what happened, which "this way" refers to: not what was asked for but didn't.
func TestRule608_2c_WhatHappenedThisWay(t *testing.T) {
	t.Parallel()

	destroyAll := instant("Destroy All", model.Do(func(ctx model.Ctx) {
		ctx.Draw(len(ctx.Destroy(ctx.Permanents(model.ObjectFilter{})...)), ctx.You())
		ctx.GainLife(ctx.LoseLife(2, ctx.Opponents()...), ctx.You())
	}))
	g := mustNewMainPhaseWith(t, nil, destroyAll)
	engine.PutOntoBattlefield(g, 1, "Darksteel Myr")
	engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	mustCastWith(t, g, 0, "Destroy All", engine.CastChoices{})
	hand := len(g.Hand(0))

	passAll(t, g)

	if drawn, life := len(g.Hand(0))-hand, g.Life(0); drawn != 2 || life != 42 {
		t.Errorf("drawn %d, Life(0) %d, want 2, 42: one has indestructible", drawn, life)
	}
}

// TestRule118_12_IfYouDoIsAboutTheChoice checks 118.12, 119.4: "if you do" checks whether the player chose to pay, and they can't choose to pay what they can't.
func TestRule118_12_IfYouDoIsAboutTheChoice(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		life, want int
		pick       []int
	}{"pays": {40, 2, []int{0}}, "doesn't": {40, 0, []int{}}, "can't": {1, 0, []int{0}}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			bargain := instant("Bargain", model.Do(func(ctx model.Ctx) {
				if ctx.MayPayLife(ctx.You(), 2) {
					ctx.Draw(2, ctx.You())
				}
			}))
			g := mustNewMainPhaseWith(t, picker{pick: func(engine.PlayerView, choices.Choice) []int { return test.pick }}, bargain)
			engine.SetLife(g, 0, test.life)
			mustCastWith(t, g, 0, "Bargain", engine.CastChoices{})
			hand := len(g.Hand(0))

			passAll(t, g)

			if drawn, life := len(g.Hand(0))-hand, g.Life(0); drawn != test.want || life != test.life-test.want {
				t.Errorf("drawn %d, Life(0) %d, want %d, %d", drawn, life, test.want, test.life-test.want)
			}
		})
	}
}

// TestRule603_12_WhenYouDo checks 603.12, 603.12a, 603.3c-d: a reflexive triggered ability triggers once for each time its trigger event happened during the resolution that created it,
// and its modes and targets are chosen as it is put on the stack, once that is over.
func TestRule603_12_WhenYouDo(t *testing.T) {
	t.Parallel()

	offering := instant("Offering", doAndWhenYouDo(func(ctx model.Ctx, whenYouDo func(model.Ctx)) {
		for range ctx.SacrificeChosen(2, model.ObjectFilter{}, ctx.You()) {
			whenYouDo(ctx)
		}
	}, destroyOrGain()))
	var modes, targets int
	g := mustNewMainPhaseWith(t, picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionTarget {
			targets++
			return []int{1}
		}
		if c.Purpose.Action == model.ActionChooseMode {
			modes++
		}
		return nil
	}}, offering)
	engine.PutOntoBattlefield(g, 0, "Sol Ring")
	engine.PutOntoBattlefield(g, 0, "Sol Ring")
	engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	mustCastWith(t, g, 0, "Offering", engine.CastChoices{})

	passAll(t, g)

	if len(g.Stack()) != 2 || modes != 2 || targets != 2 {
		t.Fatalf("len(Stack()) = %d, modes chosen %d times, targets %d times, want 2 each", len(g.Stack()), modes, targets)
	}
	passAll(t, g)
	if controls(g, 1, giant) {
		t.Error("the Hill Giant targeted is still there, want it destroyed")
	}
}

// TestRule608_2d_ChoicesOfAResolution checks 608.2d, 105.4, 107.1c, 701.38b: the choices of a resolution are made by the player the text says, among what it says, for what it says.
func TestRule608_2d_ChoicesOfAResolution(t *testing.T) {
	t.Parallel()

	var got []any
	ask := instant("Ask", model.Do(func(ctx model.Ctx) {
		it := model.Purpose{Action: model.ActionExile}
		permanents := ctx.Permanents(model.ObjectFilter{})
		p, _ := ctx.ChoosePlayer(1, it, []model.PlayerID{0, 1})
		got = append([]any{}, len(ctx.ChooseSome(1, it, 0, 2, permanents)), p, ctx.ChooseNumber(1, it, 3, 7), ctx.ChooseColor(1, it),
			ctx.ChooseOption(1, it, "death", "taxes"), ctx.Order(1, it, permanents)[0] == permanents[2], ctx.May(1, it))
	}))
	var asked []int
	g := mustNewMainPhaseWith(t, picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Player != 1 || c.Purpose.Action != model.ActionExile {
			t.Errorf("choice of player %d for %v, want player 1, %v", c.Player, c.Purpose.Action, model.ActionExile)
		}
		asked = append(asked, len(c.Options))
		if c.Ordered {
			return []int{2, 1, 0}
		}
		return []int{len(c.Options) - 1}
	}}, ask)
	for range 3 {
		engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	}
	mustCastWith(t, g, 0, "Ask", engine.CastChoices{})

	passAll(t, g)

	if want := []any{1, model.PlayerID(1), 7, model.ColorGreen, 1, true, true}; !slices.Equal(got, want) {
		t.Errorf("chosen = %v, want %v", got, want)
	}
	if want := []int{2, 3, 5, 5, 2, 3, 1}; !slices.Equal(asked, want) {
		t.Errorf("numbers of options = %v, want %v", asked, want)
	}
}

// TestRule601_2c_AsManyTargetsAsTheTextSays checks 601.2c, 700.2: a spell that says how many targets it has has as many, and one that isn't modal has no modes to choose;
// the choices made for a spell are its own, whatever becomes of what they were passed in.
func TestRule601_2c_AsManyTargetsAsTheTextSays(t *testing.T) {
	t.Parallel()

	twin := instant("Twin", model.On(model.Exactly(2, anyPermanent()), func(ctx model.Ctx, ids []model.ObjectID) { ctx.Destroy(ids...) }))
	g := mustNewMainPhaseWith(t, nil, twin, instant("Charm", destroyOrGain()))
	bears, giant := model.TargetObject(engine.PutOntoBattlefield(g, 1, "Grizzly Bears")), model.TargetObject(engine.PutOntoBattlefield(g, 1, "Hill Giant"))
	if err := castError(g, "Twin", engine.CastChoices{Targets: oneEach(bears)}); !errors.Is(err, engine.ErrWrongNumberOfTargets) {
		t.Errorf("CastSpell(Twin, one target) error = %v, want %v", err, engine.ErrWrongNumberOfTargets)
	}
	if err := castError(g, "Twin", engine.CastChoices{Modes: []int{0}, Targets: [][]model.Target{{bears, giant}}}); !errors.Is(err, engine.ErrIllegalModes) {
		t.Errorf("CastSpell(Twin, a mode) error = %v, want %v", err, engine.ErrIllegalModes)
	}
	choices := engine.CastChoices{Modes: []int{0}, Targets: oneEach(bears)}
	mustCastWith(t, g, 0, "Charm", choices)

	choices.Modes[0], choices.Targets[0][0] = 1, giant
	passAll(t, g)

	if controls(g, 1, bears.Object) || !controls(g, 1, giant.Object) {
		t.Errorf("Permanents(1) = %q, want the Bears destroyed", permanentNames(g, 1))
	}
}

// TestRule603_3c_AsManyModesAsTheTextSays checks 603.3c, 700.2b, 608.2c: a triggered ability has as many modes as its text says, or is removed from the stack if fewer can be chosen;
// they have their effects in the order printed, whatever the order chosen.
func TestRule603_3c_AsManyModesAsTheTextSays(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		creature bool
		life     int
	}{"both can be chosen": {true, 42}, "only one can": {false, 40}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			bell := model.Permanent(model.CopiableValues{
				Name: "Bell", Types: model.NewTypeSet(model.CardTypeEnchantment),
				Abilities: []model.Ability{
					model.Whenever(model.BeginningOf(model.You(), model.StepPostcombatMain), model.Choose(2, 2,
						model.NewMode("Destroy target creature.", model.On(model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}),
							func(ctx model.Ctx, ids []model.ObjectID) { ctx.Destroy(ids...) })),
						model.NewMode("Put a +1/+1 counter on target creature.", model.On(model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}),
							func(model.Ctx, []model.ObjectID) {})),
						model.NewMode("You gain 1 life for each creature, plus 2.", model.Do(func(ctx model.Ctx) {
							ctx.GainLife(2+len(ctx.Permanents(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)})), ctx.You())
						})),
					)),
				},
			})
			g := mustNewMainPhaseWith(t, picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
				if c.Purpose.Action == model.ActionChooseMode {
					return []int{2, 0}
				}
				return nil
			}}, bell)
			engine.PutOntoBattlefield(g, 0, "Bell")
			if test.creature {
				engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
			}
			mustPassUntil(t, g, 1, model.StepPostcombatMain)

			for len(g.Stack()) > 0 {
				passAll(t, g)
			}

			if got := g.Life(0); got != test.life {
				t.Errorf("Life(0) = %d, want %d", got, test.life)
			}
		})
	}
}

// TestRule701_6a_CounteredAbilityGoesNowhere checks 701.6a, 608.2n: countering an ability removes it from the stack, to no zone.
func TestRule701_6a_CounteredAbilityGoesNowhere(t *testing.T) {
	t.Parallel()

	var countered []model.LeftZone
	stifle := instant("Stifle", model.On(model.TargetAbility(model.ObjectFilter{}), func(ctx model.Ctx, ids []model.ObjectID) { countered = ctx.Counter(ids...) }))
	g := mustNewMainPhaseWith(t, nil, stifle)
	engine.PutOntoBattlefield(g, 0, "Venerated Rotpriest")
	bears := model.TargetObject(engine.PutOntoBattlefield(g, 0, "Grizzly Bears"))
	mustCastWith(t, g, 0, "Swords to Plowshares", engine.CastChoices{Targets: oneEach(bears)}, model.ColorWhite)
	ability := g.Stack()[1]
	mustCastWith(t, g, 0, "Stifle", engine.CastChoices{Targets: oneEach(model.TargetObject(ability))})

	passAll(t, g)

	if want := []model.LeftZone{{Object: ability, From: model.ZoneStack}}; !slices.Equal(countered, want) {
		t.Errorf("countered = %+v, want %+v", countered, want)
	}
}

// TestRule800_4f_PlayerWhoLeftDoesntPay checks 800.4f, 118.12: a player who has left the game, asked to pay a cost or whether to, doesn't, and nobody chooses for them;
// for another choice required of them, another player chooses (800.4g).
func TestRule800_4f_PlayerWhoLeftDoesntPay(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		poison int
		want   []choices.Choice
	}{
		"left": {poison: 10, want: []choices.Choice{{Player: 2, Purpose: model.Purpose{Action: model.ActionDraw}}}},
		"still there": {want: []choices.Choice{
			{Player: 1, Purpose: model.Purpose{Action: model.ActionPayLife}}, {Player: 1, Purpose: model.Purpose{Action: model.ActionPayMana}},
			{Player: 1, Purpose: model.Purpose{Action: model.ActionSacrifice}}, {Player: 1, Purpose: model.Purpose{Action: model.ActionDraw}},
		}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var paidLife, paidMana, paid, may bool
			tax := instant("Tax", model.Do(func(ctx model.Ctx) {
				paidLife = ctx.MayPayLife(1, 3)
				paidMana = ctx.MayPayMana(1, model.ManaCost{}) // {0}, which a player with no mana can pay (118.5)
				paid = ctx.MayPay(1, model.Purpose{Action: model.ActionSacrifice})
				may = ctx.May(1, model.Purpose{Action: model.ActionDraw})
			}))
			var asked []choices.Choice
			cfg, decks := testConfig(t, tax)
			decks = append(decks, decks[0])
			cfg.Chooser = picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
				asked = append(asked, choices.Choice{Player: c.Player, Purpose: c.Purpose})
				return []int{0}
			}}
			g := mustNewGameFrom(t, cfg, decks)
			mustPassUntil(t, g, 1, model.StepPrecombatMain)
			engine.GivePoisonCounters(g, 1, test.poison)
			mustCastWith(t, g, 0, "Tax", engine.CastChoices{})

			for len(g.Stack()) > 0 {
				mustPass(t, g, g.WaitsOn().Player)
			}

			if !slices.EqualFunc(asked, test.want, func(a, b choices.Choice) bool { return a.Player == b.Player && a.Purpose == b.Purpose }) {
				t.Errorf("choices = %+v, want %+v", asked, test.want)
			}
			if pays := test.poison == 0; paidLife != pays || paidMana != pays || paid != pays || !may {
				t.Errorf("paid life %t, paid mana %t, paid %t, did %t, want %t, %t, %t, true", paidLife, paidMana, paid, may, pays, pays, pays)
			}
		})
	}
}

// TestRule101_4_PlayersAreInAPNAPOrder checks 101.4, 608.2e: an effect that has each opponent, or each player, choose has them do it in APNAP order.
func TestRule101_4_PlayersAreInAPNAPOrder(t *testing.T) {
	t.Parallel()

	var asked []model.PlayerID
	each := instant("Each", model.Do(func(ctx model.Ctx) {
		for _, p := range slices.Concat(ctx.Opponents(), ctx.Players()) {
			ctx.May(p, model.Purpose{})
		}
	}))
	cfg, decks := testConfig(t, each)
	decks = append(decks, decks...)
	cfg.Chooser = picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		asked = append(asked, c.Player)
		return []int{0}
	}}
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 3, model.StepPrecombatMain) // player 2's turn
	mustPass(t, g, 2)
	mustPass(t, g, 3)
	mustCastWith(t, g, 0, "Each", engine.CastChoices{})

	passAll(t, g)

	if want := []model.PlayerID{2, 3, 1, 2, 3, 0, 1}; !slices.Equal(asked, want) {
		t.Errorf("players who choose = %v, want %v", asked, want)
	}
}

// TestRule603_3b_PlayersPutTheirTriggeredAbilitiesOneAfterTheOther checks 603.3b, 101.4b: a player orders and puts their triggered abilities on the stack, with their targets, before the next player does,
// who knows those choices; what triggers meanwhile waits for all of them.
func TestRule603_3b_PlayersPutTheirTriggeredAbilitiesOneAfterTheOther(t *testing.T) {
	t.Parallel()

	var seen []string
	mourner := testCreature("Mourner", model.Whenever(model.Dies(model.A(model.ObjectFilter{})), gainTarget()))
	watcher := testCreature("Watcher", model.Whenever(model.Dies(model.A(model.ObjectFilter{})), model.On(anyPermanent(), func(model.Ctx, []model.ObjectID) {})))
	skittish := testCreature("Skittish", model.Whenever(model.Each(func(v model.View, e model.BecameTarget) bool { return e.Object == v.Source() }), model.Do(func(model.Ctx) {})))
	g := mustNewMainPhaseWith(t, picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
		seen = append(seen, fmt.Sprint(c.Player, c.Purpose.Action == model.ActionOrderTriggers, len(c.Options), names(v, v.Stack()), len(v.Triggered())))
		if c.Purpose.Action == model.ActionTarget {
			return []int{0}
		}
		return nil
	}}, mourner, watcher, skittish)
	engine.PutOntoBattlefield(g, 1, "Skittish")
	engine.PutOntoBattlefield(g, 0, "Watcher")
	engine.PutOntoBattlefield(g, 1, "Mourner")
	engine.PutOntoBattlefield(g, 1, "Mourner")
	engine.PutCounters(g, engine.PutOntoBattlefield(g, 1, "Grizzly Bears"), model.CounterKindMinusOneMinusOne, 2)

	mustPass(t, g, 0) // it dies

	want := []string{
		"0 false 4 [Watcher] 2",                 // its target, player 1's two abilities waiting
		"1 true 2 [Watcher] 3",                  // the order, the ability of Skittish waiting too
		"1 false 2 [Watcher Mourner] 2",         // the target of the first
		"1 false 2 [Watcher Mourner Mourner] 1", // the target of the second
	}
	if !slices.Equal(seen, want) {
		t.Errorf("choices made = %q, want %q", seen, want)
	}
	if got, want := names(g, g.Stack()), []string{"Watcher", "Mourner", "Mourner", "Skittish"}; !slices.Equal(got, want) {
		t.Errorf("Stack() = %q, want %q", got, want)
	}
}

// TestRule101_4_CommandersReturnInAPNAPOrder checks 101.4, 903.9a: the owners of commanders exiled at once choose in APNAP order whether to put them into the command zone,
// from player 1, the active player, though player 0 has priority.
func TestRule101_4_CommandersReturnInAPNAPOrder(t *testing.T) {
	t.Parallel()

	var asked []model.PlayerID
	cfg := engine.Config{Chooser: picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		asked = append(asked, c.Player)
		return nil
	}}}
	decks := commanderDecks(atraxa, atraxa, atraxa)
	for p := range decks {
		decks[p].Library = []string{"Island", "Island", "Island"}
	}
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 2, model.StepPrecombatMain) // player 1's turn
	mustPassToPlayer(t, g, 0)
	for p := range model.PlayerID(3) {
		engine.ExilePermanent(g, engine.PutCommanderOntoBattlefield(g, p, p))
	}

	engine.PerformStateBasedActions(g)

	if want := []model.PlayerID{1, 2, 0}; !slices.Equal(asked, want) {
		t.Errorf("players who choose = %v, want %v", asked, want)
	}
}

// TestRule800_4a_AbilityOfAPlayerWhoLeftIsntPutOnTheStack checks 800.4a, 603.3a: an ability that triggered as its controller left the game isn't put on the stack, and waits no more.
func TestRule800_4a_AbilityOfAPlayerWhoLeftIsntPutOnTheStack(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 1, "Zulaport Cutthroat")
	engine.PutCounters(g, engine.PutOntoBattlefield(g, 1, "Grizzly Bears"), model.CounterKindMinusOneMinusOne, 2)
	engine.GivePoisonCounters(g, 1, 10)

	mustPass(t, g, 0)

	if got := g.Triggered(); len(got) > 0 || len(g.Stack()) > 0 {
		t.Errorf("Triggered() = %+v, Stack() = %v, want none", got, g.Stack())
	}
}

// TestRule603_12_EachReflexiveAbilityIsItsOwn checks 603.12, 603.3d: two reflexive triggered abilities of an effect are each their own, and the effect of one uses what its trigger event determined,
// for its targets too, whatever its controller controls by then.
func TestRule603_12_EachReflexiveAbilityIsItsOwn(t *testing.T) {
	t.Parallel()

	withLessPower := func(than int) model.ObjectFilter {
		return model.ObjectFilter{Where: func(_ model.View, o model.Object) bool { return o.Power < than }}
	}
	fling := instant("Fling", model.Reflexive(func(whenYouDraw func(model.Ctx)) model.Effect {
		return model.ReflexiveThat(func(whenYouSacrifice func(model.Ctx, int)) model.Effect {
			return model.Do(func(ctx model.Ctx) {
				for _, sacrificed := range ctx.SacrificeChosen(1, model.ObjectFilter{}, ctx.You()) {
					whenYouSacrifice(ctx, ctx.Object(sacrificed.Object).Power)
				}
				ctx.Draw(1, ctx.You())
				whenYouDraw(ctx)
			})
		}, "when you sacrifice a permanent this way", func(power int) model.Effect {
			return model.On(model.TargetPermanent(withLessPower(power)), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Destroy(targets...)
				ctx.GainLife(power, ctx.You())
			})
		})
	}, "when you draw a card this way", model.Do(func(ctx model.Ctx) { ctx.GainLife(10, ctx.You()) })))
	var offered []choices.Option
	g := mustNewMainPhaseWith(t, picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionTarget {
			offered = c.Options
		}
		return nil
	}}, fling)
	engine.PutOntoBattlefield(g, 0, "Hill Giant")
	engine.PutOntoBattlefield(g, 1, "Colossal Dreadmaw")
	bears := []model.ObjectID{engine.PutOntoBattlefield(g, 1, "Grizzly Bears"), engine.PutOntoBattlefield(g, 1, "Grizzly Bears")}
	mustCastWith(t, g, 0, "Fling", engine.CastChoices{})

	for range 3 {
		passAll(t, g)
	}

	if want := []choices.Option{{Kind: choices.OptionKindObject, Object: bears[0]}, {Kind: choices.OptionKindObject, Object: bears[1]}}; !slices.Equal(offered, want) {
		t.Errorf("targets offered = %v, want %v", offered, want)
	}
	if got := g.Life(0); got != 53 || controls(g, 1, bears[0]) {
		t.Errorf("Life(0) = %d, creature still there %t, want 53, false", got, controls(g, 1, bears[0]))
	}
}

// TestRule601_2c_XTargets checks 601.2c, 107.3a: a spell with X targets has as many as the value announced for X, which may be 0.
func TestRule601_2c_XTargets(t *testing.T) {
	t.Parallel()

	swine := model.Sorcery(model.CopiableValues{Name: "Swine", ManaCost: model.ManaCost{X: 1},
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.Exactly(model.View.X, anyPermanent()), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.GainLife(len(ctx.Exile(targets...)), ctx.You())
			})},
		},
	})
	for name, test := range map[string]struct {
		x, targets int
		want       error
	}{
		"as many": {x: 2, targets: 2}, "none": {}, "fewer": {x: 2, targets: 1, want: engine.ErrWrongNumberOfTargets}, "more": {x: 1, targets: 2, want: engine.ErrWrongNumberOfTargets},
		"more than there are": {x: 4, targets: 3, want: engine.ErrWrongNumberOfTargets},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustNewMainPhaseWith(t, nil, swine)
			var targets []model.Target
			for range 3 {
				targets = append(targets, model.TargetObject(engine.PutOntoBattlefield(g, 1, "Grizzly Bears")))
			}
			for range 4 {
				engine.AddMana(g, 0, model.ColorBlue)
			}
			card := engine.PutInHand(g, 0, "Swine")[0]
			if got, want := len(g.CastOptions(0, card, engine.CastChoices{X: test.x}).Modes) > 0, test.x <= 3; got != want {
				t.Errorf("CastOptions() with X = %d has a mode: %t, want %t", test.x, got, want)
			}

			err := g.CastSpell(0, card, engine.CastChoices{X: test.x, Targets: [][]model.Target{targets[:test.targets]}})

			if !errors.Is(err, test.want) {
				t.Fatalf("CastSpell() error = %v, want %v", err, test.want)
			}
			passAll(t, g)
			if got, want := g.Life(0), 40+test.targets; err == nil && got != want {
				t.Errorf("Life(0) = %d, want %d", got, want)
			}
		})
	}
}

// TestRule603_3d_UpToThatManyTargets checks 603.3d, 601.2c: a triggered ability has up to as many targets as its trigger event determined.
func TestRule603_3d_UpToThatManyTargets(t *testing.T) {
	t.Parallel()

	var most []int
	reaper := testCreature("Reaper", model.WheneverThat(model.DealCombatDamage(model.This(), model.APlayer()), func(dealt model.List[model.CombatDamage]) model.Effect {
		damage, _ := dealt.First()
		return model.On(model.UpTo(damage.Amount, anyPermanent()), func(ctx model.Ctx, targets []model.ObjectID) { ctx.GainLife(len(targets), ctx.You()) })
	}))
	g := mustNewMainPhaseWith(t, picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		most = append(most, c.Most)
		return []int{1, 2}
	}}, reaper)
	id := engine.PutOntoBattlefield(g, 0, "Reaper")
	engine.PutCounters(g, id, model.CounterKindPlusOnePlusOne, 1)
	for range 3 {
		engine.PutOntoBattlefield(g, 1, "Sol Ring")
	}

	mustAttackUnblocked(t, g, model.Attack{Attacker: id, Defender: 1})
	mustDealCombatDamage(t, g)
	passAll(t, g)

	if got := g.Life(0); !slices.Equal(most, []int{2}) || got != 42 {
		t.Errorf("most targets = %v, Life(0) = %d, want [2], 42", most, got)
	}
}

// TestRule700_2_NumberOfModesDependsOnTheGame checks 700.2, 601.2b: the number of modes that can be chosen is determined as they are, from the game as it is then, and doesn't change.
func TestRule700_2_NumberOfModesDependsOnTheGame(t *testing.T) {
	t.Parallel()

	both := func(v model.View) int {
		if len(v.Permanents(model.ObjectFilter{Controller: model.You()})) > 0 {
			return 2
		}
		return 1
	}
	gain := func(n int) model.Effect { return model.Do(func(ctx model.Ctx) { ctx.GainLife(n, ctx.You()) }) }
	will := instant("Will", model.Choose(1, both, model.NewMode("You gain 1 life.", gain(1)), model.NewMode("You gain 10 life.", gain(10))))
	g := mustNewMainPhaseWith(t, nil, will)
	card := engine.PutInHand(g, 0, "Will")[0]
	if got := g.CastOptions(0, card, engine.CastChoices{}); got.Least != 1 || got.Most != 1 {
		t.Errorf("modes chosen = %d to %d, want 1 to 1", got.Least, got.Most)
	}
	if err := g.CastSpell(0, card, engine.CastChoices{Modes: []int{0, 1}}); !errors.Is(err, engine.ErrIllegalModes) {
		t.Errorf("CastSpell() with both modes: error = %v, want %v", err, engine.ErrIllegalModes)
	}
	ring := engine.PutOntoBattlefield(g, 0, "Sol Ring")
	mustCastWith(t, g, 0, "Will", engine.CastChoices{Modes: []int{0, 1}})
	engine.ExilePermanent(g, ring)

	passAll(t, g)

	if got := g.Life(0); got != 51 {
		t.Errorf("Life(0) = %d, want 51", got)
	}
}

// TestRule603_3b_ReflexiveAbilitiesAreOrdered checks 603.12a, 603.3b: two reflexive triggered abilities that trigger in a resolution go on the stack in the order their controller chooses.
func TestRule603_3b_ReflexiveAbilitiesAreOrdered(t *testing.T) {
	t.Parallel()

	reckoning := instant("Reckoning", model.ReflexiveThat(func(whenYouDo func(model.Ctx, int)) model.Effect {
		return model.Do(func(ctx model.Ctx) {
			whenYouDo(ctx, 1)
			whenYouDo(ctx, 10)
		})
	}, "when you do", func(n int) model.Effect { return model.Do(func(ctx model.Ctx) { ctx.GainLife(n, ctx.You()) }) }))
	for name, test := range map[string]struct {
		pick func(v engine.PlayerView, c choices.Choice) []int
		want int // the life once the first of them resolved
	}{
		"as they triggered": {pick: func(engine.PlayerView, choices.Choice) []int { return nil }, want: 50},
		"the other way":     {pick: reversing, want: 41},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustNewMainPhaseWith(t, picker{pick: test.pick}, reckoning)
			mustCastWith(t, g, 0, "Reckoning", engine.CastChoices{})
			passAll(t, g)
			passAll(t, g)

			if got := g.Life(0); got != test.want {
				t.Errorf("Life(0) = %d, want %d", got, test.want)
			}
			passAll(t, g)
			if got := g.Life(0); got != 51 {
				t.Errorf("Life(0) = %d, want 51", got)
			}
		})
	}
}

// attackWithGrenzo has the Grenzo, Havoc Raiser of the active player attack the defender, who doesn't block, and its trigger resolve once the combat damage is dealt: it goads a creature the defender controls,
// the first the game offers.
func attackWithGrenzo(t *testing.T, g *engine.Game, grenzo model.ObjectID, defender model.PlayerID) {
	t.Helper()

	mustAttackUnblocked(t, g, model.Attack{Attacker: grenzo, Defender: defender})
	mustDealCombatDamage(t, g)
	resolveStack(t, g)
}

// TestRule701_15a_GoadedByTwoPlayers checks 701.15a, 701.15c, 109.5: in a game of three players, player 1's Grenzo, Havoc Raiser goads player 0's Hill Giant on turn 2, and player 2's goads it again
// on turn 3. It is goaded on turn 4 and on turn 5, where player 1's next turn has ended the goad of player 1 and not that of player 2, and no longer on turn 6, the next turn of player 2.
func TestRule701_15a_GoadedByTwoPlayers(t *testing.T) {
	t.Parallel()

	g := mustNewGameOfThreePlayersInMainPhase(t)
	giant := engine.PutOntoBattlefield(g, 0, "Hill Giant")
	first, second := engine.PutOntoBattlefield(g, 1, "Grenzo, Havoc Raiser"), engine.PutOntoBattlefield(g, 2, "Grenzo, Havoc Raiser")
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	attackWithGrenzo(t, g, first, 0)
	mustPassUntil(t, g, 3, model.StepPrecombatMain)
	attackWithGrenzo(t, g, second, 0)

	for _, test := range []struct {
		turn int
		want bool
	}{{4, true}, {5, true}, {6, false}} {
		mustPassUntil(t, g, test.turn, model.StepUpkeep)
		if got := g.IsGoaded(giant); got != test.want {
			t.Errorf("IsGoaded() on turn %d = %t, want %t", test.turn, got, test.want)
		}
	}
}
