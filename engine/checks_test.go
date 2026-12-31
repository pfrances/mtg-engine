package engine_test

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

// TestNewGameRefusesChecksWithoutReport checks that a game is refused checks that have nothing to tell what they find (#248): a check whose finding no one hears
// would check nothing, at the check's cost.
func TestNewGameRefusesChecksWithoutReport(t *testing.T) {
	t.Parallel()

	report := func(error) {}
	for name, test := range map[string]struct {
		checks  engine.Checks
		refused bool
	}{
		"none":                  {checks: engine.Checks{}},
		"a report alone":        {checks: engine.Checks{Report: report}},
		"recomputed, reported":  {checks: engine.Checks{RecomputeEvery: 1, Report: report}},
		"recomputed, no report": {checks: engine.Checks{RecomputeEvery: 1}, refused: true},
		"replayed, no report":   {checks: engine.Checks{Replay: true}, refused: true},
		"cards, no report":      {checks: engine.Checks{Cards: true}, refused: true},
		"choices, no report":    {checks: engine.Checks{Choices: true}, refused: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			cfg := engine.Config{Format: model.FormatNoCommander, Catalog: mustCatalog(t), Checks: test.checks}
			if _, err := engine.NewGame(cfg, make([]engine.Deck, 2)); (err != nil) != test.refused {
				t.Errorf("NewGame(checks %+v) error = %v, want refused %t", test.checks, err, test.refused)
			}
		})
	}
}

// TestNewGameRefusesReplayOfAnUnreplayableGame checks that a game that keeps nothing to do its acts again from is refused a check of its acts done again (#248),
// which would check nothing, and that the other checks are not refused it.
func TestNewGameRefusesReplayOfAnUnreplayableGame(t *testing.T) {
	t.Parallel()

	report := func(error) {}
	for name, test := range map[string]struct {
		checks  engine.Checks
		refused bool
	}{
		"replayed":   {checks: engine.Checks{Replay: true, Report: report}, refused: true},
		"the others": {checks: engine.Checks{Cards: true, RecomputeEvery: 1, Report: report}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			cfg := engine.Config{Format: model.FormatNoCommander, Catalog: mustCatalog(t), Unreplayable: true, Checks: test.checks}
			if _, err := engine.NewGame(cfg, make([]engine.Deck, 2)); (err != nil) != test.refused {
				t.Errorf("NewGame(unreplayable, checks %+v) error = %v, want refused %t", test.checks, err, test.refused)
			}
		})
	}
}

// TestChecksReplayTellsWhatIsntDeterministic checks that a game whose acts are done again ([engine.Checks.Replay]) tells of an effect that comes to something else as it is done again, as it keeps a state of its own,
// and of no other (#140).
func TestChecksReplayTellsWhatIsntDeterministic(t *testing.T) {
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
			ctx.PutOntoBattlefield(model.Entering{}, ids...)
		}, want: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			n := 0
			var told error
			cfg, decks := testConfig(t, instant("Spell", doAndWhenYouDo(func(ctx model.Ctx, whenYouDo func(model.Ctx)) {
				n++
				tc.effect(ctx, n, whenYouDo)
			}, destroyOrGain())))
			cfg.Checks = engine.Checks{Replay: true, Report: func(err error) { told = err }}
			g := mustNewGameFrom(t, cfg, decks)
			mustPassUntil(t, g, 1, model.StepPrecombatMain)
			for p := range model.PlayerID(2) {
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

// TestChecksCardsTellOfATriggeredAbilityThatDoesntFit checks that a game that checks its cards' data ([engine.Checks.Cards]) tells of the effect of a triggered ability that, for what its trigger event determined, isn't one,
// or has other modes or targets than the effect the card was checked by (603.3c-d) (#248).
func TestChecksCardsTellOfATriggeredAbilityThatDoesntFit(t *testing.T) {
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
			cfg, decks := testConfig(t,
				testCreature("Bell", model.WheneverThat(model.EachThat(func(_ model.View, e model.SpellCast) (int, bool) { return 1, true }), of)),
				instant("Spell", model.ReflexiveThat(func(trigger func(model.Ctx, int)) model.Effect {
					return model.Do(func(ctx model.Ctx) { trigger(ctx, 1) })
				}, "when you do", of)))
			cfg.Checks = engine.Checks{Replay: true, Cards: true, Report: func(error) { told++ }}
			g := mustNewGameFrom(t, cfg, decks)
			mustPassUntil(t, g, 1, model.StepPrecombatMain)
			engine.PutOntoBattlefield(g, 0, "Bell")

			want := 0
			if test.want {
				want = 1 // once, as it triggers: the acts done again to be checked check nothing of their own
			}
			mustCastWith(t, g, 0, "Spell", engine.CastChoices{})
			if told != want {
				t.Errorf("told %d times of the triggered ability, want %d", told, want)
			}
			told = 0
			for range 3 {
				passAll(g)
			}
			if told != want {
				t.Errorf("told %d times of the reflexive triggered ability, want %d", told, want)
			}
		})
	}
}

// TestChecksCardsTellOfRulesAboutCastingThatDontFit checks that a game that checks its cards' data tells of the rules about casting a resolving spell creates
// that can't be applied, as a permission that doesn't say which spells it covers or whose filter reads X, which no catalog could check,
// and doesn't apply them (601.3, 601.3a) (#248).
func TestChecksCardsTellOfRulesAboutCastingThatDontFit(t *testing.T) {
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
			cfg, decks := testConfig(t,
				instant("Allow", model.Do(func(ctx model.Ctx) {
					ctx.Create(model.UntilEndOfTurn, model.Continuous{Rules: []model.ScopedRulesMod{{Mod: test.rules}}})
				})),
				instant("Spell", model.Do(func(ctx model.Ctx) { ctx.GainLife(1, ctx.You()) })))
			cfg.Checks = engine.Checks{Replay: true, Cards: true, Report: func(error) { told++ }}
			g := mustNewGameFrom(t, cfg, decks)
			mustPassUntil(t, g, 1, model.StepPrecombatMain)
			mustCastWith(t, g, 0, "Allow", engine.CastChoices{})
			passAll(g)

			mustCastWith(t, g, 0, "Spell", engine.CastChoices{})
			if got := told > 0; got != test.want {
				t.Errorf("told %d times of the rules about casting, want some %t", told, test.want)
			}
		})
	}
}

// TestChecksCardsTellOfADelayedTriggeredAbilityThatIsntOne checks that a game that checks its cards' data tells, as a resolving spell creates it, of a delayed triggered ability that lacks
// its trigger event and its effect, or is a state trigger or one that remembers what it did this turn, which the engine keeps of objects' abilities alone.
// A catalog could check neither, and the game doesn't create it (603.7, 603.8) (#248).
func TestChecksCardsTellOfADelayedTriggeredAbilityThatIsntOne(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		ability model.TriggeredAbility
		want    bool
	}{
		"fits":  {ability: model.Whenever(model.BeginningOf(model.APlayer(), model.StepEnd), model.Do(func(ctx model.Ctx) { ctx.GainLife(1, ctx.You()) }))},
		"empty": {ability: model.TriggeredAbility{}, want: true},
		"a state trigger": {
			ability: model.Whenever(model.State(func(model.View) bool { return true }), model.Do(func(model.Ctx) {})), want: true,
		},
		"modes not chosen this turn": {
			ability: model.Whenever(model.BeginningOf(model.APlayer(), model.StepEnd), model.ChooseOne(model.NewMode("Nothing.", model.Do(func(model.Ctx) {}))).NotChosenThisTurn()),
			want:    true,
		},
		"counts its resolutions": {
			ability: model.Whenever(model.BeginningOf(model.APlayer(), model.StepEnd), model.Do(func(model.Ctx) {}).ThenCountingResolutions(func(model.Ctx, int) {})),
			want:    true,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var told int
			cfg, decks := testConfig(t, instant("Spell", model.Do(func(ctx model.Ctx) { ctx.CreateDelayedTrigger(test.ability) })))
			cfg.Checks = engine.Checks{Replay: true, Cards: true, Report: func(error) { told++ }}
			g := mustNewGameFrom(t, cfg, decks)
			mustPassUntil(t, g, 1, model.StepPrecombatMain)

			mustCastWith(t, g, 0, "Spell", engine.CastChoices{})
			passAll(g)
			if got := told > 0; got != test.want {
				t.Errorf("told %d times of the delayed triggered ability, want some %t", told, test.want)
			}
		})
	}
}

// TestTestGamesTellTheActThatIsntDeterministic checks that a test game, which does each of its acts again, tells of an act that comes to something else as it is done again
// as that act ends, before the acts after it may have come to the same game again (#140).
func TestTestGamesTellTheActThatIsntDeterministic(t *testing.T) {
	t.Parallel()

	n := 0
	cfg, decks := testConfig(t, instant("Spell", model.Do(func(ctx model.Ctx) {
		n++
		ctx.GainLife(n, ctx.You())
	})))
	var told []error
	cfg.Checks = engine.Checks{Replay: true, Report: func(err error) { told = append(told, err) }}
	g := mustStart(t, cfg, decks, engine.NewGameWithoutOpeningHands)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	mustCastWith(t, g, 0, "Spell", engine.CastChoices{})

	passAll(g) // the spell resolves as the last player passes
	if len(told) != 1 || !errors.Is(told[0], engine.ErrNotDeterministic) {
		t.Errorf("errors told as the spell resolved = %v, want one %v", told, engine.ErrNotDeterministic)
	}
}

// TestCheckingCardsDoesntChangeWhatTheyCreate checks that a game leaves out what a resolving spell would create that can't be, whether it checks its cards' data or not:
// rules about casting that don't say which spells they cover (601.3), a delayed triggered ability with no trigger event or effect (603.7) (#248).
// Whether they are created has one path; checking only tells of them ([engine.Checks.Cards]), so the games come to the same, and go on.
func TestCheckingCardsDoesntChangeWhatTheyCreate(t *testing.T) {
	t.Parallel()

	play := func(checks engine.Checks) *engine.Game {
		cfg, decks := testConfig(t,
			instant("Allow", model.Do(func(ctx model.Ctx) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CastPermission{From: model.ZoneGraveyard}}}})
			})),
			instant("Delay", model.Do(func(ctx model.Ctx) { ctx.CreateDelayedTrigger(model.TriggeredAbility{}) })),
			instant("Spell", model.Do(func(ctx model.Ctx) { ctx.GainLife(1, ctx.You()) })))
		cfg.Checks = checks
		g, err := startGame(t, cfg, decks, engine.NewGameWithoutOpeningHands)
		if err != nil {
			t.Fatalf("NewGame() returned unexpected error: %v", err)
		}
		mustPassUntil(t, g, 1, model.StepPrecombatMain)
		for _, name := range []string{"Allow", "Delay", "Spell"} {
			g.Actions(0) // what a player may do, which reads the rules about casting in force
			mustCastWith(t, g, 0, name, engine.CastChoices{})
			passAll(g)
		}
		return g
	}
	var told int
	checked := play(engine.Checks{Cards: true, Report: func(error) { told++ }})
	unchecked := play(engine.Checks{})

	if told != 2 {
		t.Errorf("the game that checks its cards' data told %d times, want twice: of the permission and of the delayed triggered ability", told)
	}
	if got, want := unchecked.Fingerprint(), checked.Fingerprint(); got != want {
		t.Errorf("the game that doesn't check its cards' data came to\n%s\nwant, as the one that does,\n%s", got, want)
	}
}

// TestOnlyTheRulesAboutCastingThatCantBeAppliedAreLeftOut checks that of an effect a resolving spell creates, only the rules about casting that can't be applied are left out (601.3),
// whether the game checks its cards' data or not (#248): the +1/+1 it gives the creatures and the prohibition beside the permission that doesn't say which spells it covers are created.
func TestOnlyTheRulesAboutCastingThatCantBeAppliedAreLeftOut(t *testing.T) {
	t.Parallel()

	creatures := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}
	for name, checks := range map[string]engine.Checks{
		"unchecked": {},
		"checked":   {Cards: true, Report: func(error) {}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			cfg, decks := testConfig(t,
				instant("Pump And Allow", model.Do(func(ctx model.Ctx) {
					ctx.Create(model.UntilEndOfTurn, model.Continuous{
						Objects: model.Matching{Filter: creatures},
						Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 1, Toughness: 1})}},
						Rules: []model.ScopedRulesMod{
							{Mod: model.CastPermission{From: model.ZoneGraveyard}},
							{Mod: model.CastProhibition{Spells: model.AnySpell, Text: "You can't cast spells."}},
						},
					})
				})),
				instant("Spell", model.Do(func(ctx model.Ctx) { ctx.GainLife(1, ctx.You()) })))
			cfg.Checks = checks
			g, err := startGame(t, cfg, decks, engine.NewGameWithoutOpeningHands)
			if err != nil {
				t.Fatalf("NewGame() returned unexpected error: %v", err)
			}
			mustPassUntil(t, g, 1, model.StepPrecombatMain)
			bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
			mustCastWith(t, g, 0, "Pump And Allow", engine.CastChoices{})
			passAll(g)

			if got := g.Power(bears); got != 3 {
				t.Errorf("Grizzly Bears' power = %d, want 3: the +1/+1 of the effect whose permission can't be applied", got)
			}
			var prohibited *spellcast.ProhibitedError
			if err := castError(g, "Spell", engine.CastChoices{}); !errors.As(err, &prohibited) {
				t.Errorf("casting a spell under the prohibition beside the permission that can't be applied returned %v, want a %T", err, prohibited)
			}
		})
	}
}

// TestChecksReplayTellsAnActRefusedAsItIsDoneAgain checks that a game whose acts are done again ([engine.Checks.Replay]) tells an act it accepted, and refuses as it is done again,
// as not deterministic (#140, #248): a spell that destroys the creatures only as it is done again leaves the target of the spell cast after it gone.
func TestChecksReplayTellsAnActRefusedAsItIsDoneAgain(t *testing.T) {
	t.Parallel()

	creatures := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}
	n := 0
	cfg, decks := testConfig(t,
		instant("Spell", model.Do(func(ctx model.Ctx) {
			if n++; n > 1 {
				ctx.Destroy(ctx.Permanents(creatures)...)
			}
		})),
		instant("Kill", destroyOrGain()))
	var told []error
	cfg.Checks = engine.Checks{Replay: true, Report: func(err error) { told = append(told, err) }}
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	hand := engine.PutInHand(g, 0, "Spell", "Kill")
	engine.KeepEvery(g, 64) // the acts below are all done again from the game as it is here
	if err := g.CastSpell(0, hand[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(Spell) returned unexpected error: %v", err)
	}
	passAll(g)
	told = nil

	if err := g.CastSpell(0, hand[1], engine.CastChoices{Modes: []int{0}, Targets: [][]model.Target{{{Object: bears}}}}); err != nil {
		t.Fatalf("CastSpell(Kill) returned unexpected error: %v", err)
	}
	if len(told) != 1 || !errors.Is(told[0], engine.ErrNotDeterministic) {
		t.Errorf("errors told as the spell was cast = %v, want one %v", told, engine.ErrNotDeterministic)
	}
}

// TestChecksChoicesTellOfAChoosersIllegalAnswer checks that a game that checks its players' choices ([engine.Checks.Choices]) tells of an answer of its [engine.Chooser] that isn't legal,
// with the answer and the choice, and plays [engine.DefaultChooser]'s as an unchecked game does: here the target of a triggered ability (603.3d), for which DefaultChooser takes player 1 (#112).
// A choice left for later is no answer, even in a game that can't wait for it.
func TestChecksChoicesTellOfAChoosersIllegalAnswer(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		answer       []int // nil leaves the choice for later
		unchecked    bool
		unreplayable bool
		told         bool
	}{
		"an option there is none of": {answer: []int{3}, told: true},
		"none, of the one needed":    {answer: []int{}, told: true},
		"unchecked":                  {answer: []int{3}, unchecked: true},
		"a legal answer":             {answer: []int{1}},
		"not now":                    {unreplayable: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var asked choices.Choice
			var told []error
			chooser := waiter{pick: func(_ engine.PlayerView, c choices.Choice) []int {
				asked = c
				return test.answer
			}}
			cfg, decks := testConfig(t, testCreature("Landfaller", model.Whenever(model.Enters(model.A(model.ObjectFilter{})), gainTarget())))
			cfg.Chooser, cfg.Unreplayable = chooser, test.unreplayable
			cfg.Checks = engine.Checks{Choices: !test.unchecked, Report: func(err error) { told = append(told, err) }}
			g := mustNewGameFrom(t, cfg, decks)
			mustPassUntil(t, g, 1, model.StepPrecombatMain)
			engine.PutOntoBattlefield(g, 0, "Landfaller")

			if _, err := g.PlayLand(0, engine.PutInHand(g, 0, "Forest")[0]); err != nil {
				t.Fatalf("PlayLand(0, Forest) returned unexpected error: %v", err)
			}

			stack := g.Stack()
			if got, want := g.Targets(stack[len(stack)-1]), []model.Target{model.TargetPlayer(1)}; !slices.Equal(got, want) {
				t.Errorf("Targets(the ability) = %v, want %v", got, want)
			}
			switch {
			case !test.told:
				if len(told) > 0 {
					t.Errorf("told %v, want nothing", told)
				}
			case len(told) != 1 || !errors.Is(told[0], engine.ErrIllegalChoice):
				t.Errorf("told %v, want one %v", told, engine.ErrIllegalChoice)
			default:
				for _, part := range []string{fmt.Sprintf("chose %v", test.answer), fmt.Sprintf("%+v", asked)} {
					if !strings.Contains(told[0].Error(), part) {
						t.Errorf("told %q, want it to say %q", told[0], part)
					}
				}
			}
		})
	}
}

// TestChecksChoicesTellOfAnOptionTheAskedPlayerDoesntSee checks that a game that checks its choices ([engine.Checks.Choices]) tells of a choice that offers a player a card of a hidden zone
// they don't see (400.2), and of none they looked at first (701.20e), so that a [engine.Chooser] can decide from what its player sees alone (#113).
func TestChecksChoicesTellOfAnOptionTheAskedPlayerDoesntSee(t *testing.T) {
	t.Parallel()

	take := model.Purpose{Action: model.ActionPutOntoBattlefield}
	tests := []struct {
		name   string
		effect func(model.Ctx)
		want   int // how many times it is told
	}{
		{name: "looked_at", effect: func(ctx model.Ctx) { ctx.ChooseSome(ctx.You(), take, 0, 1, ctx.LookAtTop(ctx.You(), 2)) }},
		{name: "looked_at_by_another", effect: func(ctx model.Ctx) { ctx.ChooseSome(1, take, 0, 1, ctx.LookAtTop(ctx.You(), 2)) }, want: 1},
		{name: "library_unseen", effect: func(ctx model.Ctx) { ctx.ChooseSome(ctx.You(), take, 0, 1, ctx.UnseenTopCards(ctx.You(), 2)) }, want: 1},
		{name: "own_hand", effect: func(ctx model.Ctx) { ctx.ChooseSome(1, take, 0, 1, ctx.Hand(1, model.ObjectFilter{})) }},
		{name: "anothers_hand", effect: func(ctx model.Ctx) { ctx.ChooseSome(ctx.You(), take, 0, 1, ctx.Hand(1, model.ObjectFilter{})) }, want: 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			told := 0
			checks := engine.Checks{Choices: true, Report: func(err error) {
				if !errors.Is(err, engine.ErrUnseenOption) {
					t.Errorf("a check of the game: %v", err)
				}
				told++
			}}
			player := engine.PlayerStart{Life: 20, Library: engine.NewLibrary("Forest", "Hill Giant", "Grizzly Bears"), Hand: []string{"Forest", "Hill Giant"}}
			g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, instant("Test Choosing", model.Do(tc.effect))), Checks: checks},
				engine.Start{Turn: 3, Step: model.StepPrecombatMain, Players: []engine.PlayerStart{player, player}})
			mustCastWith(t, g, 0, "Test Choosing", engine.CastChoices{})
			passAll(g)

			if told != tc.want {
				t.Errorf("told of %d unseen options, want %d", told, tc.want)
			}
		})
	}
}
