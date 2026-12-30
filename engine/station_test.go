package engine_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

const lumenClassFrigate = "Lumen-Class Frigate"

func activateStation(g *engine.Game, p model.PlayerID, spacecraft model.ObjectID, tapped ...model.ObjectID) error {
	return g.ActivateAbility(p, spacecraft, 0, engine.CastChoices{Paid: tapped})
}

// TestRule702_184a_StationTapsAnotherCreatureForChargeCountersEqualToItsPower checks 702.184a, 602.2b, 302.6: tapping another untapped creature its controller controls,
// summoning sick or not, as the cost of the station ability puts as many charge counters on the Spacecraft as the creature's power as it resolves.
func TestRule702_184a_StationTapsAnotherCreatureForChargeCountersEqualToItsPower(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	frigate := engine.PutOntoBattlefield(g, 0, lumenClassFrigate)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.PutCounters(g, bears, model.CounterKindPlusOnePlusOne, 1)

	if err := activateStation(g, 0, frigate, bears); err != nil {
		t.Fatalf("ActivateAbility(0, Lumen-Class Frigate, station) returned unexpected error: %v", err)
	}
	if tapped, _ := g.IsTapped(bears); !tapped {
		t.Errorf("Grizzly Bears tapped = %t, want it tapped as the cost is paid", tapped)
	}
	if got := g.Counters(frigate, model.CounterKindCharge); got != 0 {
		t.Errorf("charge counters before it resolves = %d, want 0", got)
	}
	mustResolveStack(t, g)

	if got := g.Counters(frigate, model.CounterKindCharge); got != 3 {
		t.Errorf("charge counters = %d, want 3, the power of the 3/3 Grizzly Bears", got)
	}
}

// TestRule702_184a_StationIsActivatedAsASorceryWithAnotherUntappedCreatureYouControl checks 702.184a, 602.5d, 118.3: the Spacecraft can't itself be tapped for it,
// nor a tapped creature or a creature another player controls, and it is activated only as a sorcery.
func TestRule702_184a_StationIsActivatedAsASorceryWithAnotherUntappedCreatureYouControl(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	frigate := engine.PutOntoBattlefield(g, 0, lumenClassFrigate)
	tappedBears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.Tap(g, tappedBears)
	opposing := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")

	for name, paid := range map[string][]model.ObjectID{
		"nothing": nil, "the Spacecraft": {frigate}, "a tapped creature": {tappedBears}, "another player's creature": {opposing}, "two creatures": {bears, tappedBears},
	} {
		if err := activateStation(g, 0, frigate, paid...); !errors.Is(err, engine.ErrIllegalPaid) {
			t.Errorf("ActivateAbility(station) tapping %s error = %v, want %v", name, err, engine.ErrIllegalPaid)
		}
	}
	mustCastWithManaInPool(t, g, 0, "Opt", model.ColorBlue)
	if err := activateStation(g, 0, frigate, bears); !errors.Is(err, engine.ErrCantActivateNow) {
		t.Errorf("ActivateAbility(station) with the stack not empty error = %v, want %v", err, engine.ErrCantActivateNow)
	}
}

// TestRule722_2_ASpacecraftHasTheAbilitiesOfTheStationSymbolsItHasChargeCountersFor checks 722.2a, 722.2b, 722.2c, 613.1d, 613.1f, 613.4b, 613.4c: Lumen-Class Frigate is an artifact
// without power and toughness; with 2 charge counters other creatures its controller controls get +1/+1; with 12 it is also a 3/5 artifact creature with flying and lifelink.
func TestRule722_2_ASpacecraftHasTheAbilitiesOfTheStationSymbolsItHasChargeCountersFor(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	frigate := engine.PutOntoBattlefield(g, 0, lumenClassFrigate)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	artifact := model.NewTypeSet(model.CardTypeArtifact)

	charged := 0
	for _, tc := range []struct {
		counters        int // the total
		wantTypes       model.TypeSet
		wantBearsPower  int
		wantPT          [2]int
		wantFlyLifelink bool
	}{
		{counters: 0, wantTypes: artifact, wantBearsPower: 2},
		{counters: 1, wantTypes: artifact, wantBearsPower: 2},
		{counters: 2, wantTypes: artifact, wantBearsPower: 3},
		{counters: 11, wantTypes: artifact, wantBearsPower: 3},
		{counters: 12, wantTypes: artifact | model.NewTypeSet(model.CardTypeCreature), wantBearsPower: 3, wantPT: [2]int{3, 5}, wantFlyLifelink: true},
	} {
		engine.PutCounters(g, frigate, model.CounterKindCharge, tc.counters-charged)
		charged = tc.counters
		o := engine.ObjectAsSeen(g, frigate)
		flyLifelink := o.Keywords.Has(model.KeywordFlying) && o.Keywords.Has(model.KeywordLifelink)
		if got := [2]int{o.Power, o.Toughness}; o.Types != tc.wantTypes || g.Power(bears) != tc.wantBearsPower || got != tc.wantPT || flyLifelink != tc.wantFlyLifelink {
			t.Errorf("with %d charge counters: types %v, Bears power %d, Spacecraft %v, flying and lifelink %t; want types %v, %d, %v, %t",
				tc.counters, o.Types, g.Power(bears), got, flyLifelink, tc.wantTypes, tc.wantBearsPower, tc.wantPT, tc.wantFlyLifelink)
		}
	}
}

// TestRule722_2a_KavaronHasItsActivatedAbilityFromTwelveChargeCounters checks 722.2a, 613.1f, 602.2: Kavaron, Memorial World's "12+ | {1}{R}, {T}, Sacrifice a land: Create a 2/2
// colorless Robot artifact creature token, then creatures you control get +1/+0 and gain haste until end of turn" is an ability it has only with 12 or more charge counters.
func TestRule722_2a_KavaronHasItsActivatedAbilityFromTwelveChargeCounters(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	kavaron := engine.PutOntoBattlefield(g, 0, "Kavaron, Memorial World")
	mountain := engine.PutOntoBattlefield(g, 0, "Mountain")
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	station := activations(g, kavaron)
	engine.PutCounters(g, kavaron, model.CounterKindCharge, 11)
	if got := activations(g, kavaron); !slices.Equal(got, station) {
		t.Fatalf("abilities of Kavaron to activate with 11 charge counters = %v, want %v, its station ability alone", got, station)
	}
	engine.PutCounters(g, kavaron, model.CounterKindCharge, 1)
	got := activations(g, kavaron)
	if len(got) != len(station)+1 {
		t.Fatalf("abilities of Kavaron to activate with 12 charge counters = %v, want its station ability and its 12+ ability", got)
	}
	engine.AddMana(g, 0, model.ColorRed)
	engine.AddMana(g, 0, model.ColorRed)
	if err := g.ActivateAbility(0, kavaron, got[len(got)-1], engine.CastChoices{Paid: []model.ObjectID{mountain}}); err != nil {
		t.Fatalf("ActivateAbility(0, Kavaron, 12+) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := names(g, g.Graveyard(0)); !slices.Equal(got, []string{"Mountain"}) {
		t.Errorf("Graveyard(0) = %q, want the Mountain sacrificed", got)
	}
	robot := lastIn(g.Permanents(0))
	if got := g.Name(robot); got != "Robot Token" {
		t.Fatalf("the last permanent of player 0 is %s, want the Robot token", got)
	}
	wantPT(t, g, robot, 3, 2)
	wantPT(t, g, bears, 3, 2)
	wantKeyword(t, g, bears, model.KeywordHaste, true, "Grizzly Bears")
}

// TestFellGravshipMillsThreeThenReturnsACreatureOrSpacecraftCard checks Fell Gravship, 701.17a, 603.6a: as it enters, its controller mills three cards, then returns a creature
// or Spacecraft card from their graveyard to their hand, one they chose among those there, the cards milled included, and no other card.
func TestFellGravshipMillsThreeThenReturnsACreatureOrSpacecraftCard(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhaseWith(t, picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionReturnToHand {
			return nil
		}
		for i, o := range c.Options {
			if v.Name(o.Object) == "Grizzly Bears" {
				return []int{i}
			}
		}
		return nil
	}})
	engine.PutInGraveyard(g, 0, "Opt")
	engine.PutInGraveyard(g, 0, "Grizzly Bears")
	engine.PutOnTopOfLibrary(g, 0, "Island", "Island", "Island")
	library := g.LibrarySize(0)

	mustCastWith(t, g, 0, "Fell Gravship", engine.CastChoices{}, model.ColorBlack, model.ColorColorless, model.ColorColorless)
	mustResolveStack(t, g)

	if got := library - g.LibrarySize(0); got != 3 {
		t.Errorf("cards milled = %d, want 3", got)
	}
	if got := names(g, g.Hand(0)); !slices.Contains(got, "Grizzly Bears") {
		t.Errorf("Hand(0) = %q, want Grizzly Bears returned to it", got)
	}
	if got := names(g, g.Graveyard(0)); !slices.Contains(got, "Opt") || len(got) != 4 {
		t.Errorf("Graveyard(0) = %q, want the Opt, the three Islands milled", got)
	}
}
