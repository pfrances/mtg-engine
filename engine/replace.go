package engine

import (
	"slices"

	"mtg-engine/model"
)

// replacementOf is a replacement effect in force (614.1), with whom its functions read the game as: its source, and its controller, its "you" (109.5).
// It holds no view, which would point to the game it was made in rather than to a clone of it.
type replacementOf struct {
	r      model.Replacement
	source ObjectID
	you    PlayerID
}

// resolutionReplacement is a resolution's replacement effect in force (611.2, 614.1), with the objects whose events it watches: nil for every object.
type resolutionReplacement struct {
	affected model.TheseObjects
	r        replacementOf
}

// permissionReplacements returns the replacement effects that come with the permission a spell is cast through, which apply to the spell for as long as it is that object:
// Kess's "If a spell cast this way would be put into a graveyard, exile it instead" (614.1a), however it leaves the stack, countered too (701.6a).
// Its source is what has the permission, not the spell, so it doesn't watch its source ([model.Replacement].This): it comes with the spell, as the object's own do.
func (g *Game) permissionReplacements(perm *rule[model.CastPermission]) []replacementOf {
	if !perm.mod.ExileInstead {
		return nil
	}
	exile := model.Replacement{
		Text:    "If a spell cast this way would be put into a graveyard, exile it instead.",
		Applies: func(_ model.View, m model.ProposedMove) bool { return m.To == zoneGraveyard },
		Modify: func(_ model.View, m model.ProposedMove) model.ProposedMove {
			m.To = zoneExile
			return m
		},
	}
	return []replacementOf{{r: exile, source: perm.view.source, you: perm.view.you}}
}

// replacements returns the replacement effects that may apply to the move, in the order [DefaultChooser] would apply them, if it chooses (616.1e):
// the object's own, which its own abilities generate (113.6b, 113.6h), while it has them (613.1f); those that came with it, as a spell from its permission;
// a commander's that the rules give its owner (903.9b); then those of the static abilities of the permanents on the battlefield that have them (604.2), in the order the permanents entered;
// last those of the effects a resolution created (611.2) that are about the object or about every object, in the order of the effects.
//
// A permanent entering is read as it would exist on the battlefield (614.12), in the state it enters in, with the continuous effects that would then apply:
// under Humility, Chameleon has no "enter as a copy" to apply. Its static abilities' replacement effects that watch other objects don't apply to its own entering.
// A permanent's own are those of before the event, whoever granted them. Another object's are looked for only if its face has some ([face].watchesItself):
// [model.OracleCard.Check] rejects a static ability's grant of one, and a resolution's grants reach permanents.
// TODO(#154): a resolution's grant of one to an object off the battlefield, through a [model.Matching] with zones, which no card makes.
// TODO(614.12): with the replacements applied so far, as a copy's own "enters with" once it enters as a copy (707.5).
// TODO(#216): with the effect that a resolution putting it onto the battlefield says it is (611.2e, [resolution.PutOntoBattlefieldThatIs]), which is created once it has entered.
// TODO(614.15): a resolving spell's or ability's self-replacement effects would come with the move it makes, as the spell's come with it.
// A token created enters through the same move, from no zone (614.16); a replacement that watches for the creation of tokens as such isn't one yet.
func (g *Game) replacements(m zoneMove) []replacementOf {
	id := m.id
	before := g.beforeEvent()
	var rs []replacementOf
	st := g.objects[id].objectState
	if m.enters.zone == zoneBattlefield {
		st = m.enters // 614.12: the permanent as it would exist on the battlefield
	}
	if g.objects[id].zone == zoneBattlefield && slices.Contains(before.battlefield, id) {
		for _, r := range before.own {
			if r.source == id {
				rs = append(rs, r)
			}
		}
	} else if g.copiable(id, st.form).watchesItself {
		c := g.characteristicsIn(id, st)
		rs = appendOwn(rs, &c, st.zone, id, st.controller)
	}
	rs = append(rs, g.objects[id].replacements...)
	if g.isCommander(id) {
		rs = append(rs, replacementOf{r: commandZoneInstead(), source: id, you: g.owner(id)}) // 903.9b
	}
	rs = append(rs, before.statics...)
	for _, x := range before.resolutions {
		if x.affected == nil || slices.Contains(x.affected, id) {
			rs = append(rs, x.r)
		}
	}
	return rs
}

// beforeEvent is the battlefield as the replacement effects of a batch of zone changes read it: as it was before the event (614.4), for each of its moves,
// as they happen at once (608.2f, 603.10a). A permanent another move of the batch has already taken out still applies its static abilities' replacements,
// and one that has lost its abilities through another's static ability hasn't got them back.
type beforeEvent struct {
	statics []replacementOf // those of the static abilities in force (604.2) that watch any object, in the order the permanents that have them entered
	own     []replacementOf // those that watch for their own permanent's zone changes only ([model.Replacement].This), of the permanents that had them (613.1f)
	// resolutions are those of the effects a resolution created (611.2), in the order of the effects, which come after the static abilities'. They are the only group that
	// [Game.replacements] filters by the moving object. While one is in force, which lasts for its duration (a turn for Scorching Dragonfire's), each batch of zone changes makes one more allocation, for their slice.
	resolutions []resolutionReplacement
	// battlefield are the permanents that were on the battlefield: what entering permanents may copy, not one entering with them (614.12a).
	battlefield []ObjectID
}

// beforeEvent returns the battlefield as it was before the event the batch of events being recorded is: what the first zone change of the batch read
// before it took its object out of its zone. It reads the battlefield as it is for a zone change outside a batch.
func (g *Game) beforeEvent() *beforeEvent {
	if g.before != nil {
		return g.before
	}
	b := &beforeEvent{battlefield: slices.Clone(g.battlefield)}
	for s := range g.staticsInForce() {
		for _, r := range s.s.replacements {
			if r, ok := r.(model.Replacement); ok {
				if r.This {
					b.own = append(b.own, replacementOf{r: r, source: s.holder, you: g.controller(s.holder)})
				} else {
					b.statics = append(b.statics, replacementOf{r: r, source: s.holder, you: g.controller(s.holder)})
				}
			}
		}
	}
	for i := range g.effects {
		e := &g.effects[i]
		for _, r := range e.replacements {
			rep, _ := r.Effect.(model.Replacement) // [Game.create] makes an effect of these alone
			b.resolutions = append(b.resolutions, resolutionReplacement{affected: r.Affected, r: replacementOf{r: rep, source: e.source, you: e.you}})
		}
	}
	if g.simultaneousDepth > 0 {
		g.before = b
	}
	return b
}

// replace applies the replacement effects to the move that would happen (614.6), in the order of 616.1: of those that apply, a self-replacement effect first (616.1a),
// then one that changes under whose control the object enters (616.1b), one that has it enter as a copy (616.1c), one that has it enter with its back face up (616.1d),
// then any other (616.1e). The affected object's controller chooses among those of the first step that has some, or its owner if it has no controller (616.1),
// which [Game.controller] returns for a card that is neither a spell nor a permanent (108.4a).
// Once one is applied, the process repeats with those that apply to the move as it is now (616.1f, 616.2), each one applied once at most (614.5).
//
// TODO(614.12a): a replacement that requires a choice as a permanent enters, such as paying life, would have Modify make it, which it can't through a View.
func (g *Game) replace(p *model.ProposedMove, rs []replacementOf) {
	if len(rs) == 0 {
		return
	}
	applied := make([]bool, len(rs))
	for {
		var first []int // those that apply, at the first step of 616.1 that has some
		step := 0
		for i := range rs {
			if applied[i] || !rs[i].r.Applies(g.view(rs[i].source, rs[i].you), *p) {
				continue
			}
			switch s := orderStep(rs[i].r.Kind); {
			case len(first) == 0 || s < step:
				first, step = []int{i}, s
			case s == step:
				first = append(first, i)
			}
		}
		if len(first) == 0 {
			return
		}
		i := first[0]
		if len(first) > 1 {
			i = g.chooseReplacement(p.Object, rs, first)
		}
		applied[i] = true
		if rs[i].r.May != 0 && !g.mayApply(p.Object, rs[i]) {
			continue
		}
		*p = rs[i].r.Modify(g.view(rs[i].source, rs[i].you), *p)
	}
}

// chooseReplacement has the affected object's controller choose which of the replacement effects, by index, to apply next (616.1), and returns the index chosen.
// Each option is the text of an effect, with its source.
func (g *Game) chooseReplacement(affected ObjectID, rs []replacementOf, among []int) int {
	options := make([]Option, len(among))
	for k, i := range among {
		options[k] = Option{Kind: OptionKindText, Object: rs[i].source, Number: k, Text: rs[i].r.Text}
	}
	return among[g.chooseOrder(g.controller(affected), affected, options)]
}

// chooseOrder has the player choose which of the replacement effects, each an option, to apply next (616.1), and returns the index of the option chosen.
// affected is the permanent or card the event is about, 0 for another.
func (g *Game) chooseOrder(player PlayerID, affected ObjectID, options []Option) int {
	c := Choice{Player: player, Object: affected, Purpose: model.Purpose{Action: model.ActionApplyReplacement}, Options: options, Least: 1, Most: 1}
	return g.chosen(c)[0]
}

// eventReplacement is a replacement effect in force for an event other than a zone change, with whom its functions read the game as, as [replacementOf] has.
type eventReplacement[E any] struct {
	r      model.EventReplacement[E]
	source ObjectID
	you    PlayerID
}

// staticEventReplacements returns the replacement effects of the static abilities in force (604.2) that watch for event E, which of picks among the replacement effects,
// in the order the permanents that have them entered. A permanent that has lost its abilities has none (613.1f).
func staticEventReplacements[E any](g *Game, of func(model.ReplacementEffect) (model.EventReplacement[E], bool)) []eventReplacement[E] {
	var rs []eventReplacement[E]
	for s := range g.staticsInForce() {
		for _, r := range s.s.replacements {
			if r, ok := of(r); ok {
				rs = append(rs, eventReplacement[E]{r: r, source: s.holder, you: g.controller(s.holder)})
			}
		}
	}
	return rs
}

// appendOwn appends to the replacement effects those of the object's abilities that function in the zone (113.6b, 113.6h) and watch for its own zone changes only,
// an object with the characteristics, controlled by you.
func appendOwn(rs []replacementOf, c *characteristics, z zone, id ObjectID, you PlayerID) []replacementOf {
	for _, s := range staticsIn(c, z) {
		for _, r := range s.replacements {
			if r, ok := r.(model.Replacement); ok && r.This {
				rs = append(rs, replacementOf{r: r, source: id, you: you})
			}
		}
	}
	return rs
}

// watchesItself reports whether the replacement effect watches for its source's own zone changes only ([model.Replacement].This).
func watchesItself(r model.ReplacementEffect) bool {
	own, ok := r.(model.Replacement)
	return ok && own.This
}

// replaceEvent applies the replacement effects to the event that would happen (614.6), and returns it as it now would: those that apply, each once at most (614.5), one at a time,
// the order among those that apply at the same time chosen by the player (616.1), the affected player or the controller of the affected permanent, who is shown
// the permanent as affected, 0 for none. Once one is applied, the process repeats with those that apply to the event as it is now (616.1f, 616.2).
// They are all "other" replacements (616.1e): none of the steps before that applies to an event that isn't a zone change.
func replaceEvent[E any](g *Game, e E, rs []eventReplacement[E], player PlayerID, affected ObjectID) E {
	applied := make([]bool, len(rs))
	for {
		var applying []int
		for i := range rs {
			if !applied[i] && rs[i].r.Applies(g.view(rs[i].source, rs[i].you), e) {
				applying = append(applying, i)
			}
		}
		if len(applying) == 0 {
			return e
		}
		i := applying[0]
		if len(applying) > 1 {
			options := make([]Option, len(applying))
			for k, j := range applying {
				options[k] = Option{Kind: OptionKindText, Object: rs[j].source, Number: k, Text: rs[j].r.Text}
			}
			i = applying[g.chooseOrder(player, affected, options)]
		}
		applied[i] = true
		e = rs[i].r.Modify(g.view(rs[i].source, rs[i].you), e)
	}
}

// mayApply has the controller of the optional replacement effect choose whether it applies to the event, and reports whether it does.
func (g *Game) mayApply(affected ObjectID, r replacementOf) bool {
	c := Choice{Player: r.you, Object: affected, Purpose: model.Purpose{Action: r.r.May}, Options: []Option{{Kind: OptionKindDo}}, Most: 1}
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
	case model.ReplacementKindOther:
		return 4 // 616.1e
	default:
		return 4
	}
}
