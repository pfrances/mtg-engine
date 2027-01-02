// Package replacement is the replacement of an event that would happen (614-616), as every mechanic whose events can be replaced asks it: the replacement effects in force
// that may apply to it, the order they apply in (616.1), and the copiable values a permanent entering as a copy acquires (707.5).
// It reads the game through the interfaces it declares, and asks for what is another's through [Asks].
package replacement

import (
	"slices"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// Of is a replacement effect in force (614.1) that watches for the events of type E, with whom its functions read the game as: its source, and its controller, its "you" (109.5).
// It holds no view, which would point to the game it was made in rather than to a clone of it.
type Of[E model.Proposed] struct {
	Replacement model.Replacement[E]
	Source      model.ObjectID
	You         model.PlayerID
	// From is the resolution's effect it comes from, which may end while the events of a batch are replaced (615.3); 0 for a static ability's.
	From cardtext.EffectID
}

// Same reports whether the two are one replacement effect: an ability of one source, or the effect of one resolution.
func (x *Of[E]) Same(y *Of[E]) bool {
	return x.Source == y.Source && x.From == y.From && x.Replacement.Text == y.Replacement.Text
}

// InForce is a replacement effect in force (614.1) of whatever type of event, with its source and its "you" as [Of] has them.
type InForce struct {
	Effect model.ReplacementEffect
	Source model.ObjectID
	You    model.PlayerID
	From   cardtext.EffectID // as [Of] has it
}

// Scoped is a resolution's replacement effect in force (611.2, 614.1), with the objects and players whose events it watches ([model.ScopedReplacement]).
type Scoped struct {
	Affected model.TheseObjects
	Players  []model.PlayerID
	InForce  InForce
}

// watches reports whether the effect watches for the events of the affected object, or of the affected player for 0: one that names neither watches every object and player.
func (x *Scoped) watches(affected model.ObjectID, p model.PlayerID) bool {
	switch {
	case x.Affected == nil && x.Players == nil:
		return true
	case affected != 0:
		return slices.Contains(x.Affected, affected)
	}
	return slices.Contains(x.Players, p)
}

// Before is the battlefield as the replacement effects of a batch of events read it: as it was before the event (614.4), for each of its zone changes, counters put and damage dealt,
// as they happen at once (608.2f, 603.10a). A permanent another move of the batch has already taken out still applies its static abilities' replacements,
// and one that has lost its abilities through another's static ability hasn't got them back.
type Before struct {
	Statics []InForce // those of the static abilities in force (604.2) that watch any object, in the order the permanents that have them entered, then those of the emblems (114.4)
	Own     []InForce // those that watch for their own permanent's events only ([model.Replacement].This), of the permanents that had them (613.1f)
	// Resolutions are those of the effects a resolution created (611.2), in the order of the effects, which come after the static abilities'. They are the only group that
	// is filtered by the affected object or player. While one is in force, which lasts for its duration (a turn for Scorching Dragonfire's), each batch of zone changes makes one more allocation, for their slice.
	Resolutions []Scoped
	// Battlefield are the permanents that were on the battlefield, and Graveyards the cards that were in graveyards: what entering permanents may copy, not one entering with them (614.12a).
	Battlefield []model.ObjectID
	Graveyards  []model.ObjectID
}

// appendOf appends to rs the replacement effects among those in force that watch for the events of type E, in their order: the one way the replacement effects
// of an event are told from the others, which needs no list of the types of events.
func appendOf[E model.Proposed](rs []Of[E], in []InForce) []Of[E] {
	for i := range in {
		rs = appendIfOf(rs, &in[i])
	}
	return rs
}

// appendIfOf appends to rs the replacement effect in force if it watches for the events of type E.
func appendIfOf[E model.Proposed](rs []Of[E], x *InForce) []Of[E] {
	if r, ok := x.Effect.(model.Replacement[E]); ok {
		rs = append(rs, Of[E]{Replacement: r, Source: x.Source, You: x.You, From: x.From})
	}
	return rs
}

// AppendOwn appends to the replacement effects of type E those of the object's abilities that function in the zone (113.6b, 113.6h) and watch for its own events only,
// an object with the characteristics, controlled by you.
func AppendOwn[E model.Proposed](rs []Of[E], c *layers.Characteristics, z model.Zone, id model.ObjectID, you model.PlayerID) []Of[E] {
	for _, s := range layers.StaticsIn(c, z) {
		for _, r := range s.Replacements {
			if r, ok := r.(model.Replacement[E]); ok && r.This {
				rs = append(rs, Of[E]{Replacement: r, Source: id, You: you})
			}
		}
	}
	return rs
}

// AppendOwnOf appends to rs the replacement effects of type E of the permanent that watch for its own events ([model.Replacement].This), as it had them before the event.
func AppendOwnOf[E model.Proposed](rs []Of[E], before *Before, id model.ObjectID) []Of[E] {
	for i := range before.Own {
		if before.Own[i].Source == id {
			rs = appendIfOf(rs, &before.Own[i])
		}
	}
	return rs
}

// AppendInForce appends to rs the replacement effects of type E of the static abilities in force before the event that watch any object, then those of the effects
// a resolution created that watch the affected object, or the affected player for an object 0 ([Scoped]).
func AppendInForce[E model.Proposed](rs []Of[E], before *Before, affected model.ObjectID, p model.PlayerID) []Of[E] {
	rs = appendOf(rs, before.Statics)
	for i := range before.Resolutions {
		if x := &before.Resolutions[i]; x.watches(affected, p) {
			rs = appendIfOf(rs, &x.InForce)
		}
	}
	return rs
}

// For returns the replacement effects that may apply to an event of type E other than a zone change, in the order the one who chooses is offered them (616.1e):
// those that watch for the affected object's own events, then those of the static abilities in force, then those of the effects a resolution created about the affected object
// or player ([model.Proposed]), or about every one. They are those of the battlefield before the event (614.4), as those of a zone change are.
func For[E model.Proposed](w eventReading, e E) []Of[E] {
	affected, player := e.Affected()
	before := BeforeEvent(w)
	var rs []Of[E]
	if affected != 0 && slices.Contains(before.Battlefield, affected) {
		rs = AppendOwnOf(rs, before, affected)
	}
	return AppendInForce(rs, before, affected, player)
}

// replacingAlone is what replacing an event that happens alone reads: what collects the effects that may apply to it, and what applies them.
type replacingAlone interface {
	replacingReading
	eventReading
}

// Event replaces an event that happens alone, other than a zone change, by the effects that may apply to it ([For], [Replace]), and returns it as it now would happen.
func Event[E model.Proposed](w replacingAlone, g Asks, e E) E {
	return Replace(w, g, NewProcess(e, For(w, e)))
}

// LifeGain is [Event] for life that would be gained, which would be no life gain event once an effect has made it none, so that no other then applies (119.10).
func LifeGain(w replacingAlone, g Asks, e model.ProposedLifeGain) model.ProposedLifeGain {
	r := NewProcess(e, For(w, e))
	r.Happens = func(e model.ProposedLifeGain) bool { return e.Amount > 0 }
	return Replace(w, g, r)
}

// LifeLoss is [Event] for life that would be lost, which would be no loss once an effect has made it none, so that no other then applies (614.7).
func LifeLoss(w replacingAlone, g Asks, e model.ProposedLifeLoss) model.ProposedLifeLoss {
	r := NewProcess(e, For(w, e))
	r.Happens = func(e model.ProposedLifeLoss) bool { return e.Amount > 0 }
	return Replace(w, g, r)
}

// ForEntering is [For] for an event about a permanent that isn't on the battlefield yet, as the counters it enters with being put on it (614.1c, 122.6):
// it is read as it would exist there (614.12), so that its own replacements that watch for its own events apply ("If one or more +1/+1 counters would be put on Mowu"),
// not its general ones ("on a creature you control"), nor those of the permanents entering with it, which don't exist before the event.
func ForEntering[E model.Proposed](w eventReading, e E, as *layers.Row) []Of[E] {
	_, player := e.Affected()
	rs := AppendOwn[E](nil, as.Characteristics, model.ZoneBattlefield, as.ID, as.State.Controller)
	return AppendInForce(rs, BeforeEvent(w), as.ID, player)
}
