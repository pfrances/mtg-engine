package engine_test

// Damage divided among targets as a spell or ability is put on the stack (601.2d, 602.2b, 603.3d): Shatterskull Smashing, Fury and Living Inferno.

import (
	"errors"
	"math"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestRule601_2d_EachTargetReceivesItsShareOfTheDivision checks 601.2d, 120.2: Shatterskull Smashing deals each target what was announced for it,
// and, X being 6 or more, twice X in all.
func TestRule601_2d_EachTargetReceivesItsShareOfTheDivision(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		x             int
		division      []int // between Ancient Brontodon, a 9/9, and Grizzly Bears, a 2/2
		damage, bears int
	}{
		"X of 3":                  {x: 3, division: []int{2, 1}, damage: 2, bears: 1},
		"X of 5":                  {x: 5, division: []int{4, 1}, damage: 4, bears: 1},
		"X of 6 is twice as much": {x: 6, division: []int{8, 4}, damage: 8, bears: 0},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := smashing(t, nil, 8, "Ancient Brontodon", "Grizzly Bears")
			theirs := g.Permanents(1)

			if err := castSmashing(g, tc.x, theirs, tc.division); err != nil {
				t.Fatalf("CastSpell returned unexpected error: %v", err)
			}
			passAll(t, g)

			if got := g.Damage(theirs[0]); got != tc.damage {
				t.Errorf("Damage(Ancient Brontodon) = %d, want %d", got, tc.damage)
			}
			if got := len(g.Permanents(1)) - 1; got != tc.bears {
				t.Errorf("Grizzly Bears left = %d, want %d", got, tc.bears)
			}
		})
	}
}

// TestRule608_2b_TheShareOfAnIllegalTargetGoesToNoOther checks 608.2b: with one target exiled by Swords to Plowshares before Shatterskull Smashing resolves,
// the other receives its own share.
func TestRule608_2b_TheShareOfAnIllegalTargetGoesToNoOther(t *testing.T) {
	t.Parallel()

	for name, exiled := range map[string]int{"the first": 0, "the second": 1} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustPerformStart(t, mustCatalog(t, ancientBrontodon(), plowshares()), nil, []string{"Shatterskull Smashing", "Swords to Plowshares"},
				append(slices.Repeat([]string{"Mountain"}, 5), "Plains"), []string{"Ancient Brontodon", "Ancient Brontodon"})
			theirs := g.Permanents(1)
			swords := g.Hand(0)[1]
			shatterskull := g.Hand(0)[0]
			for _, id := range g.Permanents(0)[:5] {
				mustTapForMana(t, g, 0, id)
			}
			mustCastHeld(t, g, shatterskull, engine.CastChoices{X: 3, Targets: [][]model.Target{objectTargets(theirs)}, Division: [][]int{{1, 2}}})
			mustTapForMana(t, g, 0, g.Permanents(0)[5])
			mustCastHeld(t, g, swords, engine.CastChoices{Targets: [][]model.Target{objectTargets(theirs[exiled : exiled+1])}})
			passAll(t, g)
			passAll(t, g)

			if got, want := g.Damage(theirs[1-exiled]), 2-exiled; got != want {
				t.Errorf("Damage(the other) = %d, want %d", got, want)
			}
		})
	}
}

// mustCastHeld has player 0 cast the card they hold with the choices.
func mustCastHeld(t *testing.T, g *engine.Game, id model.ObjectID, choices engine.CastChoices) {
	t.Helper()

	if err := g.CastSpell(0, id, choices); err != nil {
		t.Fatalf("CastSpell(%q) returned unexpected error: %v", g.Name(id), err)
	}
}

// TestRule601_2d_ADivisionGivesEachTargetAtLeastOneOfAllTheAmount checks 601.2d, 601.2e: a cast announcing any other division, or more targets than what is divided,
// is refused.
func TestRule601_2d_ADivisionGivesEachTargetAtLeastOneOfAllTheAmount(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		x        int
		targets  int
		division []int
		want     error
	}{
		"none for one target":     {x: 3, targets: 2, division: []int{3, 0}, want: engine.ErrIllegalDivision},
		"a negative share":        {x: 3, targets: 2, division: []int{4, -1}, want: engine.ErrIllegalDivision},
		"more than the amount":    {x: 3, targets: 2, division: []int{2, 2}, want: engine.ErrIllegalDivision},
		"less than the amount":    {x: 3, targets: 2, division: []int{1, 1}, want: engine.ErrIllegalDivision},
		"a share short":           {x: 3, targets: 2, division: []int{3}, want: engine.ErrIllegalDivision},
		"a share for no target":   {x: 3, targets: 1, division: []int{2, 1}, want: engine.ErrIllegalDivision},
		"none announced":          {x: 3, targets: 1, want: engine.ErrIllegalDivision},
		"a share of no target":    {x: 3, targets: 0, division: []int{3}, want: engine.ErrIllegalDivision},
		"more targets than X":     {x: 1, targets: 2, division: []int{1, 0}, want: engine.ErrWrongNumberOfTargets},
		"a target for X of 0":     {x: 0, targets: 1, want: engine.ErrWrongNumberOfTargets},
		"no target for X of 0":    {x: 0, targets: 0},
		"no target for X above 0": {x: 3, targets: 0},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := smashing(t, nil, 5, "Grizzly Bears", "Ancient Brontodon")

			err := castSmashing(g, tc.x, g.Permanents(1)[:tc.targets], tc.division)

			if !errors.Is(err, tc.want) {
				t.Errorf("CastSpell error = %v, want %v", err, tc.want)
			}
		})
	}
}

// castSmashing has player 0 cast their Shatterskull Smashing with the value of X at the targets with the division, tapping their Mountains.
func castSmashing(g *engine.Game, x int, targets []model.ObjectID, division []int) error {
	for _, id := range g.Permanents(0) {
		if err := g.TapForMana(0, id, engine.ManaChoice{}); err != nil {
			return err
		}
	}
	choices := engine.CastChoices{X: x, Targets: [][]model.Target{objectTargets(targets)}}
	if division != nil {
		choices.Division = [][]int{division}
	}
	return g.CastSpell(0, g.Hand(0)[0], choices)
}

// TestRule601_2d_ASpellThatDividesNothingTakesNoDivision checks 601.2d: a division announced for a spell that divides nothing is refused.
func TestRule601_2d_ASpellThatDividesNothingTakesNoDivision(t *testing.T) {
	t.Parallel()

	for name, division := range map[string][][]int{"shares": {{1}}, "lists for more instances": {nil, nil}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustPerformStart(t, mustCatalog(t, plowshares()), nil, []string{"Swords to Plowshares"}, []string{"Plains"}, []string{"Grizzly Bears"})
			if err := g.TapForMana(0, g.Permanents(0)[0], engine.ManaChoice{}); err != nil {
				t.Fatalf("TapForMana returned unexpected error: %v", err)
			}

			err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: [][]model.Target{objectTargets(g.Permanents(1))}, Division: division})

			if !errors.Is(err, engine.ErrIllegalDivision) {
				t.Errorf("CastSpell error = %v, want %v", err, engine.ErrIllegalDivision)
			}
		})
	}
}

// plowshares returns Swords to Plowshares, which exiles a target of a spell that waits to resolve. Its life gain isn't played.
func plowshares() *model.OracleCard {
	return model.PartlyWired(model.Instant(model.CopiableValues{
		Name: "Swords to Plowshares", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1}}, Types: model.NewTypeSet(model.CardTypeInstant),
		Oracle: "Exile target creature. Its controller gains life equal to its power.",
		Abilities: []model.Ability{model.SpellAbility{Effect: model.On(model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}),
			func(ctx model.Ctx, targets []model.ObjectID) { ctx.Exile(targets...) })}},
	}), "the life its controller gains")
}

// TestRule601_2d_WhatCanBeChosenSaysTheAmountDivided checks 601.2b-d: with X of 1, one target may be chosen, among which 1 is divided.
func TestRule601_2d_WhatCanBeChosenSaysTheAmountDivided(t *testing.T) {
	t.Parallel()

	for x, want := range map[int]choices.TargetOptions{0: {Most: 0, Divide: 0}, 1: {Most: 1, Divide: 1}, 6: {Most: 2, Divide: 12}} {
		g := smashing(t, nil, 0, "Grizzly Bears", "Ancient Brontodon")

		got := g.CastOptions(0, g.Hand(0)[0], engine.CastChoices{X: x}).Modes[0].Targets[0]

		if got.Most != want.Most || got.Divide != want.Divide {
			t.Errorf("X of %d: Most = %d, Divide = %d, want %d, %d", x, got.Most, got.Divide, want.Most, want.Divide)
		}
	}
}

// TestRule601_2d_APerformedCastAnnouncesTheDivision checks 601.2b-d: the Chooser divides X among the two targets it chose, one for each option it takes.
// A division that leaves a target without any is refused, and the default one taken: 1 to each and the rest to the last.
func TestRule601_2d_APerformedCastAnnouncesTheDivision(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		division      []int
		first, second int
	}{
		"as chosen":      {division: []int{2, 1}, first: 2, second: 1},
		"all to the one": {division: []int{3}, first: 1, second: 2},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			chooser := divides([]int{0, 1}, tc.division...)
			x3 := chooser.pick
			chooser.pick = func(v engine.PlayerView, c choices.Choice) []int {
				if c.Purpose.Action == model.ActionChooseX {
					return []int{3}
				}
				return x3(v, c)
			}
			g := smashing(t, chooser, 5, "Ancient Brontodon", "Ancient Brontodon")
			theirs := g.Permanents(1)
			card := g.Hand(0)[0]

			mustPerform(t, g, mustListed(t, g, engine.ActionKindCast, card, func(a engine.Action) bool { return a.Way.Form == model.FormNormal }))
			passAll(t, g)

			c := chooser.about(model.ActionDivide)
			want := []choices.Option{{Kind: choices.OptionKindObject, Object: theirs[0]}, {Kind: choices.OptionKindObject, Object: theirs[1]}}
			if c.Player != 0 || c.Object != card || c.Least != 3 || c.Most != 3 || !c.MoreThanOnce || !slices.Equal(c.Options, want) {
				t.Errorf("Choice of the division = %+v, want player 0 dividing 3 among %v for %d", c, want, card)
			}
			if got := [2]int{g.Damage(theirs[0]), g.Damage(theirs[1])}; got != [2]int{tc.first, tc.second} {
				t.Errorf("damage = %v, want [%d %d]", got, tc.first, tc.second)
			}
		})
	}
}

// TestRule601_2d_ADivisionThatCanBeMadeOnlyOneWayIsAskedOfNoOne checks 601.2d: with no target or one, or as many targets as what is divided, the division is what it must be.
func TestRule601_2d_ADivisionThatCanBeMadeOnlyOneWayIsAskedOfNoOne(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		targets       []int
		x             int
		first, second int
	}{
		"no target":                {targets: []int{}, x: 3},
		"one target":               {targets: []int{0}, x: 3, first: 3},
		"as many targets as X is":  {targets: []int{0, 1}, x: 2, first: 1, second: 1},
		"one target for an X of 1": {targets: []int{0}, x: 1, first: 1},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			chooser := divides(tc.targets)
			pick := chooser.pick
			chooser.pick = func(v engine.PlayerView, c choices.Choice) []int {
				if c.Purpose.Action == model.ActionChooseX {
					return []int{tc.x}
				}
				return pick(v, c)
			}
			g := smashing(t, chooser, 5, "Ancient Brontodon", "Ancient Brontodon")
			theirs := g.Permanents(1)

			mustPerform(t, g, mustListed(t, g, engine.ActionKindCast, g.Hand(0)[0], func(a engine.Action) bool { return a.Way.Form == model.FormNormal }))
			passAll(t, g)

			if c := chooser.about(model.ActionDivide); c.Least != 0 {
				t.Errorf("Choice of the division = %+v, want none", c)
			}
			if got := [2]int{g.Damage(theirs[0]), g.Damage(theirs[1])}; got != [2]int{tc.first, tc.second} {
				t.Errorf("damage = %v, want [%d %d]", got, tc.first, tc.second)
			}
		})
	}
}

// smashing starts with Shatterskull Smashing in player 0's hand, the Mountains on their side and the other permanents on player 1's.
func smashing(t *testing.T, chooser engine.Chooser, mountains int, theirs ...string) *engine.Game {
	t.Helper()

	return mustPerformStart(t, mustCatalog(t, ancientBrontodon()), chooser, []string{"Shatterskull Smashing"}, slices.Repeat([]string{"Mountain"}, mountains), theirs)
}

// TestRule603_3d_ATriggeredAbilityHasItsDivisionAnnouncedAsItIsPutOnTheStack checks 603.3d, 601.2d: Fury's controller divides 4 among the targets of its trigger.
func TestRule603_3d_ATriggeredAbilityHasItsDivisionAnnouncedAsItIsPutOnTheStack(t *testing.T) {
	t.Parallel()

	chooser := divides([]int{0, 1}, 3, 1)
	g := mustPerformStart(t, mustCatalog(t, fury(), ancientBrontodon()), chooser, []string{"Fury"}, slices.Repeat([]string{"Mountain"}, 5),
		[]string{"Ancient Brontodon", "Ancient Brontodon"})
	theirs := g.Permanents(1)

	mustPerform(t, g, mustListed(t, g, engine.ActionKindCast, g.Hand(0)[0]))
	passAll(t, g)
	passAll(t, g)

	if got := [2]int{g.Damage(theirs[0]), g.Damage(theirs[1])}; got != [2]int{3, 1} {
		t.Errorf("damage = %v, want [3 1]", got)
	}
}

// fury returns Fury, of which only the triggered ability is played.
func fury() *model.OracleCard {
	creatures := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature, model.CardTypePlaneswalker)}
	return model.PartlyWired(model.Permanent(model.CopiableValues{
		Name: "Fury", ManaCost: model.ManaCost{Generic: 3, Symbols: model.Mana{model.ColorRed: 2}}, Types: model.NewTypeSet(model.CardTypeCreature),
		Subtypes: model.ListOf("Elemental", "Incarnation"), Power: 3, Toughness: 3,
		Oracle: "Double strike\nWhen Fury enters, it deals 4 damage divided as you choose among any number of target creatures and/or planeswalkers.\nEvoke—Exile a red card from your hand.",
		Abilities: []model.Ability{model.Whenever(model.Enters(model.A(model.ObjectFilter{This: true})),
			model.OnDivided(4, model.UpTo(4, model.AsRecipient(model.TargetPermanent(creatures))),
				func(ctx model.Ctx, shares []model.Share[model.Recipient]) { ctx.DealDivided(ctx.Source(), shares...) })).Paragraph(2)},
	}), "double strike and evoke")
}

// TestRule602_2b_AnActivatedAbilityHasItsDivisionAnnounced checks 602.2b, 601.2d: Living Inferno's controller divides its power as they activate its ability,
// with the Chooser or with the choices they give.
func TestRule602_2b_AnActivatedAbilityHasItsDivisionAnnounced(t *testing.T) {
	t.Parallel()

	for name, activate := range map[string]func(t *testing.T, g *engine.Game, inferno model.ObjectID, theirs []model.ObjectID){
		"performed": func(t *testing.T, g *engine.Game, inferno model.ObjectID, _ []model.ObjectID) {
			t.Helper()
			mustPerform(t, g, mustListed(t, g, engine.ActionKindActivate, inferno))
		},
		"with its choices": func(t *testing.T, g *engine.Game, inferno model.ObjectID, theirs []model.ObjectID) {
			t.Helper()
			choices := engine.CastChoices{Targets: [][]model.Target{objectTargets(theirs)}, Division: [][]int{{6, 1}}}
			if err := g.ActivateAbility(0, inferno, 0, choices); !errors.Is(err, engine.ErrIllegalDivision) {
				t.Fatalf("ActivateAbility dividing 7 of 8 error = %v, want %v", err, engine.ErrIllegalDivision)
			}
			// Shares past the amount, whose sum overflows to it.
			three := engine.CastChoices{Targets: [][]model.Target{objectTargets(append([]model.ObjectID{inferno}, theirs...))}, Division: [][]int{{math.MaxInt, math.MaxInt, 10}}}
			if err := g.ActivateAbility(0, inferno, 0, three); !errors.Is(err, engine.ErrIllegalDivision) {
				t.Fatalf("ActivateAbility with shares past the amount error = %v, want %v", err, engine.ErrIllegalDivision)
			}
			choices.Division = [][]int{{6, 2}}
			if err := g.ActivateAbility(0, inferno, 0, choices); err != nil {
				t.Fatalf("ActivateAbility returned unexpected error: %v", err)
			}
			choices.Division[0][0] = 1 // the caller's to reuse
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustPerformStart(t, mustCatalog(t, livingInferno(), ancientBrontodon()), divides([]int{1, 2}, 6, 2), nil, []string{"Living Inferno"},
				[]string{"Ancient Brontodon", "Ancient Brontodon"})
			theirs := g.Permanents(1)

			activate(t, g, g.Permanents(0)[0], theirs)
			passAll(t, g)

			if got := [2]int{g.Damage(theirs[0]), g.Damage(theirs[1])}; got != [2]int{6, 2} {
				t.Errorf("damage = %v, want [6 2]", got)
			}
		})
	}
}

// divides returns a chooser that targets the given options and divides as told.
func divides(targets []int, division ...int) *asked {
	return &asked{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionTarget {
			return targets
		}
		var chosen []int
		if c.Purpose.Action == model.ActionDivide {
			for i, n := range division {
				chosen = append(chosen, slices.Repeat([]int{i}, n)...)
			}
		}
		return chosen
	}}
}

// livingInferno returns Living Inferno, without the damage dealt back to it.
func livingInferno() *model.OracleCard {
	power := func(v model.View) int { return v.Object(v.Source()).Power }
	return model.PartlyWired(model.Permanent(model.CopiableValues{
		Name: "Living Inferno", ManaCost: model.ManaCost{Generic: 6, Symbols: model.Mana{model.ColorRed: 2}}, Types: model.NewTypeSet(model.CardTypeCreature),
		Subtypes: model.ListOf("Elemental"), Power: 8, Toughness: 5,
		Oracle: "{T}: Living Inferno deals damage equal to its power divided as you choose among any number of target creatures. Each of those creatures deals damage equal to its power to Living Inferno.",
		Abilities: []model.Ability{model.ActivatedAbility{Cost: model.Cost{Tap: true}, Effect: model.OnDivided(power,
			model.UpTo(power, model.AsRecipient(model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}))),
			func(ctx model.Ctx, shares []model.Share[model.Recipient]) { ctx.DealDivided(ctx.Source(), shares...) })}},
	}), "the damage dealt back to it")
}

func objectTargets(ids []model.ObjectID) []model.Target {
	var targets []model.Target
	for _, id := range ids {
		targets = append(targets, model.TargetObject(id))
	}
	return targets
}

// TestRule601_2d_ADivisionIsOfTheInstanceThatDivides checks 601.2b-d, 700.2: of two modes, the second's division goes to its targets.
func TestRule601_2d_ADivisionIsOfTheInstanceThatDivides(t *testing.T) {
	t.Parallel()

	chooser := &asked{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		switch {
		case c.Purpose.Action == model.ActionTarget && c.Options[0].Kind == choices.OptionKindObject:
			return []int{0, 1}
		case c.Purpose.Action == model.ActionDivide:
			return []int{0, 0, 0, 1}
		}
		return nil
	}}
	g := mustPerformStart(t, mustCatalog(t, boons(), ancientBrontodon()), chooser, []string{"Boons"}, []string{"Mountain"},
		[]string{"Ancient Brontodon", "Ancient Brontodon"})
	theirs := g.Permanents(1)

	mustPerform(t, g, mustListed(t, g, engine.ActionKindCast, g.Hand(0)[0]))
	passAll(t, g)

	if got := [2]int{g.Damage(theirs[0]), g.Damage(theirs[1])}; got != [2]int{3, 1} {
		t.Errorf("damage = %v, want [3 1]", got)
	}
}

// boons returns a test card, no printed card known to have the shape: a modal spell whose second mode divides, so that the division isn't of the first instance
// of the word "target".
func boons() *model.OracleCard {
	return model.Sorcery(model.CopiableValues{
		Name: "Boons", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorRed: 1}}, Types: model.NewTypeSet(model.CardTypeSorcery),
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Choose(2, 2,
			model.NewMode("Target player gains 2 life.", model.On(model.TargetAPlayer(), func(ctx model.Ctx, players []model.PlayerID) { ctx.GainLife(2, players...) })),
			model.NewMode("Boons deals 4 damage divided as you choose among up to two target creatures.",
				model.OnDivided(4, model.UpTo(2, model.AsRecipient(model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}))),
					func(ctx model.Ctx, shares []model.Share[model.Recipient]) { ctx.DealDivided(ctx.Source(), shares...) })),
		)}},
	})
}

// ancientBrontodon returns Ancient Brontodon, a creature big enough to keep what a test's damage marks on it.
func ancientBrontodon() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Ancient Brontodon", ManaCost: model.ManaCost{Generic: 6, Symbols: model.Mana{model.ColorGreen: 2}},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Dinosaur"), Power: 9, Toughness: 9,
	})
}
