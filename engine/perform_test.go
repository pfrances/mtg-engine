package engine_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule117_3d_PerformingPassPassesPriority checks 117.3d: the player who has priority passes it, and no other may.
func TestRule117_3d_PerformingPassPassesPriority(t *testing.T) {
	t.Parallel()

	g := mustPerformStart(t, mustCatalog(t), nil, nil, nil, nil)
	pass := g.Actions(0)[0]

	if err := g.Perform(1, pass); !errors.Is(err, engine.ErrNoPriority) {
		t.Errorf("Perform(1, pass) without priority error = %v, want %v", err, engine.ErrNoPriority)
	}
	mustPerform(t, g, pass)

	if p, ok := g.PriorityPlayer(); !ok || p != 1 {
		t.Errorf("PriorityPlayer() = %d, %t, want 1, true", p, ok)
	}
}

// TestRule712_9_PerformingALandPlayPlaysTheListedFace checks 116.2a, 712.9: the back face listed of a modal double-faced card is the one played.
func TestRule712_9_PerformingALandPlayPlaysTheListedFace(t *testing.T) {
	t.Parallel()

	g := mustPerformStart(t, mustCatalog(t), nil, []string{"Shatterskull Smashing"}, nil, nil)

	mustPerform(t, g, mustListed(t, g, engine.ActionKindPlayLand, g.Hand(0)[0]))

	if got := permanentNames(g, 0); !slices.Equal(got, []string{"Shatterskull, the Hammer Pass"}) {
		t.Errorf("Permanents(0) = %q, want Shatterskull, the Hammer Pass", got)
	}
}

// TestRule601_2b_PerformingACastAsksXAmongThoseAllowed checks 601.2b-c, 107.3a: against Void Winnower, X of Stroke of Genius is asked among the even values
// up to the six Islands' mana, payable or not before its target is chosen, and the one chosen is the spell's.
func TestRule601_2b_PerformingACastAsksXAmongThoseAllowed(t *testing.T) {
	t.Parallel()

	chooser := &asked{pick: func(_ *engine.Game, c engine.Choice) []int {
		if c.Purpose.Action == model.ActionChooseX {
			return []int{1}
		}
		return nil
	}}
	g := mustPerformStart(t, mustCatalog(t), chooser,
		[]string{"Stroke of Genius"}, slices.Repeat([]string{"Island"}, 6), []string{"Void Winnower"})

	stroke := g.Hand(0)[0]
	mustPerform(t, g, mustListed(t, g, engine.ActionKindCast, stroke))
	if got := chooser.about(model.ActionChooseX).Object; got != stroke {
		t.Errorf("X was asked about %d, want the spell's card %d", got, stroke)
	}
	passAll(g)

	want := []engine.Option{{Kind: engine.OptionKindNumber, Number: 0}, {Kind: engine.OptionKindNumber, Number: 2}, {Kind: engine.OptionKindNumber, Number: 4}, {Kind: engine.OptionKindNumber, Number: 6}}
	if got := chooser.about(model.ActionChooseX).Options; !slices.Equal(got, want) {
		t.Errorf("X was asked among %+v, want %+v", got, want)
	}
	if got := len(g.Hand(1)); got != 2 {
		t.Errorf("len(Hand(1)) = %d, want the 2 cards of X 2", got)
	}
}

// TestRule601_2c_PerformingACastAsksTheTargetsAndWhatItsAdditionalCostNames checks 601.2b-c, 118.8: Embrace Oblivion's target and the creature it sacrifices
// are the ones chosen.
func TestRule601_2c_PerformingACastAsksTheTargetsAndWhatItsAdditionalCostNames(t *testing.T) {
	t.Parallel()

	var giant, theirs model.ObjectID
	chooser := &asked{pick: func(_ *engine.Game, c engine.Choice) []int {
		if c.Purpose.Action == model.ActionTarget {
			return indexes(c, theirs)
		}
		if c.Purpose.Action == model.ActionSacrifice {
			return indexes(c, giant)
		}
		return nil
	}}
	g := mustPerformStart(t, mustCatalog(t), chooser,
		[]string{"Embrace Oblivion"}, []string{"Swamp", "Grizzly Bears", "Hill Giant"}, []string{"Grizzly Bears", "Hill Giant"})
	giant, theirs = lastPermanent(g), g.Permanents(1)[1]

	oblivion := g.Hand(0)[0]
	mustPerform(t, g, mustListed(t, g, engine.ActionKindCast, oblivion))
	if got := chooser.about(model.ActionSacrifice).Object; got != oblivion {
		t.Errorf("the sacrifice was asked about %d, want the spell's card %d", got, oblivion)
	}
	passAll(g)

	if got := permanentNames(g, 0); !slices.Equal(got, []string{"Swamp", "Grizzly Bears"}) {
		t.Errorf("Permanents(0) = %q, want the Hill Giant sacrificed", got)
	}
	if got := permanentNames(g, 1); !slices.Equal(got, []string{"Grizzly Bears"}) {
		t.Errorf("Permanents(1) = %q, want the Hill Giant destroyed", got)
	}
}

// TestRule601_2b_PerformingAModalCastAsksItsModes checks 601.2b-c: the mode chosen of Hope Charm, and its target.
func TestRule601_2b_PerformingAModalCastAsksItsModes(t *testing.T) {
	t.Parallel()

	chooser := &asked{pick: func(_ *engine.Game, c engine.Choice) []int {
		if c.Purpose.Action == model.ActionChooseMode {
			return []int{1}
		}
		return nil
	}}
	g := mustPerformStart(t, mustCatalog(t), chooser, []string{"Hope Charm"}, []string{"Plains", "Grizzly Bears"}, nil)

	mustPerform(t, g, mustListed(t, g, engine.ActionKindCast, g.Hand(0)[0]))
	passAll(g)

	if got := g.Life(1); got != 22 {
		t.Errorf("Life(1) = %d, want 22: the life mode, targeting player 1", got)
	}
}

// TestRule601_2a_PerformingACastUsesTheListedWay checks 601.2a-b, 118.9: of the two ways Omniscience lists, the free one is performed.
func TestRule601_2a_PerformingACastUsesTheListedWay(t *testing.T) {
	t.Parallel()

	g := mustPerformStart(t, mustCatalog(t), nil, []string{"Grizzly Bears"}, []string{"Omniscience", "Forest", "Forest"}, nil)

	free := mustListed(t, g, engine.ActionKindCast, g.Hand(0)[0], func(a engine.Action) bool { return a.Cost.Mana.ManaValue() == 0 })
	mustPerform(t, g, free)
	passAll(g)

	for _, id := range g.Permanents(0) {
		if tapped, _ := g.IsTapped(id); tapped {
			t.Errorf("%q is tapped, want the Bears cast without paying", g.Name(id))
		}
	}
}

// TestRule602_2b_PerformingAnActivationAsksXAndTargets checks 602.2b, 601.2b-c: Drana's {X}{B}{B} with X 2 on the creature chosen.
func TestRule602_2b_PerformingAnActivationAsksXAndTargets(t *testing.T) {
	t.Parallel()

	var theirs model.ObjectID
	chooser := &asked{pick: func(_ *engine.Game, c engine.Choice) []int {
		if c.Purpose.Action == model.ActionChooseX {
			return []int{2}
		}
		if c.Purpose.Action == model.ActionTarget {
			return indexes(c, theirs)
		}
		return nil
	}}
	g := mustPerformStart(t, mustCatalog(t), chooser, nil,
		[]string{"Swamp", "Swamp", "Swamp", "Swamp", "Drana, Kalastria Bloodchief"}, []string{"Grizzly Bears"})
	drana := lastPermanent(g)
	theirs = g.Permanents(1)[0]

	mustPerform(t, g, mustListed(t, g, engine.ActionKindActivate, drana))
	passAll(g)

	if got := permanentNames(g, 1); len(got) != 0 {
		t.Errorf("Permanents(1) = %q, want the Bears dead of -0/-2", got)
	}
	if got := g.Power(drana); got != 6 {
		t.Errorf("Power(Drana) = %d, want 6", got)
	}
}

// TestRule602_2b_PerformingAnActivationAsksWhatItsCostNames checks 602.2b, 118.3, 601.2g-h: the station of Lumen-Class Frigate under Suppression Field costs {2}, which Birds of Paradise
// and a Forest pay, so only the other creatures are offered to tap, and the one chosen is tapped.
func TestRule602_2b_PerformingAnActivationAsksWhatItsCostNames(t *testing.T) {
	t.Parallel()

	var giant model.ObjectID
	chooser := &asked{pick: func(_ *engine.Game, c engine.Choice) []int {
		if c.Purpose.Action == 0 && c.Options[0].Kind == engine.OptionKindObject {
			return indexes(c, giant)
		}
		return nil
	}}
	g := mustPerformStart(t, mustCatalog(t), chooser, nil,
		[]string{"Lumen-Class Frigate", "Forest", "Birds of Paradise", "Grizzly Bears", "Hill Giant"}, []string{"Suppression Field"})
	spacecraft, bears := g.Permanents(0)[0], g.Permanents(0)[3]
	giant = lastPermanent(g)

	mustPerform(t, g, mustListed(t, g, engine.ActionKindActivate, spacecraft))

	if got, want := chooser.about(0).Options, []engine.Option{{Kind: engine.OptionKindObject, Object: bears}, {Kind: engine.OptionKindObject, Object: giant}}; !slices.Equal(got, want) {
		t.Errorf("the creature to tap was asked among %+v, want %+v", got, want)
	}
	if tapped, _ := g.IsTapped(giant); !tapped {
		t.Error("the Hill Giant chosen isn't tapped")
	}
}

// TestPerformAsksNothingOfAPlayerWhoMayNotBegin: what may not be begun is refused as the method that does it refuses it, without a choice (601.3, 602.5).
func TestPerformAsksNothingOfAPlayerWhoMayNotBegin(t *testing.T) {
	t.Parallel()

	chooser := &asked{}
	g := mustPerformStart(t, mustCatalog(t), chooser,
		[]string{"Stroke of Genius"}, []string{"Lightning Greaves", "Grizzly Bears", "Drana, Kalastria Bloodchief", "Swamp", "Swamp", "Island", "Island", "Island"}, []string{"Linvala, Keeper of Silence"})
	stroke := mustListed(t, g, engine.ActionKindCast, g.Hand(0)[0])

	drana := engine.Action{Kind: engine.ActionKindActivate, Object: g.Permanents(0)[2]}
	if err := g.Perform(0, drana); !errors.Is(err, engine.ErrCantActivate) {
		t.Errorf("Perform of an activation Linvala prohibits error = %v, want %v", err, engine.ErrCantActivate)
	}
	mustPerform(t, g, engine.Action{Kind: engine.ActionKindPass})
	for _, tc := range []struct {
		name string
		do   engine.Action
		want error
	}{
		{name: "a cast without priority", do: stroke, want: engine.ErrNoPriority},
		{name: "an activation without priority", do: drana, want: engine.ErrNoPriority},
		{name: "an action of no kind", do: engine.Action{}, want: engine.ErrNoSuchAction},
		{name: "a cast of no card", do: engine.Action{Kind: engine.ActionKindCast}, want: engine.ErrNoPriority},
	} {
		if err := g.Perform(0, tc.do); !errors.Is(err, tc.want) {
			t.Errorf("Perform of %s error = %v, want %v", tc.name, err, tc.want)
		}
	}
	g.PassPriority() // player 0 has priority again
	g.PassPriority()
	if err := g.Perform(7, engine.Action{Kind: engine.ActionKindPass}); !errors.Is(err, engine.ErrUnknownPlayer) {
		t.Errorf("Perform(7, pass) error = %v, want %v", err, engine.ErrUnknownPlayer)
	}
	if len(chooser.choices) != 0 {
		t.Errorf("the chooser was asked %+v, want nothing", chooser.choices)
	}
}

// TestRule601_2a_APerformedCastOfNoCardIsRefused checks 601.2a, 601.3: no permission lets a player cast what doesn't exist.
func TestRule601_2a_APerformedCastOfNoCardIsRefused(t *testing.T) {
	t.Parallel()

	g := mustPerformStart(t, mustCatalog(t), nil, nil, nil, nil)

	if err := g.Perform(0, engine.Action{Kind: engine.ActionKindCast, Object: 9999}); !errors.Is(err, engine.ErrNoPermission) {
		t.Errorf("Perform of a cast of no card error = %v, want %v", err, engine.ErrNoPermission)
	}
}

// TestRule601_2e_APerformedCastThatIsIllegalChangesNothing checks 601.2e: Stroke of Genius without the mana is refused as a cast, and stays in hand.
func TestRule601_2e_APerformedCastThatIsIllegalChangesNothing(t *testing.T) {
	t.Parallel()

	g := mustPerformStart(t, mustCatalog(t), nil, []string{"Stroke of Genius"}, []string{"Island"}, nil)
	cast := mustListed(t, g, engine.ActionKindCast, g.Hand(0)[0])

	if err := g.Perform(0, cast); !errors.Is(err, engine.ErrNotEnoughMana) {
		t.Errorf("Perform(0, Stroke of Genius) error = %v, want %v", err, engine.ErrNotEnoughMana)
	}
	if len(g.Hand(0)) != 1 || len(g.Stack()) != 0 {
		t.Errorf("hand %v and stack %v, want the card still in hand", g.Hand(0), g.Stack())
	}
}

// TestPerformWaitsForAChoiceMadeLater: a performed action is one act, so a choice not made at once is waited for and answered (#425).
func TestPerformWaitsForAChoiceMadeLater(t *testing.T) {
	t.Parallel()

	g := mustPerformStart(t, mustCatalog(t), later{}, []string{"Hope Charm"}, []string{"Plains"}, nil)

	mustPerform(t, g, mustListed(t, g, engine.ActionKindCast, g.Hand(0)[0]))
	for _, chosen := range [][]int{{1}, {0}} {
		if _, ok := g.Waiting(); !ok {
			t.Fatal("the game waits for no choice")
		}
		if err := g.Answer(chosen); err != nil {
			t.Fatalf("Answer(%v) returned unexpected error: %v", chosen, err)
		}
	}

	if got := len(g.Stack()); got != 1 {
		t.Errorf("len(Stack()) = %d, want Hope Charm", got)
	}
}

// TestPerformKeepsNothingOfTheAction: what the caller does with the action once performed doesn't change what is done, a choice still waited for included (#425).
func TestPerformKeepsNothingOfTheAction(t *testing.T) {
	t.Parallel()

	g := mustPerformStart(t, mustCatalog(t), later{}, []string{"Rout"}, slices.Concat(slices.Repeat([]string{"Plains"}, 4), slices.Repeat([]string{"Island"}, 3)), nil)
	cast := mustListed(t, g, engine.ActionKindCast, g.Hand(0)[0], func(a engine.Action) bool { return len(a.Optional) == 1 })

	mustPerform(t, g, cast)
	cast.Optional[0] = 7
	for range 7 { // the lands, as they are tapped
		if _, ok := g.Waiting(); !ok {
			break
		}
		if err := g.Answer([]int{0}); err != nil {
			t.Fatalf("Answer returned unexpected error: %v", err)
		}
	}

	for _, id := range g.Permanents(0) {
		if tapped, _ := g.IsTapped(id); !tapped {
			t.Errorf("%q is untapped, want the seven lands tapped: the optional cost is paid", g.Name(id))
		}
	}
}

// TestRule601_2b_APerformedCastWithNoPayableXTakesTheLeastAllowed checks 601.3a, 601.2h: against Void Winnower, Exsanguinate ({X}{B}{B}) allows no X of 0, so without lands
// no value is asked, and the cast is refused for its mana, as X 1.
func TestRule601_2b_APerformedCastWithNoPayableXTakesTheLeastAllowed(t *testing.T) {
	t.Parallel()

	chooser := &asked{}
	g := mustPerformStart(t, mustCatalog(t), chooser, []string{"Exsanguinate"}, nil, []string{"Void Winnower"})

	err := g.Perform(0, mustListed(t, g, engine.ActionKindCast, g.Hand(0)[0]))

	if !errors.Is(err, engine.ErrNotEnoughMana) {
		t.Errorf("Perform(0, Exsanguinate) error = %v, want %v", err, engine.ErrNotEnoughMana)
	}
	if len(chooser.choices) != 0 {
		t.Errorf("the chooser was asked %+v, want nothing", chooser.choices)
	}
}

// TestRule601_2c_TheTargetsAskedAreThoseOfTheXAnnounced checks 601.2b-c: Icy Blast asks for as many targets as the X chosen.
func TestRule601_2c_TheTargetsAskedAreThoseOfTheXAnnounced(t *testing.T) {
	t.Parallel()

	chooser := &asked{pick: func(_ *engine.Game, c engine.Choice) []int {
		if c.Purpose.Action == model.ActionChooseX {
			return []int{2}
		}
		return nil
	}}
	g := mustPerformStart(t, mustCatalog(t, icyBlast()), chooser, []string{"Icy Blast"}, []string{"Island", "Island", "Island"}, []string{"Grizzly Bears", "Hill Giant", "Darksteel Myr"})

	mustPerform(t, g, mustListed(t, g, engine.ActionKindCast, g.Hand(0)[0]))
	passAll(g)

	if got := chooser.about(model.ActionTarget).Least; got != 2 {
		t.Errorf("targets asked: at least %d, want 2", got)
	}
}

// TestRule602_2b_TheTargetsOfAnActivationAreThoseOfTheXAnnounced checks 602.2b, 601.2b-c: Candelabra of Tawnos asks for as many lands as the X chosen.
func TestRule602_2b_TheTargetsOfAnActivationAreThoseOfTheXAnnounced(t *testing.T) {
	t.Parallel()

	chooser := &asked{pick: func(_ *engine.Game, c engine.Choice) []int {
		if c.Purpose.Action == model.ActionChooseX {
			return []int{2}
		}
		return nil
	}}
	g := mustPerformStart(t, mustCatalog(t, candelabraOfTawnos()), chooser, nil, []string{"Candelabra of Tawnos", "Forest", "Forest"}, []string{"Island", "Island"})

	mustPerform(t, g, mustListed(t, g, engine.ActionKindActivate, g.Permanents(0)[0]))

	if got := chooser.about(model.ActionTarget).Least; got != 2 {
		t.Errorf("targets asked: at least %d, want 2", got)
	}
}

// TestRule601_2f_TheCreaturesToTapArePaidForAtTheReducedCostWithX checks 602.2b, 601.2f: under Training Grounds, a creature's "{X}, Tap another untapped creature you control"
// with X 3 costs {1}, which one Forest pays, so the creature chosen is tapped.
func TestRule601_2f_TheCreaturesToTapArePaidForAtTheReducedCostWithX(t *testing.T) {
	t.Parallel()

	chooser := &asked{pick: func(_ *engine.Game, c engine.Choice) []int {
		if c.Purpose.Action == model.ActionChooseX {
			return []int{3}
		}
		return nil
	}}
	g := mustPerformStart(t, mustCatalog(t, xTapper()), chooser, nil, []string{xTapperName, "Forest", "Training Grounds", "Grizzly Bears"}, nil)
	mine := g.Permanents(0)

	mustPerform(t, g, mustListed(t, g, engine.ActionKindActivate, mine[0]))

	for _, id := range []model.ObjectID{mine[1], mine[3]} {
		if tapped, _ := g.IsTapped(id); !tapped {
			t.Errorf("%q is untapped, want the Bears and the Forest tapped", g.Name(id))
		}
	}
}

// TestRule602_2b_PerformingAModalActivationAsksItsMode checks 602.2b, 601.2b-c: the mode chosen of Goblin Cratermaker's ability, and its target.
func TestRule602_2b_PerformingAModalActivationAsksItsMode(t *testing.T) {
	t.Parallel()

	chooser := &asked{pick: func(_ *engine.Game, c engine.Choice) []int {
		if c.Purpose.Action == model.ActionChooseMode {
			return []int{1}
		}
		return nil
	}}
	g := mustPerformStart(t, mustCatalog(t, goblinCratermaker()), chooser, nil, []string{"Goblin Cratermaker", "Forest"}, []string{"Lightning Greaves"})

	mustPerform(t, g, mustListed(t, g, engine.ActionKindActivate, g.Permanents(0)[0]))
	passAll(g)

	if got := permanentNames(g, 1); len(got) != 0 {
		t.Errorf("Permanents(1) = %q, want the Greaves destroyed by the second mode", got)
	}
}

// TestRule602_2b_TheCreaturesToTapAreThoseThatPayWithTheXAnnounced checks 602.2b, 601.2f, 107.3a: under Suppression Field, "{X}, Tap another untapped creature you control"
// with X 1 costs {3}, which two Forests pay only with Birds of Paradise, so the Birds aren't offered to be tapped.
func TestRule602_2b_TheCreaturesToTapAreThoseThatPayWithTheXAnnounced(t *testing.T) {
	t.Parallel()

	chooser := &asked{pick: func(_ *engine.Game, c engine.Choice) []int {
		if c.Purpose.Action == model.ActionChooseX {
			return []int{1}
		}
		return nil
	}}
	g := mustPerformStart(t, mustCatalog(t, xTapper()), chooser, nil,
		[]string{xTapperName, "Birds of Paradise", "Grizzly Bears", "Hill Giant", "Forest", "Forest"}, []string{"Suppression Field"})
	mine := g.Permanents(0)

	mustPerform(t, g, mustListed(t, g, engine.ActionKindActivate, mine[0]))

	want := []engine.Option{{Kind: engine.OptionKindObject, Object: mine[2]}, {Kind: engine.OptionKindObject, Object: mine[3]}}
	if got := chooser.about(0).Options; !slices.Equal(got, want) {
		t.Errorf("the creature to tap was asked among %+v, want %+v", got, want)
	}
}

// TestRule601_2f_APerformedCastAnnouncesAnXThatItsTargetsMakePayable checks 601.2b, 601.2c, 601.2f: with three Mountains, Shatterskull Smashing's X may be 3
// though only 0 or 1 is payable before its target is chosen, as Elderwood Scion, targeted, makes it cost {2} less.
func TestRule601_2f_APerformedCastAnnouncesAnXThatItsTargetsMakePayable(t *testing.T) {
	t.Parallel()

	chooser := &asked{pick: func(_ *engine.Game, c engine.Choice) []int {
		if c.Purpose.Action == model.ActionChooseX {
			return []int{3}
		}
		return nil
	}}
	g := mustPerformStart(t, mustCatalog(t, elderwoodScion()), chooser, []string{"Shatterskull Smashing"}, []string{"Elderwood Scion", "Mountain", "Mountain", "Mountain"}, nil)

	mustPerform(t, g, mustListed(t, g, engine.ActionKindCast, g.Hand(0)[0], func(a engine.Action) bool { return a.Way.Form == model.FormNormal }))

	if got := len(g.Stack()); got != 1 {
		t.Fatalf("len(Stack()) = %d, want Shatterskull Smashing", got)
	}
	for _, id := range g.Permanents(0)[1:] {
		if tapped, _ := g.IsTapped(id); !tapped {
			t.Errorf("%q is untapped, want {1}{R}{R} paid: X 3 less {2}", g.Name(id))
		}
	}
}

// TestRule602_5a_APerformedActivationOfASickCreatureAsksNothing checks 602.5a: a summoning-sick creature's {T} ability can't be activated, so no target is asked.
func TestRule602_5a_APerformedActivationOfASickCreatureAsksNothing(t *testing.T) {
	t.Parallel()

	chooser := &asked{}
	g := mustPerformStart(t, mustCatalog(t, prodigalSorcerer()), chooser, []string{"Prodigal Sorcerer"}, []string{"Island", "Island", "Island"}, nil)
	mustPerform(t, g, mustListed(t, g, engine.ActionKindCast, g.Hand(0)[0]))
	passAll(g)
	chooser.choices = nil // the lands tapped to cast it

	err := g.Perform(0, mustListed(t, g, engine.ActionKindActivate, lastPermanent(g)))

	if !errors.Is(err, engine.ErrSummoningSick) {
		t.Errorf("Perform of a sick Prodigal Sorcerer's ability error = %v, want %v", err, engine.ErrSummoningSick)
	}
	if len(chooser.choices) != 0 {
		t.Errorf("the chooser was asked %+v, want nothing", chooser.choices)
	}
}

// icyBlast returns Icy Blast, which no card of the catalog stands for: its targets are as many as its X. Its ferocious isn't played.
func icyBlast() *model.OracleCard {
	return model.PartlyWired(model.Instant(model.CopiableValues{
		Name: "Icy Blast", ManaCost: model.ManaCost{X: 1, Symbols: model.Mana{model.ColorBlue: 1}}, Types: model.NewTypeSet(model.CardTypeInstant),
		Oracle: "Tap X target creatures.\nFerocious — If you control a creature with power 4 or greater, those creatures don't untap during their controllers' next untap steps.",
		Abilities: []model.Ability{model.SpellAbility{Effect: model.On(
			model.Exactly(model.View.X, model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)})),
			func(ctx model.Ctx, targets []model.ObjectID) { ctx.Tap(targets...) })}},
	}), "its ferocious")
}

// candelabraOfTawnos returns Candelabra of Tawnos, whose activated ability has as many targets as its X.
func candelabraOfTawnos() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Candelabra of Tawnos", ManaCost: model.ManaCost{Generic: 1}, Types: model.NewTypeSet(model.CardTypeArtifact),
		Oracle: "{X}, {T}: Untap X target lands.",
		Abilities: []model.Ability{model.ActivatedAbility{Cost: model.Cost{Mana: model.ManaCost{X: 1}, Tap: true}, Effect: model.On(
			model.Exactly(model.View.X, model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeLand)})),
			func(ctx model.Ctx, targets []model.ObjectID) { ctx.Untap(targets...) })}},
	})
}

// goblinCratermaker returns Goblin Cratermaker, whose activated ability is modal.
func goblinCratermaker() *model.OracleCard {
	colorlessNonland := model.ObjectFilter{Where: func(_ model.View, o model.Object) bool { return o.Colors() == 0 && !o.Types.Has(model.CardTypeLand) }}
	return model.Permanent(model.CopiableValues{
		Name: "Goblin Cratermaker", ManaCost: model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorRed: 1}}, Types: model.NewTypeSet(model.CardTypeCreature),
		Subtypes: model.ListOf("Goblin", "Warrior"), Power: 2, Toughness: 2,
		Oracle: "{1}, Sacrifice this creature: Choose one —\n• This creature deals 2 damage to target creature.\n• Destroy target colorless nonland permanent.",
		Abilities: []model.Ability{model.ActivatedAbility{Cost: model.Cost{Mana: model.ManaCost{Generic: 1}, SacrificeSelf: true}, Effect: model.ChooseOne(
			model.NewMode("This creature deals 2 damage to target creature.",
				model.On(model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}), func(ctx model.Ctx, targets []model.ObjectID) {
					ctx.Damage(ctx.Source(), 2, model.RecipientObject(targets[0]))
				})),
			model.NewMode("Destroy target colorless nonland permanent.",
				model.On(model.TargetPermanent(colorlessNonland), func(ctx model.Ctx, targets []model.ObjectID) { ctx.Destroy(targets...) })),
		)}},
	})
}

// prodigalSorcerer returns Prodigal Sorcerer, whose {T} ability has a target.
func prodigalSorcerer() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Prodigal Sorcerer", ManaCost: model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorBlue: 1}}, Types: model.NewTypeSet(model.CardTypeCreature),
		Subtypes: model.ListOf("Human", "Wizard", "Sorcerer"), Power: 1, Toughness: 1,
		Oracle: "{T}: This creature deals 1 damage to any target.",
		Abilities: []model.Ability{model.ActivatedAbility{Cost: model.Cost{Tap: true}, Effect: model.On(model.TargetAPlayer(),
			func(ctx model.Ctx, targets []model.PlayerID) {
				ctx.Damage(ctx.Source(), 1, model.RecipientPlayer(targets[0]))
			})}},
	})
}

const xTapperName = "X Tapper"

// xTapper returns a test card, no printed card having the shape: a creature whose ability costs "{X}, Tap another untapped creature you control",
// where what may be tapped depends on the value of X, through the mana it takes.
func xTapper() *model.OracleCard {
	creatures := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Another: true}
	return model.Permanent(model.CopiableValues{
		Name: xTapperName, Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1,
		Abilities: []model.Ability{model.ActivatedAbility{Cost: model.Cost{Mana: model.ManaCost{X: 1}, TapUntapped: &creatures}, Effect: model.Do(func(model.Ctx) {})}},
	})
}

// asked is a Chooser that keeps every choice it is asked, and answers as pick says, by default as DefaultChooser does.
type asked struct {
	choices []engine.Choice
	pick    func(g *engine.Game, c engine.Choice) []int
}

func (a *asked) Choose(g *engine.Game, c engine.Choice) (chosen []int, now bool) {
	a.choices = append(a.choices, c)
	if a.pick != nil {
		if chosen = a.pick(g, c); chosen != nil {
			return chosen, true
		}
	}
	return engine.DefaultChooser{}.Choose(g, c)
}

// about returns the choice asked for the action, the zero Choice if none was.
func (a *asked) about(action model.Action) engine.Choice {
	i := slices.IndexFunc(a.choices, func(c engine.Choice) bool { return c.Purpose.Action == action })
	if i < 0 {
		return engine.Choice{}
	}
	return a.choices[i]
}

// mustPerformStart starts at player 0's precombat main phase, with the hand and battlefield of [mustXStart], and the chooser.
func mustPerformStart(t *testing.T, catalog *engine.Catalog, chooser engine.Chooser, hand, mine, theirs []string) *engine.Game {
	t.Helper()

	var battlefield []engine.Permanent
	for _, name := range mine {
		battlefield = append(battlefield, engine.Permanent{Card: name, Owner: 0, EnteredUnder: 0})
	}
	for _, name := range theirs {
		battlefield = append(battlefield, engine.Permanent{Card: name, Owner: 1, EnteredUnder: 1})
	}
	s := startAt(model.StepPrecombatMain, battlefield...)
	s.Players[0].Hand = hand
	return mustStartAt(t, engine.Config{Catalog: catalog, Chooser: chooser}, s)
}

// mustListed returns the first action player 0 is listed that is of the kind and about the object, and fits.
func mustListed(t *testing.T, g *engine.Game, kind engine.ActionKind, id model.ObjectID, fits ...func(engine.Action) bool) engine.Action {
	t.Helper()

	for _, a := range g.Actions(0) {
		if a.Kind == kind && a.Object == id && (len(fits) == 0 || fits[0](a)) {
			return a
		}
	}
	t.Fatalf("Actions(0) lists no action of kind %d for %q", kind, g.Name(id))
	return engine.Action{}
}

func mustPerform(t *testing.T, g *engine.Game, a engine.Action) {
	t.Helper()

	if err := g.Perform(0, a); err != nil {
		t.Fatalf("Perform(0, %+v) returned unexpected error: %v", a, err)
	}
}

// later is a Chooser that makes no choice at once.
type later struct{}

func (later) Choose(*engine.Game, engine.Choice) ([]int, bool) { return nil, false }
