package rules

import (
	"math/bits"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// inForceReading is what collecting the effects in force that affect the rules asks of the game.
type inForceReading interface {
	StoredEffects() []Effect       // those of the effects resolutions created (611.2), in the order they were created, and of the designations they gave (701.15b)
	Battlefield() []model.ObjectID // in the order the permanents entered it
	Emblems() []model.ObjectID     // in the order they were put into the command zone
	Characteristics(id model.ObjectID) layers.Characteristics
	Controller(id model.ObjectID) model.PlayerID
	Timestamp(id model.ObjectID) cardtext.Timestamp // 613.7
}

// asking is what a question about the rules of one kind in force asks of the game.
type asking interface {
	inForceReading
	views
}

// AppliesTo reports whether a rule of the kind T in force is about the player: "You can't lose life" of a permanent they control, or "Players can't gain life".
func AppliesTo[T model.PlayerRule](g asking, p model.PlayerID) bool {
	rules := InForce[T](g)
	for i := range rules {
		if r := &rules[i]; r.Mod.About(r.View, p) {
			return true
		}
	}
	return false
}

// InForce returns the rules of the kind T in force, in the order of [EffectsInForce]: for a question about one kind, as one about several lists the effects once for all of them ([Of]).
func InForce[T model.RulesMod](g asking) []Rule[T] { return Of[T](g, EffectsInForce(g)) }

// EffectsInForce returns the continuous effects in force that affect the rules of the game (613.11): the resolutions' in the order they were created (their timestamp order), those of the designations (701.15b),
// then, for each permanent in the order it entered the battlefield, and each emblem in the order it was put into the command zone (114.4), those of the static abilities and of the keyword abilities it has once the layers are applied (604.2, 113.3d, 613.1f),
// one effect for each keyword that changes the rules ([model.KeywordsWithRules]), whose rules are [model.Keyword.Rules]. An effect without rules isn't one.
//
// That order isn't timestamp order, which a question whose rules apply in that order sorts them by (613.11): a resolution's effect has its own timestamp (613.7b),
// a static ability's effect the later of its permanent's and the grant's (613.7a), and a keyword's its permanent's, granted or not: the characteristics keep no grant of a keyword,
// and no question orders the rules of keywords, which are restrictions on attacking and blocking that apply in any order.
//
// It is the one walk over what applies the rules, so that a question about them (casting, activating, blocking, the players) reads them all the same way.
func EffectsInForce(g inForceReading) []Effect {
	// Room for the effects of most boards at once: grown from nothing instead, the list has whole games (BenchmarkGame) allocate about 3% more.
	effects := make([]Effect, 0, 16)
	effects = append(effects, g.StoredEffects()...)
	effects = appendEffectsIn(effects, g, g.Battlefield(), model.ZoneBattlefield)
	return appendEffectsIn(effects, g, g.Emblems(), model.ZoneCommand) // 114.4
}

// appendEffectsIn appends to effects those of the abilities the objects, in the zone, have that affect the rules.
func appendEffectsIn(effects []Effect, g inForceReading, ids []model.ObjectID, z model.Zone) []Effect {
	for _, id := range ids {
		c := g.Characteristics(id)
		effects = AppendEffectsOf(effects, g, id, z, &c, g.Timestamp(id))
	}
	return effects
}

// controlling is what appending the effects of one permanent asks: its controller, asked only for one that has rules.
type controlling interface {
	Controller(id model.ObjectID) model.PlayerID
}

// AppendEffectsOf appends to effects those of the static abilities and keyword abilities an object in the zone with the characteristics, which entered it at the timestamp,
// has that affect the rules ([EffectsInForce]): a permanent, or an emblem.
func AppendEffectsOf(effects []Effect, g controlling, id model.ObjectID, z model.Zone, c *layers.Characteristics, at cardtext.Timestamp) []Effect {
	for ab, s := range layers.StaticsIn(c, z) {
		if len(s.Rules) > 0 {
			effects = append(effects, Effect{Ref: Ref{Origin: OriginStatic, Source: id, Key: ab.Key}, You: g.Controller(id), Stamp: layers.StaticStamp(at, ab.GrantedAt, false), Mods: s.Rules})
		}
	}
	for rest := c.Keywords & model.KeywordsWithRules; rest != 0; rest &= rest - 1 {
		k := model.Keyword(bits.TrailingZeros64(uint64(rest)))
		effects = append(effects, Effect{Ref: Ref{Origin: OriginKeyword, Source: id}, You: g.Controller(id), Stamp: layers.StaticStamp(at, 0, false), Mods: k.Rules()})
	}
	return effects
}
