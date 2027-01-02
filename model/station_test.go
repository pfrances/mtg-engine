package model_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/google/go-cmp/cmp"

	"mtg-engine/model"
)

// TestRule702_184a_StationPutsChargeCountersEqualToTheTappedCreaturesPower checks 702.184a, 602.5d: station is "Tap another untapped creature you control:
// Put a number of charge counters on this permanent equal to the tapped creature's power. Activate only as a sorcery.", a station ability.
func TestRule702_184a_StationPutsChargeCountersEqualToTheTappedCreaturesPower(t *testing.T) {
	t.Parallel()

	got := model.Station()

	want := shape{
		cost:    model.Cost{TapUntapped: got.Cost.TapUntapped},
		keyword: model.KeywordStation,
		sorcery: true,
	}
	if shapeOf(got) != want {
		t.Errorf("Station() = %+v, want %+v", shapeOf(got), want)
	}
	tapped := model.NamedCost{N: 1, Filter: &model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Another: true, Controller: model.You()}}
	if diff := cmp.Diff(tapped, got.Cost.TapUntapped, cmp.AllowUnexported(model.List[string]{}, model.Numbers{})); diff != "" {
		t.Errorf("Station().Cost.TapUntapped mismatch (-want +got):\n%s", diff)
	}
	ctx := &recordingCtx{paid: []model.ObjectID{2}, objects: map[model.ObjectID]model.Object{
		2: {ID: 2, Characteristics: model.Characteristics{Power: 3, Toughness: 5}},
	}}
	got.Effect.Resolve(ctx, []int{0}, [][]model.Target{}, nil)
	if want := []string{fmt.Sprintf("put 3 counters of kind %d on [1]", model.CounterKindCharge)}; !slices.Equal(ctx.actions, want) {
		t.Errorf("Resolve() did %q, want %q", ctx.actions, want)
	}
}

// TestRule722_2_AStationSymbolHoldsFromItsNumberOfChargeCounters checks 722.2a, 722.2b: each station symbol is a static ability of its permanent that gives it
// what follows from N charge counters on, its abilities and keywords, and with a power and toughness box the card type creature and that base power and toughness.
func TestRule722_2_AStationSymbolHoldsFromItsNumberOfChargeCounters(t *testing.T) {
	t.Parallel()

	flying := model.NewKeywordSet(model.KeywordFlying, model.KeywordLifelink)
	tap := model.AddsMana(model.Mana{model.ColorRed: 1})
	got := model.Stations(
		model.StationSymbol{N: 2, Abilities: []model.Ability{tap}},
		model.StationSymbol{N: 12, Keywords: flying, PT: &model.PT{Power: 3, Toughness: 4}},
	)

	if len(got) != 2 {
		t.Fatalf("len(Stations()) = %d, want 2: one for each symbol", len(got))
	}
	want := []struct {
		from int
		mods []model.Mod
	}{
		{from: 2, mods: []model.Mod{model.GrantAbility{Ability: tap}}},
		{from: 12, mods: []model.Mod{
			model.AddTypes{Types: model.NewTypeSet(model.CardTypeCreature)},
			model.SetPT{PT: model.Fixed(model.PT{Power: 3, Toughness: 4})},
			model.AddKeywords{Keywords: flying},
		}},
	}
	for i, w := range want {
		static, ok := got[i].(model.Static)
		if !ok {
			t.Fatalf("Stations()[%d] is a %T, want a static ability", i, got[i])
		}
		if diff := cmp.Diff(w.mods, static.Effect.Mods, cmp.AllowUnexported(model.Value[model.PT]{})); diff != "" {
			t.Errorf("Stations()[%d] modifications mismatch (-want +got):\n%s", i, diff)
		}
		scope, ok := static.Effect.Objects.(model.Matching)
		if !ok {
			t.Fatalf("Stations()[%d] has the scope %T, want a Matching", i, static.Effect.Objects)
		}
		for counters, holds := range map[int]bool{w.from - 1: false, w.from: true, w.from + 1: true} {
			v := charged{counters: counters}
			if got := static.Condition(v); got != holds {
				t.Errorf("Stations()[%d] with %d charge counters applies = %t, want %t", i, counters, got, holds)
			}
		}
		if v := (charged{counters: w.from}); !scope.Filter.Matches(v, v.Object(1)) {
			t.Errorf("Stations()[%d] doesn't apply to its own permanent", i)
		}
		if v := (charged{counters: w.from}); scope.Filter.Matches(v, v.Object(2)) {
			t.Errorf("Stations()[%d] applies to another permanent, want its own alone", i)
		}
	}
}

// charged is a view from object 1, of player 0, in which every object is a permanent with that many charge counters.
type charged struct {
	watching

	counters int
}

func (c charged) Object(id model.ObjectID) model.Object {
	return model.Object{ID: id, Kind: model.ObjectKindPermanent, Counters: model.CountersOf(model.CounterKindCharge, c.counters)}
}
