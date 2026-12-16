package engine

import (
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// permanentsPort is the game as who controls the permanents, and their destroying, sacrificing and untapping, ask it.
type permanentsPort Game

func (g *permanentsPort) MoveAll(ms []objects.ZoneMove) []model.LeftZone {
	return g.zoneChanges.moveAll((*zoneChangesPort)(g), ms)
}
func (g *permanentsPort) Move(m objects.ZoneMove) model.LeftZone {
	return g.zoneChanges.move((*zoneChangesPort)(g), m)
}
func (g *permanentsPort) Choose(c Choice) []Option { return (*Game)(g).choose(c) }
func (g *permanentsPort) Active() PlayerID         { return g.turn.Active() }
func (g *permanentsPort) APNAP(active PlayerID, among []PlayerID) []PlayerID {
	return g.players.APNAP(active, among)
}

func (g *permanentsPort) ControlledBy(p PlayerID) []ObjectID {
	return (*Game)(g).permanentsControlledBy(p)
}

func (g *permanentsPort) DoesntUntapRules() []rules.Rule[model.DoesntUntap] {
	return rulesInForceOf[model.DoesntUntap]((*Game)(g))
}
func (g *permanentsPort) Lazy(id ObjectID) rules.LazyObject { return (*Game)(g).lazyObject(id) }
func (g *permanentsPort) SetTapped(id ObjectID, tapped bool) {
	g.zoneChanges.setTapped((*zoneChangesPort)(g), id, tapped)
}

func (g *permanentsPort) UseUpFor(effect cardtext.EffectID, kept []ObjectID) {
	g.effects.endAt((*effectsPort)(g), usedUpFor(effect, kept))
}

func (g *permanentsPort) BeginSimultaneous() { g.batch.begin() }
func (g *permanentsPort) EndSimultaneous()   { g.batch.end((*batchPort)(g)) }

func (g *permanentsPort) IsCreature(id ObjectID) bool { return (*Game)(g).isCreature(id) }
func (g *permanentsPort) HasKeyword(id ObjectID, k Keyword) bool {
	return g.layers.HasKeyword((*layersPort)(g), id, k)
}
func (g *permanentsPort) Controller(id ObjectID) PlayerID { return (*Game)(g).controller(id) }
func (g *permanentsPort) EnteredTurn(id ObjectID) int     { return g.objects.Object(id).EnteredTurn() }
func (g *permanentsPort) ControlledSinceTurnBegan(p PlayerID, enteredTurn int) bool {
	return g.players.ControlledSinceTurnBegan(p, enteredTurn)
}
func (g *permanentsPort) IsPermanent(id ObjectID) bool { return g.objects.Permanent(id) != nil }
func (g *permanentsPort) Battlefield() []ObjectID      { return g.objects.Battlefield() }
func (g *permanentsPort) Tapped(id ObjectID) bool      { return g.objects.Object(id).Tapped() }
