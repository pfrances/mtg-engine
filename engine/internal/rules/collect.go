package rules

import (
	"math/bits"
	"slices"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// inForceReading is what collecting the effects in force that affect the rules asks of the game.
type inForceReading interface {
	StoredCount() int                  // how many effects resolutions created (611.2) are stored, in the order they were created
	StoredEffect(i int) (Effect, bool) // the one at the index, and whether it changes the rules
	Battlefield() []model.ObjectID     // in the order the permanents entered it
	Emblems() []model.ObjectID         // in the order they were put into the command zone
	Count() model.PlayerID             // the number of players, those who left included
	CommandZone(p model.PlayerID) []model.ObjectID
	Characteristics(id model.ObjectID) layers.Characteristics
	controlling
	Timestamp(id model.ObjectID) cardtext.Timestamp // 613.7
}

// AppliesTo reports whether a rule of the kind T in force is about the player: "You can't lose life" of a permanent they control, or "Players can't gain life".
// It lists no effects, being asked too often to allocate: it stops at the first that is.
func AppliesTo[T model.PlayerRule](g inForceReading, p model.PlayerID) bool {
	found := false
	walk(g, holds[T], func(e Effect) bool {
		found = isAbout[T](g, &e, p)
		return !found
	})
	return found
}

// isAbout reports whether a rule of the kind T of the effect is about the player.
func isAbout[T model.PlayerRule](g views, e *Effect, p model.PlayerID) bool {
	for _, r := range e.Mods {
		if m, ok := r.Mod.(T); ok && m.About(g.View(e.Ref.Source, e.You), p) {
			return true
		}
	}
	return false
}

// InForce returns the rules of the kind T in force, in the order of [EffectsInForce]: for a question about one kind, as one about several lists the effects once for all of them ([Of]).
func InForce[T model.RulesMod](g inForceReading) []Rule[T] {
	return Of[T](g, effectsAsked(g, holds[T]))
}

// EffectsInForce returns the continuous effects in force that affect the rules of the game (613.11): the resolutions' in the order they were created (their timestamp order),
// then, for each permanent in the order it entered the battlefield, and each emblem in the order it was put into the command zone (114.4), those of the static abilities and of the keyword abilities it has once the layers are applied (604.2, 113.3d, 613.1f),
// one effect for each keyword that changes the rules ([model.KeywordsWithRules]), whose rules are [model.RulesOfKeyword]; then, for each player in ID order, those of the static
// abilities of their cards in the command zone that say they function there (113.6b), as eminence does. An effect without rules isn't one.
//
// That order isn't timestamp order, which a question whose rules apply in that order sorts them by (613.11): a resolution's effect has its own timestamp (613.7b),
// a static ability's effect the later of its permanent's and the grant's (613.7a), and a keyword's its permanent's, granted or not: the characteristics keep no grant of a keyword,
// and no question orders the rules of keywords, which are restrictions on attacking and blocking that apply in any order.
func EffectsInForce(g inForceReading) []Effect { return effectsAsked(g, anyRules) }

// asked reports whether a question about the rules reads a static ability that holds these: the condition of one it doesn't read isn't read either (611.3a),
// so that a condition may itself ask about rules of another kind, as whether a creature is goaded.
type asked func(rules []model.ScopedRulesMod) bool

// anyRules is what a question about every kind of rule asks.
func anyRules(rules []model.ScopedRulesMod) bool { return len(rules) > 0 }

// holds is what a question about the rules of the kind T asks.
func holds[T model.RulesMod](rules []model.ScopedRulesMod) bool {
	return slices.ContainsFunc(rules, func(r model.ScopedRulesMod) bool {
		_, ok := r.Mod.(T)
		return ok
	})
}

// effectsAsked returns the effects of [EffectsInForce], without those of the static abilities the question doesn't read.
func effectsAsked(g inForceReading, reads asked) []Effect {
	// Room for the effects of most boards at once: grown from nothing instead, the list has whole games (BenchmarkGame) allocate about 3% more.
	effects := make([]Effect, 0, 16)
	walk(g, reads, func(e Effect) bool {
		effects = append(effects, e)
		return true
	})
	return effects
}

// walk yields the continuous effects in force that affect the rules, in the order of [EffectsInForce], without those of the static abilities the question doesn't read,
// until yield returns false. It is the one walk over what applies the rules, so that a question about them (casting, activating, blocking, the players) reads them all the same way. It yields values: a pointer would have each effect allocated.
func walk(g inForceReading, reads asked, yield func(Effect) bool) {
	for i := range g.StoredCount() {
		if e, ok := g.StoredEffect(i); ok && !yield(e) {
			return
		}
	}
	if walkAbilities(g, g.Battlefield(), model.ZoneBattlefield, reads, yield) && walkAbilities(g, g.Emblems(), model.ZoneCommand, reads, yield) { // 114.4
		walkCommandZones(g, reads, yield)
	}
}

// walkCommandZones yields the effects of the static abilities the cards in the command zones have that function there (113.6b): not of their keywords,
// which function on the battlefield (113.6). An emblem, which the command zone holds too, is no card (114.5): [walk] reads it with the others.
func walkCommandZones(g inForceReading, reads asked, yield func(Effect) bool) {
	var room [2]Effect
	for p := range g.Count() {
		for _, id := range g.CommandZone(p) {
			if slices.Contains(g.Emblems(), id) {
				continue
			}
			c := g.Characteristics(id)
			for _, e := range appendStatics(room[:0], g, id, model.ZoneCommand, &c, g.Timestamp(id), reads) {
				if !yield(e) {
					return
				}
			}
		}
	}
}

// walkAbilities yields the effects of the abilities the objects, in the zone, have that affect the rules; it reports whether yield asks for more.
func walkAbilities(g inForceReading, ids []model.ObjectID, z model.Zone, reads asked, yield func(Effect) bool) bool {
	var room [4]Effect
	for _, id := range ids {
		c := g.Characteristics(id)
		for _, e := range appendAsked(room[:0], g, id, z, &c, g.Timestamp(id), reads) {
			if !yield(e) {
				return false
			}
		}
	}
	return true
}

// controlling is what appending the effects of one permanent asks: its controller, asked only for one that has rules, and the view its static ability's condition reads.
type controlling interface {
	views
	Controller(id model.ObjectID) model.PlayerID
}

// AppendEffectsOf appends to effects those of the static abilities and keyword abilities an object in the zone with the characteristics, which entered it at the timestamp,
// has that affect the rules ([EffectsInForce]): a permanent, or an emblem.
func AppendEffectsOf(effects []Effect, g controlling, id model.ObjectID, z model.Zone, c *layers.Characteristics, at cardtext.Timestamp) []Effect {
	return appendAsked(effects, g, id, z, c, at, anyRules)
}

// appendAsked appends to effects those of [AppendEffectsOf], without those of the static abilities the question doesn't read.
func appendAsked(effects []Effect, g controlling, id model.ObjectID, z model.Zone, c *layers.Characteristics, at cardtext.Timestamp, reads asked) []Effect {
	effects = appendStatics(effects, g, id, z, c, at, reads)
	for rest := c.Keywords & model.KeywordsWithRules; rest != 0; rest &= rest - 1 {
		k := model.Keyword(bits.TrailingZeros64(uint64(rest)))
		effects = append(effects, Effect{Ref: Ref{Origin: OriginKeyword, Source: id}, You: g.Controller(id), Stamp: layers.StaticStamp(at, 0, false), Mods: model.RulesOfKeyword(k)})
	}
	return effects
}

// appendStatics appends to effects those of [AppendEffectsOf] that are static abilities': of one with a condition, only while it holds (611.3a).
func appendStatics(effects []Effect, g controlling, id model.ObjectID, z model.Zone, c *layers.Characteristics, at cardtext.Timestamp, reads asked) []Effect {
	for ab, s := range layers.StaticsIn(c, z) {
		if reads(s.Rules) && (s.Condition == nil || s.Condition(g.View(id, g.Controller(id)))) {
			effects = append(effects, Effect{Ref: Ref{Origin: OriginStatic, Source: id, Key: ab.Key}, You: g.Controller(id), Stamp: layers.StaticStamp(at, ab.GrantedAt, false), Mods: s.Rules})
		}
	}
	return effects
}
