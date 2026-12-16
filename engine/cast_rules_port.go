package engine

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// castRulesPort is the game as its cast rules ask it.
type castRulesPort Game

func (g *castRulesPort) Hand(p PlayerID) []ObjectID        { return g.objects.Hand(p) }
func (g *castRulesPort) Graveyard(p PlayerID) []ObjectID   { return g.objects.Graveyard(p) }
func (g *castRulesPort) CommandZone(p PlayerID) []ObjectID { return g.objects.CommandZone(p) }
func (g *castRulesPort) Exiled() []ObjectID                { return g.objects.Exiled() }
func (g *castRulesPort) Library(p PlayerID) []ObjectID     { return g.objects.Library(p) }
func (g *castRulesPort) Battlefield() []ObjectID           { return g.objects.Battlefield() }
func (g *castRulesPort) Entry(id ObjectID) *cardtext.Entry { return g.objects.Entry(id) }
func (g *castRulesPort) Zone(id ObjectID) model.Zone       { return g.objects.Object(id).Zone }
func (g *castRulesPort) Owner(id ObjectID) PlayerID        { return g.objects.Owner(id) }
func (g *castRulesPort) OnTopOfLibrary(id ObjectID) bool   { return g.objects.OnTopOfLibrary(id) }
func (g *castRulesPort) InCommandZone(id ObjectID, p PlayerID) bool {
	return g.objects.InZone(id, zoneCommand, p)
}
func (g *castRulesPort) IsCommander(id ObjectID) bool { return g.objects.IsCommander(id) }
func (g *castRulesPort) Gone(id ObjectID) bool        { return g.objects.Object(id).Gone }

func (g *castRulesPort) Copiable(id ObjectID, form model.Form) *cardtext.Face {
	return g.layers.Copiable((*layersPort)(g), id, form)
}

func (g *castRulesPort) Active() PlayerID            { return g.turn.Active() }
func (g *castRulesPort) Number() int                 { return g.turn.Number() }
func (g *castRulesPort) Step() Step                  { return g.turn.Step() }
func (g *castRulesPort) HasPriority(p PlayerID) bool { return g.turn.HasPriority((*turnPort)(g), p) }
func (g *castRulesPort) CanActAtSorcerySpeed(p PlayerID) bool {
	return g.turn.CanActAtSorcerySpeed((*turnPort)(g), p)
}

func (g *castRulesPort) Label(id ObjectID) string { return g.targeting.label((*targetingPort)(g), id) }

func (g *castRulesPort) SacrificeCandidates(p PlayerID, source ObjectID, c Cost) []ObjectID {
	return g.costs.sacrificeCandidates((*costsPort)(g), p, source, c)
}

func (g *castRulesPort) CastThisTurn() []spellCast { return g.spellCasting.castThisTurn }
func (g *castRulesPort) CastAs(cc *castCtx, way CastWay) layers.Characteristics {
	return g.castRules.castAs(g, cc, way)
}

func (g *castRulesPort) CharacteristicsIn(id ObjectID, st layers.ObjectState) layers.Characteristics {
	return (*Game)(g).characteristicsIn(id, st)
}

func (g *castRulesPort) CastSpell(p PlayerID, id ObjectID, choices CastChoices, mode castMode) error {
	return g.spellCasting.castSpell((*spellCastingPort)(g), p, id, choices, mode)
}

func (g *castRulesPort) RulesEffectsInto(dst []rules.Effect) []rules.Effect {
	return (*Game)(g).rulesEffectsInto(dst)
}

func (g *castRulesPort) View(source ObjectID, you PlayerID) model.View {
	return (*Game)(g).view(source, you)
}

func (g *castRulesPort) GameView(you PlayerID) view { return (*Game)(g).viewValue(0, you) }

func (g *castRulesPort) Matcher(source ObjectID, you PlayerID) func(*ObjectFilter, ObjectID) bool {
	return (*Game)(g).view(source, you).matches
}
func (g *castRulesPort) Lazy(id ObjectID) rules.LazyObject { return (*Game)(g).lazyObject(id) }
func (g *castRulesPort) ObjectWith(id ObjectID, c layers.Characteristics) model.Object {
	return (*Game)(g).objectWith(id, c)
}
func (g *castRulesPort) CheckInGame(p PlayerID) error { return (*Game)(g).checkInGame(p) }
func (g *castRulesPort) Choose(c Choice) []Option     { return (*Game)(g).choose(c) }
func (g *castRulesPort) Name(id ObjectID) string      { return (*Game)(g).Name(id) }
func (g *castRulesPort) ChecksCards() bool            { return g.checks.Cards }
func (g *castRulesPort) Report(err error)             { g.checks.Report(err) }
