// Package replacement is the replacement of an event that would happen (614-616), as every mechanic whose events can be replaced asks it: the replacement effects in force
// that may apply to it, and the order they apply in (616.1).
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
	Statics []InForce // those of the static abilities in force (604.2) that watch any object, in the order the permanents that have them entered
	Own     []InForce // those that watch for their own permanent's events only ([model.Replacement].This), of the permanents that had them (613.1f)
	// Resolutions are those of the effects a resolution created (611.2), in the order of the effects, which come after the static abilities'. They are the only group that
	// is filtered by the affected object or player. While one is in force, which lasts for its duration (a turn for Scorching Dragonfire's), each batch of zone changes makes one more allocation, for their slice.
	Resolutions []Scoped
	// Battlefield are the permanents that were on the battlefield: what entering permanents may copy, not one entering with them (614.12a).
	Battlefield []model.ObjectID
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

// collecting is what collecting the replacement effects that may apply to an event asks of the game.
type collecting interface {
	Before() *Before // the battlefield as it was before the event (614.4)
	Zone(id model.ObjectID) model.Zone
	WatchesItself(id model.ObjectID) bool // whether its face has a replacement effect that watches its own events
	Characteristics(id model.ObjectID) layers.Characteristics
	Controller(id model.ObjectID) model.PlayerID
}

// For returns the replacement effects that may apply to an event of type E other than a zone change, in the order the one who chooses is offered them (616.1e):
// those that watch for the affected object's own events, then those of the static abilities in force, then those of the effects a resolution created about the affected object
// or player ([model.Proposed]), or about every one. They are those of the battlefield before the event (614.4), as those of a zone change are.
//
// A permanent that has entered in the same event, as the counters it enters with are put on it (614.1c, 122.6), is read as it exists on the battlefield (614.12):
// its own replacements that watch for its own events apply ("If one or more +1/+1 counters would be put on Mowu"), not its general ones ("on a creature you control"),
// nor those of the permanents entering with it, which didn't exist before the event.
func For[E model.Proposed](g collecting, e E) []Of[E] {
	affected, player := e.Affected()
	before := g.Before()
	var rs []Of[E]
	switch {
	case affected == 0:
	case slices.Contains(before.Battlefield, affected):
		rs = AppendOwnOf(rs, before, affected)
	case g.Zone(affected) == model.ZoneBattlefield && g.WatchesItself(affected):
		c := g.Characteristics(affected)
		rs = AppendOwn(rs, &c, model.ZoneBattlefield, affected, g.Controller(affected))
	}
	return AppendInForce(rs, before, affected, player)
}
