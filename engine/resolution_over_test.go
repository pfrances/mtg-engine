package engine_test

import (
	"reflect"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestACtxWhoseResolutionIsOverAnswersNothingAndChangesNothing checks what [model.Ctx] promises (#415): every method of a Ctx a card keeps after the resolution, those of its View included,
// changes nothing, asks no player anything and returns nothing of the game. Each is called with what it would act on: a creature of each tapped status, one with counters,
// an Aura that another creature could be attached to, a creature the sorcery goaded, a card in the hand and one in the graveyard, poison counters to proliferate,
// and Matoya, Archon Elder, whose ability would trigger on a scry or a surveil.
func TestACtxWhoseResolutionIsOverAnswersNothingAndChangesNothing(t *testing.T) {
	t.Parallel()

	const tapped, bears, magic, matoyaID = 1, 2, 3, 4
	draws := model.Do(func(ctx model.Ctx) { ctx.Draw(1, ctx.You()) })
	matoya := model.Permanent(model.CopiableValues{Name: "Matoya, Archon Elder", Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 4,
		Abilities: []model.Ability{model.Whenever(model.Scry(model.You()), draws), model.Whenever(model.Surveil(model.You()), draws)}})
	var kept model.Ctx
	var triggerReflexive func(model.Ctx)
	probe := model.Sorcery(model.CopiableValues{Name: "Probe", Types: model.NewTypeSet(model.CardTypeSorcery),
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Reflexive(func(trigger func(model.Ctx)) model.Effect {
			return model.Do(func(ctx model.Ctx) {
				kept, triggerReflexive = ctx, trigger
				ctx.Goad(bears)
			})
		}, "When you do", model.Do(func(ctx model.Ctx) { ctx.GainLife(1, ctx.You()) }))}}})
	var asked int
	chooser := picker{pick: func(engine.PlayerView, choices.Choice) []int {
		asked++
		return nil
	}}
	start := startAt(model.StepPrecombatMain,
		engine.Permanent{Card: "Grizzly Bears", Owner: 0, EnteredUnder: 0, Tapped: true},
		engine.Permanent{Card: "Grizzly Bears", Owner: 0, EnteredUnder: 0, Counters: model.CountersOf(model.CounterKindPlusOnePlusOne, 1)},
		engine.Permanent{Card: "Control Magic", Owner: 0, EnteredUnder: 0, AttachedTo: tapped},
		engine.Permanent{Card: "Matoya, Archon Elder", Owner: 0, EnteredUnder: 0},
	)
	start.Players[0].Graveyard = []string{"Grizzly Bears"}
	start.Players[0].Hand = []string{"Forest", "Grizzly Bears"}
	start.Players[0].Counters = model.CountersOf(model.CounterKindPoison, 1)
	// Unreplayable, so that the Ctx kept is the game's own: an act done again from the game last kept would have Probe keep the one of that other game.
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, probe, matoya), Chooser: chooser, Unreplayable: true}, start)
	mustCastWith(t, g, 0, "Probe", engine.CastChoices{})
	passAll(t, g)
	if kept == nil {
		t.Fatal("Probe didn't resolve")
	}

	ids := append(append(g.Hand(0), g.Graveyard(0)...), tapped, bears, magic, matoyaID)
	before, askedBefore := g.Fingerprint(), asked
	triggerReflexive(kept)
	ctx := reflect.ValueOf(&kept).Elem()
	for i := range ctx.Type().NumMethod() {
		method := ctx.Type().Method(i)
		for _, id := range ids {
			for _, kind := range []model.CounterKind{model.CounterKindPoison, model.CounterKindPlusOnePlusOne} { // a player's kind, and the one on the creature
				args := mustCtxArguments(t, method.Type, id, bears, kind)
				results := ctx.Method(i).Call(args)
				for _, result := range results {
					if !saysNothing(method.Name, result) {
						t.Errorf("%s(%v) = %v, want nothing", method.Name, args, result)
					}
				}
			}
		}
		if g.Fingerprint() != before || asked != askedBefore {
			t.Fatalf("%s changed the game, or asked a player a choice (%d asked, want %d)", method.Name, asked, askedBefore)
		}
	}
}

// TestACtxWhoseResolutionIsOverSeesNoBlockers checks [model.Ctx] on Blockers while there are blockers to see (#415).
func TestACtxWhoseResolutionIsOverSeesNoBlockers(t *testing.T) {
	t.Parallel()

	var kept model.Ctx
	probe := model.Instant(model.CopiableValues{Name: "Probe", Types: model.NewTypeSet(model.CardTypeInstant),
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) { kept = ctx })}}})
	s := startAt(model.StepPrecombatMain,
		engine.Permanent{Card: "Grizzly Bears"}, engine.Permanent{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1})
	s.Players[0].Hand = []string{"Probe"}
	// Unreplayable, so that the Ctx kept is the game's own.
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, probe), Unreplayable: true}, s)
	mustReachDeclareAttackers(t, g)
	attacker, blocker := g.Permanents(0)[0], g.Permanents(1)[0]
	mustDeclareAttackers(t, g, model.Attack{Attacker: attacker, Defender: 1})
	passAll(t, g)
	mustDeclareBlockers(t, g, 1, model.Block{Blocker: blocker, Attacker: attacker})
	mustCastWith(t, g, 0, "Probe", engine.CastChoices{})
	resolveStack(t, g)

	if got := kept.Blockers(attacker); len(got) != 0 {
		t.Errorf("Blockers(%d) = %v after the resolution, want none", attacker, got)
	}
}

// saysNothing reports whether the result of the method says nothing of the game: it is zero, or it is what the method answers of its own resolution or arguments.
func saysNothing(method string, result reflect.Value) bool {
	switch method {
	case "You", "Source", "X", "Paid":
		return true // the resolution's own
	case "ChooseNumber":
		return result.Int() == 1 // the least asked
	}
	if result.Kind() == reflect.Slice {
		return result.Len() == 0
	}
	return result.IsZero()
}

// mustCtxArguments returns arguments for a method of Ctx that would have it act in the game: the first object is id, alone in a list of objects, as a lone one needs no ordering, and any other one the creature.
func mustCtxArguments(t *testing.T, method reflect.Type, id, creature model.ObjectID, kind model.CounterKind) []reflect.Value {
	t.Helper()

	card := model.Permanent(model.CopiableValues{Name: "Saproling", Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1})
	values := []any{
		[]model.Fighters{{One: id, Other: creature}},
		model.RecipientPlayer(1),
		model.PlayerID(0),
		model.ColorRed,
		1,
		id,
		model.Purpose{},
		model.ObjectFilter{},
		kind,
		model.UntilEndOfTurn,
		model.Continuous{Objects: model.TheseObjects{creature}, Mods: []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 1, Toughness: 1})}}},
		model.ReflexiveTriggering{},
		model.Whenever(model.BeginningOf(model.You(), model.StepEnd), model.Do(func(model.Ctx) {})),
		model.ManaCost{},
		model.Mana{model.ColorGreen: 1},
		model.ManaTerms{},
		(func(*model.CopiableValues))(nil),
		model.Entering{},
		model.Discarding{Hand: true},
		model.WithoutPayingManaCost(),
		[]model.Phase{model.PhaseCombat},
		model.StepUpkeep,
		model.LibraryPlacement{},
		[]model.LibraryPosition{model.LibraryPositionBottom},
		model.Numbers{},
		model.CastFilter(model.InstantOrSorcery),
		card,
		model.CreatureToken(1, 1, model.NewColors(model.ColorGreen), "Saproling"),
		model.NewEmblem("", model.Whenever(model.BeginningOf(model.You(), model.StepEnd), model.Do(func(model.Ctx) {}))),
		[]model.ObjectID{id},
		[]model.PlayerID{0, 1},
		[]model.Recipient{model.RecipientPlayer(1), model.RecipientObject(creature)},
		[]string{"one", "another"},
		[]model.Share[model.Recipient]{{To: model.RecipientPlayer(1), Amount: 1}, {To: model.RecipientObject(creature), Amount: 1}},
	}
	var args []reflect.Value
	objects := 0
	for i := range method.NumIn() {
		in, variadic := method.In(i), method.IsVariadic() && i == method.NumIn()-1
		var arg reflect.Value
		for _, v := range values {
			if reflect.TypeOf(v) == in {
				arg = reflect.ValueOf(v)
			}
		}
		if !arg.IsValid() {
			t.Fatalf("mustCtxArguments has no value of type %v: add one", in)
		}
		if in == reflect.TypeFor[model.ObjectID]() {
			if objects > 0 {
				arg = reflect.ValueOf(creature)
			}
			objects++
		}
		if variadic {
			for j := range arg.Len() {
				args = append(args, arg.Index(j))
			}
			continue
		}
		args = append(args, arg)
	}
	return args
}

// TestACtxWhoseResolutionIsOverSeesNoCardThatDied checks 700.4: a Ctx kept past its resolution doesn't say a card died this turn, which it did.
func TestACtxWhoseResolutionIsOverSeesNoCardThatDied(t *testing.T) {
	t.Parallel()

	var kept model.Ctx
	var during bool
	probe := model.Sorcery(model.CopiableValues{Name: "Probe", Types: model.NewTypeSet(model.CardTypeSorcery),
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
			kept, during = ctx, ctx.DiedThisTurn(ctx.Graveyard(ctx.You(), model.ObjectFilter{})[0])
		})}}})
	start := startAt(model.StepPrecombatMain, engine.Permanent{Card: "Grizzly Bears"})
	start.Players[0].Hand = []string{"Probe"}
	// Unreplayable, so that the Ctx kept is the game's own.
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, probe), Unreplayable: true}, start)
	engine.MarkDamage(g, g.Permanents(0)[0], 2)
	engine.PerformStateBasedActions(g)
	mustCastWith(t, g, 0, "Probe", engine.CastChoices{})
	card := g.Graveyard(0)[0]
	resolveStack(t, g)

	if !during || kept.DiedThisTurn(card) {
		t.Errorf("DiedThisTurn = %v while resolving and %v after, want true and false", during, kept.DiedThisTurn(card))
	}
}

// TestACtxWhoseResolutionIsOverTellsNoActivePlayer checks 102.1: a Ctx kept past its resolution no longer says whose turn it is, as it did while resolving.
func TestACtxWhoseResolutionIsOverTellsNoActivePlayer(t *testing.T) {
	t.Parallel()

	var kept model.Ctx
	var during model.PlayerID
	probe := model.Instant(model.CopiableValues{Name: "Probe", Types: model.NewTypeSet(model.CardTypeInstant),
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) { kept, during = ctx, ctx.ActivePlayer() })}}})
	start := startAt(model.StepPrecombatMain)
	start.Active = 1
	start.Players[0].Hand = []string{"Probe"}
	// Unreplayable, so that the Ctx kept is the game's own.
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, probe), Unreplayable: true}, start)
	mustPass(t, g, 1)
	mustCastWith(t, g, 0, "Probe", engine.CastChoices{})
	resolveStack(t, g)

	if during != 1 || kept.ActivePlayer() != 0 {
		t.Errorf("ActivePlayer = %d while resolving and %d after, want 1 and 0", during, kept.ActivePlayer())
	}
}
