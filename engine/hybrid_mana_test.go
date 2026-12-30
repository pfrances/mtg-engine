package engine_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

// borosRecruit is Boros Recruit, {R/W}, with first strike.
func borosRecruit() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Boros Recruit", ManaCost: model.ManaCost{Hybrid: model.HybridMana{model.HybridSymbolRW: 1}},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Goblin", "Soldier"), Power: 1, Toughness: 1,
		Keywords: model.NewKeywordSet(model.KeywordFirstStrike),
	})
}

// ashenmoorGouger is Ashenmoor Gouger, {B/R}{B/R}{B/R}, but for its "can't block".
func ashenmoorGouger() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Ashenmoor Gouger", ManaCost: model.ManaCost{Hybrid: model.HybridMana{model.HybridSymbolBR: 3}},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Elemental", "Warrior"), Power: 4, Toughness: 4,
	})
}

// announcing announces the half of the color for every hybrid mana symbol and records what is asked, and leaves the other choices to the DefaultChooser.
func announcing(half model.Color, asked *[][]choices.Option) engine.Chooser {
	return picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionPayHybrid {
			return nil
		}
		if asked != nil {
			*asked = append(*asked, c.Options)
		}
		return []int{slices.IndexFunc(c.Options, func(o choices.Option) bool { return o.Color == half })}
	}}
}

// TestRule107_4e_AHybridManaSymbolIsPaidWithManaOfEitherHalf checks 107.4e, 118.3: Boros Recruit's {R/W} is paid with {R} or {W}, and not with {G}.
func TestRule107_4e_AHybridManaSymbolIsPaidWithManaOfEitherHalf(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		mana   model.Color
		inPool int // of that mana once the cast is made or refused
		want   error
	}{
		{name: "red", mana: R},
		{name: "white", mana: W},
		{name: "green", mana: G, inPool: 1, want: engine.ErrNotEnoughMana},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			recruit := engine.PutCardInHand(g, 0, borosRecruit())
			engine.AddMana(g, 0, tc.mana)

			if err := g.CastSpell(0, recruit, engine.CastChoices{}); !errors.Is(err, tc.want) {
				t.Fatalf("CastSpell(0, Boros Recruit) with %v error = %v, want %v", tc.mana, err, tc.want)
			}
			if got := g.ManaInPool(0, tc.mana); got != tc.inPool {
				t.Errorf("ManaInPool(0, %v) = %d, want %d", tc.mana, got, tc.inPool)
			}
		})
	}
}

// TestRule107_4e_EachHybridManaSymbolIsPaidApart checks 107.4e, 118.3: Ashenmoor Gouger's three {B/R} are paid with any mix of {B} and {R}, three mana in all.
func TestRule107_4e_EachHybridManaSymbolIsPaidApart(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		mana []model.Color
		want error
	}{
		{name: "black", mana: []model.Color{B, B, B}},
		{name: "red", mana: []model.Color{R, R, R}},
		{name: "mixed", mana: []model.Color{R, B, R}},
		{name: "one_short", mana: []model.Color{B, R}, want: engine.ErrNotEnoughMana},
		{name: "one_of_neither", mana: []model.Color{B, R, G}, want: engine.ErrNotEnoughMana},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			gouger := engine.PutCardInHand(g, 0, ashenmoorGouger())
			for _, c := range tc.mana {
				engine.AddMana(g, 0, c)
			}

			if err := g.CastSpell(0, gouger, engine.CastChoices{}); !errors.Is(err, tc.want) {
				t.Errorf("CastSpell(0, Ashenmoor Gouger) with %v error = %v, want %v", tc.mana, err, tc.want)
			}
		})
	}
}

// TestRule601_2b_ThePlayerAnnouncesTheHalfOfEachHybridManaSymbolThatTheyIntendToPay checks 601.2b, 107.4e: each of the Gouger's three {B/R} is announced, both halves offered each time,
// though the player has no {B}: the one that can be paid comes first.
func TestRule601_2b_ThePlayerAnnouncesTheHalfOfEachHybridManaSymbolThatTheyIntendToPay(t *testing.T) {
	t.Parallel()

	var asked [][]choices.Option
	g := mustNewGameInMainPhaseWith(t, announcing(R, &asked))
	gouger := engine.PutCardInHand(g, 0, ashenmoorGouger())
	for range 3 {
		engine.AddMana(g, 0, R)
	}

	if err := g.CastSpell(0, gouger, engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Ashenmoor Gouger) with {R}{R}{R} returned unexpected error: %v", err)
	}
	want := []choices.Option{{Kind: choices.OptionKindMana, Color: R}, {Kind: choices.OptionKindMana, Color: B}}
	if !slices.EqualFunc(asked, [][]choices.Option{want, want, want}, slices.Equal) {
		t.Errorf("announcements = %v, want three of %v", asked, want)
	}
}

// TestRule601_2h_AnnouncingAHalfThatCantBePaidMakesTheCastIllegal checks 601.2b, 601.2h: a player with {R} alone who announces {W} for Boros Recruit's {R/W} can't pay it.
func TestRule601_2h_AnnouncingAHalfThatCantBePaidMakesTheCastIllegal(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhaseWith(t, announcing(W, nil))
	recruit := engine.PutCardInHand(g, 0, borosRecruit())
	engine.AddMana(g, 0, R)

	if err := g.CastSpell(0, recruit, engine.CastChoices{}); !errors.Is(err, engine.ErrNotEnoughMana) {
		t.Errorf("CastSpell(0, Boros Recruit) error = %v, want %v", err, engine.ErrNotEnoughMana)
	}
	if got := g.ManaInPool(0, R); got != 1 {
		t.Errorf("ManaInPool(0, R) = %d, want 1: the cast was reversed", got)
	}
}

// TestRule601_2g_TheLandTappedForAHybridManaSymbolIsOfTheAnnouncedHalf checks 601.2b, 601.2g: with a Plains and a Mountain, the one that adds the half announced for Boros Recruit's {R/W} is tapped.
func TestRule601_2g_TheLandTappedForAHybridManaSymbolIsOfTheAnnouncedHalf(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		half          model.Color
		tapped, spare string
	}{
		{name: "white", half: W, tapped: "Plains", spare: "Mountain"},
		{name: "red", half: R, tapped: "Mountain", spare: "Plains"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhaseWith(t, announcing(tc.half, nil))
			lands := map[string]model.ObjectID{"Plains": engine.PutOntoBattlefield(g, 0, "Plains"), "Mountain": engine.PutOntoBattlefield(g, 0, "Mountain")}
			recruit := engine.PutCardInHand(g, 0, borosRecruit())

			if err := g.CastSpell(0, recruit, engine.CastChoices{}); err != nil {
				t.Fatalf("CastSpell(0, Boros Recruit) returned unexpected error: %v", err)
			}
			if tapped, _ := g.IsTapped(lands[tc.tapped]); !tapped {
				t.Errorf("IsTapped(%s) = false, want it tapped for the half announced", tc.tapped)
			}
			if tapped, _ := g.IsTapped(lands[tc.spare]); tapped {
				t.Errorf("IsTapped(%s) = true, want it untapped", tc.spare)
			}
		})
	}
}

// TestRule601_2h_ACastIsOfferedAsPayableWithManaOfEitherHalf checks 601.2h, 107.4e: Actions says Boros Recruit can be paid for with a Mountain alone, or a Plains, and not with a Forest.
func TestRule601_2h_ACastIsOfferedAsPayableWithManaOfEitherHalf(t *testing.T) {
	t.Parallel()

	for land, payable := range map[string]bool{"Mountain": true, "Plains": true, "Forest": false} {
		t.Run(land, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			engine.PutOntoBattlefield(g, 0, land)
			engine.PutCardInHand(g, 0, borosRecruit())

			want := castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: model.Cost{Mana: model.ManaCost{Hybrid: model.HybridMana{model.HybridSymbolRW: 1}}}, Payable: payable}
			wantOffers(t, g, "Boros Recruit", want)
		})
	}
}

// TestRule609_4b_AnyColorPaysAHybridManaSymbolWithNothingToAnnounce checks 609.4b, 107.4e: a player who may spend mana as though it were of any color pays Boros Recruit's {R/W} with {G},
// and is asked for no half, as either is paid with any mana. The symbol still has to be paid: with no mana they can't cast it.
func TestRule609_4b_AnyColorPaysAHybridManaSymbolWithNothingToAnnounce(t *testing.T) {
	t.Parallel()

	var asked [][]choices.Option
	g := mustNewGameInMainPhaseWith(t, announcing(W, &asked))
	engine.Tap(g, engine.PutOntoBattlefield(g, 0, "Chromatic Orrery")) // its own mana would pay it
	recruit := engine.PutCardInHand(g, 0, borosRecruit())

	if err := g.CastSpell(0, recruit, engine.CastChoices{}); !errors.Is(err, engine.ErrNotEnoughMana) {
		t.Fatalf("CastSpell(0, Boros Recruit) with no mana error = %v, want %v", err, engine.ErrNotEnoughMana)
	}
	engine.AddMana(g, 0, G)
	if err := g.CastSpell(0, recruit, engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Boros Recruit) with {G} returned unexpected error: %v", err)
	}
	if len(asked) != 0 {
		t.Errorf("announcements = %v, want none", asked)
	}
}

// TestRule202_2d_APermanentWithAHybridManaSymbolIsBothColors checks 202.2d, 202.3f: Boros Recruit on the battlefield is red and white, with mana value 1.
func TestRule202_2d_APermanentWithAHybridManaSymbolIsBothColors(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	recruit := engine.PutCardOntoBattlefield(g, 0, borosRecruit())

	o, _ := g.Object(recruit)
	if want := model.NewColors(R, W); o.Colors != want {
		t.Errorf("Colors = %b, want %b", o.Colors, want)
	}
	if o.ManaValue != 1 {
		t.Errorf("ManaValue = %d, want 1", o.ManaValue)
	}
}
