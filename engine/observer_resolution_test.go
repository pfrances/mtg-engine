package engine_test

// What an observer is told of the spells and abilities that resolve or are countered, and of the mana spent on costs (#667).

import (
	"slices"
	"testing"

	"mtg-engine/engine"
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
	passAll(g)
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
	passAll(g)
	if err := g.CastSpell(0, strike, engine.CastChoices{Targets: oneEach(model.Target{Player: 0})}); err != nil {
		t.Fatalf("CastSpell(%s) returned unexpected error: %v", lightningStrike, err)
	}
	want := []model.ObjectID{spell, g.Stack()[1]}

	resolveStack(t, g)

	if got := resolvedObjects(o); !slices.Equal(got, want) {
		t.Errorf("observer was told %v resolved, want %v", got, want)
	}
}
