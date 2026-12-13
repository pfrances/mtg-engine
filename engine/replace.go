package engine

import (
	"slices"

	"mtg-engine/engine/internal/choosing"
	"mtg-engine/engine/internal/replacement"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/model"
)

// permissionReplacements returns the replacement effects that come with the permission a spell is cast through, which apply to the spell for as long as it is that object:
// Kess's "If a spell cast this way would be put into a graveyard, exile it instead" (614.1a), however it leaves the stack, countered too (701.6a).
// Its source is what has the permission, not the spell, so it doesn't watch its source ([model.Replacement].This): it comes with the spell, as the object's own do.
func (g *Game) permissionReplacements(perm *rules.Rule[model.CastPermission]) []replacement.Of[model.ProposedMove] {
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
	return []replacement.Of[model.ProposedMove]{{Replacement: exile, Source: perm.View.Source(), You: perm.View.You()}}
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
func (g *Game) replacements(m zoneMove) []replacement.Of[model.ProposedMove] {
	id := m.id
	before := g.beforeEvent()
	var rs []replacement.Of[model.ProposedMove]
	st := g.objects.byID[id].ObjectState
	if m.enters.Zone == zoneBattlefield {
		st = m.enters // 614.12: the permanent as it would exist on the battlefield
	}
	if g.objects.byID[id].Zone == zoneBattlefield && slices.Contains(before.Battlefield, id) {
		rs = replacement.AppendOwnOf(rs, before, id)
	} else if g.layers.Copiable((*layerInput)(g), id, st.Form).WatchesItself {
		c := g.characteristicsIn(id, st)
		rs = replacement.AppendOwn(rs, &c, st.Zone, id, st.Controller)
	}
	rs = append(rs, g.objects.byID[id].replacements...)
	if g.objects.isCommander(id) {
		rs = append(rs, replacement.Of[model.ProposedMove]{Replacement: commandZoneInstead(), Source: id, You: g.objects.owner(id)}) // 903.9b
	}
	return replacement.AppendInForce(rs, before, id, 0)
}

// replacingMove starts the replacement of the zone change, proposed as the event, by the effects that may apply to it ([Game.replacements]).
// If one of them may have the object enter as a copy (616.1c), the process collects the object's own effects again once one has, from the copy as it would exist on the battlefield
// (614.12, 707.5); no other move pays for it.
func (g *Game) replacingMove(m zoneMove, e model.ProposedMove) replacement.Process[model.ProposedMove] {
	r := replacement.NewProcess(e, g.replacements(m))
	if !slices.ContainsFunc(r.Effects, func(x replacement.Of[model.ProposedMove]) bool {
		return x.Replacement.Kind == model.ReplacementKindCopy
	}) {
		return r
	}
	enters := m.enters
	r.Recollect = func(now model.ProposedMove) ([]replacement.Of[model.ProposedMove], bool) {
		if now.AsCopy == nil {
			return nil, false
		}
		st := enters
		st.Controller, st.CopiedFace = now.Controller, g.copiedFace(now.AsCopy)
		c := g.characteristicsIn(now.Object, st)
		return replacement.AppendOwn[model.ProposedMove](nil, &c, zoneBattlefield, now.Object, now.Controller), true
	}
	return r
}

// beforeEvent returns the battlefield as it was before the event the batch of events being recorded is: what the first event of the batch that has replacement effects
// to apply read, before a zone change took its object out of its zone. It reads the battlefield as it is for an event outside a batch.
func (g *Game) beforeEvent() *replacement.Before {
	if b := g.batch.readBefore(); b != nil {
		return b
	}
	b := &replacement.Before{Battlefield: slices.Clone(g.objects.battlefield)}
	for s := range g.staticsInForce() {
		for _, r := range s.s.Replacements {
			x := replacement.InForce{Effect: r, Source: s.holder, You: g.controller(s.holder)}
			if r.WatchesItself() {
				b.Own = append(b.Own, x)
			} else {
				b.Statics = append(b.Statics, x)
			}
		}
	}
	for i := range g.effects {
		e := &g.effects[i]
		for _, r := range e.replacements {
			b.Resolutions = append(b.Resolutions, replacement.Scoped{Affected: r.Affected, Players: r.Players, InForce: replacement.InForce{Effect: r.Effect, Source: e.Source, You: e.You, From: e.ID}})
		}
	}
	g.batch.keepBefore(b)
	return b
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
	for _, id := range a.g.beforeEvent().Battlefield { // 614.12a: what is already there, not what enters with it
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

// mayApply has the controller of the optional replacement effect, you, choose whether to do what may does as it would apply to the event, and reports whether they do.
func (g *Game) mayApply(affected ObjectID, you PlayerID, may model.Action) bool {
	c := Choice{Player: you, Object: affected, Purpose: model.Purpose{Action: may}, Options: []Option{{Kind: OptionKindDo}}, Most: 1}
	return len(g.chosen(c)) > 0
}
