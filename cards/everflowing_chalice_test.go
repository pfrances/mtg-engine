package cards_test

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// chaliceStart has player 0, in their main phase, with Everflowing Chalice in hand and that many Forests.
func chaliceStart(forests int) engine.Start {
	s := engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Everflowing Chalice"}}, {Life: 20}},
	}
	for range forests {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Forest"})
	}
	return s
}

func TestEverflowingChalice_Multikicked(t *testing.T) {
	t.Parallel()

	for _, times := range []int{0, 1, 2} {
		t.Run(strconv.Itoa(times), func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, chaliceStart(5))
			card := mustInHand(t, g, "Everflowing Chalice")
			if err := g.CastSpell(0, card, engine.CastChoices{Times: []int{times}}); err != nil {
				t.Fatalf("CastSpell(Everflowing Chalice, %d times) returned unexpected error: %v", times, err)
			}
			if got := tappedPermanents(g); got != 2*times {
				t.Errorf("casting it kicked %d times tapped %d Forests, want %d", times, got, 2*times)
			}
			mustResolveStack(t, g)

			chalice := mustPermanentNamed(t, g, 0, "Everflowing Chalice").ID
			if got := mustObject(t, g, chalice).Counters.Of(model.CounterKindCharge); got != times {
				t.Errorf("kicked %d times, it has %d charge counters, want %d", times, got, times)
			}
			if times == 0 {
				return // with no charge counter there is no mana to add
			}
			if err := g.TapForMana(0, chalice, engine.ManaChoice{Ability: 1}); err != nil {
				t.Fatalf("TapForMana(Everflowing Chalice) returned unexpected error: %v", err)
			}
			if got := mustPlayer(t, g, 0).ManaPool[model.ColorColorless]; got != times {
				t.Errorf("kicked %d times, it added %d {C}, want %d", times, got, times)
			}
		})
	}
}

func TestEverflowingChalice_IllegalTimes(t *testing.T) {
	t.Parallel()

	// a spell without a cost paid any number of times has no number to announce (702.33a, 702.33c)
	kicker := mustGameAt(t, engine.Start{Turn: 3, Step: model.StepPrecombatMain, Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Blood-Sport Champion"}}, {Life: 20}}})
	if err := kicker.CastSpell(0, mustInHand(t, kicker, "Blood-Sport Champion"), engine.CastChoices{Times: []int{1}}); !errors.Is(err, engine.ErrIllegalTimes) {
		t.Errorf("CastSpell(Blood-Sport Champion, 1 time) returned %v, want ErrIllegalTimes", err)
	}

	g := mustGameAt(t, chaliceStart(5))
	card := mustInHand(t, g, "Everflowing Chalice")
	if err := g.CastSpell(0, card, engine.CastChoices{Times: []int{-1}}); !errors.Is(err, engine.ErrIllegalTimes) {
		t.Errorf("CastSpell(Everflowing Chalice, -1 times) returned %v, want ErrIllegalTimes", err)
	}
	if err := g.CastSpell(0, card, engine.CastChoices{Times: []int{3}}); !errors.Is(err, engine.ErrNotEnoughMana) {
		t.Errorf("CastSpell(Everflowing Chalice, 3 times) with 5 Forests returned %v, want ErrNotEnoughMana", err)
	}
	// a number no player could pay is refused before it is added up
	if err := g.CastSpell(0, card, engine.CastChoices{Times: []int{1 << 62}}); !errors.Is(err, engine.ErrIllegalTimes) {
		t.Errorf("CastSpell(Everflowing Chalice, 1<<62 times) returned %v, want ErrIllegalTimes", err)
	}
	// nor is a cost paid any number of times one a proposal lists as paid once
	if err := g.CastSpell(0, card, engine.CastChoices{Optional: []int{0}}); !errors.Is(err, engine.ErrNoSuchWay) {
		t.Errorf("CastSpell(Everflowing Chalice, its multikicker listed once) returned %v, want ErrNoSuchWay", err)
	}
}

// numberChooser pays every optional cost: it takes the greatest of the numbers of times offered to it, which it keeps, and does what it may.
type numberChooser struct {
	engine.DefaultChooser

	offered []int
}

func (c *numberChooser) Choose(v engine.PlayerView, choice choices.Choice) ([]int, bool) {
	if choice.Purpose.Action != model.ActionChooseTimes {
		if len(choice.Options) == 1 && choice.Options[0].Kind == choices.OptionKindDo {
			return []int{0}, true
		}
		return c.DefaultChooser.Choose(v, choice)
	}
	for _, o := range choice.Options {
		c.offered = append(c.offered, o.Number)
	}
	return []int{len(choice.Options) - 1}, true
}

// TestEverflowingChalice_TimesAsked checks that the player who casts it by an action announces how many times they kick it, up to what they can pay (601.2b, 608.2d).
func TestEverflowingChalice_TimesAsked(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		forests int
		offered []int
	}{
		{1, nil},
		{2, []int{0, 1}},
		{5, []int{0, 1, 2}},
	} {
		t.Run(fmt.Sprintf("%d_forests", tc.forests), func(t *testing.T) {
			t.Parallel()

			chooser := &numberChooser{}
			g := mustGameChoosingAt(t, chooser, chaliceStart(tc.forests))
			if err := g.Perform(0, mustCastAction(t, g, g.Hand(0)[0])); err != nil {
				t.Fatalf("Perform(cast Everflowing Chalice) returned unexpected error: %v", err)
			}
			mustResolveStack(t, g)

			if !slices.Equal(chooser.offered, tc.offered) {
				t.Errorf("with %d Forests, the numbers of times offered are %v, want %v", tc.forests, chooser.offered, tc.offered)
			}
			chalice := mustPermanentNamed(t, g, 0, "Everflowing Chalice").ID
			if got, want := mustObject(t, g, chalice).Counters.Of(model.CounterKindCharge), max(len(tc.offered)-1, 0); got != want {
				t.Errorf("with %d Forests, it has %d charge counters, want %d", tc.forests, got, want)
			}
		})
	}
}

// TestEverflowingChalice_CastByCascade checks that a spell cast as another resolves takes its optional costs too (601.2b, 608.2g), though its mana cost isn't paid (118.9d).
func TestEverflowingChalice_CastByCascade(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		card       string
		tapped     int
		counters   int
		deathtouch bool
	}{
		{"Everflowing Chalice", 8, 2, false},
		{"Blood-Sport Champion", 6, 0, true},
	} {
		t.Run(tc.card, func(t *testing.T) {
			t.Parallel()

			start := engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Bloodbraid Elf"}, Library: engine.NewLibrary("Island", tc.card)}, {Life: 20}},
			}
			start.Battlefield = append(start.Battlefield, engine.Permanent{Card: "Merfolk of the Pearl Trident"})
			for _, land := range []string{"Mountain", "Mountain", "Forest", "Forest", "Forest", "Forest", "Forest", "Forest"} {
				start.Battlefield = append(start.Battlefield, engine.Permanent{Card: land})
			}
			g := mustGameChoosingAt(t, &numberChooser{}, start)
			mustCastFromHandAndResolve(t, g)

			if got := tappedPermanents(g); got != tc.tapped {
				t.Errorf("cascading into %s tapped %d lands, want %d", tc.card, got, tc.tapped)
			}
			if got := mustObject(t, g, mustPermanentNamed(t, g, 0, tc.card).ID).Counters.Of(model.CounterKindCharge); got != tc.counters {
				t.Errorf("%s has %d charge counters, want %d", tc.card, got, tc.counters)
			}
			if got := mustPermanentNamed(t, g, 0, "Merfolk of the Pearl Trident").Keywords.Has(model.KeywordDeathtouch); got != tc.deathtouch {
				t.Errorf("after cascading into %s, the Merfolk has deathtouch: %t, want %t", tc.card, got, tc.deathtouch)
			}
		})
	}
}
