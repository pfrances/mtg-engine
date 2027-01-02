package replacement

import (
	"slices"

	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/model"
)

// keeping is where the batch of events being recorded keeps the battlefield as it was before its event (614.4).
type keeping interface {
	KeptBefore() *Before  // nil if the batch keeps none
	KeepBefore(b *Before) // for the later events of the batch
}

// inForceReading is what reading the replacement effects in force asks of the game.
type inForceReading interface {
	Battlefield() []model.ObjectID // in the order the permanents entered it
	Emblems() []model.ObjectID     // in the order they were put into the command zone
	Characteristics(id model.ObjectID) layers.Characteristics
	AppendResolutions(rs []Scoped) []Scoped // those of the effects resolutions created (611.2), in the order of the effects
	Controller(id model.ObjectID) model.PlayerID
}

// eventReading is what reading the battlefield as it was before an event asks.
type eventReading interface {
	keeping
	inForceReading
	BattlefieldAndGraveyards() (ids []model.ObjectID, onBattlefield int) // in one slice of its own
}

// characterizing is what reading an object as it would exist in a state asks (614.12).
type characterizing interface {
	CharacteristicsIn(id model.ObjectID, st layers.ObjectState) layers.Characteristics
}

// AsItWouldExist returns the object as it would exist on the battlefield, having entered in the state st with the counters (614.12): with its own static abilities
// and the continuous effects that already exist. A kind of counter a rule keeps from being put on it is none it would have (614.17d).
func AsItWouldExist(w characterizing, g forbidding, id model.ObjectID, st layers.ObjectState, counters model.Counters) *layers.Row {
	row := enteringWith(w, id, st, counters)
	kept := g.PuttableEntering(row, counters)
	for kind := range counters.All() {
		if kept.Of(kind) == 0 {
			return enteringWith(w, id, st, kept) // read again, without what it can't have
		}
	}
	return row
}

// enteringWith returns the object as having entered in the state st with all the counters.
func enteringWith(w characterizing, id model.ObjectID, st layers.ObjectState, counters model.Counters) *layers.Row {
	st.Entering = &counters
	c := w.CharacteristicsIn(id, st)
	return &layers.Row{ID: id, State: st, Characteristics: &c}
}

// movingObject is what collecting the effects of the object that would move asks of it.
type movingObject interface {
	characterizing
	Zone(id model.ObjectID) model.Zone
	ObjectState(id model.ObjectID) layers.ObjectState
	WatchesItselfIn(id model.ObjectID, form model.Form) bool           // whether the face it has in the form has a replacement effect that watches its own events
	CastReplacements(id model.ObjectID) []Of[model.ProposedZoneChange] // those it has as the spell it was cast as ([ForSpell])
	IsCommander(id model.ObjectID) bool                                // 903.3
	Owner(id model.ObjectID) model.PlayerID
	CountersOn(id model.ObjectID) model.Counters
}

// zoneChangeCollecting is what collecting the replacement effects that may apply to a zone change asks.
type zoneChangeCollecting interface {
	eventReading
	movingObject
}

// asking is how a player makes a choice.
type asking interface {
	Chosen(c choices.Choice) []int
}

// BeforeEvent returns the battlefield as it was before the event the batch of events being recorded is: what the first event of the batch that has replacement effects
// to apply read, before a zone change took its object out of its zone (614.4). It reads the battlefield as it is for an event outside a batch.
func BeforeEvent(w eventReading) *Before {
	if b := w.KeptBefore(); b != nil {
		return b
	}
	ids, n := w.BattlefieldAndGraveyards()
	b := &Before{Battlefield: ids[:n:n], Graveyards: ids[n:]}
	for _, holder := range b.Battlefield {
		b.appendStaticsOf(w, holder, model.ZoneBattlefield)
	}
	for _, holder := range w.Emblems() {
		b.appendStaticsOf(w, holder, model.ZoneCommand) // 114.4
	}
	b.Resolutions = w.AppendResolutions(b.Resolutions)
	w.KeepBefore(b)
	return b
}

// appendStaticsOf appends the replacement effects of the static abilities of the holder, in the zone.
func (b *Before) appendStaticsOf(w inForceReading, holder model.ObjectID, z model.Zone) {
	c := w.Characteristics(holder) // the abilities it has once the layers are applied (613.1f): a copy's are what it copied (707.2)
	for _, s := range layers.StaticsIn(&c, z) {
		for _, r := range s.Replacements {
			x := InForce{Effect: r, Source: holder, You: w.Controller(holder)} // "you" is its controller (109.5)
			if r.WatchesItself() {
				b.Own = append(b.Own, x)
			} else {
				b.Statics = append(b.Statics, x)
			}
		}
	}
}

// ForZoneChange returns the replacement effects that may apply to the zone change of the object, which would enter in the state enters, in the order the one who chooses
// is offered them (616.1e): the object's own, which its own abilities generate (113.6b, 113.6h), while it has them (613.1f); those that came with it as a spell was cast ([ForSpell]);
// the self-replacement effect of the spell or ability that moves it, self, which comes with the move (614.15); those the rules give a commander (903.9b) and a permanent with finality counters (122.1h); then those of the static abilities of the permanents on the battlefield that have them (604.2), in the order the permanents entered, and of the emblems (114.4);
// last those of the effects a resolution created (611.2) that are about the object or about every object, in the order of the effects.
//
// A permanent entering is read as it would exist on the battlefield (614.12, [AsItWouldExist]), in the state it enters in with the counters of the event, with the continuous effects that would then apply:
// under Humility, Chameleon has no "enter as a copy" to apply. Its static abilities' replacement effects that watch other objects don't apply to its own entering.
// A permanent's own are those of before the event, whoever granted them. Another object's are looked for only if its face has some ([cardtext.Face].WatchesItself):
// [model.OracleCard.Check] rejects a static ability's grant of one, and a resolution's grants reach permanents.
// TODO(#154): a resolution's grant of one to an object off the battlefield, through a [model.Matching] with zones, which no card makes.
// With the replacements applied so far (614.12): once it enters as a copy, its own are the copy's, and the effects read the permanent as they have it enter ([NewZoneChangeProcess]).
// TODO(#216): with the effect that a resolution putting it onto the battlefield says it is (611.2e), which is created once it has entered.
// A token created enters through the same move, from no zone, after the effects that replace creating tokens applied to its [model.ProposedTokens] (614.16).
func ForZoneChange(w zoneChangeCollecting, g forbidding, id model.ObjectID, enters layers.ObjectState, counters model.Counters, self *Of[model.ProposedZoneChange]) []Of[model.ProposedZoneChange] {
	before := BeforeEvent(w)
	var rs []Of[model.ProposedZoneChange]
	st := w.ObjectState(id)
	if enters.Zone == model.ZoneBattlefield {
		st = enters // 614.12: the permanent as it would exist on the battlefield
	}
	if w.Zone(id) == model.ZoneBattlefield && slices.Contains(before.Battlefield, id) {
		rs = AppendOwnOf(rs, before, id)
	} else if w.WatchesItselfIn(id, st.Form) {
		var c *layers.Characteristics
		if enters.Zone == model.ZoneBattlefield {
			c = AsItWouldExist(w, g, id, st, counters).Characteristics
		} else {
			now := w.CharacteristicsIn(id, st)
			c = &now
		}
		rs = AppendOwn(rs, c, st.Zone, id, st.Controller)
	}
	rs = append(rs, w.CastReplacements(id)...)
	if self != nil {
		rs = append(rs, *self)
	}
	if w.IsCommander(id) {
		rs = append(rs, Of[model.ProposedZoneChange]{Replacement: commandZone(), Source: id, You: w.Owner(id)}) // 903.9b
	}
	if w.CountersOn(id).Of(model.CounterKindFinality) > 0 {
		rs = append(rs, Of[model.ProposedZoneChange]{Replacement: finality(), Source: id, You: w.Controller(id)}) // 122.1h
	}
	return AppendInForce(rs, before, id, 0)
}

// NewZoneChangeProcess starts the replacement of the zone change, proposed as the event, of an object that would enter in the state enters, by the effects that may apply to it ([ForZoneChange]).
// The effects read an object that would enter the battlefield as it would exist there (614.12), as those applied so far have it enter: under its controller, a copy of what it copies,
// with its counters.
// If one of them may have the object enter as a copy (616.1c), the process collects the object's own effects again once one has, from the copy (707.5).
func NewZoneChangeProcess(w zoneChangeCollecting, g forbidding, e model.ProposedZoneChange, enters layers.ObjectState, self *Of[model.ProposedZoneChange]) Process[model.ProposedZoneChange] {
	r := NewProcess(e, ForZoneChange(w, g, e.Object, enters, e.Counters, self))
	if enters.Zone != model.ZoneBattlefield || len(r.Effects) == 0 {
		return r // nothing reads a permanent as it would exist, and no other move pays for it
	}
	entering := enters // a copy of its own, so that only such a move moves it to the heap
	asEntering := func(now model.ProposedZoneChange) *layers.Row {
		if now.To != model.ZoneBattlefield {
			return nil
		}
		st := entering
		st.Controller, st.Chosen = now.Controller, now.Chosen
		if now.AsCopy != nil {
			st.CopiedFace = CopiedFace(w, now.AsCopy)
		}
		return AsItWouldExist(w, g, now.Object, st, now.Counters)
	}
	r.Entering = asEntering
	if slices.ContainsFunc(r.Effects, func(x Of[model.ProposedZoneChange]) bool { return x.Replacement.Kind == model.ReplacementKindCopy }) {
		r.Recollect = func(now model.ProposedZoneChange) ([]Of[model.ProposedZoneChange], bool) {
			if now.AsCopy == nil {
				return nil, false
			}
			return AppendOwn[model.ProposedZoneChange](nil, asEntering(now).Characteristics, model.ZoneBattlefield, now.Object, now.Controller), true
		}
	}
	return r
}

// commandZone is the replacement effect the rules give the owner of a commander (903.9b): one that would be put into its owner's hand or library, from anywhere,
// may be put into the command zone instead. One already in that zone is put there from nowhere, as when scrying moves it within its library (701.22a).
// It gets one opportunity at an event, as 614.5 has it, where 903.9b lets it apply more than once. That is the same for every card: it would be offered again only once
// another effect, after its opportunity, had the event put the commander into a hand or library again, and every effect that puts a card there instead replaces its being put
// into a graveyard or exile (Wheel of Sun and Moon, Progenitus), but The Grand Calcutron's, which no format allows.
func commandZone() model.Replacement[model.ProposedZoneChange] {
	return model.Replacement[model.ProposedZoneChange]{
		Text: "If this commander would be put into its owner's hand or library, its owner may put it into the command zone instead.",
		Applies: func(_ model.View, m model.ProposedZoneChange) bool {
			return m.From != m.To && (m.To == model.ZoneHand || m.To == model.ZoneLibrary)
		},
		Modify: func(_ model.Replacing, m model.ProposedZoneChange) model.ProposedZoneChange {
			m.To = model.ZoneCommand
			return m
		},
		May: model.ActionReturnToCommandZone,
	}
}

// finality is the one replacement effect the finality counters on a permanent create, however many they are (122.1h).
func finality() model.Replacement[model.ProposedZoneChange] {
	return model.Replacement[model.ProposedZoneChange]{
		Text: "If this permanent would be put into a graveyard from the battlefield, exile it instead.",
		Applies: func(_ model.View, m model.ProposedZoneChange) bool {
			return m.From == model.ZoneBattlefield && m.To == model.ZoneGraveyard
		},
		Modify: func(_ model.Replacing, m model.ProposedZoneChange) model.ProposedZoneChange {
			m.To = model.ZoneExile
			return m
		},
	}
}

// MayApply has the controller of the optional replacement effect, you, choose whether to do what may does as it would apply to the event about the affected object, and reports whether they do.
func MayApply(g asking, affected model.ObjectID, you model.PlayerID, may model.Action) bool {
	c := choices.Choice{Player: you, Object: affected, Purpose: model.Purpose{Action: may}, Options: []choices.Option{{Kind: choices.OptionKindDo}}, Most: 1}
	return len(g.Chosen(c)) > 0
}
