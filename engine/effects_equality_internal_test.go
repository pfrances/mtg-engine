package engine

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/replacement"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// TestEffectsDoAsTheGameDid checks that the effects do what the code of the game they replace does, on each state of the corpus (#277).
// It goes with the old code.
func TestEffectsDoAsTheGameDid(t *testing.T) {
	t.Parallel()

	was := effectsCode{
		create:         (*Game).create,
		designate:      (*Game).designate,
		endAt:          (*Game).endAt,
		chooseShielded: (*Game).chooseShielded,
		reduceShield:   (*Game).reduceShield,
		reads:          oldEffectReads,
	}
	is := effectsCode{
		create: func(g *Game, source ObjectID, you PlayerID, until model.Duration, c model.Continuous) {
			g.continuousEffects.create((*effectsPort)(g), source, you, until, c)
		},
		designate: func(g *Game, d designation) { g.continuousEffects.designate(d) },
		endAt:     func(g *Game, m moment) { g.continuousEffects.endAt((*effectsPort)(g), m) },
		chooseShielded: func(g *Game, events []replacement.Process[model.ProposedDamage]) {
			g.continuousEffects.chooseShielded((*effectsPort)(g), events)
		},
		reduceShield: func(g *Game, id cardtext.EffectID, n int) {
			g.continuousEffects.reduceShield((*effectsPort)(g), id, n)
		},
		reads: newEffectReads,
	}
	// The calls make their own effects, so they run on the states built by hand and one in eight of those played.
	states := mustCorpus(t)
	built := slices.IndexFunc(states, func(s state) bool { return strings.HasSuffix(s.name, " set up") })
	for i, s := range states {
		if i < built && i%8 != 0 {
			continue
		}
		t.Run(s.name, func(t *testing.T) {
			t.Parallel()

			if diff := mustCompare(t, s, was.run, is.run); diff != "" {
				t.Errorf("%s: the old and the new code of the effects differ (-old +new):\n%s", s.name, diff)
			}
		})
	}
}

// effectsCode is the code of one side: the old methods of the game, or those of its effects.
type effectsCode struct {
	create         func(g *Game, source ObjectID, you PlayerID, until model.Duration, c model.Continuous)
	designate      func(g *Game, d designation)
	endAt          func(g *Game, m moment)
	chooseShielded func(g *Game, events []replacement.Process[model.ProposedDamage])
	reduceShield   func(g *Game, id cardtext.EffectID, n int)
	reads          func(g *Game) []string
}

// run has the code do what the effects do on the game, and returns what it comes to: each on a clone of its own but the creations, whose game is played on
// ([mustCompare]), as playing a game on is most of the cost.
func (code effectsCode) run(g *Game) any {
	var came []any
	for _, on := range []func(code effectsCode, g *Game) any{endEffects, endEffectsFromCleanup, endNoEffects, shieldEffects, readEffects} {
		clone := g.Clone()
		came = append(came, on(code, clone), string(clone.fingerprint(nil)))
	}
	return append(came, createEffects(code, g))
}

// effectFixture is what the effects of the calls are about: two creatures of player 0, one of player 1, and an ID no object has.
type effectFixture struct {
	mine, other, theirs, none ObjectID
}

func mustEffectFixture(g *Game) effectFixture {
	return effectFixture{
		mine:   PutOntoBattlefield(g, 0, "Grizzly Bears"),
		other:  PutOntoBattlefield(g, 0, "Hill Giant"),
		theirs: PutOntoBattlefield(g, 1, "Grizzly Bears"),
		none:   100000,
	}
}

// creation is a resolution's effect to create, of the spell of player you.
type creation struct {
	source ObjectID
	you    PlayerID
	until  model.Duration
	c      model.Continuous
}

// effectCreations are effects that take each way through their creation, the ones of which nothing is left among them.
func effectCreations(f effectFixture) []creation {
	pumps := []model.Mod{model.ModifyPT{PT: model.PT{Power: 1, Toughness: 1}}}
	creatures := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}
	some := func(ids ...ObjectID) model.TheseObjects { return ids }
	rule := func(scope model.Scope, m model.RulesMod) model.Continuous {
		return model.Continuous{Rules: []model.ScopedRulesMod{{Scope: scope, Mod: m}}}
	}
	alive := model.ForAsLongAs(func(v model.View) bool { return len(v.Permanents(creatures)) > 0 })
	exile := exiledInstead()
	return []creation{
		{source: f.mine, until: model.UntilEndOfTurn, c: model.Continuous{Objects: some(f.mine, f.none, f.theirs), Mods: pumps}},
		{source: f.mine, until: model.UntilYourNextTurn, c: model.Continuous{Objects: model.Matching{Filter: creatures}, Mods: pumps}},
		{source: f.mine, you: 1, until: model.UntilEndOfYourNextTurn, c: model.Continuous{Objects: model.Matching{Filter: model.ObjectFilter{This: true}}, Mods: pumps}},
		{source: f.mine, until: model.UntilEndOfGame, c: model.Continuous{Objects: model.Matching{Zones: model.NewZoneSet(model.ZoneGraveyard, model.ZoneHand)}, Mods: pumps}},
		{source: f.mine, you: 1, until: alive, c: model.Continuous{Objects: some(f.other), Mods: []model.Mod{model.GainControl{}}}},
		{source: f.mine, you: 1, until: model.UntilEndOfTurn, c: model.Continuous{Objects: model.Matching{Filter: model.ObjectFilter{Controller: model.You()}}, Mods: pumps}},
		{source: f.mine, until: model.UntilEndOfGame, c: model.Continuous{Objects: some(f.none), Mods: pumps}},
		{source: f.mine, until: model.UntilEndOfTurn, c: model.Continuous{Objects: some(f.none), Mods: pumps, Rules: rule(nil, model.CantBlock{}).Rules}},
		{source: f.mine, until: model.UntilEndOfTurn, c: rule(some(f.none), model.CantBeBlocked{})},
		{source: f.mine, until: model.UntilEndOfTurn, c: rule(some(f.none, f.theirs), model.CantBeBlocked{})},
		{source: f.mine, until: model.UntilEndOfGame, c: rule(model.Matching{Filter: creatures}, model.CantBlock{})},
		{source: f.mine, until: model.UntilEndOfTurn, c: rule(nil, model.CastPermission{From: model.ZoneGraveyard})}, // no spells: left out
		{source: f.mine, until: model.UntilEndOfGame, c: model.Continuous{Replacements: []model.ScopedReplacement{{Affected: some(f.none), Effect: exile}}}},
		{source: f.mine, until: model.UntilEndOfGame, c: model.Continuous{Replacements: []model.ScopedReplacement{{Affected: some(f.mine, f.theirs), Effect: exile}}}},
		{source: f.mine, until: model.UntilEndOfTurn, c: model.PreventTheNext("shield", 3, model.RecipientPlayer(0))},
		{source: f.mine, you: 1, until: model.UntilEndOfTurn, c: model.PreventTheNext("shield", 3, model.RecipientPlayer(1))},
		{source: f.mine, until: model.UntilEndOfTurn, c: model.PreventTheNext("shield", 2, model.RecipientObject(f.theirs))},
		{source: f.mine, until: model.UntilEndOfTurn, c: model.PreventTheNext("shield", 4, model.RecipientObject(f.mine))},
		{source: f.mine, until: model.UntilEndOfTurn, c: model.PreventTheNext("shield", 1, model.RecipientObject(f.other))},
		{source: f.mine, until: model.Next(model.UntilEndOfGame), c: rule(some(f.mine, f.other), model.DoesntUntap{})},
		{source: f.mine, until: model.Next(model.UntilEndOfGame), c: rule(some(f.theirs), model.DoesntUntap{})},
		{source: f.mine, until: model.UntilEndOfGame, c: rule(some(f.mine, f.other), model.DoesntUntap{})},
	}
}

// exiledInstead is a replacement effect about the objects and players a resolution names.
func exiledInstead() model.ReplacementEffect {
	return model.Replacement[model.ProposedMove]{
		Text:    "Exile it instead.",
		Applies: func(_ model.View, m model.ProposedMove) bool { return m.To == zoneGraveyard },
		Modify: func(_ model.Replacing, m model.ProposedMove) model.ProposedMove {
			m.To = zoneExile
			return m
		},
	}
}

// createAll creates the effects with the code, and returns the slices it was given once it has changed them: they aren't the effects' to keep.
func createAll(code effectsCode, g *Game, creations []creation) {
	for _, n := range creations {
		code.create(g, n.source, n.you, n.until, n.c)
		for _, r := range n.c.Rules {
			if these, ok := r.Scope.(model.TheseObjects); ok {
				these[0] = 0
			}
		}
		for _, r := range n.c.Replacements {
			clear(r.Affected)
			clear(r.Players)
		}
	}
}

// createEffects creates effects, and returns why those that are mistakes in their cards are refused.
func createEffects(code effectsCode, g *Game) any {
	f := mustEffectFixture(g)
	createAll(code, g, effectCreations(f))
	own := model.ExileInsteadOfGraveyard().Effect.Replacements[0] // which watches its own events
	pumps := []model.Mod{model.ModifyPT{PT: model.PT{Power: 1}}}
	shield := model.PreventTheNext("shield", 1, model.RecipientPlayer(0))
	negative := model.PreventTheNext("shield", -1, model.RecipientPlayer(0))
	shieldAndRule := shield
	shieldAndRule.Rules = []model.ScopedRulesMod{{Mod: model.CantBlock{}}}
	var refused []string
	for _, c := range []struct {
		until model.Duration
		c     model.Continuous
	}{
		{until: model.Next(model.UntilEndOfGame), c: model.Continuous{Objects: model.TheseObjects{f.mine}, Mods: pumps}},
		{c: model.Continuous{Mods: pumps}},
		{c: model.Continuous{Objects: model.TheseObjects{f.mine}, Mods: []model.Mod{model.SetPT{PT: model.Dynamic(func(model.View, model.Object) model.PT { return model.PT{} })}}}},
		{c: model.Continuous{Rules: []model.ScopedRulesMod{{Scope: model.TheseObjects{f.mine}, Mod: model.DamageCantBePrevented{}}}}},
		{c: model.Continuous{Replacements: []model.ScopedReplacement{{}}}},
		{c: model.Continuous{Replacements: []model.ScopedReplacement{own}}},
		{c: negative},
		{c: shieldAndRule},
	} {
		refused = append(refused, refusal(func() { code.create(g, f.mine, 0, c.until, c.c) }))
	}
	return refused
}

// refusal returns what the call panics with, empty if it doesn't.
func refusal(call func()) (why string) {
	defer func() {
		if r := recover(); r != nil {
			why = fmt.Sprint(r)
		}
	}()
	call()
	return ""
}

// designateAll gives goaded designations with the code, one of them twice, lasting until the next turn of who goads.
func designateAll(code effectsCode, g *Game, f effectFixture) {
	for _, d := range []struct {
		holder ObjectID
		by     PlayerID
	}{{f.mine, 1}, {f.mine, 1}, {f.mine, 0}, {f.theirs, 1}, {f.other, 1}} {
		code.designate(g, designation{kind: designationGoaded, holder: d.holder, by: d.by, until: durationOf(d.by, g.turn.Number(), model.UntilYourNextTurn)})
	}
}

// cameTo returns what an ending has left: the effects and designations, and what each object is as the layers then have it.
func cameTo(g *Game, after string) string {
	var left []any
	for _, e := range g.effects {
		left = append(left, e.ID, e.Timestamp, e.shield, len(e.rules), e.until.next)
		for _, r := range e.rules {
			left = append(left, r.Scope)
		}
	}
	for _, d := range g.designations {
		left = append(left, d.holder, d.by)
	}
	for id := range ObjectID(len(g.objects.byID)) {
		if o, ok := g.Object(id); ok {
			controller, _ := g.Controller(id)
			left = append(left, o.ID, o.Power, controller)
		}
	}
	return fmt.Sprint(after, left, g.effectsMade, g.settling.unsettled)
}

// mustEndingGame creates effects, with the old code on both sides, and gives designations with the code, for the ending calls to end.
func mustEndingGame(code effectsCode, g *Game) effectFixture {
	old := effectsCode{create: (*Game).create}
	f := mustEffectFixture(g)
	createAll(old, g, effectCreations(f))
	designateAll(code, g, f)
	return f
}

// endEffects ends effects at each moment: an occurrence using some of them, a batch closing once objects are gone and a condition no longer holds,
// a player leaving, turns beginning or not, and cleanup steps.
func endEffects(code effectsCode, g *Game) any {
	f := mustEndingGame(code, g)
	after := []string{cameTo(g, "designated")}
	end := func(what string, m moment) {
		code.endAt(g, m)
		after = append(after, cameTo(g, what))
	}
	for _, id := range nextOccurrences(g) {
		end("used for one object", usedUpFor(id, []ObjectID{f.mine, f.none}))
	}
	for _, id := range nextOccurrences(g) {
		end("used for all", usedUp(id))
	}
	end("a batch closing on nothing", batchCloses())
	g.batch.begin() // so that what leaves is ended by this call alone
	for _, id := range g.objects.battlefield {
		if g.isCreature(id) && id != f.other {
			g.move(zoneMove{id: id, enters: layers.ObjectState{Zone: zoneGraveyard}})
		}
	}
	end("a batch closing once creatures are gone", batchCloses())
	g.move(zoneMove{id: f.other, enters: layers.ObjectState{Zone: zoneGraveyard}})
	end("a batch closing once no creature is left", batchCloses())
	g.batch.end((*batchPort)(g))
	end("player 1 leaving", leftGame(1))
	end("the turn of player 1 not beginning", turnWouldHaveBegun(1))
	end("the turn of player 0 beginning", turnBegins(0))
	end("a cleanup step", cleanupOf(0, g.turn.Number()+1))
	return after
}

// endEffectsFromCleanup ends them from the cleanup step on, while all their objects are there, and ends none that no longer is.
func endEffectsFromCleanup(code effectsCode, g *Game) any {
	f := mustEndingGame(code, g)
	last := g.effects[len(g.effects)-1].ID // which is for no next occurrence
	var after []string
	for _, m := range []moment{
		cleanupOf(0, g.turn.Number()),
		cleanupOf(1, g.turn.Number()+1),
		turnBegins(1),
		turnWouldHaveBegun(0),
		leftGame(0),
		usedUpFor(last, []ObjectID{f.mine}),
		usedUp(last),
		usedUpFor(cardtext.EffectID(g.effectsMade+1), []ObjectID{}),
	} {
		code.endAt(g, m)
		after = append(after, cameTo(g, fmt.Sprint(m)))
	}
	return after
}

// endNoEffects ends effects in a game that has neither an effect nor a designation, in which nothing is bracketed: the change left to settle stays so.
func endNoEffects(code effectsCode, g *Game) any {
	g.effects, g.designations = nil, nil
	g.settling.layersChanged((*settlingPort)(g))
	code.endAt(g, batchCloses())
	return cameTo(g, "nothing to end")
}

// nextOccurrences returns the ids of the effects for their next occurrence only that are rules.
func nextOccurrences(g *Game) []cardtext.EffectID {
	var ids []cardtext.EffectID
	for _, e := range g.effects {
		if e.until.next && len(e.rules) > 0 {
			ids = append(ids, e.ID)
		}
	}
	return ids
}

// shieldEffects has the players choose what their shields prevent of damage from several sources, deals it, then uses the shields up:
// damage from two sources, more than a shield covers or as much, and from one source alone.
func shieldEffects(code effectsCode, g *Game) any {
	f := mustEffectFixture(g)
	old := effectsCode{create: (*Game).create}
	createAll(old, g, effectCreations(f))
	var events []replacement.Process[model.ProposedDamage]
	for _, source := range []ObjectID{f.mine, f.other} {
		for _, d := range []model.ProposedDamage{
			{Source: source, To: model.RecipientPlayer(1), Amount: 2},
			{Source: source, To: model.RecipientPlayer(0), Amount: 2},
			{Source: source, To: model.RecipientObject(f.theirs), Amount: 2},
			{Source: source, To: model.RecipientObject(f.mine), Amount: 2},
		} {
			events = append(events, g.damage.replacingDamage((*damagePort)(g), d, false))
		}
	}
	alone := model.ProposedDamage{Source: f.theirs, To: model.RecipientObject(f.other), Amount: 5}
	events = append(events, g.damage.replacingDamage((*damagePort)(g), alone, false))
	code.chooseShielded(g, events)
	g.batch.begin()
	replacement.ReplaceAll((*replacementPort)(g), events)
	var came []any
	for _, e := range events {
		came = append(came, e.Event.Amount)
	}
	after := []string{fmt.Sprint(came), cameTo(g, "shields used")}
	for _, n := range []int{1, 100} {
		for _, e := range slices.Clone(g.effects) {
			if e.shield > 0 {
				code.reduceShield(g, e.ID, min(n, g.shieldLeft(e.ID)))
				after = append(after, cameTo(g, "a shield reduced"))
			}
		}
	}
	g.batch.end((*batchPort)(g))
	return after
}

// readEffects reads what the effects say, with rules about players in force, from permanents and resolutions.
func readEffects(code effectsCode, g *Game) any {
	f := mustEffectFixture(g)
	old := effectsCode{create: (*Game).create, designate: (*Game).designate}
	createAll(old, g, effectCreations(f))
	designateAll(old, g, f)
	for _, name := range []string{"Jin-Gitaxias, Core Augur", "Leyline of Sanctity", "Chromatic Orrery"} {
		PutOntoBattlefield(g, 0, name) // older than the rules below, which the walk has first
	}
	for _, m := range []model.RulesMod{
		model.SetMaximumHandSize{Players: model.You(), N: 3},
		model.ModifyMaximumHandSize{Players: model.AnOpponent(), By: -9},
		model.PlayerKeywords{Players: model.AnOpponent(), Keywords: model.NewKeywordSet(model.KeywordShroud)},
		model.SpendMana{Players: model.You(), AsThough: model.SpendAsThoughAnyColor},
	} {
		g.create(f.theirs, 1, model.UntilEndOfTurn, model.Continuous{Rules: []model.ScopedRulesMod{{Mod: m}}})
	}
	g.create(f.theirs, 1, model.UntilEndOfTurn, model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.ModifyMaximumHandSize{Players: model.You(), By: -2}}}})
	g.batch.begin() // so that a goaded creature that leaves keeps its designation as it is read
	defer g.batch.end((*batchPort)(g))
	g.move(zoneMove{id: f.theirs, enters: layers.ObjectState{Zone: zoneGraveyard}})
	return code.reads(g)
}

// scopesRead are the scopes whose objects are read as an effect would determine them.
func scopesRead() []model.Scope {
	return []model.Scope{
		nil,
		model.TheseObjects{0, 1, 2, 3, 100000},
		model.Matching{},
		model.Matching{Filter: model.ObjectFilter{This: true}},
		model.Matching{Filter: model.ObjectFilter{Controller: model.AnOpponent()}},
		model.Matching{Zones: model.NewZoneSet(model.ZoneGraveyard, model.ZoneStack)},
	}
}

func ruleEffectRead(e rules.Effect) string {
	return fmt.Sprint(e.Ref, e.You, e.Stamp, len(e.Mods))
}

func replacementRead(r replacement.Scoped) string {
	return fmt.Sprintf("%v %v %d %d %d %T", r.Affected, r.Players, r.InForce.Source, r.InForce.You, r.InForce.From, r.InForce.Effect)
}

func oldEffectReads(g *Game) []string {
	var read []string
	for p := range g.players.Count() {
		read = append(read, fmt.Sprint(g.maximumHandSize(p), g.playerKeywords(p), g.spendingNow(p)))
	}
	for _, e := range g.rulesEffectsInto(nil) {
		if e.Ref.Origin == rules.OriginEffect {
			read = append(read, ruleEffectRead(e))
		}
	}
	g.batch.before = nil // an open batch has kept the battlefield as it was before the effects made here
	for _, r := range g.beforeEvent().Resolutions {
		read = append(read, replacementRead(r))
	}
	in := (*layerInput)(g)
	for i := range in.EffectCount() {
		e := in.Effect(i)
		read = append(read, fmt.Sprint(e.ID, e.Source, e.You, e.Timestamp, e.Objects))
	}
	for id := range ObjectID(len(g.objects.byID) + 1) {
		read = append(read, fmt.Sprint(id, g.IsGoaded(id)))
		for _, s := range scopesRead() {
			read = append(read, fmt.Sprint(g.affectedAtStart(id, 0, s)))
		}
	}
	for id := range cardtext.EffectID(g.effectsMade + 2) {
		k, ok := g.effectIndex(id)
		read = append(read, fmt.Sprint(k, ok, g.shieldLeft(id)))
	}
	table := g.layers.BattlefieldLayers(in)
	for _, e := range effectsRead(g) {
		read = append(read, fmt.Sprint(g.noneLeft(&e), g.holds(&e, table)))
	}
	return read
}

func newEffectReads(g *Game) []string {
	ce, port := &g.continuousEffects, (*effectsPort)(g)
	var read []string
	for p := range g.players.Count() {
		read = append(read, fmt.Sprint(ce.maximumHandSize(port, p), ce.playerKeywords(port, p), ce.spendingNow(port, p)))
	}
	for _, e := range ce.appendRulesEffects(nil) {
		read = append(read, ruleEffectRead(e))
	}
	g.batch.before = nil
	g.beforeEvent() // as the old side reads it, which an open batch keeps
	for _, r := range ce.appendReplacements(nil) {
		read = append(read, replacementRead(r))
	}
	for i := range ce.count() {
		e := ce.layered(i)
		read = append(read, fmt.Sprint(e.ID, e.Source, e.You, e.Timestamp, e.Objects))
	}
	for id := range ObjectID(len(g.objects.byID) + 1) {
		read = append(read, fmt.Sprint(id, ce.isGoaded(port, id)))
		for _, scope := range scopesRead() {
			read = append(read, fmt.Sprint(ce.affectedAtStart(port, id, 0, scope)))
		}
	}
	for id := range cardtext.EffectID(ce.effectsMade + 2) {
		k, ok := ce.effectIndex(id)
		read = append(read, fmt.Sprint(k, ok, ce.shieldLeft(id)))
	}
	table := g.layers.BattlefieldLayers((*layerInput)(g))
	for _, e := range effectsRead(g) {
		read = append(read, fmt.Sprint(ce.noneLeft(port, &e), ce.holds(port, &e, table)))
	}
	return read
}

// effectsRead returns the stored effects, and some of which nothing, or one part alone, is left.
func effectsRead(g *Game) []effect {
	gone := model.TheseObjects{100000}
	ofPlayer1 := func(v model.View) bool { return v.You() == 1 }
	return append(slices.Clone(g.effects),
		effect{},
		effect{rules: []model.ScopedRulesMod{{Scope: gone}}},
		effect{rules: []model.ScopedRulesMod{{Scope: gone}, {}}},
		effect{replacements: []model.ScopedReplacement{{Affected: gone}}},
		effect{replacements: []model.ScopedReplacement{{Affected: gone}, {}}},
		effect{until: duration{asLongAs: ofPlayer1}},
		effect{You: 1, until: duration{asLongAs: ofPlayer1}},
	)
}
