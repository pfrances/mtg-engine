package model_test

import (
	"testing"

	"mtg-engine/model"
)

// watching is a view from object 1, of player 0.
type watching struct{ model.View }

func (watching) You() model.PlayerID          { return 0 }
func (watching) Source() model.ObjectID       { return 1 }
func (watching) SourceBecame() model.ObjectID { return 0 }
func (watching) InGame(model.PlayerID) bool   { return true }

// TestRule109_2_AFilterSaysWhatAnObjectIsNotWhereItIs checks 109.2, 109.3, 111.1, 109.5: each part of a filter, and its negation, on a creature, on a creature spell
// (which a "noncreature" filter doesn't match), and on what isn't an object, which none matches.
func TestRule109_2_AFilterSaysWhatAnObjectIsNotWhereItIs(t *testing.T) {
	t.Parallel()

	creature, artifact := model.NewTypeSet(model.CardTypeCreature), model.NewTypeSet(model.CardTypeArtifact)
	legendary := model.NewSupertypeSet(model.SupertypeLegendary)
	flying, trample := model.NewKeywordSet(model.KeywordFlying), model.NewKeywordSet(model.KeywordTrample)
	bird := model.Object{
		ID: 1, Kind: model.ObjectKindPermanent, Types: creature, Supertypes: legendary, Subtypes: model.ListOf("Bird", "Wizard"), Keywords: flying, Token: true,
	}
	spell := model.Object{ID: 2, Kind: model.ObjectKindSpell, Types: creature, Controller: 1}
	tests := []struct {
		name        string
		filter      model.ObjectFilter
		bird, spell bool
	}{
		{name: "any", bird: true, spell: true},
		{name: "creature", filter: model.ObjectFilter{Types: creature | artifact}, bird: true, spell: true},
		{name: "artifact", filter: model.ObjectFilter{Types: artifact}},
		{name: "noncreature", filter: model.ObjectFilter{ExcludedTypes: creature}},
		{name: "legendary", filter: model.ObjectFilter{Supertypes: legendary}, bird: true},
		{name: "nonlegendary", filter: model.ObjectFilter{ExcludedSupertypes: legendary}, spell: true},
		{name: "wizard_or_elf", filter: model.ObjectFilter{Subtypes: model.ListOf("Elf", "Wizard")}, bird: true},
		{name: "non_bird", filter: model.ObjectFilter{ExcludedSubtypes: model.ListOf("Bird")}, spell: true},
		{name: "with_flying", filter: model.ObjectFilter{Keywords: flying}, bird: true},
		{name: "with_flying_and_trample", filter: model.ObjectFilter{Keywords: flying | trample}},
		{name: "without_flying", filter: model.ObjectFilter{ExcludedKeywords: flying}, spell: true},
		{name: "token", filter: model.ObjectFilter{Token: true}, bird: true},
		{name: "nontoken", filter: model.ObjectFilter{Nontoken: true}, spell: true},
		{name: "this", filter: model.ObjectFilter{This: true}, bird: true},
		{name: "another", filter: model.ObjectFilter{Another: true}, spell: true},
		{name: "you_control", filter: model.ObjectFilter{Controller: model.You()}, bird: true},
		{name: "an_opponent_controls", filter: model.ObjectFilter{Controller: model.AnOpponent()}, spell: true},
		{name: "where", filter: model.ObjectFilter{Where: func(_ model.View, o model.Object) bool { return o.ID == 2 }}, spell: true},
		{
			name:   "where_and_creature",
			filter: model.ObjectFilter{Types: artifact, Where: func(model.View, model.Object) bool { return true }},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := tc.filter.Matches(watching{}, bird); got != tc.bird {
				t.Errorf("Matches(bird) = %t, want %t", got, tc.bird)
			}
			if got := tc.filter.Matches(watching{}, spell); got != tc.spell {
				t.Errorf("Matches(spell) = %t, want %t", got, tc.spell)
			}
			if tc.filter.Matches(watching{}, model.Object{}) {
				t.Error("Matches(no object) = true, want false")
			}
			if got, want := tc.filter.IsZero(), tc.name == "any"; got != want {
				t.Errorf("IsZero() = %t, want %t", got, want)
			}
		})
	}
}

// TestRule702_11e_AFilterForHexproofFindsHexproofFrom checks 702.11e, 702.1d: a "hexproof from [quality]" ability is a hexproof ability, so "with hexproof" finds
// a creature that has one and "without hexproof" doesn't; "with hexproof from" doesn't find a creature with hexproof alone.
func TestRule702_11e_AFilterForHexproofFindsHexproofFrom(t *testing.T) {
	t.Parallel()

	hexproof, from := model.NewKeywordSet(model.KeywordHexproof), model.NewKeywordSet(model.KeywordHexproofFrom)
	tests := []struct {
		name     string
		filter   model.ObjectFilter
		keywords model.KeywordSet
		want     bool
	}{
		{name: "with_hexproof_finds_hexproof_from", filter: model.ObjectFilter{Keywords: hexproof}, keywords: from, want: true},
		{name: "without_hexproof_leaves_out_hexproof_from", filter: model.ObjectFilter{ExcludedKeywords: hexproof}, keywords: from, want: false},
		{name: "with_hexproof_from_leaves_out_hexproof", filter: model.ObjectFilter{Keywords: from}, keywords: hexproof, want: false},
		{name: "with_hexproof_finds_hexproof", filter: model.ObjectFilter{Keywords: hexproof}, keywords: hexproof, want: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			o := model.Object{ID: 2, Kind: model.ObjectKindPermanent, Types: model.NewTypeSet(model.CardTypeCreature), Keywords: tc.keywords}
			if got := tc.filter.Matches(watching{}, o); got != tc.want {
				t.Errorf("Matches(creature with keywords %b) = %t, want %t", tc.keywords, got, tc.want)
			}
		})
	}
}

// afterPlayer2Left is a view from player 0 of a game player 2 has left.
type afterPlayer2Left struct{ watching }

func (afterPlayer2Left) InGame(p model.PlayerID) bool { return p != 2 }

// TestRule102_3_AnOpponentIsAPlayerInTheGameOtherThanYou checks 102.1, 102.3, 800.4g: "an opponent" is a player in the game other than you, so it isn't one who has left it,
// while "a player", "you" and "that player" say nothing of who is in the game.
func TestRule102_3_AnOpponentIsAPlayerInTheGameOtherThanYou(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		filter model.PlayerFilter
		want   [3]bool // for players 0 (you), 1 and 2 (who has left)
	}{
		{"a_player", model.APlayer(), [3]bool{true, true, true}},
		{"you", model.You(), [3]bool{true, false, false}},
		{"an_opponent", model.AnOpponent(), [3]bool{false, true, false}},
		{"that_player_who_left", model.ThatPlayer(2), [3]bool{false, false, true}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			for p := range model.PlayerID(3) {
				if got := tc.filter.Matches(afterPlayer2Left{}, p); got != tc.want[p] {
					t.Errorf("Matches(player %d) = %t, want %t", p, got, tc.want[p])
				}
			}
		})
	}
}

func TestRule508_1k_AFilterOfAttackersIsNotTheZeroValue(t *testing.T) {
	t.Parallel()

	if (model.ObjectFilter{Attacking: true}).IsZero() {
		t.Errorf("IsZero() of a filter of attacking objects = true, want false")
	}
}

func TestRule701_15b_AFilterOfGoadedCreaturesIsNotTheZeroValue(t *testing.T) {
	t.Parallel()

	if (model.ObjectFilter{Goaded: true}).IsZero() {
		t.Errorf("IsZero() of a filter of goaded objects = true, want false")
	}
}

// TestRule110_5d_OnlyAPermanentIsTappedOrUntapped checks 110.5, 110.5d, 614.12: "tapped" and "untapped" each keep a permanent with that status, and no card or spell elsewhere,
// which has none. A permanent about to enter is read as it would be on the battlefield, though it is still a card.
func TestRule110_5d_OnlyAPermanentIsTappedOrUntapped(t *testing.T) {
	t.Parallel()

	tapped := model.Object{ID: 1, Kind: model.ObjectKindPermanent, Zone: model.ZoneBattlefield, Tapped: true}
	untapped := model.Object{ID: 2, Kind: model.ObjectKindPermanent, Zone: model.ZoneBattlefield}
	card := model.Object{ID: 3, Kind: model.ObjectKindCard, Zone: model.ZoneGraveyard}
	spell := model.Object{ID: 4, Kind: model.ObjectKindSpell, Zone: model.ZoneStack}
	entering := model.Object{ID: 5, Kind: model.ObjectKindCard, Zone: model.ZoneBattlefield}
	tests := []struct {
		name                                    string
		filter                                  model.ObjectFilter
		tapped, untapped, card, spell, entering bool
	}{
		{name: "tapped", filter: model.ObjectFilter{Tapped: true}, tapped: true},
		{name: "untapped", filter: model.ObjectFilter{Untapped: true}, untapped: true, entering: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			for o, want := range map[*model.Object]bool{&tapped: tc.tapped, &untapped: tc.untapped, &card: tc.card, &spell: tc.spell, &entering: tc.entering} {
				if got := tc.filter.Matches(watching{}, *o); got != want {
					t.Errorf("Matches(object %d) = %t, want %t", o.ID, got, want)
				}
			}
			if tc.filter.IsZero() {
				t.Error("IsZero() = true, want false")
			}
		})
	}
}

// TestRule303_4b_AFilterForAttachedToAPermanentKeepsWhatIsAttached checks 301.5a, 303.4b: "attached to a permanent" keeps a permanent attached to one, and no other.
func TestRule303_4b_AFilterForAttachedToAPermanentKeepsWhatIsAttached(t *testing.T) {
	t.Parallel()

	attached := model.ObjectFilter{AttachedToPermanent: true}
	aura := model.Object{ID: 1, Kind: model.ObjectKindPermanent, AttachedTo: 2}

	if !attached.Matches(watching{}, aura) {
		t.Error("Matches(an Aura attached to a permanent) = false, want true")
	}
	if attached.Matches(watching{}, model.Object{ID: 3, Kind: model.ObjectKindPermanent}) {
		t.Error("Matches(a permanent attached to nothing) = true, want false")
	}
	if attached.IsZero() {
		t.Error("IsZero() = true, want false")
	}
}

// TestRule122_1_AFilterSaysWhichCountersAnObjectHas checks 122.1: "with a slime counter on it", "with a counter on it" and "with no counters on it".
func TestRule122_1_AFilterSaysWhichCountersAnObjectHas(t *testing.T) {
	t.Parallel()

	slimed := model.Object{ID: 1, Kind: model.ObjectKindPermanent, Counters: model.CountersOf(model.CounterKindSlime, 1)}
	grown := model.Object{ID: 2, Kind: model.ObjectKindPermanent, Counters: model.CountersOf(model.CounterKindPlusOnePlusOne, 2)}
	bare := model.Object{ID: 3, Kind: model.ObjectKindPermanent}
	tests := []struct {
		name                 string
		filter               model.ObjectFilter
		slimed, grown, plain bool
	}{
		{name: "a_slime_counter", filter: model.ObjectFilter{Counter: model.CounterKindSlime}, slimed: true},
		{name: "a_counter", filter: model.ObjectFilter{AnyCounter: true}, slimed: true, grown: true},
		{name: "no_counters", filter: model.ObjectFilter{NoCounters: true}, plain: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			for o, want := range map[*model.Object]bool{&slimed: tc.slimed, &grown: tc.grown, &bare: tc.plain} {
				if got := tc.filter.Matches(watching{}, *o); got != want {
					t.Errorf("Matches(object %d) = %t, want %t", o.ID, got, want)
				}
			}
			if tc.filter.IsZero() {
				t.Error("IsZero() = true, want false")
			}
		})
	}
}

// TestRule202_3_AFilterSaysWhichManaValuesAnObjectHas checks 202.3, 202.3a: "with mana value 3 or less" keeps an object of mana value 3 and one with no mana cost, whose
// mana value is 0, and not one of mana value 4.
func TestRule202_3_AFilterSaysWhichManaValuesAnObjectHas(t *testing.T) {
	t.Parallel()

	atMostThree := model.ObjectFilter{ManaValue: model.AtMost(3)}
	for generic, want := range map[int]bool{0: true, 3: true, 4: false} {
		o := model.Object{ID: 1, Kind: model.ObjectKindPermanent, ManaCost: model.ManaCost{Generic: generic}}
		if got := atMostThree.Matches(watching{}, o); got != want {
			t.Errorf("Matches(mana value %d) = %t, want %t", generic, got, want)
		}
	}
	if atMostThree.IsZero() {
		t.Error("IsZero() = true, want false")
	}
}
