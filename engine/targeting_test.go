package engine_test

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// atPostcombatMain returns a game with a permanent whose ability with the effect triggers as player 0's postcombat main phase begins, player 1 controlling the permanents named,
// passed until that phase, along with the choices of the action asked of a player on the way.
func atPostcombatMain(t *testing.T, action model.Action, pick []int, effect model.Effect, others ...string) (*engine.Game, *[]choices.Choice) {
	t.Helper()

	var asked []choices.Choice
	bell := model.Permanent(model.CopiableValues{
		Name: "Bell", Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{model.Whenever(model.BeginningOf(model.You(), model.StepPostcombatMain), effect)},
	})
	g := mustNewMainPhaseWith(t, picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != action {
			return nil
		}
		asked = append(asked, c)
		return pick
	}}, bell)
	engine.PutOntoBattlefield(g, 0, "Bell")
	for _, name := range others {
		engine.PutOntoBattlefield(g, 1, name)
	}
	mustPassUntil(t, g, 1, model.StepPostcombatMain)
	return g, &asked
}

func destroyCreature(text string) model.Mode {
	return model.NewMode(text, model.On(model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}),
		func(ctx model.Ctx, ids []model.ObjectID) { ctx.Destroy(ids...) }))
}

func gainOne(text string) model.Mode {
	return model.NewMode(text, model.Do(func(ctx model.Ctx) { ctx.GainLife(1, ctx.You()) }))
}

// TestRule700_2d_AModeIsChosenAgainWhenTooFewCanBe checks 700.2d, 603.3c: "choose three, you may choose the same mode more than once" is chosen with one mode that can be,
// that one three times.
func TestRule700_2d_AModeIsChosenAgainWhenTooFewCanBe(t *testing.T) {
	t.Parallel()

	g, _ := atPostcombatMain(t, model.ActionChooseMode, []int{0, 0, 0}, model.Choose(3, 3, destroyCreature("Destroy."), gainOne("Gain.")).MoreThanOnce())
	passAll(t, g)

	if got := g.Life(0); got != 43 {
		t.Errorf("Life(0) = %d, want 43: the only mode that can be chosen, three times", got)
	}
}

// TestRule700_2d_AModeMayBeChosenTwiceAmongAsManyAsAreAsked checks 700.2d, 603.3c: "choose two, you may choose the same mode more than once" among two modes
// lets its controller choose one of them twice.
func TestRule700_2d_AModeMayBeChosenTwiceAmongAsManyAsAreAsked(t *testing.T) {
	t.Parallel()

	five := model.NewMode("Gain five.", model.Do(func(ctx model.Ctx) { ctx.GainLife(5, ctx.You()) }))
	g, _ := atPostcombatMain(t, model.ActionChooseMode, []int{0, 0}, model.Choose(2, 2, gainOne("Gain."), five).MoreThanOnce())
	passAll(t, g)

	if got := g.Life(0); got != 42 {
		t.Errorf("Life(0) = %d, want 42", got)
	}
}

// TestRule700_2b_OnlyTheModesThatCanBeChosenAreOffered checks 700.2b, 603.3c: a player chooses at most as many modes as can be chosen, fewer than the text allows
// when a mode has no legal target.
func TestRule700_2b_OnlyTheModesThatCanBeChosenAreOffered(t *testing.T) {
	t.Parallel()

	_, asked := atPostcombatMain(t, model.ActionChooseMode, nil, model.Choose(1, 3, destroyCreature("Destroy."), gainOne("Gain."), gainOne("Gain again.")))

	if len(*asked) != 1 || (*asked)[0].Most != 2 || len((*asked)[0].Options) != 2 {
		t.Errorf("choices of modes = %+v, want one, of up to the 2 modes that can be chosen", *asked)
	}
}

// TestRule601_2c_UpToMoreTargetsThanThereAre checks 601.2c, 603.3d: "up to three target creatures" with two creatures has its controller choose at most two.
func TestRule601_2c_UpToMoreTargetsThanThereAre(t *testing.T) {
	t.Parallel()

	creatures := model.UpTo(3, model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}))
	_, asked := atPostcombatMain(t, model.ActionTarget, nil, model.On(creatures, func(model.Ctx, []model.ObjectID) {}), "Grizzly Bears", "Hill Giant")

	if len(*asked) != 1 || (*asked)[0].Most != 2 {
		t.Errorf("choices of targets = %+v, want one, of up to the 2 creatures", *asked)
	}
}

// TestRule115_1_ACardInExileCanBeTargeted checks 115.1: a spell that targets a card in exile offers the cards there, and acts on the one chosen.
func TestRule115_1_ACardInExileCanBeTargeted(t *testing.T) {
	t.Parallel()

	recall := instant("Recall", model.On(model.TargetCardIn(model.ZoneExile, model.ObjectFilter{}),
		func(ctx model.Ctx, ids []model.ObjectID) { ctx.PutOntoBattlefield(model.Entering{}, ids...) }))
	g := mustNewMainPhaseWith(t, nil, recall)
	giant := model.TargetObject(exiled(g, 1, "Hill Giant"))
	card := engine.PutInHand(g, 0, "Recall")[0]
	if got := g.CastOptions(0, card, engine.CastChoices{}).Modes; len(got) != 1 || !slices.Equal(got[0].Targets[0].Candidates, []model.Target{giant}) {
		t.Fatalf("CastOptions(Recall).Modes = %+v, want the Hill Giant in exile as the only candidate", got)
	}

	mustCastWith(t, g, 0, "Recall", engine.CastChoices{Targets: oneEach(giant)})
	passAll(t, g)

	if got := len(g.Exile()); got != 0 {
		t.Errorf("len(Exile()) = %d, want 0", got)
	}
}

// TestCandidatesAreListedPlayersFirstAndGraveyardsInSeatOrder checks the order of Game.CastOptions' candidates, which no rule gives and a Chooser chooses by index (#277):
// players before permanents, and the cards of the graveyards in seat order.
func TestCandidatesAreListedPlayersFirstAndGraveyardsInSeatOrder(t *testing.T) {
	t.Parallel()

	bolt := instant("Bolt", model.On(model.AnyTarget(), func(model.Ctx, []model.Recipient) {}))
	raise := instant("Raise", model.On(model.TargetCardIn(model.ZoneGraveyard, model.ObjectFilter{}), func(model.Ctx, []model.ObjectID) {}))
	cfg, decks := testConfig(t, bolt, raise)
	g := mustNewGameFrom(t, cfg, decks[:2])
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.PutInGraveyard(g, 1, "Hill Giant")
	engine.PutInGraveyard(g, 0, "Grizzly Bears")
	candidates := func(name string) []model.Target {
		modes := g.CastOptions(0, engine.PutInHand(g, 0, name)[0], engine.CastChoices{}).Modes
		if len(modes) != 1 {
			t.Fatalf("CastOptions(%s).Modes = %+v, want one", name, modes)
		}
		return modes[0].Targets[0].Candidates
	}

	want := []model.Target{model.TargetPlayer(0), model.TargetPlayer(1), model.TargetObject(bears)}
	if got := candidates("Bolt"); !slices.Equal(got, want) {
		t.Errorf("candidates of Bolt = %v, want %v", got, want)
	}
	var cards []model.ObjectID
	for _, c := range candidates("Raise") {
		cards = append(cards, c.Object)
	}
	if got, want := names(g, cards), []string{"Grizzly Bears", "Hill Giant"}; !slices.Equal(got, want) {
		t.Errorf("candidates of Raise = %q, want %q", got, want)
	}
}

// TestRule702_11b_HexproofIsJudgedByThePermanentsController checks 702.11b: Gladecover Scout, owned by player 0 and controlled by player 1 through Control Magic,
// can't be the target of player 0's spell.
func TestRule702_11b_HexproofIsJudgedByThePermanentsController(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	scout := engine.PutOntoBattlefield(g, 0, "Gladecover Scout")
	mustAttach(t, g, engine.PutOntoBattlefield(g, 1, "Control Magic"), scout)
	id := engine.PutInHand(g, 0, "Swords to Plowshares")[0]
	engine.AddMana(g, 0, model.ColorWhite)

	err := g.CastSpell(0, id, engine.CastChoices{Targets: oneEach(model.TargetObject(scout))})

	if !errors.Is(err, engine.ErrIllegalTarget) {
		t.Errorf("CastSpell(0, Swords to Plowshares, Gladecover Scout they own) error = %v, want %v", err, engine.ErrIllegalTarget)
	}
}

// TestRule107_3a_WhatAnAbilityCanTargetDependsOnX checks 107.3a, 602.2b: X is announced before the targets of an activated ability are chosen,
// so what can be one can depend on it.
func TestRule107_3a_WhatAnAbilityCanTargetDependsOnX(t *testing.T) {
	t.Parallel()

	small := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Where: func(v model.View, o model.Object) bool { return o.Power <= v.X() }}
	zapper := model.Permanent(model.CopiableValues{
		Name: "Zapper", Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{model.ActivatedAbility{
			Cost:   model.Cost{Mana: model.ManaCost{X: 1}},
			Effect: model.On(model.TargetPermanent(small), func(model.Ctx, []model.ObjectID) {}),
		}},
	})
	g := mustNewMainPhaseWith(t, nil, zapper)
	id := engine.PutOntoBattlefield(g, 0, "Zapper")
	engine.PutOntoBattlefield(g, 1, "Hill Giant")

	for x, want := range map[int]int{2: 0, 3: 1} {
		if got := len(g.ActivationOptions(0, id, engine.AbilityAt(g, id, 0), engine.CastChoices{X: x}).Modes); got != want {
			t.Errorf("modes that can be chosen with X = %d: %d, want %d", x, got, want)
		}
	}
	engine.AddMana(g, 0, model.ColorRed)
	engine.AddMana(g, 0, model.ColorRed)
	engine.AddMana(g, 0, model.ColorRed)
	giant := g.Permanents(1)[0]
	if err := g.ActivateAbility(0, id, 0, engine.CastChoices{X: 3, Targets: oneEach(model.TargetObject(giant))}); err != nil {
		t.Errorf("ActivateAbility(0, Zapper) with X = 3 targeting Hill Giant returned unexpected error: %v", err)
	}
}

// TestRule603_3d_AnAbilityTargetingAnotherPermanentIsRemovedWhenItsSourceIsTheOnlyOne checks 603.3d: Hostage Taker's "exile another target creature or artifact" can't target
// Hostage Taker, its source, so with no other creature or artifact the ability has no legal target and is removed from the stack.
func TestRule603_3d_AnAbilityTargetingAnotherPermanentIsRemovedWhenItsSourceIsTheOnlyOne(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	mustCastID(t, g, 0, engine.PutInHand(g, 0, "Hostage Taker")[0], engine.CastChoices{}, U, B, B, B)

	passAll(t, g)

	if got, mine := names(g, g.Stack()), names(g, g.Permanents(0)); len(got) != 0 || !slices.Equal(mine, []string{"Hostage Taker"}) {
		t.Errorf("Stack() = %q, Permanents(0) = %q, want the ability removed and Hostage Taker alone", got, mine)
	}
}

// TestRule107_3m_AnAbilityTriggeredAsItsSourceEntersTargetsByTheXOfTheSpell checks 107.3m, 603.3d: what the ability of a permanent cast with X = 3 can target,
// "another creature with power X or less", is told with that X.
func TestRule107_3m_AnAbilityTriggeredAsItsSourceEntersTargetsByTheXOfTheSpell(t *testing.T) {
	t.Parallel()

	small := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Another: true, Where: func(v model.View, o model.Object) bool { return o.Power <= v.X() }}
	warden := model.Permanent(model.CopiableValues{
		Name: "Warden", ManaCost: model.ManaCost{X: 1}, Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1,
		Abilities: []model.Ability{model.Whenever(model.Enters(model.This()), model.On(model.TargetPermanent(small), func(model.Ctx, []model.ObjectID) {}))},
	})
	g := mustNewMainPhaseWith(t, nil, warden)
	giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	mustCastWith(t, g, 0, "Warden", engine.CastChoices{X: 3}, model.ColorGreen, model.ColorGreen, model.ColorGreen)

	passAll(t, g)

	stack := g.Stack()
	if len(stack) != 1 || !slices.Equal(g.Targets(stack[0]), []model.Target{model.TargetObject(giant)}) {
		t.Errorf("Stack() = %q, want the ability of the Warden targeting Hill Giant", names(g, stack))
	}
}

// TestOptionsAreNoneForAnAbilityOnTheStack checks Game.CastOptions (#248): an ability on the stack is no card to cast.
func TestOptionsAreNoneForAnAbilityOnTheStack(t *testing.T) {
	t.Parallel()

	g, _ := atPostcombatMain(t, model.ActionTarget, nil, model.Do(func(model.Ctx) {}))
	ability := g.Stack()[0]

	if got := g.CastOptions(0, ability, engine.CastChoices{}); len(got.Modes) != 0 {
		t.Errorf("CastOptions(0, an ability on the stack) = %+v, want none", got)
	}
}

// TestTargetsAndModesAreNoneForWhatHasNone checks the reads of targets and modes (#277): a spell that isn't modal has no modes, and an ID no object has neither.
func TestTargetsAndModesAreNoneForWhatHasNone(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := mustCastWith(t, g, 0, "Grizzly Bears", engine.CastChoices{}, model.ColorColorless, model.ColorGreen)

	if got := g.Modes(bears); got != nil {
		t.Errorf("Modes(Grizzly Bears) = %v, want none", got)
	}
	const unknown model.ObjectID = 1 << 20
	if targets, modes := g.Targets(unknown), g.Modes(unknown); targets != nil || modes != nil {
		t.Errorf("Targets and Modes of an ID no object has = %v, %v, want none", targets, modes)
	}
}

// TestAnErrorNamesAnUnknownObjectByItsID checks that the error of an act on an ID no object has names that ID, where it names any other object by its name (#21).
func TestAnErrorNamesAnUnknownObjectByItsID(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	const unknown model.ObjectID = 1 << 20

	err := g.CastSpell(0, unknown, engine.CastChoices{})

	if want := fmt.Sprintf("object %d", unknown); err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("CastSpell(0, %d) error = %v, want one naming %q", unknown, err, want)
	}
}
