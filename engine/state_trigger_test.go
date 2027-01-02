package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

func stifle() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name:     "Stifle",
		ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlue: 1}},
		Types:    model.NewTypeSet(model.CardTypeInstant),
		Oracle:   "Counter target activated or triggered ability. (Mana abilities can't be targeted.)",
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetAbility(model.ObjectFilter{}), func(ctx model.Ctx, targets []model.ObjectID) { ctx.Counter(targets...) })},
		},
	})
}

func vedalkenOrrery() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:     "Vedalken Orrery",
		ManaCost: model.ManaCost{Generic: 4},
		Types:    model.NewTypeSet(model.CardTypeArtifact),
		Oracle:   "You may cast spells as though they had flash.",
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.AsThoughFlash{Spells: model.AnySpell}}}}},
		},
	})
}

func dropOfHoney() *model.OracleCard {
	creatures := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}
	noCreatures := func(v model.View) bool { return len(v.Permanents(creatures)) == 0 }
	return model.Permanent(model.CopiableValues{
		Name:     "Drop of Honey",
		ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorGreen: 1}},
		Types:    model.NewTypeSet(model.CardTypeEnchantment),
		Oracle: "At the beginning of your upkeep, destroy the creature with the least power. It can't be regenerated. " +
			"If two or more creatures are tied for least power, you choose one of them.\nWhen there are no creatures on the battlefield, sacrifice this enchantment.",
		Abilities: []model.Ability{
			model.Whenever(model.BeginningOf(model.You(), model.StepUpkeep), model.Do(func(ctx model.Ctx) {
				least := ctx.Permanents(creatures)
				for _, id := range least {
					if ctx.Object(id).Power < ctx.Object(least[0]).Power {
						least = []model.ObjectID{id}
					}
				}
				if id, ok := ctx.Choose(ctx.You(), model.Purpose{}, least); ok {
					ctx.Destroy(id)
				}
			})).Paragraph(1),
			model.Whenever(model.State(noCreatures), model.Do(func(ctx model.Ctx) {
				ctx.SacrificeChosen(1, model.ObjectFilter{This: true}, ctx.You())
			})).Paragraph(2),
		},
	})
}

func anguishedUnmaking() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name:     "Anguished Unmaking",
		ManaCost: model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorWhite: 1, model.ColorBlack: 1}},
		Types:    model.NewTypeSet(model.CardTypeInstant),
		Oracle:   "Exile target nonland permanent. You lose 3 life.",
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(model.ObjectFilter{}), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Exile(targets...)
				ctx.LoseLife(3, ctx.You())
			})},
		},
	})
}

// mustStateTriggerGame starts a game of player 0's main phase with the permanents on the battlefield.
func mustStateTriggerGame(t *testing.T, permanents ...engine.Permanent) *engine.Game {
	t.Helper()

	return mustStartAt(t, engine.Config{Catalog: mustCatalog(t, stifle(), vedalkenOrrery())}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Library: engine.NewLibrary("Plains", "Plains")},
			{Life: 20, Library: engine.NewLibrary("Plains")},
		},
		Battlefield: permanents,
	})
}

// mustPermanentNamed returns the first permanent of the name.
func mustPermanentNamed(t *testing.T, g *engine.Game, name string) model.ObjectID {
	t.Helper()

	for p := range model.PlayerID(g.PlayerCount()) {
		for _, id := range g.Permanents(p) {
			if g.Name(id) == name {
				return id
			}
		}
	}
	t.Fatalf("no %s on the battlefield", name)
	return 0
}

// TestRule603_8_AStateTriggerTriggersAsSoonAsItsStateIsTrue checks 603.8: Tethered Griffin's ability triggers when a spell leaves its controller with no enchantment,
// not before, and goes on the stack at the next priority.
func TestRule603_8_AStateTriggerTriggersAsSoonAsItsStateIsTrue(t *testing.T) {
	t.Parallel()

	g := mustStateTriggerGame(t, engine.Permanent{Card: "Tethered Griffin"}, engine.Permanent{Card: "Glorious Anthem"})
	griffin := mustPermanentNamed(t, g, "Tethered Griffin")
	if len(g.Stack()) != 0 {
		t.Fatalf("Stack() = %v with an enchantment, want it empty", names(g, g.Stack()))
	}

	mustCastTestSpell(t, g, model.On(model.TargetPermanent(model.ObjectFilter{}), func(ctx model.Ctx, targets []model.ObjectID) { ctx.Destroy(targets...) }),
		mustPermanentNamed(t, g, "Glorious Anthem"))
	passAll(g)

	if got := len(g.Stack()); got != 1 {
		t.Fatalf("len(Stack()) = %d once no enchantment is left, want 1", got)
	}
	passAll(g)
	if got := names(g, g.Graveyard(0)); !slices.Contains(got, "Tethered Griffin") {
		t.Errorf("Graveyard(0) = %v, want Tethered Griffin (%d) in it", got, griffin)
	}
}

// TestRule603_8_AStateTriggerTriggersOnAStateThatHoldsOnlyDuringAResolution checks 603.8: a resolution that destroys the only enchantment, then returns one,
// leaves Tethered Griffin's ability waiting, though the state no longer holds as a player would next receive priority.
func TestRule603_8_AStateTriggerTriggersOnAStateThatHoldsOnlyDuringAResolution(t *testing.T) {
	t.Parallel()

	g := mustStateTriggerGame(t, engine.Permanent{Card: "Tethered Griffin"}, engine.Permanent{Card: "Glorious Anthem"})
	mustCastTestSpell(t, g, model.On(model.TargetPermanent(model.ObjectFilter{}), func(ctx model.Ctx, targets []model.ObjectID) {
		for _, left := range ctx.Destroy(targets...) {
			ctx.PutOntoBattlefield(model.Entering{}, left.Became)
		}
	}), mustPermanentNamed(t, g, "Glorious Anthem"))
	passAll(g)

	mustPermanentNamed(t, g, "Glorious Anthem")
	if got := len(g.Stack()); got != 1 {
		t.Errorf("len(Stack()) = %d though an enchantment is back, want 1", got)
	}
}

// TestRule603_8_AStateTriggerTriggersOnALifeTotalThatHoldsOnlyBetweenTwoInstructions checks 603.8: a resolution that has its controller lose life, then gain it back,
// leaves the ability of their low life total waiting.
func TestRule603_8_AStateTriggerTriggersOnALifeTotalThatHoldsOnlyBetweenTwoInstructions(t *testing.T) {
	t.Parallel()

	low := func(v model.View) bool { return v.Life(v.You()) <= 5 }
	onLowLife := model.Permanent(model.CopiableValues{
		Name:      "On Low Life",
		Types:     model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{model.Whenever(model.State(low), model.Do(func(model.Ctx) {}))},
	})
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, onLowLife)}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "On Low Life"}},
	})

	mustCastTestSpell(t, g, model.Do(func(ctx model.Ctx) {
		ctx.LoseLife(18, ctx.You())
		ctx.GainLife(18, ctx.You())
	}))
	passAll(g)

	if stack := g.Stack(); len(stack) != 1 || g.Life(0) != 20 {
		t.Errorf("Stack() = %v with %d life, want the state trigger's ability and 20 life", names(g, stack), g.Life(0))
	}
}

// TestRule603_8_AStateTriggerTriggersOnTheStateBetweenADepartureAndTheReturnItCauses checks 603.8, 610.3: as Hostage Taker dies, there is no creature on the battlefield
// until the card it exiled returns, immediately after, which Drop of Honey's state trigger sees.
func TestRule603_8_AStateTriggerTriggersOnTheStateBetweenADepartureAndTheReturnItCauses(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, dropOfHoney())}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Hostage Taker"}}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Drop of Honey"}, {Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1}},
	})
	mustCastWith(t, g, 0, "Hostage Taker", engine.CastChoices{}, model.ColorBlue, model.ColorBlack, model.ColorColorless, model.ColorColorless)
	passAll(g) // Hostage Taker resolves
	passAll(g) // its ability exiles Grizzly Bears

	mustCastTestSpell(t, g, model.On(model.TargetPermanent(model.ObjectFilter{}), func(ctx model.Ctx, targets []model.ObjectID) { ctx.Destroy(targets...) }),
		mustPermanentNamed(t, g, "Hostage Taker"))
	passAll(g)

	mustPermanentNamed(t, g, "Grizzly Bears")
	if got := len(g.Stack()); got != 1 {
		t.Errorf("len(Stack()) = %d though Grizzly Bears is back, want 1", got)
	}
}

// TestRule603_8_AStateTriggerDoesntTriggerAgainWhileItWaitsOrIsOnTheStack checks 603.8: the ability doesn't trigger again as the game changes,
// while it waits to be put on the stack, during the resolution that made its state true, nor once on it.
func TestRule603_8_AStateTriggerDoesntTriggerAgainWhileItWaitsOrIsOnTheStack(t *testing.T) {
	t.Parallel()

	g := mustStateTriggerGame(t, engine.Permanent{Card: "Tethered Griffin"}, engine.Permanent{Card: "Glorious Anthem"})
	mustCastTestSpell(t, g, model.On(model.TargetPermanent(model.ObjectFilter{}), func(ctx model.Ctx, targets []model.ObjectID) {
		ctx.Destroy(targets...)
		ctx.Draw(1, ctx.You())
	}), mustPermanentNamed(t, g, "Glorious Anthem"))
	passAll(g)
	if got := len(g.Stack()); got != 1 {
		t.Fatalf("len(Stack()) = %d after the destruction and the draw, want 1", got)
	}

	mustCastTestSpell(t, g, model.Do(func(ctx model.Ctx) { ctx.Draw(1, 1) }))
	passAll(g)

	if got := len(g.Stack()); got != 1 {
		t.Errorf("len(Stack()) = %d after another spell resolved, want 1", got)
	}
}

// TestRule603_8_AStateTriggerWaitsForNoOtherAbilityOfItsSource checks 603.8 with Drop of Honey: its state trigger triggers as the last creature dies,
// with its upkeep ability on the stack.
func TestRule603_8_AStateTriggerWaitsForNoOtherAbilityOfItsSource(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, dropOfHoney())}, engine.Start{
		Turn: 3, Step: model.StepUpkeep,
		Players:     []engine.PlayerStart{{Life: 20}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Drop of Honey"}, {Card: "Grizzly Bears"}},
	})
	if len(g.Stack()) != 1 {
		t.Fatalf("Stack() = %v, want the upkeep ability", names(g, g.Stack()))
	}
	var waiting []engine.TriggeredAbility
	mustCastTestSpell(t, g, model.On(model.TargetPermanent(model.ObjectFilter{}), func(ctx model.Ctx, targets []model.ObjectID) {
		ctx.Destroy(targets...)
		if waiting == nil { // g is the game, not the one the act is done again in (Checks.Replay)
			waiting = g.Triggered()
		}
	}), mustPermanentNamed(t, g, "Grizzly Bears"))
	passAll(g)

	if len(waiting) != 1 || waiting[0].Ability != 1 {
		t.Errorf("Triggered() = %+v as the creature is destroyed, want the second ability of Drop of Honey", waiting)
	}

	if got := len(g.Stack()); got != 2 {
		t.Errorf("len(Stack()) = %d with no creature left, want the upkeep ability and the state trigger", got)
	}
}

// TestRule603_8_NoEventTriggersAStateTrigger checks 603.8 with Drop of Honey and no creature: its controller's upkeep beginning triggers its other ability alone.
func TestRule603_8_NoEventTriggersAStateTrigger(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, dropOfHoney())}, engine.Start{
		Turn: 3, Step: model.StepUpkeep,
		Players:     []engine.PlayerStart{{Life: 20}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Drop of Honey"}},
	})

	if stack := g.Stack(); len(stack) != 2 {
		t.Errorf("Stack() = %v, want the upkeep ability and one of the state trigger", names(g, stack))
	}
}

// TestRule603_8_AStateTriggerTriggersAgainOnceItsAbilityIsCountered checks 603.8, 701.6a: once countered, the ability triggers again, as the state still holds.
func TestRule603_8_AStateTriggerTriggersAgainOnceItsAbilityIsCountered(t *testing.T) {
	t.Parallel()

	g := mustStateTriggerGame(t, engine.Permanent{Card: "Tethered Griffin"})
	first := g.Stack()[0]
	mustCastWith(t, g, 0, "Stifle", engine.CastChoices{Targets: oneEach(model.TargetObject(first))}, model.ColorBlue)
	passAll(g)

	if stack := g.Stack(); len(stack) != 1 || stack[0] == first {
		t.Errorf("Stack() = %v after %d was countered, want another ability", stack, first)
	}
}

// TestRule603_8_EachObjectsStateTriggerWaitsForItsOwnAbilityToLeaveTheStack checks 603.8 with two Tethered Griffins: countering the ability of one has that one alone trigger again.
func TestRule603_8_EachObjectsStateTriggerWaitsForItsOwnAbilityToLeaveTheStack(t *testing.T) {
	t.Parallel()

	g := mustStateTriggerGame(t, engine.Permanent{Card: "Tethered Griffin"}, engine.Permanent{Card: "Tethered Griffin"})
	stack := slices.Clone(g.Stack())
	if len(stack) != 2 {
		t.Fatalf("len(Stack()) = %d, want an ability for each Griffin", len(stack))
	}
	mustCastWith(t, g, 0, "Stifle", engine.CastChoices{Targets: oneEach(model.TargetObject(stack[0]))}, model.ColorBlue)
	passAll(g)

	if got := g.Stack(); len(got) != 2 || got[0] != stack[1] {
		t.Errorf("Stack() = %v after %d was countered, want %d and another ability", got, stack[0], stack[1])
	}
}

// TestRule603_3b_StateTriggersAreOrderedAsOtherTriggeredAbilities checks 603.3b, 603.8: the abilities of two Tethered Griffins, which trigger at once,
// are put on the stack in the order their controller chooses.
func TestRule603_3b_StateTriggersAreOrderedAsOtherTriggeredAbilities(t *testing.T) {
	t.Parallel()

	var chosen []model.ObjectID // the sources of the abilities, in the order they are chosen
	reversing := picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionOrderTriggers {
			return nil
		}
		chosen = []model.ObjectID{c.Options[1].Object, c.Options[0].Object}
		return []int{1, 0}
	}}
	g := mustStartAt(t, engine.Config{Chooser: reversing}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Tethered Griffin"}, {Card: "Tethered Griffin"}},
	})

	passAll(g) // the ability chosen last is on top, and resolves first

	if got := g.Permanents(0); len(chosen) != 2 || !slices.Equal(got, chosen[:1]) {
		t.Errorf("Permanents(0) = %v once one ability has resolved, want the source of the one chosen first, of %v", got, chosen)
	}
}

// TestRule603_8_AStateTriggerTriggersAgainOnceItsAbilityHasResolved checks 603.8, 701.21a: a player who took control of Tethered Griffin while its ability was on the stack
// has it trigger for them only once that ability has resolved, which sacrificed nothing, as its controller can't sacrifice a permanent they don't control.
func TestRule603_8_AStateTriggerTriggersAgainOnceItsAbilityHasResolved(t *testing.T) {
	t.Parallel()

	g := mustStateTriggerGame(t, engine.Permanent{Card: "Tethered Griffin"}, engine.Permanent{Card: "Vedalken Orrery", Owner: 1, EnteredUnder: 1})
	griffin, first := mustPermanentNamed(t, g, "Tethered Griffin"), g.Stack()[0]
	g.PassPriority()
	mustCastWith(t, g, 1, "Act of Treason", engine.CastChoices{Targets: oneEach(model.TargetObject(griffin))}, model.ColorRed, model.ColorRed, model.ColorRed)
	passAll(g)
	if got := g.Stack(); !slices.Equal(got, []model.ObjectID{first}) {
		t.Fatalf("Stack() = %v once player 1 controls the Griffin, want the first ability alone (%d)", got, first)
	}

	passAll(g)
	if got := g.Stack(); len(got) != 1 || got[0] == first || mustController(g, got[0]) != 1 {
		t.Fatalf("Stack() = %v once the first ability has resolved, want one of player 1's", got)
	}
	passAll(g)

	if got := names(g, g.Graveyard(0)); !slices.Equal(got, []string{"Tethered Griffin"}) {
		t.Errorf("Graveyard(0) = %v, want Tethered Griffin", got)
	}
}

// TestRule603_8_ADepartedPlayersWaitingAbilityHoldsNoStateTriggerBack checks 603.8, 800.4a: player 1, who loses with the ability of the Tethered Griffin they took waiting
// to be put on the stack, leaves, and player 0, who gets the Griffin back and controls no enchantment, has it trigger for them.
func TestRule603_8_ADepartedPlayersWaitingAbilityHoldsNoStateTriggerBack(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, vedalkenOrrery(), anguishedUnmaking())}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20}, {Life: 3}, {Life: 20}},
		Battlefield: []engine.Permanent{
			{Card: "Tethered Griffin"},
			{Card: "Vedalken Orrery", Owner: 1, EnteredUnder: 1},
			{Card: "Glorious Anthem", Owner: 1, EnteredUnder: 1},
		},
	})
	griffin, anthem := mustPermanentNamed(t, g, "Tethered Griffin"), mustPermanentNamed(t, g, "Glorious Anthem")
	g.PassPriority()
	mustCastWith(t, g, 1, "Act of Treason", engine.CastChoices{Targets: oneEach(model.TargetObject(griffin))}, model.ColorRed, model.ColorRed, model.ColorRed)
	passAll(g) // Act of Treason resolves
	passAll(g) // player 0's ability resolves, and can't sacrifice the Griffin
	g.PassPriority()
	mustCastWith(t, g, 1, "Anguished Unmaking", engine.CastChoices{Targets: oneEach(model.TargetObject(anthem))}, model.ColorWhite, model.ColorBlack, model.ColorColorless)
	passAll(g)

	if !g.HasLost(1) || mustController(g, griffin) != 0 {
		t.Fatalf("HasLost(1) = %t, the Griffin's controller = %d, want player 1 gone and the Griffin back", g.HasLost(1), mustController(g, griffin))
	}
	if stack := g.Stack(); len(stack) != 1 || mustController(g, stack[0]) != 0 {
		t.Errorf("Stack() = %v as player 0 receives priority with no enchantment, want their Griffin's ability", names(g, stack))
	}
}

// TestRule113_6b_AStateTriggerFunctionsOnlyWhereItSays checks 113.6, 113.6b, 603.8: of a card with a state trigger of the battlefield and one of the graveyard,
// the second alone triggers in a graveyard.
func TestRule113_6b_AStateTriggerFunctionsOnlyWhereItSays(t *testing.T) {
	t.Parallel()

	always := func(model.View) bool { return true }
	nothing := model.Do(func(model.Ctx) {})
	twoZones := model.Permanent(model.CopiableValues{
		Name:  "Two Zones",
		Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{
			model.Whenever(model.State(always), nothing),
			model.Whenever(model.State(always), nothing).FunctioningIn(model.ZoneGraveyard),
		},
	})
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, twoZones)}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Graveyard: []string{"Two Zones"}}, {Life: 20}},
	})

	if stack := g.Stack(); len(stack) != 1 {
		t.Errorf("Stack() = %v, want the graveyard's ability alone", names(g, stack))
	}
}

// TestRule603_2d_AStateTriggerTriggersAnAdditionalTimeForAnEffectOnEveryTriggeredAbility checks 603.2d for "if a triggered ability of a permanent you control
// triggers, that ability triggers an additional time": Tethered Griffin's state trigger, which no event causes, is put on the stack twice.
func TestRule603_2d_AStateTriggerTriggersAnAdditionalTimeForAnEffectOnEveryTriggeredAbility(t *testing.T) {
	t.Parallel()

	choir := model.Permanent(model.CopiableValues{
		Name: "Choir", Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{
			Scope: model.Matching{Filter: model.ObjectFilter{Controller: model.You()}},
			Mod:   model.AdditionalTriggerOfAny{},
		}}}}},
	})
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, choir)}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Library: engine.NewLibrary("Plains", "Plains")},
			{Life: 20, Library: engine.NewLibrary("Plains")},
		},
		Battlefield: []engine.Permanent{{Card: "Choir"}, {Card: "Tethered Griffin"}},
	})

	if got := len(g.Stack()); got != 2 {
		t.Errorf("len(Stack()) = %d, want the ability twice", got)
	}
}
