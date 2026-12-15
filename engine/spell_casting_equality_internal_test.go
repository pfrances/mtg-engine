package engine

import (
	"fmt"
	"slices"
	"testing"

	"mtg-engine/engine/internal/rules"
	"mtg-engine/model"
)

// TestSpellCastingDoesAsTheGameDid checks #277: the casting of spells, and the targeting's recording of the targets chosen, do what the old Game methods they replace do,
// on each state of the corpus and on states built around the cards that decide what casting does. It goes with the old code.
func TestSpellCastingDoesAsTheGameDid(t *testing.T) {
	t.Parallel()

	states := slices.Concat(mustCorpus(t), mustCastingStates(t))
	for _, s := range states {
		t.Run(s.name, func(t *testing.T) {
			t.Parallel()

			if diff := mustCompare(t, s, oldCasting.calls, newCasting.calls); diff != "" {
				t.Errorf("%s: the old and the new casting of spells differ (-old +new):\n%s", s.name, diff)
			}
		})
	}
}

// TestSpellCastingCopiesAndWritesAsTheGameDid checks #277: the casting of spells copies the spells cast this turn for a clone, sharing no memory with them,
// and writes them in the fingerprint as the game did, on each state of the corpus and on the states built around casting.
func TestSpellCastingCopiesAndWritesAsTheGameDid(t *testing.T) {
	t.Parallel()

	for _, s := range slices.Concat(mustCorpus(t), mustCastingStates(t)) {
		g := s.game
		old := writer{g: g}
		for i := range g.castThisTurn {
			old.lineOf("castThisTurn", i)
			old.spellCast(&g.castThisTurn[i])
		}
		tip := writer{g: g}
		g.spellCasting.fingerprint((*mechanicWriter)(&tip))
		if string(tip.b) != string(old.b) {
			t.Errorf("%s: the spells cast this turn are written %q, want %q", s.name, tip.b, old.b)
		}
		c := g.spellCasting.copyInto(spellCasting{})
		if got, want := fmt.Sprintf("%+v", c.castThisTurn), fmt.Sprintf("%+v", g.castThisTurn); got != want {
			t.Errorf("%s: the spells cast this turn are copied as %s, want %s", s.name, got, want)
		}
		if len(c.castThisTurn) > 0 && &c.castThisTurn[0] == &g.castThisTurn[0] {
			t.Errorf("%s: the copy of the spells cast this turn shares their memory", s.name)
		}
	}
}

// castingCode is one side of the comparison: the old Game methods, or the casting of spells and the targeting through their ports.
type castingCode struct {
	castSpell     func(g *Game, p PlayerID, id ObjectID, choices CastChoices, mode castMode) error
	canBegin      func(g *Game, cc *castCtx) ([]candidate, error)
	propose       func(g *Game, cc *castCtx, choices CastChoices) (candidate, CastChoices, error)
	costToCast    func(g *Game, cc *castCtx, cand candidate) (Cost, appliedEffects)
	canAffordCast func(g *Game, cc *castCtx, cand candidate, total Cost, sources []manaSource) bool
	payableNow    func(g *Game, cc *castCtx, cand candidate) bool
	chooseCasting func(g *Game, cc *castCtx, begin []candidate, resolving ObjectID) (CastChoices, bool)
	spellsCast    func(g *Game, p PlayerID) int
	setChoices    func(g *Game, id ObjectID, modes []int, targets [][]Target)
}

var oldCasting = castingCode{ //nolint:gochecknoglobals // a read-only table of the test
	castSpell:     (*Game).castSpell,
	canBegin:      (*Game).canBegin,
	propose:       (*Game).propose,
	costToCast:    (*Game).costToCast,
	canAffordCast: (*Game).canAffordCast,
	payableNow:    (*Game).payableNow,
	chooseCasting: (*Game).chooseCasting,
	spellsCast:    (*Game).spellsCast,
	setChoices:    (*Game).setChoices,
}

var newCasting = castingCode{ //nolint:gochecknoglobals // a read-only table of the test
	castSpell: func(g *Game, p PlayerID, id ObjectID, choices CastChoices, mode castMode) error {
		return g.spellCasting.castSpell((*spellCastingPort)(g), p, id, choices, mode)
	},
	canBegin: func(g *Game, cc *castCtx) ([]candidate, error) {
		return g.spellCasting.canBegin((*spellCastingPort)(g), cc)
	},
	propose: func(g *Game, cc *castCtx, choices CastChoices) (candidate, CastChoices, error) {
		return g.spellCasting.propose((*spellCastingPort)(g), cc, choices)
	},
	costToCast: func(g *Game, cc *castCtx, cand candidate) (Cost, appliedEffects) {
		return g.spellCasting.costToCast((*spellCastingPort)(g), cc, cand)
	},
	canAffordCast: func(g *Game, cc *castCtx, cand candidate, total Cost, sources []manaSource) bool {
		return g.spellCasting.canAffordCast((*spellCastingPort)(g), cc, cand, total, sources)
	},
	payableNow: func(g *Game, cc *castCtx, cand candidate) bool {
		return g.spellCasting.payableNow((*spellCastingPort)(g), cc, cand)
	},
	chooseCasting: func(g *Game, cc *castCtx, begin []candidate, resolving ObjectID) (CastChoices, bool) {
		return g.spellCasting.chooseCasting((*spellCastingPort)(g), cc, begin, resolving)
	},
	spellsCast: func(g *Game, p PlayerID) int { return g.spellCasting.spellsCast(p) },
	setChoices: func(g *Game, id ObjectID, modes []int, targets [][]Target) {
		g.targeting.setChoices((*targetingPort)(g), id, modes, targets)
	},
}

// calls makes every call of the code on the game: for each player and each card they might cast, what they may begin to cast it as, the total cost of each,
// whether they can pay it, the spell proposed with its choices, with other values of X and each first target, with its total cost then, and with choices
// no permission allows, and the cast as a resolution has them cast it free; what they may begin to cast of the cards no permission lets them cast from where they are;
// then each cast, each on a clone of its own; then each object on the stack given its choices again; and last, on the game itself, the first cast that is legal,
// so that the game played on from it is compared too.
func (code castingCode) calls(g *Game) any {
	var came []string
	note := func(what string, values ...any) {
		came = append(came, fmt.Sprint(append([]any{what + ":"}, values...)...))
	}
	onClone := func(what string, do func(c *Game) any) {
		c := g.Clone()
		note(what, do(c), string(c.fingerprint(nil)), (&side{game: c}).objects())
	}
	var first func(c *Game) error
	for p := range g.players.Count() {
		note("spells cast", p, code.spellsCast(g, p))
		sources := g.mana.manaAvailable((*costsPort)(g), p)
		for _, id := range g.castRules.castable((*castRulesPort)(g), p) {
			at := fmt.Sprintf("player %d, %s", p, g.targeting.label((*targetingPort)(g), id))
			cc := newCastCtx(p, id)
			cands, err := code.canBegin(g, cc)
			note(at+" begins", errText(err))
			for _, cand := range cands {
				cand.x = cand.xs.Min()
				cost, applied := code.costToCast(g, cc, cand)
				note(at+" candidate", candidateText(cand), fmt.Sprintf("%+v", cost), slices.Collect(applied.ids()),
					code.canAffordCast(g, cc, cand, cost, sources), code.payableNow(g, cc, cand))
				choices := firstChoices(g, p, id, CastChoices{Proposal: cand.Proposal, X: cand.x})
				proposed, announced, err := code.propose(g, newCastCtx(p, id), choices)
				note(at+" proposed", candidateText(proposed), fmt.Sprintf("%+v", announced), errText(err))
				onClone(at+" cast "+candidateText(cand), func(c *Game) any { return errText(code.castSpell(c, p, id, choices, castMode{})) })
				if first == nil && err == nil {
					first = func(c *Game) error { return code.castSpell(c, p, id, choices, castMode{}) }
				}
				if cost.Mana.Phyrexian != (Mana{}) {
					onClone(at+" cast announcing Phyrexian mana against the chooser "+candidateText(cand), func(c *Game) any {
						c.chooser = contrary{c.chooser}
						return errText(code.castSpell(c, p, id, choices, castMode{}))
					})
				}
				named := choices
				named.Paid = []ObjectID{id}
				onClone(at+" cast naming itself "+candidateText(cand), func(c *Game) any { return errText(code.castSpell(c, p, id, named, castMode{})) })
				anyPermission := choices
				anyPermission.Via = Permission{}
				for _, other := range []CastChoices{anyPermission, {Proposal: cand.Proposal, X: cand.x + 1}, {Proposal: cand.Proposal, X: cand.x + 2}} {
					other = firstChoices(g, p, id, other)
					oc := newCastCtx(p, id)
					proposed, announced, err := code.propose(g, oc, other)
					note(at+fmt.Sprintf(" proposed %+v", other), candidateText(proposed), fmt.Sprintf("%+v", announced), errText(err))
					if err == nil {
						cost, applied := code.costToCast(g, oc, proposed)
						note(at+fmt.Sprintf(" total cost %+v", other), fmt.Sprintf("%+v", cost), slices.Collect(applied.ids()), code.canAffordCast(g, oc, proposed, cost, sources))
					}
					if err == nil && other.X > 0 {
						onClone(at+fmt.Sprintf(" cast %+v", other), func(c *Game) any { return errText(code.castSpell(c, p, id, other, castMode{})) })
					}
				}
				for _, other := range eachFirstTarget(g, p, id, choices) {
					tc := newCastCtx(p, id)
					proposed, _, err := code.propose(g, tc, other)
					note(at+fmt.Sprintf(" proposed %+v", other), candidateText(proposed), errText(err))
					if err == nil {
						cost, applied := code.costToCast(g, tc, proposed)
						note(at+fmt.Sprintf(" total cost %+v", other), fmt.Sprintf("%+v", cost), slices.Collect(applied.ids()))
					}
				}
			}
			for _, choices := range []CastChoices{{X: -1}, {X: 1}, {Way: CastWay{Form: model.FormAdventure}}, {Way: CastWay{From: zoneLibrary}}} {
				proposed, announced, err := code.propose(g, newCastCtx(p, id), choices)
				note(at+fmt.Sprintf(" proposed %+v", choices), candidateText(proposed), fmt.Sprintf("%+v", announced), errText(err))
				onClone(at+fmt.Sprintf(" cast %+v", choices), func(c *Game) any { return errText(code.castSpell(c, p, id, choices, castMode{})) })
			}
			mode := castMode{duringResolution: true, granted: freePermission(g, p, id)}
			if begin, err := code.canBegin(g, newCastCtxIn(p, id, mode)); err == nil {
				for _, cand := range begin {
					large := CastChoices{Proposal: cand.Proposal, X: cand.xs.Min() + 6}
					proposed, _, err := code.propose(g, newCastCtxIn(p, id, mode), large)
					note(at+fmt.Sprintf(" proposed free %+v", large), candidateText(proposed), errText(err))
				}
				for _, optional := range []string{"as the chooser does", "always", "never"} {
					onClone(at+" cast free, paying the optional costs "+optional, func(c *Game) any {
						if optional != "as the chooser does" {
							c.chooser = answering{c.chooser, optional == "always"}
						}
						asked := &recording{Chooser: c.chooser}
						c.chooser = asked
						choices, ok := code.chooseCasting(c, newCastCtxIn(p, id, mode), begin, id)
						if !ok {
							return fmt.Sprintf("%+v not chosen, asked %v", choices, asked.choices)
						}
						return fmt.Sprintf("%+v asked %v %s", choices, asked.choices, errText(code.castSpell(c, p, id, choices, mode)))
					})
				}
			}
		}
		for _, id := range unavailableTo(g, p) {
			cc := newCastCtx(p, id)
			_, err := code.canBegin(g, cc)
			note(fmt.Sprintf("player %d begins %d, not theirs to cast", p, id), errText(err))
			onClone(fmt.Sprintf("player %d casts %d, not theirs to cast", p, id), func(c *Game) any {
				return errText(code.castSpell(c, p, id, CastChoices{}, castMode{}))
			})
		}
		onClone(fmt.Sprintf("player %d casts no object", p), func(c *Game) any {
			return errText(code.castSpell(c, p, ObjectID(1<<30), CastChoices{}, castMode{}))
		})
	}
	for _, id := range g.objects.Stack() {
		cast := g.objects.Object(id).Cast()
		onClone(fmt.Sprintf("choices of %d set again", id), func(c *Game) any {
			code.setChoices(c, id, cast.Modes, cast.Targets)
			return nil
		})
		onClone(fmt.Sprintf("choices of %d set to none", id), func(c *Game) any {
			code.setChoices(c, id, nil, nil)
			return nil
		})
	}
	if first != nil {
		note("first cast", errText(first(g)))
	}
	return came
}

// answering is a chooser that pays each optional cost it is offered as a spell is cast as another resolves, or declines each (608.2d),
// and leaves every other choice to the chooser it wraps.
type answering struct {
	Chooser

	pay bool
}

func (a answering) Choose(g *Game, c Choice) (chosen []int, now bool) {
	if c.Purpose.Action == model.ActionCast && len(c.Options) == 1 && c.Options[0].Kind == OptionKindDo {
		if a.pay {
			return []int{0}, true
		}
		return nil, true
	}
	return a.Chooser.Choose(g, c)
}

// recording is the chooser that notes each choice it is asked to make: what for, among how many options, and how many it may choose.
type recording struct {
	Chooser

	choices []string
}

func (r *recording) Choose(g *Game, c Choice) (chosen []int, now bool) {
	r.choices = append(r.choices, fmt.Sprintf("%+v of %d, %d to %d", c.Purpose, len(c.Options), c.Least, c.Most))
	return r.Chooser.Choose(g, c)
}

// contrary is a chooser that announces each Phyrexian mana symbol the other way than the one it is offered first (107.4f), which the player may be unable to pay,
// and leaves every other choice to the chooser it wraps.
type contrary struct{ Chooser }

func (c contrary) Choose(g *Game, choice Choice) (chosen []int, now bool) {
	if choice.Purpose.Action == model.ActionPayPhyrexian {
		return []int{len(choice.Options) - 1}, true
	}
	return c.Chooser.Choose(g, choice)
}

// firstChoices returns the choices with the first mode, the first legal targets for it and the first object the additional cost may name, as [Game.CastOptions] lists them.
func firstChoices(g *Game, p PlayerID, id ObjectID, choices CastChoices) CastChoices {
	o := g.CastOptions(p, id, choices)
	modes := o.Modes[:min(max(o.Least, 1), len(o.Modes))]
	if o.MoreThanOnce {
		modes = slices.Repeat(o.Modes[:1], o.Least)
	}
	for _, mode := range modes {
		if mode.Text != "" {
			choices.Modes = append(choices.Modes, mode.Mode)
		}
		for _, t := range mode.Targets {
			choices.Targets = append(choices.Targets, t.Candidates[:min(max(t.Least, 1), t.Most, len(t.Candidates))])
		}
	}
	if len(o.Paid) > 0 {
		choices.Paid = o.Paid[:1]
	}
	return choices
}

// eachFirstTarget returns the choices with each candidate for the first target in turn, the others as they are.
func eachFirstTarget(g *Game, p PlayerID, id ObjectID, choices CastChoices) []CastChoices {
	if len(choices.Targets) == 0 {
		return nil
	}
	o := g.CastOptions(p, id, choices)
	var each []CastChoices
	for _, t := range o.Modes[0].Targets[0].Candidates {
		other := choices
		other.Targets = slices.Clone(choices.Targets)
		other.Targets[0] = []Target{t}
		each = append(each, other)
	}
	return each
}

// unavailableTo returns cards a permission may name the zone of that player p can't use it from (400.3): those in another player's hand,
// and the card under the top of their library.
func unavailableTo(g *Game, p PlayerID) []ObjectID {
	var ids []ObjectID
	for q := range g.players.Count() {
		if q != p {
			ids = append(ids, g.objects.Hand(q)...)
		}
	}
	if library := g.objects.Library(p); len(library) > 1 {
		ids = append(ids, library[len(library)-2])
	}
	return ids
}

// freePermission is the permission an instruction gives to cast the card from where it is without paying its mana cost (608.2g), as [resolution.MayCastWithoutPaying] gives it.
func freePermission(g *Game, p PlayerID, id ObjectID) *rules.Rule[model.CastPermission] {
	return &rules.Rule[model.CastPermission]{
		Ref:  rules.Ref{Origin: rules.OriginInstruction, Source: id},
		View: g.view(id, p),
		Mod: model.CastPermission{
			From: g.objects.Object(id).Zone, Spells: model.AnySpell, Instead: model.WithoutPayingManaCost(), ManaValue: model.Always(model.AtMost(5)),
		},
	}
}

// candidateText names what the candidate is, but for the rule of its permission, which is the card's for the one call that read it.
func candidateText(c candidate) string {
	return fmt.Sprintf("%+v id=%d alt=%v x=%d xs=%+v", c.Proposal, c.id, c.alt.Kind(), c.x, c.xs)
}

// errText names the error by its type and text.
func errText(err error) string {
	if err == nil {
		return "nil"
	}
	return fmt.Sprintf("%T: %v", err, err)
}

// mustPassUntil passes priority, and declares no attacker or blocker, until the game is at the step of the turn.
func mustPassUntil(t *testing.T, g *Game, turn int, step Step) {
	t.Helper()

	for range 500 {
		if g.turn.Number() == turn && g.turn.Step() == step {
			return
		}
		if p, ok := g.DeclaringPlayer(); ok {
			mustDeclare(t, g, p)
			continue
		}
		g.PassPriority()
	}
	t.Fatalf("the game doesn't come to turn %d, %v", turn, step)
}

// mustCastBefore has the player cast the card with the choices before the player with priority does: a spell already on the stack.
func mustCastBefore(t *testing.T, g *Game, p PlayerID, id ObjectID, choices CastChoices) {
	t.Helper()

	if err := g.castSpell(p, id, choices, castMode{duringResolution: true}); err != nil {
		t.Fatalf("castSpell(%d) returned unexpected error: %v", id, err)
	}
}

// mustCastingStates returns the states built around the cards that decide what casting a spell does: the kinds of spells, costs and ways to cast them,
// the rules that change what a spell costs, prohibit it or permit it, a commander, and an opponent who casts while a spell is on the stack.
func mustCastingStates(t *testing.T) []state {
	t.Helper()

	var states []state
	add := func(name string, g *Game) {
		states = append(states, state{name: "casting_" + name, game: g, playedOn: map[string]bool{}})
	}
	mana := func(g *Game, p PlayerID, n int) {
		for range n {
			for _, c := range []Color{ColorWhite, ColorBlue, ColorBlack, ColorRed, ColorGreen} {
				AddMana(g, p, c)
			}
		}
	}

	// Spells of every kind: modal, with targets, with X, an optional cost that lets it be cast as though it had flash (601.3c), Phyrexian mana (107.4f),
	// a sacrifice, a choice and X life as additional costs (118.8), an Adventure (716), bestow and warp (702.103, 702.185), faces (712), a split card with fuse (702.102),
	// a land (305.9), and a cost effect a resolution created, which a cast uses up (611.2f).
	kinds := mustCorpusGame(t, DefaultChooser{}, 2)
	PutInHand(kinds, 0, "Grizzly Bears", "Path to Exile", "Hope Charm", "Stroke of Genius", "Rout", "Dismember", "Embrace Oblivion", "Close Encounter", "Toxic Deluge",
		"Bonecrusher Giant", "Nyxborn Rollicker", "Sink into Stupor", "Far // Away", "Forest", "Timeline Culler", "Berserk", "Light Up the Stage", "Lunarch Veteran")
	PutInGraveyard(kinds, 0, "Lunarch Veteran") // which disturb lets them cast transformed (702.146a)
	PutInHand(kinds, 1, "Counterspell", "Grizzly Bears")
	PutOntoBattlefield(kinds, 1, "Venerated Rotpriest") // the first creature, which spells target, and which triggers as it becomes a target (601.2c)
	PutOntoBattlefield(kinds, 1, "Grizzly Bears")
	PutOntoBattlefield(kinds, 0, "Grizzly Bears") // which a spell's additional cost may sacrifice or choose
	berserker := PutOntoBattlefield(kinds, 0, "Hardened Berserker")
	Create(kinds, berserker, 0, model.Next(model.UntilEndOfTurn), model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CostLess(1, model.AnySpell)}}})
	mana(kinds, 0, 4)
	mana(kinds, 1, 2)
	confluence := PutInHand(kinds, 1, "Brokers Confluence")[0]
	mustCastBefore(t, kinds, 1, confluence, CastChoices{Modes: []int{1, 1, 1}, Targets: [][]Target{{{Object: berserker}}, {{Object: berserker}}, {{Object: berserker}}}})
	PutOntoBattlefield(kinds, 0, "Venerated Rotpriest") // which triggers once for the berserker, however many times the Confluence targets it (601.2c)
	add("spells_of_every_kind", kinds)

	// Spells whose cost reads what they target, or the spells cast this turn (118.9d), with lands to tap for too little mana (601.2g), one of them Ancient Tomb,
	// and a mana value an opponent's Lavinia limits to the lands player 0 controls, which X can bring over it (601.2e).
	lands := mustCorpusGame(t, DefaultChooser{}, 2)
	for range 3 {
		PutOntoBattlefield(lands, 0, "Forest")
	}
	PutOntoBattlefield(lands, 0, "Ancient Tomb") // whose damage can't be undone, so a cast never taps it (605.3a)
	Tap(lands, PutOntoBattlefield(lands, 1, "Grizzly Bears"))
	PutOntoBattlefield(lands, 1, "Lavinia, Azorius Renegade")
	PutOntoBattlefield(lands, 1, "Vedalken Orrery")
	PutInHand(lands, 1, "Karador, Ghost Chieftain") // whose "your graveyard" is player 1's, which holds no creature card
	PutInGraveyard(lands, 0, "Grizzly Bears")
	PutInHand(lands, 0, "Magnificent End", "Gigastorm Titan", "Karador, Ghost Chieftain", "Lashwhip Predator", "Stroke of Genius", "Diplomatic Relations", "Grizzly Bears", "Dismember", "Counterspell")
	PutOntoBattlefield(lands, 0, "Grizzly Bears")
	add("lands_to_tap_and_costs_that_read_the_spell", lands)

	// Costs that read the targets chosen and the mana value with the X chosen (601.2f, 202.3e): Magnificent End's, if it targets a tapped creature, Charix's,
	// for a spell that targets it, and Spectacle Mage's, for a spell of mana value 5 or more.
	targeted := mustCorpusGame(t, DefaultChooser{}, 2)
	for range 6 {
		PutOntoBattlefield(targeted, 0, "Forest")
	}
	PutOntoBattlefield(targeted, 0, "Spectacle Mage")
	Tap(targeted, PutOntoBattlefield(targeted, 1, "Grizzly Bears"))
	PutOntoBattlefield(targeted, 1, "Charix, the Raging Isle")
	PutInHand(targeted, 0, "Magnificent End", "Stroke of Genius", "Path to Exile")
	mana(targeted, 0, 1)
	add("costs_that_read_the_targets_and_X", targeted)

	// The rules that change what a spell costs (601.2f), Thalia's and Trinisphere's, and how its caster may spend mana (609.4b), Chromatic Orrery's.
	costed := mustCorpusGame(t, DefaultChooser{}, 2)
	for _, name := range []string{"Thalia, Guardian of Thraben", "Trinisphere", "Chromatic Orrery"} {
		PutOntoBattlefield(costed, 0, name)
	}
	PutInHand(costed, 0, "Path to Exile", "Stroke of Genius", "Grizzly Bears", "Dismember", "Opt")
	AddMana(costed, 0, ColorColorless)
	AddMana(costed, 0, ColorBlue)
	AddMana(costed, 0, ColorBlue)
	add("costs_changed_and_mana_spent_as_any_color", costed)

	// The rules that prohibit spells (601.3), after a spell player 0 cast this turn, which is on the stack: Rule of Law, Gaddock Teeg, Void Winnower, Lavinia,
	// Drannith Magistrate against a card Kess lets them cast from their graveyard, and Teferi, Time Raveler.
	prohibited := mustCorpusGame(t, DefaultChooser{}, 2)
	mana(prohibited, 0, 3)
	if err := prohibited.CastSpell(0, PutInHand(prohibited, 0, "Grizzly Bears")[0], CastChoices{}); err != nil {
		t.Fatalf("CastSpell(Grizzly Bears) returned unexpected error: %v", err)
	}
	for _, name := range []string{"Rule of Law", "Gaddock Teeg", "Void Winnower", "Lavinia, Azorius Renegade", "Drannith Magistrate", "Teferi, Time Raveler"} {
		PutOntoBattlefield(prohibited, 1, name)
	}
	PutOntoBattlefield(prohibited, 0, "Kess, Dissident Mage")
	PutOntoBattlefield(prohibited, 0, "Grand Abolisher") // against player 1 on player 0's turn
	PutInGraveyard(prohibited, 0, "Opt")
	PutInHand(prohibited, 0, "Stroke of Genius", "Hill Giant", "Rout", "Path to Exile", "Opt")
	add("spells_prohibited_after_one_cast", prohibited)

	// The same, player 1 holding priority with the spell on the stack, their Counterspell in hand (117.1a).
	answering := prohibited.Clone()
	PutInHand(answering, 1, "Counterspell", "Grizzly Bears")
	mana(answering, 1, 2)
	answering.PassPriority()
	add("an_opponent_with_priority_over_a_spell", answering)

	// The rules that permit spells (601.3): two Lurrus, which permit the same card the same way (ErrWhichPermission), each once a turn,
	// Bolas's Citadel and Garruk's Horde from the top of the library, Kess from the graveyard, Omniscience without paying the mana cost,
	// Teferi, Mage of Zhalfir and Vedalken Orrery as though they had flash, and Hostage Taker's card, cast with mana spent as though of any type.
	permitted := mustCorpusGame(t, DefaultChooser{}, 2)
	PutOntoBattlefield(permitted, 1, "Grizzly Bears") // the first creature, which Hostage Taker exiles
	for _, c := range []Color{ColorBlue, ColorBlack, ColorBlack, ColorBlack} {
		AddMana(permitted, 0, c)
	}
	if err := permitted.CastSpell(0, PutInHand(permitted, 0, "Hostage Taker")[0], CastChoices{}); err != nil {
		t.Fatalf("CastSpell(Hostage Taker) returned unexpected error: %v", err)
	}
	for len(permitted.objects.Stack()) > 0 {
		permitted.PassPriority()
	}
	if len(permitted.objects.Exiled()) == 0 {
		t.Fatal("Hostage Taker exiled nothing in the state built for its permission")
	}
	for _, name := range []string{"Lurrus of the Dream-Den", "Lurrus of the Dream-Den", "Bolas's Citadel", "Garruk's Horde", "Kess, Dissident Mage", "Omniscience",
		"Teferi, Mage of Zhalfir", "Vedalken Orrery"} {
		PutOntoBattlefield(permitted, 0, name)
	}
	PutInGraveyard(permitted, 0, "Grizzly Bears")
	PutInGraveyard(permitted, 0, "Opt")
	PutOnTopOfLibrary(permitted, 0, "Hill Giant")
	PutOnTopOfLibrary(permitted, 0, "Colossal Dreadmaw")
	PutInHand(permitted, 0, "Hill Giant", "Rout", "Stroke of Genius")
	mana(permitted, 0, 2)
	add("spells_permitted", permitted.Clone())

	// The same with a spell of player 0's on the stack, so that only Vedalken Orrery's and Teferi's flash lets them cast a creature spell (117.1a, 702.8a).
	mustCastBefore(t, permitted, 0, PutInHand(permitted, 0, "Opt")[0], CastChoices{})
	add("spells_permitted_with_a_spell_on_the_stack", permitted)

	// A commander in the command zone, cast from there once already: its tax (903.8).
	cfg := mustCorpusConfig(t, DefaultChooser{})
	cfg.Format = FormatCommander
	commander, err := NewGameWithoutOpeningHands(cfg, []Deck{
		{Commanders: []string{"Breena, the Demagogue"}, Library: slices.Repeat([]string{"Plains"}, 10)},
		{Commanders: []string{"Khorvath Brightflame"}, Library: slices.Repeat([]string{"Mountain"}, 10)},
	})
	if err != nil {
		t.Fatalf("NewGameWithoutOpeningHands() returned unexpected error: %v", err)
	}
	for commander.turn.Step() != StepPrecombatMain {
		commander.PassPriority()
	}
	commander.objects.CountCommandZoneCast(commander.objects.CommandZone(0)[0])
	mana(commander, 0, 2)
	add("a_commander_cast_once", commander)

	// Rout, cast as a resolution lets player 0 cast it free, with no mana to pay the {2} more of casting it as though it had flash (608.2d, 601.2b).
	unpayable := mustCorpusGame(t, DefaultChooser{}, 2)
	PutInHand(unpayable, 0, "Rout")
	add("an_optional_cost_they_cant_pay", unpayable)

	// Colossal Rattlewurm in player 1's hand on player 0's turn: it has flash there, as its would-be controller controls a Desert, which player 0 doesn't (601.3d).
	flashing := mustCorpusGame(t, DefaultChooser{}, 2)
	PutOntoBattlefield(flashing, 1, "Desert")
	PutInHand(flashing, 1, "Colossal Rattlewurm")
	mana(flashing, 1, 4)
	flashing.PassPriority()
	add("flash_under_a_condition_on_its_controller", flashing)

	// Nyxborn Rollicker after a spell was cast this turn: Rule of Law prohibits it either way, and Lavinia only for its bestow cost, which makes it a noncreature spell
	// of mana value greater than the lands player 0 controls (601.3, 702.103b).
	bestowing := mustCorpusGame(t, DefaultChooser{}, 2)
	mana(bestowing, 0, 1)
	mustCastBefore(t, bestowing, 0, PutInHand(bestowing, 0, "Grizzly Bears")[0], CastChoices{})
	for len(bestowing.objects.Stack()) > 0 {
		bestowing.PassPriority()
	}
	PutOntoBattlefield(bestowing, 1, "Rule of Law")
	PutOntoBattlefield(bestowing, 1, "Lavinia, Azorius Renegade")
	PutInHand(bestowing, 0, "Nyxborn Rollicker")
	mana(bestowing, 0, 1)
	add("a_bestow_prohibited_by_more_rules", bestowing)

	// After combat damage, with Berserk in hand, which can't be cast then; then player 0's next turn, Timeline Culler in exile, which warp lets them cast after the turn it was warped (702.185b),
	// and Bonecrusher Giant gone on an adventure, which they may cast from exile, but not as the Adventure (716.3d).
	later := mustCorpusGame(t, DefaultChooser{}, 2)
	mana(later, 0, 2)
	culler := PutInHand(later, 0, "Timeline Culler")[0]
	if err := later.CastSpell(0, culler, CastChoices{Way: CastWay{AlternativeCost: model.AlternativeCostKindWarp}}); err != nil {
		t.Fatalf("CastSpell(Timeline Culler) returned unexpected error: %v", err)
	}
	mustPassUntil(t, later, 1, StepPostcombatMain)
	giant := PutInHand(later, 0, "Bonecrusher Giant")[0]
	mana(later, 0, 1)
	if err := later.CastSpell(0, giant, CastChoices{Way: CastWay{Form: model.FormAdventure}, Targets: [][]Target{{{Player: 1}}}}); err != nil {
		t.Fatalf("CastSpell(Stomp) returned unexpected error: %v", err)
	}
	for len(later.objects.Stack()) > 0 {
		later.PassPriority()
	}
	PutInHand(later, 0, "Berserk")
	mana(later, 0, 1)
	add("after_combat_damage", later.Clone())
	mustPassUntil(t, later, 3, StepPrecombatMain)
	mana(later, 0, 2)
	add("a_later_turn_cards_in_exile_to_cast", later)

	return states
}
