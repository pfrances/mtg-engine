package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

const (
	bloodbraid = "Bloodbraid Elf"
	lightUp    = "Light Up the Stage"
	bears      = "Grizzly Bears"
)

// cascadeFrom has player 0 cast Bloodbraid Elf, with the cards on top of their library, the last one given on top, and everyone pass until its cascade trigger resolved.
// The players choose as the chooser does, nil being DefaultChooser. set puts the game as the test needs it before Bloodbraid Elf is cast; it may be nil.
func cascadeFrom(t *testing.T, chooser engine.Chooser, set func(*engine.Game), library ...string) *engine.Game {
	t.Helper()

	g := mustNewGameInMainPhaseWith(t, chooser)
	engine.PutOnTopOfLibrary(g, 0, library...)
	if set != nil {
		set(g)
	}
	mustCastWith(t, g, 0, bloodbraid, engine.CastChoices{}, model.ColorRed, model.ColorGreen, model.ColorColorless, model.ColorColorless)
	passAll(t, g) // the cascade trigger is put on the stack above Bloodbraid Elf as player 0 receives priority, and everyone passes it
	return g
}

// declines is the chooser of a player who doesn't cast what an effect has them cast, and chooses everything else as DefaultChooser does.
func declines() engine.Chooser {
	return picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionCast {
			return []int{}
		}
		return nil
	}}
}

// bottomOfLibrary returns the names of the n cards at the bottom of player 0's library, in alphabetical order, which a random order puts in no other.
func bottomOfLibrary(g *engine.Game, n int) []string {
	bottom := names(g, g.Library(0)[:n])
	slices.Sort(bottom)
	return bottom
}

// TestRule608_2g_CascadeCastsTheSpellAboveTheResolvingOne checks 608.2g, 117.1a, 702.85a: cascade has player 0 cast Light Up the Stage, a sorcery, as it resolves,
// with the stack not empty: no timing restriction applies, the spell goes on the stack above Bloodbraid Elf, and the cascade ability resolves in full.
func TestRule608_2g_CascadeCastsTheSpellAboveTheResolvingOne(t *testing.T) {
	t.Parallel()

	g := cascadeFrom(t, nil, nil, lightUp, "Forest", "Island")
	if got := names(g, g.Stack()); !slices.Equal(got, []string{bloodbraid, lightUp}) {
		t.Errorf("Stack() = %q, want Light Up the Stage above Bloodbraid Elf", got)
	}
	if p, ok := engine.PriorityPlayer(g); !ok || p != 0 {
		t.Errorf("PriorityPlayer() = %d, %t, want player 0, who receives priority once the cascade has resolved", p, ok)
	}
}

// TestRule608_2g_NoPlayerReceivesPriorityAfterASpellIsCastDuringAResolution checks 608.2g, 603.3, 702.85a: Path to Exile, cast by cascade, targets Venerated Rotpriest,
// whose ability triggers, but is put on the stack, with its target chosen, only once a player would receive priority: after the Forest cascade exiled is on the bottom of the library.
func TestRule608_2g_NoPlayerReceivesPriorityAfterASpellIsCastDuringAResolution(t *testing.T) {
	t.Parallel()

	var exiled [][]string // the cards in exile at each choice of a target for an ability
	watching := picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
		if o, _ := v.Object(c.Object); c.Purpose.Action == model.ActionTarget && o.Name == "Venerated Rotpriest" {
			exiled = append(exiled, names(v, v.Exile()))
		}
		return nil
	}}
	g := cascadeFrom(t, watching, func(g *engine.Game) { engine.PutOntoBattlefield(g, 1, "Venerated Rotpriest") }, "Path to Exile", "Forest")
	if got := names(g, g.Stack()); !slices.Equal(got, []string{bloodbraid, "Path to Exile", "Venerated Rotpriest"}) {
		t.Fatalf("Stack() = %q, want Venerated Rotpriest's ability above Path to Exile", got)
	}
	if len(exiled) != 1 || len(exiled[0]) != 0 {
		t.Errorf("the cards in exile as the target of Venerated Rotpriest's ability is chosen = %q, want one choice, with the Forest on the bottom of the library by then", exiled)
	}
}

// TestRule702_85a_CascadeExilesUntilANonlandCardThatCostsLessAndPutsTheRestOnTheBottom checks 702.85a, 401.4: lands and a card whose mana value isn't less than
// Bloodbraid Elf's are exiled and put on the bottom of the library, in a random order, and the card cast is not.
func TestRule702_85a_CascadeExilesUntilANonlandCardThatCostsLessAndPutsTheRestOnTheBottom(t *testing.T) {
	t.Parallel()

	g := cascadeFrom(t, nil, nil, "Mountain", lightUp, "Rout", "Forest")
	if got := bottomOfLibrary(g, 2); !slices.Equal(got, []string{"Forest", "Rout"}) {
		t.Errorf("the bottom of the library = %q, want Forest and Rout", got)
	}
	if got := g.Exile(); len(got) != 0 {
		t.Errorf("Exile() = %q, want no cards: the others were put on the bottom, and Light Up the Stage was cast", names(g, got))
	}
}

// TestRule608_2g_DecliningToCastPutsTheCardOnTheBottom checks 608.2g, 702.85a: the player may cast the card; if they don't, it is put on the bottom with the others.
func TestRule608_2g_DecliningToCastPutsTheCardOnTheBottom(t *testing.T) {
	t.Parallel()

	g := cascadeFrom(t, declines(), nil, lightUp, "Forest")
	if got := names(g, g.Stack()); !slices.Equal(got, []string{bloodbraid}) {
		t.Errorf("Stack() = %q, want only Bloodbraid Elf", got)
	}
	if got := bottomOfLibrary(g, 2); !slices.Equal(got, []string{"Forest", lightUp}) {
		t.Errorf("the bottom of the library = %q, want Forest and Light Up the Stage", got)
	}
}

// TestRule107_3b_CastWithoutPayingItsManaCostXIsZero checks 107.3b, 118.9: Walking Ballista, with {X}{X} in its mana cost, is cast for free with X = 0,
// so it enters with no counters and, as a 0/0, is put into its owner's graveyard (704.5f).
func TestRule107_3b_CastWithoutPayingItsManaCostXIsZero(t *testing.T) {
	t.Parallel()

	g := cascadeFrom(t, nil, nil, "Walking Ballista")
	if got := names(g, g.Stack()); !slices.Equal(got, []string{bloodbraid, "Walking Ballista"}) {
		t.Fatalf("Stack() = %q, want Walking Ballista above Bloodbraid Elf", got)
	}
	passAll(t, g)
	if got := names(g, g.Graveyard(0)); !slices.Equal(got, []string{"Walking Ballista"}) {
		t.Errorf("Graveyard(0) = %q, want Walking Ballista, which entered with no counters", got)
	}
}

// TestRule118_9d_CastWithoutPayingItsManaCostTheTotalCostStillAppliesCostEffects checks 118.9d, 601.2f, 601.2h: Trinisphere makes each spell cost at least {3}
// even cast without paying its mana cost: with no mana the spell can't be cast, and with three it is, and they are spent.
func TestRule118_9d_CastWithoutPayingItsManaCostTheTotalCostStillAppliesCostEffects(t *testing.T) {
	t.Parallel()

	trinisphere := func(g *engine.Game) { engine.PutOntoBattlefield(g, 1, "Trinisphere") }
	g := cascadeFrom(t, nil, trinisphere, lightUp)
	if got := names(g, g.Stack()); !slices.Equal(got, []string{bloodbraid}) {
		t.Errorf("Stack() = %q, want Light Up the Stage not cast without the {3} to pay", got)
	}
	if got := bottomOfLibrary(g, 1); !slices.Equal(got, []string{lightUp}) {
		t.Errorf("the bottom of the library = %q, want the card that wasn't cast", got)
	}

	g = cascadeFrom(t, nil, func(g *engine.Game) {
		trinisphere(g)
		for range 3 {
			engine.PutOntoBattlefield(g, 0, "Forest") // untapped lands, whose mana abilities the player activates as they pay (601.2g)
		}
	}, lightUp)
	if got := names(g, g.Stack()); !slices.Equal(got, []string{bloodbraid, lightUp}) {
		t.Errorf("Stack() = %q, want Light Up the Stage cast, for {3}", got)
	}
	for _, id := range g.Permanents(0) {
		if g.Name(id) == "Forest" && !isTapped(g, id) {
			t.Errorf("a Forest is untapped, want all three tapped for mana to pay the {3}")
		}
	}
}

// TestRule608_2g_CascadeCastsTheSpellInAnotherPlayersTurn checks 608.2g, 109.5, 702.85a: player 1 casts Bloodbraid Elf on player 0's turn, through Vedalken Orrery,
// and it is player 1 whom its cascade has cast Light Up the Stage, as their spell.
func TestRule608_2g_CascadeCastsTheSpellInAnotherPlayersTurn(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 1, "Vedalken Orrery")
	engine.PutOnTopOfLibrary(g, 1, lightUp)
	mustPassToPlayer(t, g, 1)
	mustCastWith(t, g, 1, bloodbraid, engine.CastChoices{}, model.ColorRed, model.ColorGreen, model.ColorColorless, model.ColorColorless)
	passAll(t, g) // the cascade trigger resolves
	if got := names(g, g.Stack()); !slices.Equal(got, []string{bloodbraid, lightUp}) {
		t.Fatalf("Stack() = %q, want Light Up the Stage above Bloodbraid Elf", got)
	}
	if o, _ := g.Object(lastIn(g.Stack())); o.Controller != 1 {
		t.Errorf("the controller of Light Up the Stage = %d, want 1", o.Controller)
	}
}

// TestRule601_2g_CastDuringAResolutionActivatesManaAbilitiesToPay checks 601.2g, 608.2g, 605.3: Thalia, Guardian of Thraben makes noncreature spells cost {1} more, so cascade's
// Light Up the Stage costs {1}, which the player pays by tapping a Mountain: a mana ability, which doesn't use the stack. Only the land needed is tapped.
// With no land to tap, the cast is impossible, and the lands tapped for a cast that fails are untapped again.
func TestRule601_2g_CastDuringAResolutionActivatesManaAbilitiesToPay(t *testing.T) {
	t.Parallel()

	var mountains []model.ObjectID
	g := cascadeFrom(t, nil, func(g *engine.Game) {
		engine.PutOntoBattlefield(g, 0, "Thalia, Guardian of Thraben")
		mountains = append(mountains, engine.PutOntoBattlefield(g, 0, "Mountain"), engine.PutOntoBattlefield(g, 0, "Mountain"))
	}, lightUp)
	if got := names(g, g.Stack()); !slices.Equal(got, []string{bloodbraid, lightUp}) {
		t.Fatalf("Stack() = %q, want Light Up the Stage cast, for {1}", got)
	}
	if tapped := isTapped(g, mountains[0]) != isTapped(g, mountains[1]); !tapped {
		t.Errorf("the Mountains are tapped: %t, %t, want exactly one", isTapped(g, mountains[0]), isTapped(g, mountains[1]))
	}

	g = cascadeFrom(t, nil, func(g *engine.Game) {
		engine.PutOntoBattlefield(g, 1, "Trinisphere")
		mountains = []model.ObjectID{engine.PutOntoBattlefield(g, 0, "Mountain"), engine.PutOntoBattlefield(g, 0, "Mountain")}
	}, lightUp)
	if got := names(g, g.Stack()); !slices.Equal(got, []string{bloodbraid}) {
		t.Errorf("Stack() = %q, want Light Up the Stage not cast with two lands for {3}", got)
	}
	if isTapped(g, mountains[0]) || isTapped(g, mountains[1]) {
		t.Errorf("the Mountains are tapped for a cast that failed, want them untapped")
	}
	if got := g.ManaInPool(0, model.ColorRed); got != 0 {
		t.Errorf("ManaInPool(0, red) = %d, want 0: the mana of a cast that failed is gone", got)
	}
}

// TestRule101_2_CastWithoutPayingItsManaCostProhibitionsStillApply checks 101.2, 601.3: Drannith Magistrate keeps its controller's opponent from casting Light Up the Stage
// from exile, though an effect has them cast it: it is put on the bottom of the library.
func TestRule101_2_CastWithoutPayingItsManaCostProhibitionsStillApply(t *testing.T) {
	t.Parallel()

	g := cascadeFrom(t, nil, func(g *engine.Game) { engine.PutOntoBattlefield(g, 1, "Drannith Magistrate") }, lightUp)
	if got := names(g, g.Stack()); !slices.Equal(got, []string{bloodbraid}) {
		t.Errorf("Stack() = %q, want Light Up the Stage not cast", got)
	}
	if got := bottomOfLibrary(g, 1); !slices.Equal(got, []string{lightUp}) {
		t.Errorf("the bottom of the library = %q, want Light Up the Stage", got)
	}
}

// TestRule601_2c_SpellCastDuringAResolutionHasItsTargetsChosenThroughTheChooser checks 601.2c, 608.2g: Swords to Plowshares, cast by cascade, has the player choose
// its target among the creatures, as the Chooser does, and one is needed: with none it can't be cast.
func TestRule601_2c_SpellCastDuringAResolutionHasItsTargetsChosenThroughTheChooser(t *testing.T) {
	t.Parallel()

	var second model.ObjectID
	pickSecond := picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionTarget {
			return indexes(c, second)
		}
		return nil
	}}
	g := cascadeFrom(t, pickSecond, func(g *engine.Game) {
		engine.PutOntoBattlefield(g, 1, bears)
		second = engine.PutOntoBattlefield(g, 2, bears)
	}, "Swords to Plowshares")
	swords := g.Stack()[len(g.Stack())-1]
	if got := g.Name(swords); got != "Swords to Plowshares" {
		t.Fatalf("Name(top of the Stack()) = %q, want Swords to Plowshares", got)
	}
	if got := g.Targets(swords); !slices.Equal(got, []model.Target{model.TargetObject(second)}) {
		t.Errorf("Targets(Swords to Plowshares) = %v, want the creature the Chooser chose", got)
	}

	g = cascadeFrom(t, nil, nil, "Swords to Plowshares")
	if got := names(g, g.Stack()); !slices.Equal(got, []string{bloodbraid}) {
		t.Errorf("Stack() without a creature to target = %q, want Swords to Plowshares not cast", got)
	}
}

// TestRule601_2b_SpellCastDuringAResolutionHasItsModeChosenThroughTheChooser checks 601.2b, 700.2, 608.2g: Heartless Act, cast by cascade, has the player choose
// its mode, then the targets of that mode.
func TestRule601_2b_SpellCastDuringAResolutionHasItsModeChosenThroughTheChooser(t *testing.T) {
	t.Parallel()

	secondMode := picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionChooseMode {
			return []int{1}
		}
		return nil
	}}
	g := cascadeFrom(t, secondMode, func(g *engine.Game) { engine.PutOntoBattlefield(g, 1, bears) }, "Heartless Act")
	act := g.Stack()[len(g.Stack())-1]
	if got := g.Modes(act); !slices.Equal(got, []int{1}) {
		t.Errorf("Modes(Heartless Act) = %v, want the second", got)
	}
}

// TestRule601_2b_SpellCastDuringAResolutionIsCastInTheFormTheChooserChose checks 601.2b, 601.3e, 716.3a: Bonecrusher Giant, cast by cascade, is cast as the creature
// or as Stomp, its Adventure, as the player chooses, whose mana value is the one the resulting spell has.
func TestRule601_2b_SpellCastDuringAResolutionIsCastInTheFormTheChooserChose(t *testing.T) {
	t.Parallel()

	stomp := picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionCast {
			for i, o := range c.Options {
				if o.Form == model.FormAdventure {
					return []int{i}
				}
			}
		}
		return nil
	}}
	g := cascadeFrom(t, stomp, nil, "Bonecrusher Giant")
	if got := names(g, g.Stack()); !slices.Equal(got, []string{bloodbraid, "Stomp"}) {
		t.Errorf("Stack() = %q, want Stomp above Bloodbraid Elf", got)
	}
}

// TestRule601_2b_AFormOptionSaysItsFormAndName checks 601.2b, 601.3e, 716.2: the player choosing the form Bonecrusher Giant is cast in is offered the creature and Stomp,
// each as the form it is, with the name it has in it.
func TestRule601_2b_AFormOptionSaysItsFormAndName(t *testing.T) {
	t.Parallel()

	var got []choices.Option
	recording := picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionCast {
			got = c.Options
		}
		return nil
	}}
	cascadeFrom(t, recording, nil, "Bonecrusher Giant")
	want := []choices.Option{
		{Kind: choices.OptionKindForm, Number: 0, Form: model.FormNormal, Text: "Bonecrusher Giant"},
		{Kind: choices.OptionKindForm, Number: 1, Form: model.FormAdventure, Text: "Stomp"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("the options to cast Bonecrusher Giant in = %+v, want %+v", got, want)
	}
}

// TestAChoiceMadeAsAnAbilityResolvesIsForThatAbility checks that the choice of the form Bonecrusher Giant is cast in by cascade names the cascade ability resolving,
// the top of the stack, and not the card cast: [choices.Choice]'s Object is "the spell or ability resolving", as #61 decided when it had a spell cast during
// a resolution make its choices through the Chooser.
func TestAChoiceMadeAsAnAbilityResolvesIsForThatAbility(t *testing.T) {
	t.Parallel()

	var object, resolving model.ObjectID
	recording := picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionCast && len(c.Options) > 0 && c.Options[0].Kind == choices.OptionKindForm {
			object, resolving = c.Object, lastIn(v.Stack())
		}
		return nil
	}}
	cascadeFrom(t, recording, nil, "Bonecrusher Giant")
	if resolving == 0 {
		t.Fatal("no choice of the form Bonecrusher Giant is cast in, want one")
	}
	if object != resolving {
		t.Errorf("the choice of the form is for object %d, want %d, the cascade ability resolving", object, resolving)
	}
}

// TestRule601_2h_SpellCastDuringAResolutionHasItsAdditionalCostPaid checks 601.2b, 601.2h, 118.8, 701.21a: Embrace Oblivion, cast by cascade without paying its mana cost,
// still has its additional cost paid: the player sacrifices a creature, which they must have, chosen among their own creatures as a sacrifice.
func TestRule601_2h_SpellCastDuringAResolutionHasItsAdditionalCostPaid(t *testing.T) {
	t.Parallel()

	var mine, theirs model.ObjectID
	var purposes []model.Purpose // of the choices of what to sacrifice: player 0's creatures, without player 1's, which Embrace Oblivion may target
	sacrificing := picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if at := indexes(c, mine, theirs); at[0] >= 0 && at[1] < 0 {
			purposes = append(purposes, c.Purpose)
			return at[:1]
		}
		return nil
	}}
	g := cascadeFrom(t, sacrificing, func(g *engine.Game) {
		mine = engine.PutOntoBattlefield(g, 0, bears)
		engine.PutOntoBattlefield(g, 0, "Hill Giant")
		theirs = engine.PutOntoBattlefield(g, 1, bears)
	}, "Embrace Oblivion")
	if got := names(g, g.Stack()); !slices.Equal(got, []string{bloodbraid, "Embrace Oblivion"}) {
		t.Fatalf("Stack() = %q, want Embrace Oblivion above Bloodbraid Elf", got)
	}
	if slices.Contains(g.Permanents(0), mine) {
		t.Errorf("Permanents(0) = %q, want the creature sacrificed for the additional cost gone", names(g, g.Permanents(0)))
	}
	if want := []model.Purpose{{Action: model.ActionSacrifice}}; !slices.Equal(purposes, want) {
		t.Errorf("the purposes of the choices of what to sacrifice = %+v, want %+v: the additional cost is a sacrifice", purposes, want)
	}

	g = cascadeFrom(t, nil, func(g *engine.Game) { engine.PutOntoBattlefield(g, 1, bears) }, "Embrace Oblivion")
	if got := names(g, g.Stack()); !slices.Equal(got, []string{bloodbraid}) {
		t.Errorf("Stack() without a creature to sacrifice = %q, want Embrace Oblivion not cast", got)
	}
}

// TestRule601_2b_TheCreatureChosenForAnAdditionalCostIsNotSacrificed checks 601.2b, 608.2g, 118.8: Close Encounter, cast by cascade, has player 0 choose a creature they control
// for its additional cost, a choice that isn't one of what to sacrifice: the creature stays.
func TestRule601_2b_TheCreatureChosenForAnAdditionalCostIsNotSacrificed(t *testing.T) {
	t.Parallel()

	var mine []model.ObjectID
	var purposes []model.Purpose
	choosing := picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if len(mine) == 2 && len(c.Options) == 2 && !slices.Contains(indexes(c, mine...), -1) && c.Purpose.Action != model.ActionTarget {
			purposes = append(purposes, c.Purpose)
		}
		return nil
	}}
	g := cascadeFrom(t, choosing, func(g *engine.Game) {
		mine = []model.ObjectID{engine.PutOntoBattlefield(g, 0, bears), engine.PutOntoBattlefield(g, 0, "Hill Giant")}
	}, "Close Encounter")
	if got := names(g, g.Stack()); !slices.Equal(got, []string{bloodbraid, "Close Encounter"}) {
		t.Fatalf("Stack() = %q, want Close Encounter above Bloodbraid Elf", got)
	}
	if want := []model.Purpose{{}}; !slices.Equal(purposes, want) {
		t.Errorf("the purposes of the choices between player 0's creatures = %+v, want %+v", purposes, want)
	}
	if got := names(g, g.Permanents(0)); !slices.Equal(got, []string{bears, "Hill Giant"}) {
		t.Errorf("Permanents(0) = %q, want both creatures: the one chosen isn't sacrificed", got)
	}
}

// TestRule601_2c_SpellCastDuringAResolutionWithoutALegalTargetHasNothingElseChosen checks 601.2c, 601.2h, 608.2g: Embrace Oblivion, cast by cascade with no creature to target,
// isn't cast, so player 0 isn't asked which of their artifacts to sacrifice for its additional cost.
func TestRule601_2c_SpellCastDuringAResolutionWithoutALegalTargetHasNothingElseChosen(t *testing.T) {
	t.Parallel()

	asked := 0
	watching := picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionSacrifice {
			asked++
		}
		return nil
	}}
	g := cascadeFrom(t, watching, func(g *engine.Game) {
		engine.PutOntoBattlefield(g, 0, "Sol Ring")
		engine.PutOntoBattlefield(g, 0, "Arcane Signet")
	}, "Embrace Oblivion")
	if got := names(g, g.Stack()); !slices.Equal(got, []string{bloodbraid}) {
		t.Errorf("Stack() = %q, want Embrace Oblivion not cast", got)
	}
	if asked != 0 {
		t.Errorf("player 0 was asked %d times what to sacrifice, want 0: the spell has no legal target", asked)
	}
}

const carnosaur = "Trumpeting Carnosaur"

var carnosaurMana = []model.Color{model.ColorRed, model.ColorRed, model.ColorColorless, model.ColorColorless, model.ColorColorless, model.ColorColorless} //nolint:gochecknoglobals // read-only

// discoverFrom has player 0 cast Trumpeting Carnosaur, with the cards on top of their library, the last one given on top, and everyone pass until its discover 5 resolved.
func discoverFrom(t *testing.T, chooser engine.Chooser, library ...string) *engine.Game {
	t.Helper()

	g := mustNewGameInMainPhaseWith(t, chooser)
	engine.PutOnTopOfLibrary(g, 0, library...)
	mustCastWith(t, g, 0, carnosaur, engine.CastChoices{}, carnosaurMana...)
	passAll(t, g) // the creature spell resolves
	passAll(t, g) // the discover trigger goes on the stack and resolves
	return g
}

// TestRule701_57a_DiscoverCastsTheCardWithoutPayingItsManaCost checks 701.57a, 608.2g: discover 5 exiles cards until a nonland card with mana value 5 or less,
// skipping lands and Void Winnower, with mana value 9, and has player 0 cast it without paying its mana cost: it goes on the stack, and the others on the bottom of the library.
func TestRule701_57a_DiscoverCastsTheCardWithoutPayingItsManaCost(t *testing.T) {
	t.Parallel()

	g := discoverFrom(t, nil, "Rout", "Void Winnower", "Island")
	if got := names(g, g.Stack()); !slices.Equal(got, []string{"Rout"}) {
		t.Errorf("Stack() = %q, want Rout, a sorcery cast with the Carnosaur's ability gone", got)
	}
	if got := bottomOfLibrary(g, 2); !slices.Equal(got, []string{"Island", "Void Winnower"}) {
		t.Errorf("the bottom of the library = %q, want Island and Void Winnower", got)
	}
}

// TestRule701_57a_DiscoverPutsTheCardIntoHandIfItIsNotCast checks 701.57a: a card that isn't cast is put into its owner's hand, and the others on the bottom.
func TestRule701_57a_DiscoverPutsTheCardIntoHandIfItIsNotCast(t *testing.T) {
	t.Parallel()

	g := discoverFrom(t, declines(), "Rout", "Island")
	if got := len(g.Stack()); got != 0 {
		t.Errorf("len(Stack()) = %d, want 0: nothing was cast", got)
	}
	if got := g.Hand(0); !slices.ContainsFunc(g.Hand(0), func(id model.ObjectID) bool { return g.Name(id) == "Rout" }) {
		t.Errorf("Hand(0) = %q, want Rout, discovered", names(g, got))
	}
	if got := bottomOfLibrary(g, 1); !slices.Equal(got, []string{"Island"}) {
		t.Errorf("the bottom of the library = %q, want Island", got)
	}
}

// TestRule701_57b_DiscoverWithoutANonlandCardStillFinishes checks 701.57b, 701.57a: a library with only lands is exiled whole and put back on the bottom, and the player has discovered.
func TestRule701_57b_DiscoverWithoutANonlandCardStillFinishes(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.EmptyLibrary(g, 0)
	engine.PutOnTopOfLibrary(g, 0, "Island", "Forest")
	mustCastWith(t, g, 0, carnosaur, engine.CastChoices{}, carnosaurMana...)
	passAll(t, g)
	passAll(t, g)
	if got := bottomOfLibrary(g, 2); !slices.Equal(got, []string{"Forest", "Island"}) {
		t.Errorf("the library = %q, want the two lands", got)
	}
	if got := len(g.Exile()); got != 0 {
		t.Errorf("len(Exile()) = %d, want 0", got)
	}
}

// TestRule601_2b_OptionalCostIsOfferedOnlyIfItCanBePaid checks 601.2b, 601.2f, 608.2d: Rout, discovered, may be cast paying the {2} of its optional cost, which the player
// can't choose without the mana to pay it: with it floating they are asked whether to pay it, and the mana is spent; without, they are only asked whether to cast Rout.
func TestRule601_2b_OptionalCostIsOfferedOnlyIfItCanBePaid(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		mana      int
		wantAsked int
	}{"with_the_mana": {mana: 2, wantAsked: 2}, "without_the_mana": {mana: 0, wantAsked: 1}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			asked := 0
			g := mustNewGameInMainPhaseWith(t, picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
				if c.Purpose.Action == model.ActionCast {
					asked++ // whether to cast it, then whether to pay the optional cost
				}
				return nil
			}})
			engine.PutOnTopOfLibrary(g, 0, "Rout")
			mustCastWith(t, g, 0, carnosaur, engine.CastChoices{}, carnosaurMana...)
			passAll(t, g)
			for range test.mana {
				engine.AddMana(g, 0, model.ColorColorless)
			}
			passAll(t, g)
			if asked != test.wantAsked {
				t.Errorf("asked %d choices to cast Rout, want %d", asked, test.wantAsked)
			}
			if got := g.ManaInPool(0, model.ColorColorless); got != 0 {
				t.Errorf("ManaInPool(0, colorless) = %d, want 0: the {2} of the optional cost spent", got)
			}
			if got := names(g, g.Stack()); !slices.Equal(got, []string{"Rout"}) {
				t.Errorf("Stack() = %q, want Rout", got)
			}
		})
	}
}

// TestRule608_2d_ADeclinedOptionalCostIsNotPaid checks 601.2b, 608.2d: Rout, discovered with {C}{C} floating, is cast without the {2} of its optional cost, which player 0 declines to pay.
func TestRule608_2d_ADeclinedOptionalCostIsNotPaid(t *testing.T) {
	t.Parallel()

	asked := 0
	declining := picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionCast {
			return nil
		}
		if asked++; asked == 1 {
			return []int{0} // to cast Rout
		}
		return []int{} // to pay its optional cost
	}}
	g := mustNewGameInMainPhaseWith(t, declining)
	engine.PutOnTopOfLibrary(g, 0, "Rout")
	mustCastWith(t, g, 0, carnosaur, engine.CastChoices{}, carnosaurMana...)
	passAll(t, g)
	addManaToPlayer0(g, model.ColorColorless, model.ColorColorless)
	passAll(t, g)
	if got := names(g, g.Stack()); asked != 2 || !slices.Equal(got, []string{"Rout"}) {
		t.Fatalf("Stack() = %q after %d choices to cast Rout, want Rout after 2", got, asked)
	}
	if got := g.ManaInPool(0, model.ColorColorless); got != 2 {
		t.Errorf("ManaInPool(0, colorless) = %d, want 2: the optional cost was declined", got)
	}
}

// TestRule608_2d_CastDuringAResolutionWaitsForTheChoicesOfAGame checks 608.2d, 601.2b-c: in a game whose players choose later, the resolution of cascade waits for each choice
// casting needs, whether to cast, then the target, and goes on from there once it is made.
func TestRule608_2d_CastDuringAResolutionWaitsForTheChoicesOfAGame(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhaseWith(t, engine.Deferring{})
	engine.PutOnTopOfLibrary(g, 0, "Swords to Plowshares")
	creature := engine.PutOntoBattlefield(g, 1, bears)
	engine.PutOntoBattlefield(g, 2, bears)
	mustCastWith(t, g, 0, bloodbraid, engine.CastChoices{}, model.ColorRed, model.ColorGreen, model.ColorColorless, model.ColorColorless)
	passAll(t, g)
	var purposes []model.Action
	for {
		c, ok := engine.Waiting(g)
		if !ok {
			break
		}
		purposes = append(purposes, c.Purpose.Action)
		if err := g.Choose(g.WaitsOn().Player, []int{0}); err != nil {
			t.Fatalf("Choose([0]) returned unexpected error: %v", err)
		}
	}
	if want := []model.Action{model.ActionCast, model.ActionTarget}; !slices.Equal(purposes, want) {
		t.Errorf("purposes of the choices waited for = %v, want %v", purposes, want)
	}
	swords := g.Stack()[len(g.Stack())-1]
	if got := g.Targets(swords); g.Name(swords) != "Swords to Plowshares" || !slices.Equal(got, []model.Target{model.TargetObject(creature)}) {
		t.Errorf("top of the stack = %s targeting %v, want Swords to Plowshares targeting the creature", g.Name(swords), got)
	}
}

// isTapped reports whether the permanent is tapped.
func isTapped(g *engine.Game, id model.ObjectID) bool {
	tapped, _ := g.IsTapped(id)
	return tapped
}

// TestRule603_3_TriggerOfASpellCastDuringAResolutionWaitsForItsEnd checks 603.3, 608.2g, 601.2i: Inexorable Tide triggers as cascade has Light Up the Stage cast,
// but no player receives priority until the resolution is over, so the ability is put on the stack then, above the spell.
func TestRule603_3_TriggerOfASpellCastDuringAResolutionWaitsForItsEnd(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Inexorable Tide")
	engine.PutOnTopOfLibrary(g, 0, lightUp)
	mustCastWith(t, g, 0, bloodbraid, engine.CastChoices{}, model.ColorRed, model.ColorGreen, model.ColorColorless, model.ColorColorless)
	for range 6 {
		if slices.Contains(names(g, g.Stack()), lightUp) {
			break
		}
		passAll(t, g)
	}
	stack := names(g, g.Stack())
	if n := len(stack); n < 2 || !slices.Equal(stack[n-2:], []string{lightUp, "Inexorable Tide"}) {
		t.Errorf("Stack() = %q, want Light Up the Stage with the ability it triggered above it", stack)
	}
}

// TestRule702_85a_CascadeSeesTheCombinedManaValueOfASplitCard checks 702.85a, 708.4, 202.3: Far // Away has a mana value of 5 in the library, the sum of its halves', 2 and 3,
// which is not less than Bloodbraid Elf's 4, though each half costs less: it is exiled, not cast, and put on the bottom.
func TestRule702_85a_CascadeSeesTheCombinedManaValueOfASplitCard(t *testing.T) {
	t.Parallel()

	g := cascadeFrom(t, nil, nil, lightUp, "Far // Away")
	if got := names(g, g.Stack()); !slices.Equal(got, []string{bloodbraid, lightUp}) {
		t.Errorf("Stack() = %q, want Light Up the Stage cast, not Far // Away, whose mana value is 5", got)
	}
	if got := bottomOfLibrary(g, 1); !slices.Equal(got, []string{"Far // Away"}) {
		t.Errorf("the bottom of the library = %q, want Far // Away", got)
	}
}

// TestRule702_85a_CascadeDoesNotCastAFaceWhoseManaValueIsNotLess checks 702.85a, 712.8c: cascade exiles Valentin, Dean of the Vein, with a mana value of 1, less than
// Bloodbraid Elf's 4, but the resulting spell's must be less too: the player who would rather cast the back face, Lisette, Dean of the Root, with a mana value of 4, can't.
func TestRule702_85a_CascadeDoesNotCastAFaceWhoseManaValueIsNotLess(t *testing.T) {
	t.Parallel()

	backFace := picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if i := slices.IndexFunc(c.Options, func(o choices.Option) bool { return o.Form == model.FormBackFace }); i >= 0 {
			return []int{i}
		}
		return nil
	}}
	g := cascadeFrom(t, backFace, nil, valentin)
	if got := names(g, g.Stack()); !slices.Equal(got, []string{bloodbraid, valentin}) {
		t.Errorf("Stack() = %q, want Valentin above Bloodbraid Elf: Lisette's mana value isn't less than 4", got)
	}
}

// TestRule601_2g_OptionalCostIsPaidWithManaAbilities checks 601.2b, 601.2g, 608.2d: Rout, discovered, is cast with the {2} of its optional cost paid by tapping two Forests,
// which the player may choose to pay as they have the lands to.
func TestRule601_2g_OptionalCostIsPaidWithManaAbilities(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	forests := []model.ObjectID{engine.PutOntoBattlefield(g, 0, "Forest"), engine.PutOntoBattlefield(g, 0, "Forest")}
	engine.PutOnTopOfLibrary(g, 0, "Rout")
	mustCastWith(t, g, 0, carnosaur, engine.CastChoices{}, carnosaurMana...)
	passAll(t, g)
	passAll(t, g)
	if got := names(g, g.Stack()); !slices.Equal(got, []string{"Rout"}) {
		t.Fatalf("Stack() = %q, want Rout", got)
	}
	if !isTapped(g, forests[0]) || !isTapped(g, forests[1]) {
		t.Errorf("the Forests are tapped: %t, %t, want both, for the {2} of the optional cost", isTapped(g, forests[0]), isTapped(g, forests[1]))
	}
}

// TestRule608_2g_AnInstructionHasAPlayerCastACardFromAnotherPlayersGraveyard checks 608.2g, 108.3, 112.2: a resolving spell has player 0 cast a card from player 1's
// graveyard, which no permission "from your graveyard" would let them do. Player 0 is its controller, and player 1 still its owner.
func TestRule608_2g_AnInstructionHasAPlayerCastACardFromAnotherPlayersGraveyard(t *testing.T) {
	t.Parallel()

	rob := model.Instant(model.CopiableValues{
		Name: "Test Rob", Types: model.NewTypeSet(model.CardTypeInstant), ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlue: 1}},
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
			for _, p := range ctx.Opponents() {
				ctx.LetCastOneWithoutPaying(ctx.You(), ctx.Graveyard(p, model.ObjectFilter{}), model.AnySpell, model.AtLeast(0))
			}
		})}},
	})
	g := mustPerformStart(t, mustCatalog(t, rob), nil, []string{"Test Rob"}, []string{"Island"}, nil)
	engine.PutInGraveyard(g, 1, bears)

	mustCastWith(t, g, 0, "Test Rob", engine.CastChoices{}, model.ColorBlue)
	resolveStack(t, g)

	stolen := slices.IndexFunc(g.Permanents(0), func(id model.ObjectID) bool { return g.Name(id) == bears })
	if stolen < 0 {
		t.Fatalf("Permanents(0) = %q, want Grizzly Bears, cast from player 1's graveyard", names(g, g.Permanents(0)))
	}
	if o, _ := g.Object(g.Permanents(0)[stolen]); o.Owner != 1 || o.Controller != 0 {
		t.Errorf("Grizzly Bears' owner = %d and controller = %d, want 1 and 0", o.Owner, o.Controller)
	}
}
