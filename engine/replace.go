package engine

import (
	"slices"

	"mtg-engine/engine/internal/rules"

	"mtg-engine/engine/internal/choosing"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// replacementOf is a replacement effect in force (614.1) that watches for the events of type E, with whom its functions read the game as: its source, and its controller, its "you" (109.5).
// It holds no view, which would point to the game it was made in rather than to a clone of it.
type replacementOf[E model.Proposed] struct {
	r      model.Replacement[E]
	source ObjectID
	you    PlayerID
	// from is the resolution's effect it comes from, which may end while the events of a batch are replaced (615.3); 0 for a static ability's.
	from cardtext.EffectID
}

// inForce is a replacement effect in force (614.1) of whatever type of event, with its source and its "you" as [replacementOf] has them: [appendOf] takes those of one type.
type inForce struct {
	effect model.ReplacementEffect
	source ObjectID
	you    PlayerID
	from   cardtext.EffectID // as [replacementOf] has it
}

// resolutionReplacement is a resolution's replacement effect in force (611.2, 614.1), with the objects and players whose events it watches ([model.ScopedReplacement]).
type resolutionReplacement struct {
	affected model.TheseObjects
	players  []PlayerID
	r        inForce
}

// watches reports whether the effect watches for the events of the affected object, or of the affected player for 0: one that names neither watches every object and player.
func (x *resolutionReplacement) watches(affected ObjectID, p PlayerID) bool {
	switch {
	case x.affected == nil && x.players == nil:
		return true
	case affected != 0:
		return slices.Contains(x.affected, affected)
	}
	return slices.Contains(x.players, p)
}

// appendOf appends to rs the replacement effects among those in force that watch for the events of type E, in their order: the one way the replacement effects
// of an event are told from the others, which needs no list of the types of events.
func appendOf[E model.Proposed](rs []replacementOf[E], in []inForce) []replacementOf[E] {
	for i := range in {
		rs = appendIfOf(rs, &in[i])
	}
	return rs
}

// appendIfOf appends to rs the replacement effect in force if it watches for the events of type E.
func appendIfOf[E model.Proposed](rs []replacementOf[E], x *inForce) []replacementOf[E] {
	if r, ok := x.effect.(model.Replacement[E]); ok {
		rs = append(rs, replacementOf[E]{r: r, source: x.source, you: x.you, from: x.from})
	}
	return rs
}

// permissionReplacements returns the replacement effects that come with the permission a spell is cast through, which apply to the spell for as long as it is that object:
// Kess's "If a spell cast this way would be put into a graveyard, exile it instead" (614.1a), however it leaves the stack, countered too (701.6a).
// Its source is what has the permission, not the spell, so it doesn't watch its source ([model.Replacement].This): it comes with the spell, as the object's own do.
func (g *Game) permissionReplacements(perm *rules.Rule[model.CastPermission]) []replacementOf[model.ProposedMove] {
	if !perm.Mod.ExileInstead {
		return nil
	}
	exile := model.Replacement[model.ProposedMove]{
		Text:    "If a spell cast this way would be put into a graveyard, exile it instead.",
		Applies: func(_ model.View, m model.ProposedMove) bool { return m.To == zoneGraveyard },
		Modify: func(_ model.Replacing, m model.ProposedMove) model.ProposedMove {
			m.To = zoneExile
			return m
		},
	}
	return []replacementOf[model.ProposedMove]{{r: exile, source: perm.View.Source(), you: perm.View.You()}}
}

// replacements returns the replacement effects that may apply to the move, in the order [DefaultChooser] would apply them, if it chooses (616.1e):
// the object's own, which its own abilities generate (113.6b, 113.6h), while it has them (613.1f); those that came with it, as a spell from its permission;
// a commander's that the rules give its owner (903.9b); then those of the static abilities of the permanents on the battlefield that have them (604.2), in the order the permanents entered;
// last those of the effects a resolution created (611.2) that are about the object or about every object, in the order of the effects.
//
// A permanent entering is read as it would exist on the battlefield (614.12), in the state it enters in, with the continuous effects that would then apply:
// under Humility, Chameleon has no "enter as a copy" to apply. Its static abilities' replacement effects that watch other objects don't apply to its own entering.
// A permanent's own are those of before the event, whoever granted them. Another object's are looked for only if its face has some ([cardtext.Face].WatchesItself):
// [model.OracleCard.Check] rejects a static ability's grant of one, and a resolution's grants reach permanents.
// TODO(#154): a resolution's grant of one to an object off the battlefield, through a [model.Matching] with zones, which no card makes.
// With the replacements applied so far (614.12): once it enters as a copy, its own are the copy's ([Game.replacingMove]).
// TODO(#216): with the effect that a resolution putting it onto the battlefield says it is (611.2e, [resolution.PutOntoBattlefieldThatIs]), which is created once it has entered.
// TODO(#279, 614.15): a resolving spell's or ability's self-replacement effects would come with the move it makes, as the spell's come with it.
// A token created enters through the same move, from no zone (614.16); a replacement that watches for the creation of tokens as such isn't one yet.
func (g *Game) replacements(m zoneMove) []replacementOf[model.ProposedMove] {
	id := m.id
	before := g.beforeEvent()
	var rs []replacementOf[model.ProposedMove]
	st := g.objects.byID[id].ObjectState
	if m.enters.Zone == zoneBattlefield {
		st = m.enters // 614.12: the permanent as it would exist on the battlefield
	}
	if g.objects.byID[id].Zone == zoneBattlefield && slices.Contains(before.battlefield, id) {
		rs = appendOwnOf(rs, before, id)
	} else if g.layers.Copiable((*layerInput)(g), id, st.Form).WatchesItself {
		c := g.characteristicsIn(id, st)
		rs = appendOwn(rs, &c, st.Zone, id, st.Controller)
	}
	rs = append(rs, g.objects.byID[id].replacements...)
	if g.objects.isCommander(id) {
		rs = append(rs, replacementOf[model.ProposedMove]{r: commandZoneInstead(), source: id, you: g.objects.owner(id)}) // 903.9b
	}
	return appendInForceOf(rs, before, id, 0)
}

// replacementsOf returns the replacement effects that may apply to an event of type E other than a zone change, in the order [DefaultChooser] would apply them, if it chooses (616.1e):
// those that watch for the affected object's own events, then those of the static abilities in force, then those of the effects a resolution created about the affected object
// or player ([model.Proposed]), or about every one. They are those of the battlefield before the event (614.4), as [Game.replacements] has them.
//
// A permanent that has entered in the same event, as the counters it enters with are put on it (614.1c, 122.6), is read as it exists on the battlefield (614.12):
// its own replacements that watch for its own events apply ("If one or more +1/+1 counters would be put on Mowu"), not its general ones ("on a creature you control"),
// nor those of the permanents entering with it, which didn't exist before the event.
func replacementsOf[E model.Proposed](g *Game, e E) []replacementOf[E] {
	affected, player := e.Affected()
	before := g.beforeEvent()
	var rs []replacementOf[E]
	switch {
	case affected == 0:
	case slices.Contains(before.battlefield, affected):
		rs = appendOwnOf(rs, before, affected)
	case g.objects.byID[affected].Zone == zoneBattlefield && g.layers.Copiable((*layerInput)(g), affected, g.objects.byID[affected].Form).WatchesItself:
		c := g.characteristics(affected)
		rs = appendOwn(rs, &c, zoneBattlefield, affected, g.controller(affected))
	}
	return appendInForceOf(rs, before, affected, player)
}

// replacingMove starts the replacement of the zone change, proposed as the event, by the effects that may apply to it ([Game.replacements]).
// If one of them may have the object enter as a copy (616.1c), the process collects the object's own effects again once one has, from the copy as it would exist on the battlefield
// (614.12, 707.5); no other move pays for it.
func (g *Game) replacingMove(m zoneMove, e model.ProposedMove) replacementProcess[model.ProposedMove] {
	r := newReplacementProcess(e, g.replacements(m))
	if !slices.ContainsFunc(r.rs, func(x replacementOf[model.ProposedMove]) bool { return x.r.Kind == model.ReplacementKindCopy }) {
		return r
	}
	enters := m.enters
	r.recollect = func(now model.ProposedMove) ([]replacementOf[model.ProposedMove], bool) {
		if now.AsCopy == nil {
			return nil, false
		}
		st := enters
		st.Controller, st.CopiedFace = now.Controller, g.copiedFace(now.AsCopy)
		c := g.characteristicsIn(now.Object, st)
		return appendOwn[model.ProposedMove](nil, &c, zoneBattlefield, now.Object, now.Controller), true
	}
	return r
}

// appendOwnOf appends to rs the replacement effects of type E of the permanent that watch for its own events ([model.Replacement].This), as it had them before the event.
func appendOwnOf[E model.Proposed](rs []replacementOf[E], before *beforeEvent, id ObjectID) []replacementOf[E] {
	for i := range before.own {
		if before.own[i].source == id {
			rs = appendIfOf(rs, &before.own[i])
		}
	}
	return rs
}

// appendInForceOf appends to rs the replacement effects of type E of the static abilities in force before the event that watch any object, then those of the effects
// a resolution created that watch the affected object, or the affected player for an object 0 ([resolutionReplacement.watches]).
func appendInForceOf[E model.Proposed](rs []replacementOf[E], before *beforeEvent, affected ObjectID, p PlayerID) []replacementOf[E] {
	rs = appendOf(rs, before.statics)
	for i := range before.resolutions {
		if x := &before.resolutions[i]; x.watches(affected, p) {
			rs = appendIfOf(rs, &x.r)
		}
	}
	return rs
}

// beforeEvent is the battlefield as the replacement effects of a batch of events read it: as it was before the event (614.4), for each of its zone changes, counters put and damage dealt,
// as they happen at once (608.2f, 603.10a). A permanent another move of the batch has already taken out still applies its static abilities' replacements,
// and one that has lost its abilities through another's static ability hasn't got them back.
type beforeEvent struct {
	statics []inForce // those of the static abilities in force (604.2) that watch any object, in the order the permanents that have them entered
	own     []inForce // those that watch for their own permanent's events only ([model.Replacement].This), of the permanents that had them (613.1f)
	// resolutions are those of the effects a resolution created (611.2), in the order of the effects, which come after the static abilities'. They are the only group that
	// is filtered by the affected object or player. While one is in force, which lasts for its duration (a turn for Scorching Dragonfire's), each batch of zone changes makes one more allocation, for their slice.
	resolutions []resolutionReplacement
	// battlefield are the permanents that were on the battlefield: what entering permanents may copy, not one entering with them (614.12a).
	battlefield []ObjectID
}

// beforeEvent returns the battlefield as it was before the event the batch of events being recorded is: what the first event of the batch that has replacement effects
// to apply read, before a zone change took its object out of its zone. It reads the battlefield as it is for an event outside a batch.
func (g *Game) beforeEvent() *beforeEvent {
	if b := g.batch.readBefore(); b != nil {
		return b
	}
	b := &beforeEvent{battlefield: slices.Clone(g.objects.battlefield)}
	for s := range g.staticsInForce() {
		for _, r := range s.s.Replacements {
			x := inForce{effect: r, source: s.holder, you: g.controller(s.holder)}
			if r.WatchesItself() {
				b.own = append(b.own, x)
			} else {
				b.statics = append(b.statics, x)
			}
		}
	}
	for i := range g.effects {
		e := &g.effects[i]
		for _, r := range e.replacements {
			b.resolutions = append(b.resolutions, resolutionReplacement{affected: r.Affected, players: r.Players, r: inForce{effect: r.Effect, source: e.Source, you: e.You, from: e.ID}})
		}
	}
	g.batch.keepBefore(b)
	return b
}

// replace applies the replacement effects to the event that would happen (614.6), and returns it as it now would, in the order of 616.1 ([replacementProcess]).
// [replacementProcess] is the one replacement process, whatever the event: [replaceAll] steps it for the events that happen at once, and so for a lone one.
func replace[E model.Proposed](g *Game, r replacementProcess[E]) E {
	if len(r.rs) == 0 {
		return r.e
	}
	one := [1]replacementProcess[E]{r}
	replaceAll(g, one[:])
	return one[0].e
}

// replaceAll applies the replacement effects to the events that happen at once, each event to its own (614.6): one per object or player an action affects at once,
// as a spell that returns every creature to its owner's hand moves each, or a proliferating puts counters on each. The choices of which effect applies next, and of whether
// an optional one does, that players make for them at the same time are made in APNAP order (616.1, 101.4): the next such choice is always one of the earliest player in that
// order who has one to make, so that a choice that has an earlier player make one gives them the next (101.4d). A player who has choices for several events makes them
// in the order of the events: 101.4c lets the player choose that order, which the engine fixes, as one player's choices for separate events don't depend on each other.
//
// The choices an effect's Modify makes as it applies (614.12a: paying life as a land enters, what a permanent enters as a copy of) are made as it applies, in the order of the events.
// No batch reaches it with those of several players: no caller of [Game.moveAll] puts permanents onto the battlefield, the actions that put those of several players
// move them one at a time in APNAP order ([resolution.putOntoBattlefieldUnderEach]), and no replacement of counters put chooses in Modify.
// TODO(#279, 101.4): a batch that puts permanents of several players onto the battlefield at once, or whose replacements choose in Modify, schedules those choices in APNAP order.
func replaceAll[E model.Proposed](g *Game, rs []replacementProcess[E]) {
	for i := range rs {
		rs[i].next(g)
	}
	for {
		k := -1
		for i := range rs {
			if rs[i].waits && (k < 0 || g.players.APNAPRank(g.turn.Active(), rs[i].chooser) < g.players.APNAPRank(g.turn.Active(), rs[k].chooser)) {
				k = i
			}
		}
		if k < 0 {
			return
		}
		rs[k].choose(g)
		rs[k].next(g)
	}
}

// replacementProcess is the replacement of one event under way, in the order of 616.1: of the effects that apply, a self-replacement effect first (616.1a), then one that changes
// under whose control the object enters (616.1b), one that has it enter as a copy (616.1c), one that has it enter with its back face up (616.1d), then any other (616.1e).
// The affected object's controller, or its owner if it has no controller, or the affected player ([model.Proposed]) chooses among those of the first step that has some (616.1);
// [layers.Layers.Controller] returns the owner of a card that is neither a spell nor a permanent (108.4a). An optional one's controller then chooses whether it applies; one they decline
// leaves the event as it is. Once one is applied, the process repeats with those that apply to the event as it is now (616.1f, 616.2), each one applied once at most (614.5).
//
// It goes on by itself until a player has a choice to make ([replacementProcess.next]), which [replacementProcess.choose] has them make: [replaceAll] interleaves the choices of several events.
type replacementProcess[E model.Proposed] struct {
	e       E // the event as the effects applied so far have modified it
	rs      []replacementOf[E]
	applied []bool // the effects that have had their opportunity to apply (614.5)
	// among are the effects, by index, the chooser chooses one of to apply next; or, if optional, the one optional effect whose controller chooses whether it applies.
	among    []int
	optional bool
	chooser  PlayerID
	waits    bool // a choice is to be made, by the chooser
	// happens reports whether the event still happens as the effects applied so far have made it; nil for an event that always does. Once it doesn't, no effect is left
	// to apply to it: damage all of which is prevented never happens (615.6), and nothing is left for a doubling to double (120.8).
	happens func(e E) bool
	// prevent returns the event as the prevention effect x has modified it (615.1), after, given the event as it was before, with only what the rules let the effect prevent
	// taken off; nil while the rules let a prevention effect prevent what its Modify says. Damage that can't be prevented has [damage.preventsNothing] (615.12).
	// Other damage has [damage.prevented], which prevents no more than what is left of a shield (615.7).
	prevent func(g *Game, x *replacementOf[E], before, after E) E
	// recollect returns the affected object's own effects as it would exist once a copy effect has applied to the event (616.1c), those of the copy (614.12, 707.5),
	// and false if none has made it a copy; nil for an event no copy effect may apply to ([Game.replacingMove]).
	recollect func(e E) ([]replacementOf[E], bool)
}

// newReplacementProcess starts the replacement of the event by the effects that may apply to it.
func newReplacementProcess[E model.Proposed](e E, rs []replacementOf[E]) replacementProcess[E] {
	return replacementProcess[E]{e: e, rs: rs, applied: make([]bool, len(rs))}
}

// next applies the effects that apply without a choice until the event waits for one, which sets waits and the chooser, or none is left to apply.
func (r *replacementProcess[E]) next(g *Game) {
	for !r.optional {
		r.among = r.applicable(g, r.among[:0])
		switch len(r.among) {
		case 0:
			r.waits = false
			return
		case 1:
			r.offer(g, r.among[0])
		default:
			affected, player := r.e.Affected()
			r.chooser = player
			if affected != 0 {
				r.chooser = g.controller(affected)
			}
			r.waits = true
			return
		}
	}
	r.chooser, r.waits = r.rs[r.among[0]].you, true
}

// applicable appends to among, by index, the effects that haven't had their opportunity and apply to the event as it is now, of the first step of 616.1 that has some,
// none once the event no longer happens.
// One whose effect has ended since the batch began, as a shield another event of it has used up (615.3, 615.7), doesn't apply.
func (r *replacementProcess[E]) applicable(g *Game, among []int) []int {
	if r.happens != nil && !r.happens(r.e) {
		return among[:0]
	}
	step := 0
	for i := range r.rs {
		if r.applied[i] || r.ended(g, i) || !r.rs[i].r.Applies(g.view(r.rs[i].source, r.rs[i].you), r.e) {
			continue
		}
		switch s := orderStep(r.rs[i].r.Kind); {
		case len(among) == 0 || s < step:
			among, step = append(among[:0], i), s
		case s == step:
			among = append(among, i)
		}
	}
	return among
}

// choose has the chooser make the choice the event waits for: which effect applies next, or whether the optional one does.
// The effects to choose among are those that apply as the choice is made: another event of the batch may have ended the effect of one since this one began to wait,
// as by using up a shield (615.3, 615.7), which leaves one effect, applied with no choice, or none.
func (r *replacementProcess[E]) choose(g *Game) {
	affected, _ := r.e.Affected()
	if r.optional {
		i := r.among[0]
		r.optional = false
		if !r.ended(g, i) && g.mayApply(affected, r.rs[i].you, r.rs[i].r.May) {
			r.modify(g, i)
		}
		return
	}
	if r.among = r.applicable(g, r.among[:0]); len(r.among) < 2 {
		if len(r.among) == 1 {
			r.offer(g, r.among[0])
		}
		return
	}
	r.offer(g, chooseReplacement(g, r.chooser, affected, r.rs, r.among))
}

// ended reports whether the effect, by index, is of a resolution's effect that has ended since the event's replacement began.
func (r *replacementProcess[E]) ended(g *Game, i int) bool {
	if r.rs[i].from == 0 {
		return false
	}
	_, ok := g.effectIndex(r.rs[i].from)
	return !ok
}

// chooseReplacement has the player who chooses for the event (616.1) choose which of the replacement effects, by index, to apply next, and returns the index chosen.
// Each option is the text of an effect, with its source; the choice is about the affected object, 0 for none.
func chooseReplacement[E model.Proposed](g *Game, chooser PlayerID, affected ObjectID, rs []replacementOf[E], among []int) int {
	options := make([]Option, len(among))
	for k, i := range among {
		options[k] = Option{Kind: OptionKindText, Object: rs[i].source, Number: k, Text: rs[i].r.Text}
	}
	c := Choice{Player: chooser, Object: affected, Purpose: model.Purpose{Action: model.ActionApplyReplacement}, Options: options, Least: 1, Most: 1}
	return among[g.chosen(c)[0]]
}

// offer gives the effect its one opportunity to apply to the event (614.5): it applies, unless it is optional, whose controller is then to choose whether it does.
func (r *replacementProcess[E]) offer(g *Game, i int) {
	r.applied[i] = true
	if r.rs[i].r.May != 0 {
		r.among, r.optional = append(r.among[:0], i), true
		return
	}
	r.modify(g, i)
}

// modify applies the effect to the event (614.6), the choices it has players make being made as it does (614.12a); a prevention effect prevents only what the rules let it (615.12).
// Once a copy effect has made the object a copy, the effects of its own abilities are the copy's (614.12, 707.5): those of what it was that haven't applied no longer do,
// and the copy's "enters with" and "as [this] enters" may now (616.1f, 616.2).
func (r *replacementProcess[E]) modify(g *Game, i int) {
	affected, _ := r.e.Affected()
	before := r.e
	r.e = r.rs[i].r.Modify(&applying{view: g.viewValue(r.rs[i].source, r.rs[i].you), affected: affected}, r.e)
	if r.prevent != nil && r.rs[i].r.Kind == model.ReplacementKindPrevention {
		r.e = r.prevent(g, &r.rs[i], before, r.e)
	}
	if r.rs[i].r.Kind != model.ReplacementKindCopy || r.recollect == nil {
		return
	}
	if own, ok := r.recollect(r.e); ok {
		r.reown(affected, own)
	}
}

// reown has the affected object's own effects ([model.Replacement].This) be those given, none of which has applied yet, in place of those it had.
func (r *replacementProcess[E]) reown(affected ObjectID, own []replacementOf[E]) {
	rs, applied := own, make([]bool, len(own), len(own)+len(r.rs))
	for i := range r.rs {
		if !r.rs[i].r.This || r.rs[i].source != affected {
			rs, applied = append(rs, r.rs[i]), append(applied, r.applied[i])
		}
	}
	r.rs, r.applied = rs, applied
}

// applying is the game as a replacement effect sees it as it modifies an event ([model.Replacing]): a view from its source for its controller, and the choices it has players make,
// about the affected object, 0 for an event that affects a player.
type applying struct {
	view

	affected ObjectID
}

var _ model.Replacing = (*applying)(nil)

func (a *applying) MayPayLife(p PlayerID, n int) bool { return a.g.mayPayLife(p, n, a.affected) }

func (a *applying) MayChoosePermanent(p PlayerID, purpose model.Purpose, f model.ObjectFilter) (chosen ObjectID, ok bool) {
	var among []ObjectID
	chooser := a.g.viewValue(a.source, p)
	for _, id := range a.g.beforeEvent().battlefield { // 614.12a: what is already there, not what enters with it
		if a.g.objects.permanent(id) != nil && chooser.matches(&f, id) {
			among = append(among, id)
		}
	}
	if len(among) == 0 {
		return 0, false
	}
	o, ok := first(a.g.choose(Choice{Player: p, Object: a.affected, Purpose: purpose, Options: choosing.ObjectOptions(among), Most: 1}))
	return o.Object, ok
}

// appendOwn appends to the replacement effects of type E those of the object's abilities that function in the zone (113.6b, 113.6h) and watch for its own events only,
// an object with the characteristics, controlled by you.
func appendOwn[E model.Proposed](rs []replacementOf[E], c *layers.Characteristics, z zone, id ObjectID, you PlayerID) []replacementOf[E] {
	for _, s := range layers.StaticsIn(c, z) {
		for _, r := range s.Replacements {
			if r, ok := r.(model.Replacement[E]); ok && r.This {
				rs = append(rs, replacementOf[E]{r: r, source: id, you: you})
			}
		}
	}
	return rs
}

// mayApply has the controller of the optional replacement effect, you, choose whether to do what may does as it would apply to the event, and reports whether they do.
func (g *Game) mayApply(affected ObjectID, you PlayerID, may model.Action) bool {
	c := Choice{Player: you, Object: affected, Purpose: model.Purpose{Action: may}, Options: []Option{{Kind: OptionKindDo}}, Most: 1}
	return len(g.chosen(c)) > 0
}

// orderStep returns the step of 616.1 at which a replacement of the kind may be chosen, the lower first.
func orderStep(k model.ReplacementKind) int {
	switch k {
	case model.ReplacementKindSelf:
		return 0 // 616.1a
	case model.ReplacementKindControl:
		return 1 // 616.1b
	case model.ReplacementKindCopy:
		return 2 // 616.1c
	case model.ReplacementKindBackFaceUp:
		return 3 // 616.1d
	case model.ReplacementKindOther, model.ReplacementKindPrevention:
		return 4 // 616.1e
	default:
		return 4
	}
}
