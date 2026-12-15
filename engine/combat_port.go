package engine

import (
	"mtg-engine/engine/internal/rules"
	"mtg-engine/model"
)

// combatPort is the game as its combat asks it.
type combatPort Game

func (g *combatPort) Object(id ObjectID) model.Object        { return (*Game)(g).objectOf(id) }
func (g *combatPort) Types(id ObjectID) TypeSet              { return (*Game)(g).characteristics(id).Types }
func (g *combatPort) IsCreature(id ObjectID) bool            { return (*Game)(g).isCreature(id) }
func (g *combatPort) HasKeyword(id ObjectID, k Keyword) bool { return (*Game)(g).hasKeyword(id, k) }
func (g *combatPort) Power(id ObjectID) int                  { return (*Game)(g).characteristics(id).Power }
func (g *combatPort) Toughness(id ObjectID) int              { return (*Game)(g).characteristics(id).Toughness }
func (g *combatPort) Controller(id ObjectID) PlayerID        { return (*Game)(g).controller(id) }
func (g *combatPort) Name(id ObjectID) string                { return (*Game)(g).Name(id) }

func (g *combatPort) ControlledBy(p PlayerID) []ObjectID { return (*Game)(g).permanentsControlledBy(p) }
func (g *combatPort) Controls(p PlayerID, id ObjectID) bool {
	return (*Game)(g).permanentControlledBy(p, id) != nil
}
func (g *combatPort) OnBattlefield(id ObjectID) bool { return g.objects.Permanent(id) != nil }
func (g *combatPort) Tapped(id ObjectID) bool        { return g.objects.Object(id).Tapped() }
func (g *combatPort) Damage(id ObjectID) int         { return g.objects.Object(id).Damage() }
func (g *combatPort) SummoningSick(id ObjectID) bool {
	return g.permanents.isSummoningSick((*permanentsPort)(g), id)
}

func (g *combatPort) Active() PlayerID        { return g.turn.Active() }
func (g *combatPort) Step() Step              { return g.turn.Step() }
func (g *combatPort) GivePriority(p PlayerID) { g.turn.GivePriority((*turnPort)(g), p) }

func (g *combatPort) Count() PlayerID        { return g.players.Count() }
func (g *combatPort) InGame(p PlayerID) bool { return g.players.InGame(p) }

func (g *combatPort) Over() bool                   { return g.sba.isOver() }
func (g *combatPort) Waiting() bool                { return g.waiting != nil }
func (g *combatPort) CheckInGame(p PlayerID) error { return (*Game)(g).checkInGame(p) }

func (g *combatPort) Tap(id ObjectID) { g.zoneChanges.setTapped((*zoneChangesPort)(g), id, true) }

func (g *combatPort) BeginSimultaneous()   { g.batch.begin() }
func (g *combatPort) EndSimultaneous()     { g.batch.end((*batchPort)(g)) }
func (g *combatPort) Record(e model.Event) { g.batch.record((*batchPort)(g), e) }

func (g *combatPort) DealDamage(dealt []model.ProposedDamage) {
	g.damage.dealDamage((*damagePort)(g), dealt)
}
func (g *combatPort) Chosen(c Choice) []int { return (*Game)(g).chosen(c) }

func (g *combatPort) RulesEffectsInto(dst []rules.Effect) []rules.Effect {
	return (*Game)(g).rulesEffectsInto(dst)
}

func (g *combatPort) CantBeBlockedRules(effects []rules.Effect) []rules.Rule[model.CantBeBlocked] {
	return rules.Of[model.CantBeBlocked]((*rulesPort)(g), effects)
}

func (g *combatPort) CantBlockRules(effects []rules.Effect) []rules.Rule[model.CantBlock] {
	return rules.Of[model.CantBlock]((*rulesPort)(g), effects)
}

func (g *combatPort) MinimumBlockerRules(effects []rules.Effect) []rules.Rule[model.MinimumBlockers] {
	return rules.Of[model.MinimumBlockers]((*rulesPort)(g), effects)
}
