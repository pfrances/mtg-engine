package engine_test

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestVerifyTellsWhatIsntDeterministic checks that a game that is verified tells of an effect that comes to something else as it is done again, as it keeps a state of its own,
// and of no other.
func TestVerifyTellsWhatIsntDeterministic(t *testing.T) {
	t.Parallel()

	creatures := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}
	tests := []struct {
		name   string
		effect func(ctx model.Ctx, n int, whenYouDo func(model.Ctx)) // given how many times it was run
		want   bool
	}{
		{name: "nothing_kept", effect: func(ctx model.Ctx, _ int, _ func(model.Ctx)) { ctx.GainLife(len(ctx.Permanents(creatures)), ctx.You()) }},
		{name: "nothing_done_of_it", effect: func(ctx model.Ctx, n int, _ func(model.Ctx)) { ctx.GainLife(min(n, 1), ctx.You()) }},
		{name: "amount", effect: func(ctx model.Ctx, n int, _ func(model.Ctx)) { ctx.GainLife(n, ctx.You()) }, want: true},
		{name: "object", effect: func(ctx model.Ctx, n int, _ func(model.Ctx)) { ctx.Destroy(ctx.Permanents(creatures)[n%2]) }, want: true},
		{name: "counters", effect: func(ctx model.Ctx, n int, _ func(model.Ctx)) {
			ctx.PutCounters(model.CounterKindPlusOnePlusOne, n, ctx.Permanents(creatures)[0])
		}, want: true},
		{name: "options", effect: func(ctx model.Ctx, n int, _ func(model.Ctx)) {
			ctx.Choose(ctx.You(), model.Purpose{}, ctx.Permanents(creatures)[n%2:])
		}, want: true},
		{name: "choice", effect: func(ctx model.Ctx, n int, _ func(model.Ctx)) {
			if n%2 == 0 {
				ctx.May(ctx.You(), model.Purpose{})
			}
		}, want: true},
		{name: "trigger", effect: func(ctx model.Ctx, n int, whenYouDo func(model.Ctx)) {
			if n%2 == 0 {
				whenYouDo(ctx)
			}
		}, want: true},
		{name: "order", effect: func(ctx model.Ctx, n int, _ func(model.Ctx)) {
			ids := ctx.Hand(ctx.You(), model.ObjectFilter{})
			if n%2 == 0 {
				slices.Reverse(ids)
			}
			ctx.PutOntoBattlefield(ids...)
		}, want: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			n := 0
			var told error
			cfg := testConfig(t, instant("Spell", doAndWhenYouDo(func(ctx model.Ctx, whenYouDo func(model.Ctx)) {
				n++
				tc.effect(ctx, n, whenYouDo)
			}, destroyOrGain())))
			cfg.Verify = func(err error) { told = err }
			g := mustNewGameFrom(t, cfg)
			mustPassUntil(t, g, 1, engine.StepPrecombatMain)
			for p := range engine.PlayerID(2) {
				engine.PutOntoBattlefield(g, p, "Grizzly Bears")
				engine.PutOntoBattlefield(g, p, "Hill Giant")
			}
			engine.PutInHand(g, 0, "Sol Ring", "Forest")
			mustCastWith(t, g, 0, "Spell", engine.CastChoices{})

			passAll(g)

			if got := errors.Is(told, engine.ErrNotDeterministic); got != tc.want {
				t.Errorf("told %v, want an error %t", told, tc.want)
			}
		})
	}
}

// TestVerifyTellsOfATriggeredAbilityThatDoesntFit checks that a game that is verified tells of the effect of a triggered ability that, for what its trigger event determined, isn't one,
// or has other modes or targets than the effect the card was checked by (603.3c-d).
func TestVerifyTellsOfATriggeredAbilityThatDoesntFit(t *testing.T) {
	t.Parallel()

	gain := model.Do(func(ctx model.Ctx) { ctx.GainLife(1, ctx.You()) })
	for name, test := range map[string]struct {
		effect model.Effect
		want   bool
	}{"fits": {effect: gain}, "no effect": {effect: model.Effect{}, want: true}, "a target": {effect: gainTarget(), want: true}, "modes": {effect: destroyOrGain(), want: true}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			of := func(determined int) model.Effect {
				if determined == 0 {
					return gain
				}
				return test.effect
			}
			var told int
			cfg := testConfig(t,
				testCreature("Bell", model.WheneverThat(model.EachThat(func(_ model.View, e model.SpellCast) (int, bool) { return 1, true }), of)),
				instant("Spell", model.ReflexiveThat(func(trigger func(model.Ctx, int)) model.Effect {
					return model.Do(func(ctx model.Ctx) { trigger(ctx, 1) })
				}, "when you do", of)))
			cfg.Verify = func(error) { told++ }
			g := mustNewGameFrom(t, cfg)
			mustPassUntil(t, g, 1, engine.StepPrecombatMain)
			engine.PutOntoBattlefield(g, 0, "Bell")

			mustCastWith(t, g, 0, "Spell", engine.CastChoices{})
			if got := told > 0; got != test.want {
				t.Errorf("told %d times of the triggered ability, want some %t", told, test.want)
			}
			told = 0
			for range 3 {
				passAll(g)
			}
			if got := told > 0; got != test.want {
				t.Errorf("told %d times of the reflexive triggered ability, want some %t", told, test.want)
			}
		})
	}
}

// TestVerifyTellsOfRulesAboutCastingThatDontFit checks that a game that is verified tells of the rules about casting a resolving spell creates
// that can't be applied, as a permission that doesn't say which spells it covers or whose filter reads X, which no catalog could check,
// and doesn't apply them (601.3, 601.3a).
func TestVerifyTellsOfRulesAboutCastingThatDontFit(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		rules model.RulesMod
		want  bool
	}{
		"fits":                   {rules: model.CastPermission{From: model.ZoneGraveyard, Spells: model.AnySpell}},
		"a permission":           {rules: model.CastPermission{From: model.ZoneGraveyard}, want: true},
		"a prohibition":          {rules: model.CastProhibition{Text: "You can't cast spells."}, want: true},
		"as though it had flash": {rules: model.AsThoughFlash{}, want: true},
		"a filter that reads X": {
			rules: model.CastPermission{From: model.ZoneGraveyard, Spells: func(_ model.View, c model.Casting) bool { return c.Spell.X == 0 }},
			want:  true,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var told int
			cfg := testConfig(t,
				instant("Allow", model.Do(func(ctx model.Ctx) {
					ctx.Create(model.UntilEndOfTurn, model.Continuous{Rules: []model.ScopedRulesMod{{Mod: test.rules}}})
				})),
				instant("Spell", model.Do(func(ctx model.Ctx) { ctx.GainLife(1, ctx.You()) })))
			cfg.Verify = func(error) { told++ }
			g := mustNewGameFrom(t, cfg)
			mustPassUntil(t, g, 1, engine.StepPrecombatMain)
			mustCastWith(t, g, 0, "Allow", engine.CastChoices{})
			passAll(g)

			mustCastWith(t, g, 0, "Spell", engine.CastChoices{})
			if got := told > 0; got != test.want {
				t.Errorf("told %d times of the rules about casting, want some %t", told, test.want)
			}
		})
	}
}

// TestVerifyTellsOfADelayedTriggeredAbilityThatIsntOne checks that a game that is verified tells, as a resolving spell creates it, of a delayed triggered ability that lacks
// its trigger event and its effect, which no catalog could check, and doesn't create it (603.7).
func TestVerifyTellsOfADelayedTriggeredAbilityThatIsntOne(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		ability model.TriggeredAbility
		want    bool
	}{
		"fits":  {ability: model.Whenever(model.BeginningOf(model.APlayer(), model.StepEnd), model.Do(func(ctx model.Ctx) { ctx.GainLife(1, ctx.You()) }))},
		"empty": {ability: model.TriggeredAbility{}, want: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var told int
			cfg := testConfig(t, instant("Spell", model.Do(func(ctx model.Ctx) { ctx.CreateDelayedTrigger(test.ability) })))
			cfg.Verify = func(error) { told++ }
			g := mustNewGameFrom(t, cfg)
			mustPassUntil(t, g, 1, engine.StepPrecombatMain)

			mustCastWith(t, g, 0, "Spell", engine.CastChoices{})
			passAll(g)
			if got := told > 0; got != test.want {
				t.Errorf("told %d times of the delayed triggered ability, want some %t", told, test.want)
			}
		})
	}
}

// TestTestGamesTellTheActThatIsntDeterministic checks that a test game, which verifies its acts, tells of an act that comes to something else as it is done again
// as that act ends, before the acts after it may have come to the same game again (#140).
func TestTestGamesTellTheActThatIsntDeterministic(t *testing.T) {
	t.Parallel()

	n := 0
	told := &recorder{TB: t}
	g := mustStart(told, testConfig(t, instant("Spell", model.Do(func(ctx model.Ctx) {
		n++
		ctx.GainLife(n, ctx.You())
	}))), engine.NewGameWithoutOpeningHands)
	mustPassUntil(t, g, 1, engine.StepPrecombatMain)
	mustCastWith(t, g, 0, "Spell", engine.CastChoices{})

	passAll(g) // the spell resolves as the last player passes
	if len(told.errors) == 0 {
		t.Errorf("the game told nothing as the spell resolved, want that doing it again gains another amount of life")
	}
}

// recorder records the errors a test reports, which don't fail it.
type recorder struct {
	testing.TB

	errors []string
}

func (r *recorder) Errorf(format string, args ...any) {
	r.errors = append(r.errors, fmt.Sprintf(format, args...))
}
