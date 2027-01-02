package engine_test

// What an observer is told of the spells and abilities that resolve or are countered, and of the mana spent on costs (#667).

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// eventsOf returns the events told of the type E, in order.
func eventsOf[E model.Event](o *observed) []E {
	var of []E
	for _, e := range o.events() {
		if e, ok := e.(E); ok {
			of = append(of, e)
		}
	}
	return of
}

// TestRule608_2n_TheObserverIsToldThatASpellResolvedOnceItHasLeftTheStack checks 608.2n: Lightning Strike resolves and is put into its owner's graveyard.
func TestRule608_2n_TheObserverIsToldThatASpellResolvedOnceItHasLeftTheStack(t *testing.T) {
	t.Parallel()

	o := &observed{}
	g := observedStrike(t, engine.Config{Observer: o})
	castStrike(t, g)
	strike := g.Stack()[0]

	resolveStack(t, g)

	events := o.events()
	left := slices.IndexFunc(events, func(e model.Event) bool { l, ok := e.(model.LeftZone); return ok && l.Object == strike })
	resolved := slices.Index(events, model.Event(model.Resolved{Object: strike}))
	if left < 0 || resolved < left {
		t.Errorf("observer was told %#v, want the Strike's departure from the stack and then that it resolved", events)
	}
}

// resolvedObjects returns the spells and abilities the observer was told resolved, in order.
func resolvedObjects(o *observed) []model.ObjectID {
	var ids []model.ObjectID
	for _, e := range eventsOf[model.Resolved](o) {
		ids = append(ids, e.Object)
	}
	return ids
}

// TestRule608_2n_TheObserverIsToldThatASpellAndAnAbilityResolved checks 608.2n, 608.3a: Wall of Omens resolves and becomes a permanent, then the ability it triggers resolves.
func TestRule608_2n_TheObserverIsToldThatASpellAndAnAbilityResolved(t *testing.T) {
	t.Parallel()

	o := &observed{}
	s := startInMainPhase(engine.Permanent{Card: "Plains"}, engine.Permanent{Card: "Plains"})
	s.Players[0].Hand = []string{"Wall of Omens"}
	g := mustStartAt(t, engine.Config{Observer: o}, s)
	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(Wall of Omens) returned unexpected error: %v", err)
	}
	spell := g.Stack()[0]
	passAll(t, g)
	ability := g.Stack()[0]

	resolveStack(t, g)

	if got, want := resolvedObjects(o), []model.ObjectID{spell, ability}; !slices.Equal(got, want) {
		t.Errorf("observer was told %v resolved, want %v", got, want)
	}
}

// TestRule608_2b_TheObserverIsNotToldThatASpellWithItsTargetIllegalResolved checks 608.2b, 608.3b, 702.103e: each spell targets Grizzly Bears, which Lightning Strike,
// cast over it, has die first. A bestowed Aura spell resolves all the same, as a creature spell.
func TestRule608_2b_TheObserverIsNotToldThatASpellWithItsTargetIllegalResolved(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		card     string
		bestowed bool
		resolves bool
	}{
		"an instant":       {card: lightningStrike},
		"an Aura":          {card: "Holy Strength"},
		"a bestowed spell": {card: "Nyxborn Rollicker", bestowed: true, resolves: true},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			o := &observed{}
			s := startInMainPhase(engine.Permanent{Card: "Grizzly Bears"}, engine.Permanent{Card: "Plains"},
				engine.Permanent{Card: "Mountain"}, engine.Permanent{Card: "Mountain"}, engine.Permanent{Card: "Mountain"}, engine.Permanent{Card: "Mountain"})
			s.Players[0].Hand = []string{tc.card, lightningStrike}
			g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, lightningStrikeCard(), holyStrength()), Observer: o}, s)
			const bears = model.ObjectID(1)
			strike := g.Hand(0)[1]
			choices := engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}
			if tc.bestowed {
				choices = bestowed(bears)
			}
			if err := g.CastSpell(0, g.Hand(0)[0], choices); err != nil {
				t.Fatalf("CastSpell(%s) returned unexpected error: %v", tc.card, err)
			}
			spell := g.Stack()[0]
			if err := g.CastSpell(0, strike, engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}); err != nil {
				t.Fatalf("CastSpell(%s) returned unexpected error: %v", lightningStrike, err)
			}
			want := []model.ObjectID{g.Stack()[1]}
			if tc.resolves {
				want = append(want, spell)
			}

			resolveStack(t, g)

			if got := resolvedObjects(o); !slices.Equal(got, want) {
				t.Errorf("observer was told %v resolved, want %v", got, want)
			}
		})
	}
}

// TestRule608_2a_TheObserverIsNotToldThatAnAbilityResolvedOnceItsInterveningIfIsFalse checks 608.2a, 603.4: the creature's "if you have 20 or more life" holds as it enters
// and no longer as its ability would resolve, Lightning Strike having dealt its controller 3 damage in response.
func TestRule608_2a_TheObserverIsNotToldThatAnAbilityResolvedOnceItsInterveningIfIsFalse(t *testing.T) {
	t.Parallel()

	watcher := testCreature("Unhurt Watcher", model.Whenever(model.Enters(model.This()).If(func(v model.View, _ model.List[model.EnteredZone]) bool {
		return v.Life(v.You()) >= 20
	}), model.Do(func(ctx model.Ctx) { ctx.GainLife(1, ctx.You()) })))
	o := &observed{}
	s := startInMainPhase(engine.Permanent{Card: "Mountain"}, engine.Permanent{Card: "Mountain"})
	s.Players[0].Hand = []string{"Unhurt Watcher", lightningStrike}
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, lightningStrikeCard(), watcher), Observer: o}, s)
	strike := g.Hand(0)[1]
	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(Unhurt Watcher) returned unexpected error: %v", err)
	}
	spell := g.Stack()[0]
	passAll(t, g)
	if err := g.CastSpell(0, strike, engine.CastChoices{Targets: oneEach(model.Target{Player: 0})}); err != nil {
		t.Fatalf("CastSpell(%s) returned unexpected error: %v", lightningStrike, err)
	}
	want := []model.ObjectID{spell, g.Stack()[1]}

	resolveStack(t, g)

	if got := resolvedObjects(o); !slices.Equal(got, want) {
		t.Errorf("observer was told %v resolved, want %v", got, want)
	}
}

// batchOf returns the batch of the only event told that matches, failing the test if the observer was told of none or of several.
func batchOf(t *testing.T, o *observed, matches func(model.Event) bool) int {
	t.Helper()

	var batches []int
	for _, told := range o.tellings {
		for _, e := range told {
			if matches(e.Event) {
				batches = append(batches, e.Batch)
			}
		}
	}
	if len(batches) != 1 {
		t.Fatalf("observer was told %v, want one such event", o.events())
	}
	return batches[0]
}

// TestRule701_6a_TheObserverIsToldOfACounteredSpellOrAbilityAsItLeavesTheStack checks 701.6a, 603.2c: a spell and an ability countered leave the stack as they are countered,
// and don't resolve.
func TestRule701_6a_TheObserverIsToldOfACounteredSpellOrAbilityAsItLeavesTheStack(t *testing.T) {
	t.Parallel()

	stifle := instant("Stifle", model.On(model.TargetAbility(model.ObjectFilter{}), func(ctx model.Ctx, targets []model.ObjectID) { ctx.Counter(targets...) }))
	tests := map[string]struct {
		counter string
		ability bool // the ability Wall of Omens triggers is countered, rather than the spell
	}{
		"a spell":    {counter: "Counterspell"},
		"an ability": {counter: "Stifle", ability: true},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			o := &observed{}
			s := startInMainPhase(engine.Permanent{Card: "Plains"}, engine.Permanent{Card: "Plains"},
				permanentOfPlayer(1, "Island"), permanentOfPlayer(1, "Island"))
			s.Players[0].Hand, s.Players[1].Hand = []string{"Wall of Omens"}, []string{tc.counter}
			g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, counterspell(), stifle), Observer: o}, s)
			counter := g.Hand(1)[0]
			if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); err != nil {
				t.Fatalf("CastSpell(Wall of Omens) returned unexpected error: %v", err)
			}
			if tc.ability {
				passAll(t, g)
			}
			countered := g.Stack()[0]
			mustPass(t, g, 0)
			if err := g.CastSpell(1, counter, engine.CastChoices{Targets: oneEach(model.TargetObject(countered))}); err != nil {
				t.Fatalf("CastSpell(%s) returned unexpected error: %v", tc.counter, err)
			}
			by := g.Stack()[1]

			resolveStack(t, g)

			if got := eventsOf[model.Countered](o); !slices.Equal(got, []model.Countered{{Object: countered}}) {
				t.Fatalf("observer was told %v countered, want %d", got, countered)
			}
			if got := resolvedObjects(o); slices.Contains(got, countered) || !slices.Contains(got, by) {
				t.Errorf("observer was told %v resolved, want %s and not what it countered", got, tc.counter)
			}
			if !tc.ability {
				left := batchOf(t, o, func(e model.Event) bool { l, ok := e.(model.LeftZone); return ok && l.Object == countered })
				if got := batchOf(t, o, func(e model.Event) bool { _, ok := e.(model.Countered); return ok }); got != left {
					t.Errorf("told countered in batch %d, want %d, the batch of its departure", got, left)
				}
			}
		})
	}
}

// TestRule101_2_TheObserverIsNotToldOfASpellThatCantBeCountered checks 101.2, 701.6a: Counterspell resolves at Akroma, which stays on the stack.
func TestRule101_2_TheObserverIsNotToldOfASpellThatCantBeCountered(t *testing.T) {
	t.Parallel()

	const akroma = "Akroma, Angel of Fury"
	o := &observed{}
	s := startInMainPhase(slices.Repeat([]engine.Permanent{{Card: "Mountain"}}, 8)...)
	s.Battlefield = append(s.Battlefield, permanentOfPlayer(1, "Island"), permanentOfPlayer(1, "Island"))
	s.Players[0].Hand, s.Players[1].Hand = []string{akroma}, []string{"Counterspell"}
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, counterspell()), Observer: o}, s)
	counter := g.Hand(1)[0]
	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(%s) returned unexpected error: %v", akroma, err)
	}
	spell := g.Stack()[0]
	mustPass(t, g, 0)
	if err := g.CastSpell(1, counter, engine.CastChoices{Targets: oneEach(model.TargetObject(spell))}); err != nil {
		t.Fatalf("CastSpell(Counterspell) returned unexpected error: %v", err)
	}

	resolveStack(t, g)

	if got := eventsOf[model.Countered](o); len(got) != 0 {
		t.Errorf("observer was told %v countered, want none", got)
	}
}

// TestRule601_2h_TheObserverIsToldWhatManaWasSpentOnEachCost checks 106.4, 118.10, 601.2h: one payment of a cost that has mana is told once, with what it is the cost of,
// none being of a declaration of attackers. A Mountain's ability, whose cost has none, spends none.
func TestRule601_2h_TheObserverIsToldWhatManaWasSpentOnEachCost(t *testing.T) {
	t.Parallel()

	t.Run("a spell and a mana ability", func(t *testing.T) {
		t.Parallel()

		o := &observed{}
		s := startInMainPhase(engine.Permanent{Card: "Mountain"}, engine.Permanent{Card: "Azorius Signet"})
		s.Players[0].Hand = []string{"Wall of Omens"}
		g := mustStartAt(t, engine.Config{Observer: o}, s)
		const signet = model.ObjectID(2)

		if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); err != nil {
			t.Fatalf("CastSpell(Wall of Omens) returned unexpected error: %v", err)
		}

		want := []model.ManaSpent{
			{Player: 0, Object: signet, Mana: model.Mana{model.ColorRed: 1}},
			{Player: 0, Object: g.Stack()[0], Mana: model.Mana{model.ColorWhite: 1, model.ColorBlue: 1}},
		}
		if got := eventsOf[model.ManaSpent](o); !slices.Equal(got, want) {
			t.Errorf("observer was told %v spent, want %v", got, want)
		}
	})

	t.Run("colored mana alone", func(t *testing.T) {
		t.Parallel()

		o := &observed{}
		s := startInMainPhase(engine.Permanent{Card: "Grizzly Bears"}, engine.Permanent{Card: "Plains"})
		s.Players[0].Hand = []string{"Holy Strength"}
		g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, holyStrength()), Observer: o}, s)

		if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: oneEach(model.TargetObject(1))}); err != nil {
			t.Fatalf("CastSpell(Holy Strength) returned unexpected error: %v", err)
		}

		want := []model.ManaSpent{{Player: 0, Object: g.Stack()[0], Mana: model.Mana{model.ColorWhite: 1}}}
		if got := eventsOf[model.ManaSpent](o); !slices.Equal(got, want) {
			t.Errorf("observer was told %v spent, want %v", got, want)
		}
	})

	t.Run("a declaration of attackers", func(t *testing.T) {
		t.Parallel()

		o := &observed{}
		g := mustStartAt(t, engine.Config{Observer: o}, startInMainPhase(engine.Permanent{Card: "Grizzly Bears"},
			engine.Permanent{Card: "Forest"}, engine.Permanent{Card: "Forest"}, permanentOfPlayer(1, "Propaganda")))
		mustReachDeclareAttackers(t, g)

		if err := g.DeclareAttackers(0, []model.Attack{{Attacker: 1, Defender: 1}}); err != nil {
			t.Fatalf("DeclareAttackers returned unexpected error: %v", err)
		}

		want := []model.ManaSpent{{Player: 0, Mana: model.Mana{model.ColorGreen: 2}}}
		if got := eventsOf[model.ManaSpent](o); !slices.Equal(got, want) {
			t.Errorf("observer was told %v spent, want %v", got, want)
		}
	})
}

// TestRule734_1_TheObserverIsNotToldOfTheManaOfAReversedAbility checks 734.1: as the madness ability resolves, player 0 taps a Mountain, then their Azorius Signet, paying for it with
// the Mountain's mana, to cast Arrogant Wurm, then stops. The cast is reversed, and the Signet's activation with it.
func TestRule734_1_TheObserverIsNotToldOfTheManaOfAReversedAbility(t *testing.T) {
	t.Parallel()

	var activated []string
	chooser := picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionActivateMana || v.Name(c.Object) != "Arrogant Wurm" {
			return nil
		}
		if slices.Contains(activated, "Azorius Signet") {
			return []int{}
		}
		next := "Mountain"
		if len(activated) > 0 {
			next = "Azorius Signet"
		}
		i := slices.IndexFunc(c.Options, func(o choices.Option) bool { return v.Name(o.Object) == next })
		if i < 0 {
			return []int{}
		}
		activated = append(activated, next)
		return []int{i}
	}}
	s := madnessStart("Arrogant Wurm", "Island")
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Forest"}, engine.Permanent{Card: "Azorius Signet"})
	o := &observed{}
	g := mustStartAt(t, engine.Config{Chooser: chooser, Observer: o}, s)

	mustDiscardToMindRot(t, g)

	if !slices.Contains(activated, "Azorius Signet") {
		t.Fatalf("player 0 activated %v for Arrogant Wurm, want the Signet too", activated)
	}
	for _, e := range eventsOf[model.ManaSpent](o) {
		if g.Name(e.Object) != "Mind Rot" {
			t.Errorf("observer was told %v of %q, whose payment was reversed", e, g.Name(e.Object))
		}
	}
}

// TestRule608_2c_TheObserverIsToldOfNoCounteringByASpellThatHasResolved checks 608.2c: the instructions of a spell are followed as it resolves. What one card keeps of its resolution
// counters nothing once that is over, so another spell using it leaves Wall of Omens on the stack.
func TestRule608_2c_TheObserverIsToldOfNoCounteringByASpellThatHasResolved(t *testing.T) {
	t.Parallel()

	var kept model.Ctx
	var wall model.ObjectID
	keeper := instant("Keeper", model.Do(func(ctx model.Ctx) { kept = ctx }))
	late := instant("Late Counter", model.Do(func(model.Ctx) { kept.Counter(wall) }))
	o := &observed{}
	s := startInMainPhase(engine.Permanent{Card: "Plains"}, engine.Permanent{Card: "Plains"})
	s.Players[0].Hand = []string{"Keeper", "Wall of Omens", "Late Counter"}
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, keeper, late), Observer: o}, s)
	hand := g.Hand(0)
	if err := g.CastSpell(0, hand[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(Keeper) returned unexpected error: %v", err)
	}
	resolveStack(t, g)
	if err := g.CastSpell(0, hand[1], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(Wall of Omens) returned unexpected error: %v", err)
	}
	wall = g.Stack()[0]
	if err := g.CastSpell(0, hand[2], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(Late Counter) returned unexpected error: %v", err)
	}

	resolveStack(t, g)

	if got := eventsOf[model.Countered](o); len(got) != 0 {
		t.Errorf("observer was told %v countered, want none", got)
	}
}
