package engine

import (
	"fmt"
	"slices"
	"testing"

	"mtg-engine/model"
)

// TestTargetingDoesAsTheGameDid checks that the targeting does what the code of the game it replaces does, on each state of the corpus sampled (#277).
// It goes with the old code.
func TestTargetingDoesAsTheGameDid(t *testing.T) {
	t.Parallel()

	for _, s := range mustSample(t, "set up", "a batch open", "control of control", "tapped and phased out", "a turn with much to end", "a player gone before their turn") {
		t.Run(s.name, func(t *testing.T) {
			t.Parallel()

			mustSayBothWays(t, s)
			mustAct(t, s, oldTargeting.calls)
			if diff := mustCompare(t, s, oldTargeting.run, newTargeting.run); diff != "" {
				t.Errorf("%s: the old and the new code of the targeting differ (-old +new):\n%s", s.name, diff)
			}
		})
	}
}

// targetingCode is the code of one side: the old methods of the game, or those of its targeting. What takes a view is given the source and player it is made of.
type targetingCode struct {
	announce              func(g *Game, source ObjectID, ability onStack, choices CastChoices, p PlayerID) (CastChoices, error)
	checkTargets          func(g *Game, instances []model.TargetInstance, targets [][]Target, source ObjectID, you PlayerID, spell ObjectID) error
	isLegalTarget         func(g *Game, instance model.TargetInstance, t Target, source ObjectID, you PlayerID, spell ObjectID) bool
	fits                  func(g *Game, spec TargetSpec, t Target, source ObjectID, you PlayerID) bool
	canBeTargetedBy       func(g *Game, id, source ObjectID, you PlayerID) bool
	playerCanBeTargetedBy func(g *Game, p, you PlayerID) bool
	options               func(g *Game, a model.Announcement, source ObjectID, you PlayerID, spell ObjectID) Options
	candidates            func(g *Game, instance model.TargetInstance, source ObjectID, you PlayerID, spell ObjectID) []Target
	chooseAnnounced       func(g *Game, id ObjectID, o Options, p PlayerID) ([]int, [][]Target, bool)
	chooseTargets         func(g *Game, id ObjectID, t TargetOptions, text string, p PlayerID) []Target
	label                 func(g *Game, id ObjectID) string
	castOptions           func(g *Game, p PlayerID, id ObjectID, choices CastChoices) Options
	activationOptions     func(g *Game, p PlayerID, id ObjectID, ability int, choices CastChoices) Options
	targetsOf             func(g *Game, id ObjectID) []Target
	modesOf               func(g *Game, id ObjectID) []int
}

var oldTargeting = targetingCode{ //nolint:gochecknoglobals // a read-only table of the test
	announce: (*Game).announce,
	checkTargets: func(g *Game, instances []model.TargetInstance, targets [][]Target, source ObjectID, you PlayerID, spell ObjectID) error {
		return g.checkTargets(instances, targets, g.view(source, you), spell)
	},
	isLegalTarget: func(g *Game, instance model.TargetInstance, t Target, source ObjectID, you PlayerID, spell ObjectID) bool {
		return g.isLegalTarget(instance, t, g.view(source, you), spell)
	},
	fits: func(g *Game, spec TargetSpec, t Target, source ObjectID, you PlayerID) bool {
		return g.fits(&spec, t, g.view(source, you))
	},
	canBeTargetedBy:       (*Game).canBeTargetedBy,
	playerCanBeTargetedBy: (*Game).playerCanBeTargetedBy,
	options: func(g *Game, a model.Announcement, source ObjectID, you PlayerID, spell ObjectID) Options {
		return g.options(a, g.view(source, you), spell)
	},
	candidates: func(g *Game, instance model.TargetInstance, source ObjectID, you PlayerID, spell ObjectID) []Target {
		return g.candidates(instance, g.view(source, you), spell)
	},
	chooseAnnounced:   (*Game).chooseAnnounced,
	chooseTargets:     (*Game).chooseTargets,
	label:             (*Game).label,
	castOptions:       (*Game).CastOptions,
	activationOptions: (*Game).ActivationOptions,
	targetsOf:         (*Game).Targets,
	modesOf:           (*Game).Modes,
}

var newTargeting = targetingCode{ //nolint:gochecknoglobals // a read-only table of the test
	announce: func(g *Game, source ObjectID, ability onStack, choices CastChoices, p PlayerID) (CastChoices, error) {
		return g.targeting.announce((*targetingPort)(g), source, ability, choices, p)
	},
	checkTargets: func(g *Game, instances []model.TargetInstance, targets [][]Target, source ObjectID, you PlayerID, spell ObjectID) error {
		return g.targeting.checkTargets((*targetingPort)(g), instances, targets, (*targetingPort)(g).Sight(source, you, 0), spell)
	},
	isLegalTarget: func(g *Game, instance model.TargetInstance, t Target, source ObjectID, you PlayerID, spell ObjectID) bool {
		return g.targeting.isLegalTarget((*targetingPort)(g), instance, t, (*targetingPort)(g).Sight(source, you, 0), spell)
	},
	fits: func(g *Game, spec TargetSpec, t Target, source ObjectID, you PlayerID) bool {
		return g.targeting.fits((*targetingPort)(g), &spec, t, (*targetingPort)(g).Sight(source, you, 0))
	},
	canBeTargetedBy: func(g *Game, id, source ObjectID, you PlayerID) bool {
		return g.targeting.canBeTargetedBy((*targetingPort)(g), id, source, you)
	},
	playerCanBeTargetedBy: func(g *Game, p, you PlayerID) bool {
		return g.targeting.playerCanBeTargetedBy((*targetingPort)(g), p, you)
	},
	options: func(g *Game, a model.Announcement, source ObjectID, you PlayerID, spell ObjectID) Options {
		return g.targeting.options((*targetingPort)(g), a, (*targetingPort)(g).Sight(source, you, 0), spell)
	},
	candidates: func(g *Game, instance model.TargetInstance, source ObjectID, you PlayerID, spell ObjectID) []Target {
		return g.targeting.candidates((*targetingPort)(g), instance, (*targetingPort)(g).Sight(source, you, 0), spell)
	},
	chooseAnnounced: func(g *Game, id ObjectID, o Options, p PlayerID) ([]int, [][]Target, bool) {
		return g.targeting.chooseAnnounced((*targetingPort)(g), id, o, p)
	},
	chooseTargets: func(g *Game, id ObjectID, t TargetOptions, text string, p PlayerID) []Target {
		return g.targeting.chooseTargets((*targetingPort)(g), id, t, text, p)
	},
	label: func(g *Game, id ObjectID) string { return g.targeting.label((*targetingPort)(g), id) },
	castOptions: func(g *Game, p PlayerID, id ObjectID, choices CastChoices) Options {
		return g.targeting.castOptions((*targetingPort)(g), p, id, choices)
	},
	activationOptions: func(g *Game, p PlayerID, id ObjectID, ability int, choices CastChoices) Options {
		return g.targeting.activationOptions((*targetingPort)(g), p, id, ability, choices)
	},
	targetsOf: func(g *Game, id ObjectID) []Target { return g.targeting.targetsOf((*targetingPort)(g), id) },
	modesOf:   func(g *Game, id ObjectID) []int { return g.targeting.modesOf((*targetingPort)(g), id) },
}

func (code targetingCode) run(g *Game) any {
	g = g.Clone()
	return came(g, code.calls(g))
}

// lastFirst chooses the last options it may, the last of them first.
type lastFirst struct{}

func (lastFirst) Choose(_ *Game, c Choice) ([]int, bool) {
	var chosen []int
	for i := len(c.Options) - 1; len(chosen) < c.Least; i-- {
		chosen = append(chosen, i)
	}
	return chosen, true
}

// targetingObjects are the objects the calls on the targeting are about, which [mustTargetingObjects] makes.
type targetingObjects struct {
	p, q                                         PlayerID
	bears, scout, own, swallower, warded         ObjectID
	memorial, horror, tapper                     ObjectID
	red, green, charm, confluence, ability, fall ObjectID
	hand                                         []ObjectID
}

// mustTargetingObjects puts into the game permanents and players that some can't target, spells and abilities on the stack with targets and modes,
// cards to target in a graveyard and in exile, and cards to cast and abilities to activate with costs that name objects.
func mustTargetingObjects(g *Game) targetingObjects {
	var o targetingObjects
	o.p, o.q = inGamePlayers(g)
	o.bears = PutOntoBattlefield(g, o.p, "Grizzly Bears")
	o.scout = PutOntoBattlefield(g, o.q, "Gladecover Scout")
	o.own = PutOntoBattlefield(g, o.p, "Gladecover Scout")
	o.swallower = PutOntoBattlefield(g, o.q, "Simic Sky Swallower")
	o.warded = PutOntoBattlefield(g, o.q, "Grizzly Bears")
	Create(g, o.warded, o.q, model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects{o.warded}, Mods: []model.Mod{model.GrantAbility{Ability: model.HexproofFrom(model.ColorRed)}}})
	PutOntoBattlefield(g, o.q, "True Believer")       // q has shroud (702.18a)
	PutOntoBattlefield(g, o.p, "Leyline of Sanctity") // p has hexproof (702.11c)
	o.memorial = PutOntoBattlefield(g, o.p, "Kavaron, Memorial World")
	PutCounters(g, o.memorial, CounterKindCharge, 12)
	PutOntoBattlefield(g, o.p, "Island")
	// No card of the catalog has a target that depends on X, nor a back face with an additional cost.
	sought := model.ObjectFilter{Where: func(v model.View, _ model.Object) bool { return v.X() > 0 }}
	nothing := func(model.Ctx, []model.ObjectID) {}
	o.tapper = PutCardOntoBattlefield(g, o.p, model.Permanent(model.CopiableValues{Name: "Test Tapper", Types: model.NewTypeSet(model.CardTypeArtifact), Abilities: []model.Ability{model.ActivatedAbility{
		Cost:   model.Cost{TapUntapped: &model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}},
		Effect: model.Do(func(model.Ctx) {}),
	}, model.ActivatedAbility{
		Cost:   model.Cost{Tap: true},
		Effect: model.On(model.TargetPermanent(sought), nothing),
	}}}))
	PutInGraveyard(g, o.p, "Grizzly Bears")
	PutInGraveyard(g, o.q, "Hill Giant")
	ExilePermanent(g, PutOntoBattlefield(g, o.p, "Hill Giant"))

	onStack := func(p PlayerID, name string) ObjectID {
		return g.putCard(g.newCard(mustLookupCard(g, name), p, false), zoneStack, p)
	}
	o.red = onStack(o.q, "Act of Treason")
	o.green = onStack(o.p, "Nature's Lore")
	g.setChoices(o.red, []int{0}, [][]Target{{TargetObject(o.bears)}}) // the only mode of a spell that isn't modal
	o.charm = onStack(o.p, "Archmage's Charm")
	g.setChoices(o.charm, []int{0}, [][]Target{{TargetObject(o.red)}})
	o.confluence = onStack(o.p, "Brokers Confluence")
	g.setChoices(o.confluence, []int{0, 1, 1}, [][]Target{{TargetObject(o.bears)}, {TargetObject(o.own)}})
	o.ability = g.putAbility(o.memorial, activatedAt(g.characteristics(o.memorial), len(g.characteristics(o.memorial).Abilities)-1), o.p)

	// A modal ability that triggered, whose modes are those of its triggering.
	o.horror = PutOntoBattlefield(g, o.p, "Hullbreaker Horror")
	g.triggers.pending = g.triggers.pending[:0]
	g.triggers.collectTriggered((*triggersPort)(g), []model.Event{model.SpellCast{Spell: o.green}})
	for _, t := range slices.Clone(g.triggers.pending) {
		if t.Source == o.horror {
			o.fall = g.putAbility(o.horror, t.ability, o.p)
			g.objects.byID[o.fall].triggering = t.triggering
			g.setChoices(o.fall, []int{1}, [][]Target{{TargetObject(o.bears)}})
		}
	}
	g.triggers.pending = g.triggers.pending[:0]

	o.hand = PutInHand(g, o.p, "Brokers Confluence", "Archmage's Charm", "Control Magic", "Frost Breath", "Diplomatic Relations", "Stroke of Genius", "Grizzly Bears",
		"Bonecrusher Giant", "Embrace Oblivion", "Close Encounter", "Diabolic Edict", "Path to Exile")
	o.hand = append(o.hand,
		PutCardInHand(g, o.p, model.Instant(model.CopiableValues{Name: "Test Seek", Abilities: []model.Ability{model.SpellAbility{Effect: model.On(model.TargetPermanent(sought), nothing)}}})),
		PutCardInHand(g, o.p, model.ModalDFC(model.Permanent(model.CopiableValues{Name: "Test Front", Types: model.NewTypeSet(model.CardTypeArtifact)}),
			model.Permanent(model.CopiableValues{Name: "Test Back", Types: model.NewTypeSet(model.CardTypeArtifact),
				AdditionalCost: model.Cost{Sacrifice: &model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}}}))))
	return o
}

// mustSayBothWays fails the test if the objects made for the calls don't give each question of the targeting both its answers, so that a comparison of them says something.
func mustSayBothWays(t *testing.T, s state) {
	t.Helper()

	g := mustClone(t, s).game
	o := mustTargetingObjects(g)
	for what, holds := range map[string]bool{
		"hexproof against an opponent":          !g.canBeTargetedBy(o.scout, o.green, o.p),
		"hexproof for its controller":           g.canBeTargetedBy(o.own, o.green, o.p),
		"shroud":                                !g.canBeTargetedBy(o.swallower, o.green, o.q),
		"hexproof from red":                     !g.canBeTargetedBy(o.warded, o.red, o.p),
		"hexproof from red against green":       g.canBeTargetedBy(o.warded, o.green, o.p),
		"a player with shroud":                  !g.playerCanBeTargetedBy(o.q, o.q),
		"a player with hexproof":                !g.playerCanBeTargetedBy(o.p, o.q),
		"a player with hexproof, their own":     g.playerCanBeTargetedBy(o.p, o.p),
		"targets on the stack":                  len(g.Targets(o.charm)) == 1,
		"modes on the stack":                    len(g.Modes(o.confluence)) == 3,
		"modes of a triggered ability":          slices.Equal(g.Modes(o.fall), []int{1}),
		"what can be sacrificed":                len(g.ActivationOptions(o.p, o.memorial, len(g.characteristics(o.memorial).Abilities)-1, CastChoices{}).Paid) > 0,
		"what can be tapped":                    len(g.ActivationOptions(o.p, o.tapper, 0, CastChoices{}).Paid) > 0,
		"an ability's targets that depend on X": len(g.ActivationOptions(o.p, o.tapper, 1, CastChoices{X: 1}).Modes) == 1 && len(g.ActivationOptions(o.p, o.tapper, 1, CastChoices{}).Modes) == 0,
		"what can be chosen for a spell":        len(g.CastOptions(o.p, o.hand[1], CastChoices{}).Modes) > 1,
		"what can be named for a spell":         len(g.CastOptions(o.p, o.hand[8], CastChoices{}).Paid) > 0,
		"targets that depend on X":              len(g.CastOptions(o.p, o.hand[12], CastChoices{X: 2}).Modes) == 1 && len(g.CastOptions(o.p, o.hand[12], CastChoices{}).Modes) == 0,
		"what can be named for a back face":     len(g.CastOptions(o.p, o.hand[13], CastChoices{Way: CastWay{Form: model.FormBackFace}}).Paid) > 0,
	} {
		if !holds {
			t.Errorf("%s: the objects don't show %s", s.name, what)
		}
	}
}

// calls makes the objects the calls are about, and returns them.
func (code targetingCode) calls(g *Game) []call {
	o := mustTargetingObjects(g)
	// each returns what f answers for every ID, one no object has had included, and for every player, one that isn't included.
	ids := func(c *Game, f func(id ObjectID) string) []string {
		var said []string
		for id := ObjectID(-1); id <= ObjectID(len(c.objects.byID)); id++ {
			said = append(said, f(id))
		}
		return said
	}
	everyTarget := func(c *Game) []Target {
		var targets []Target
		for p := PlayerID(-1); p <= c.players.Count(); p++ {
			targets = append(targets, TargetPlayer(p))
		}
		for id := ObjectID(1); id <= ObjectID(len(c.objects.byID)); id++ {
			targets = append(targets, TargetObject(id))
		}
		return targets
	}
	specs := []TargetSpec{
		{Kind: TargetKindPermanent, Filter: ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}},
		{Kind: TargetKindPlayer},
		{Kind: TargetKindPlayer, Player: model.AnOpponent()},
		{Kind: TargetKindSpell},
		{Kind: model.TargetKindAbility},
		{Kind: model.TargetKindCard, Zone: zoneGraveyard},
		{Kind: model.TargetKindCard, Zone: zoneExile},
		{},
	}
	sources := []struct {
		source ObjectID
		you    PlayerID
	}{{o.red, o.p}, {o.green, o.p}, {o.red, o.q}, {o.charm, o.q}}
	anyTarget := model.TargetInstance{}
	calls := []call{
		{name: "label", do: func(c *Game) any { return ids(c, func(id ObjectID) string { return code.label(c, id) }) }},
		{name: "targets", do: func(c *Game) any {
			return ids(c, func(id ObjectID) string { return fmt.Sprint(code.targetsOf(c, id)) })
		}},
		{name: "modes", do: func(c *Game) any { return ids(c, func(id ObjectID) string { return fmt.Sprint(code.modesOf(c, id)) }) }},
		{name: "fit", do: func(c *Game) any {
			var said []string
			for _, from := range sources {
				for _, spec := range specs {
					for _, t := range everyTarget(c) {
						if code.fits(c, spec, t, from.source, from.you) {
							said = append(said, fmt.Sprint(from, spec.Kind, spec.Zone, t))
						}
						anyTarget.AnyOf = []TargetSpec{{}, spec}
						said = append(said, fmt.Sprint(code.isLegalTarget(c, anyTarget, t, from.source, from.you, o.charm), code.isLegalTarget(c, anyTarget, t, from.source, from.you, 0)))
					}
					said = append(said, fmt.Sprint(code.candidates(c, model.TargetInstance{AnyOf: []TargetSpec{spec}}, from.source, from.you, o.charm)))
				}
				// "Target spell or nonland permanent": the permanents come before the spells.
				said = append(said, fmt.Sprint(code.candidates(c, model.TargetInstance{AnyOf: []TargetSpec{{Kind: TargetKindSpell}, {Kind: TargetKindPermanent}}}, from.source, from.you, 0)))
			}
			return said
		}},
		{name: "protected", do: func(c *Game) any {
			var said []string
			for _, id := range slices.Clone(c.objects.battlefield) {
				for _, from := range sources {
					said = append(said, fmt.Sprint(id, code.canBeTargetedBy(c, id, from.source, from.you)))
				}
			}
			for p := PlayerID(-1); p <= c.players.Count(); p++ {
				for you := range c.players.Count() {
					said = append(said, fmt.Sprint(p, you, code.playerCanBeTargetedBy(c, p, you)))
				}
			}
			return said
		}},
		{name: "cast options", do: func(c *Game) any {
			var said []string
			for p := range c.players.Count() {
				for _, way := range []CastWay{{}, {Form: model.FormAdventure}, {Form: model.FormBackFace}} {
					said = append(said, ids(c, func(id ObjectID) string { return fmt.Sprint(code.castOptions(c, p, id, CastChoices{Way: way, X: 2})) })...)
				}
			}
			return said
		}},
		{name: "activation options", do: func(c *Game) any {
			var said []string
			for p := range c.players.Count() {
				for ability := -1; ability < 4; ability++ {
					said = append(said, ids(c, func(id ObjectID) string {
						return fmt.Sprint(code.activationOptions(c, p, id, ability, CastChoices{X: 1}))
					})...)
				}
			}
			return said
		}},
	}
	for _, id := range o.hand {
		ability := targetingIn(g.castAs(newCastCtx(o.p, id), CastWay{}))
		a := ability.Announcement(nil)
		calls = append(calls,
			call{name: fmt.Sprint("options ", g.Name(id)), do: func(c *Game) any { return code.options(c, a, id, o.p, 0) }},
			call{name: fmt.Sprint("choose ", g.Name(id)), acts: a.Modal, do: func(c *Game) any {
				modes, targets, ok := code.chooseAnnounced(c, id, code.options(c, a, id, o.p, 0), o.p)
				return fmt.Sprint(modes, targets, ok)
			}})
		for _, tc := range []struct {
			name    string
			choices CastChoices
		}{
			{"nothing", CastChoices{}},
			{"the first", CastChoices{Modes: []int{0}, Targets: [][]Target{{TargetObject(o.bears)}}}},
			{"two", CastChoices{Modes: []int{1}, Targets: [][]Target{{TargetObject(o.bears), TargetObject(o.own)}}}},
			{"the same twice", CastChoices{Targets: [][]Target{{TargetObject(o.bears), TargetObject(o.bears)}}}},
			{"one that can't be", CastChoices{Targets: [][]Target{{TargetObject(o.scout)}}}},
			{"a player", CastChoices{Modes: []int{1}, Targets: [][]Target{{TargetPlayer(o.p)}}}},
			{"too many modes", CastChoices{Modes: []int{0, 1, 2, 2}}},
			{"modes unordered", CastChoices{Modes: []int{1, 0, 0}}},
			{"a mode thrice", CastChoices{Modes: []int{0, 0, 0}}},
			{"of two instances", CastChoices{Targets: [][]Target{{TargetObject(o.bears)}, {TargetObject(o.warded)}}}},
			{"with X", CastChoices{X: 2, Targets: [][]Target{{TargetObject(o.bears)}}}},
		} {
			calls = append(calls,
				call{name: fmt.Sprint("announce ", tc.name, " of ", g.Name(id)), do: func(c *Game) any {
					announced, err := code.announce(c, id, ability, tc.choices, o.p)
					return fmt.Sprint(announced, err)
				}},
				call{name: fmt.Sprint("check ", tc.name, " of ", g.Name(id)), do: func(c *Game) any {
					return fmt.Sprint(code.checkTargets(c, targetInstances(a, []int{0}), tc.choices.Targets, id, o.p, o.charm))
				}})
		}
	}
	// Modes to choose among, which the player is asked about or not: none, fewer than must be chosen, whether or not a mode can be chosen again, fewer than may be, and one that may be left.
	one, two := []ModeOption{{Text: "First."}}, []ModeOption{{Text: "First."}, {Mode: 1, Text: "Second."}}
	for _, tc := range []struct {
		name    string
		options Options
		acts    bool
	}{
		{"no mode", Options{}, false},
		{"too few modes", Options{Least: 2, Most: 2, Modes: one}, false},
		{"one mode more than once", Options{Least: 2, Most: 2, MoreThanOnce: true, Modes: one}, false},
		{"one of two modes more than once", Options{Least: 3, Most: 3, MoreThanOnce: true, Modes: two}, true},
		{"one or more modes", Options{Least: 1, Most: 3, Modes: two}, true},
		{"up to one mode", Options{Most: 1, Modes: one}, true},
		{"one of two modes", Options{Least: 1, Most: 1, Modes: two}, true},
	} {
		calls = append(calls, call{name: "choose " + tc.name, acts: tc.acts, do: func(c *Game) any {
			modes, targets, ok := code.chooseAnnounced(c, o.charm, tc.options, o.p)
			return fmt.Sprint(modes, targets, ok)
		}})
	}
	calls = append(calls,
		call{name: "choose modes the last first", do: func(c *Game) any {
			c.chooser = lastFirst{}
			modes, targets, ok := code.chooseAnnounced(c, o.charm, Options{Least: 2, Most: 2, Modes: append(slices.Clone(two), ModeOption{Mode: 2, Text: "Third."})}, o.p)
			return fmt.Sprint(modes, targets, ok)
		}},
		call{name: "choose modes more than once", acts: true, do: func(c *Game) any {
			modes, targets, ok := code.chooseAnnounced(c, o.confluence, code.castOptions(c, o.p, o.hand[0], CastChoices{}), o.p)
			return fmt.Sprint(modes, targets, ok)
		}},
		call{name: "choose targets", acts: true, do: func(c *Game) any {
			return code.chooseTargets(c, o.charm, TargetOptions{Least: 1, Most: 5, Candidates: []Target{TargetObject(o.bears), TargetPlayer(o.q)}}, "Target.", o.p)
		}},
	)
	return calls
}
