package engine

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// castRulesPort is the game as its cast rules ask it.
type castRulesPort Game

func (g *castRulesPort) Hand(p model.PlayerID) []model.ObjectID      { return g.objects.Hand(p) }
func (g *castRulesPort) Graveyard(p model.PlayerID) []model.ObjectID { return g.objects.Graveyard(p) }
func (g *castRulesPort) CommandZone(p model.PlayerID) []model.ObjectID {
	return g.objects.CommandZone(p)
}
func (g *castRulesPort) Exiled() []model.ObjectID                  { return g.objects.Exiled() }
func (g *castRulesPort) Library(p model.PlayerID) []model.ObjectID { return g.objects.Library(p) }
func (g *castRulesPort) Entry(id model.ObjectID) *cardtext.Entry   { return g.objects.Entry(id) }
func (g *castRulesPort) Zone(id model.ObjectID) model.Zone         { return g.objects.Object(id).Zone }
func (g *castRulesPort) Owner(id model.ObjectID) model.PlayerID    { return g.objects.Owner(id) }
func (g *castRulesPort) OnTopOfLibrary(id model.ObjectID) bool     { return g.objects.OnTopOfLibrary(id) }
func (g *castRulesPort) InCommandZone(id model.ObjectID, p model.PlayerID) bool {
	return g.objects.InZone(id, model.ZoneCommand, p)
}
func (g *castRulesPort) IsCommander(id model.ObjectID) bool { return g.objects.IsCommander(id) }
func (g *castRulesPort) CeasedToExist(id model.ObjectID) bool {
	return g.objects.Object(id).CeasedToExist
}

func (g *castRulesPort) Copiable(id model.ObjectID, form model.Form) *cardtext.Face {
	return g.layers.Copiable((*layersPort)(g), id, form)
}

func (g *castRulesPort) Active() model.PlayerID { return g.turn.Active() }
func (g *castRulesPort) Number() int            { return g.turn.Number() }
func (g *castRulesPort) Step() model.Step       { return g.turn.Step() }
func (g *castRulesPort) HasPriority(p model.PlayerID) bool {
	return g.turn.HasPriority((*turnPort)(g), p)
}
func (g *castRulesPort) CanActAtSorcerySpeed(p model.PlayerID) bool {
	return g.turn.CanActAtSorcerySpeed((*turnPort)(g), p)
}

func (g *castRulesPort) Label(id model.ObjectID) string { return label((*Game)(g), id) }

func (g *castRulesPort) CastThisTurn() []spellCast { return g.spellCasting.castThisTurn }
func (g *castRulesPort) CastAs(cc *castCtx, way CastWay) layers.Characteristics {
	return g.castRules.castAs(g, cc, way)
}

func (g *castRulesPort) CharacteristicsIn(id model.ObjectID, st layers.ObjectState) layers.Characteristics {
	return (*Game)(g).characteristicsIn(id, st)
}

func (g *castRulesPort) CastSpell(p model.PlayerID, id model.ObjectID, choices CastChoices, mode castMode) error {
	return g.spellCasting.castSpell((*spellCastingPort)(g), p, id, choices, mode)
}

func (g *castRulesPort) RulesEffects() []rules.Effect { return rules.EffectsInForce((*rulesPort)(g)) }

func (g *castRulesPort) View(source model.ObjectID, you model.PlayerID) model.View {
	return (*Game)(g).view(source, you)
}

func (g *castRulesPort) GameView(you model.PlayerID) view { return (*Game)(g).viewValue(0, you) }

func (g *castRulesPort) Lazy(id model.ObjectID) rules.LazyObject {
	return rules.Lazy((*rulesPort)(g), id)
}
func (g *castRulesPort) ObjectWith(id model.ObjectID, c layers.Characteristics) model.Object {
	return (*Game)(g).objectWith(id, c)
}
func (g *castRulesPort) CheckInGame(p model.PlayerID) error { return (*Game)(g).checkInGame(p) }
func (g *castRulesPort) Choose(c Choice) []Option           { return (*Game)(g).choose(c) }
func (g *castRulesPort) Name(id model.ObjectID) string      { return (*Game)(g).Name(id) }
func (g *castRulesPort) ChecksCards() bool                  { return g.checks.Cards }
func (g *castRulesPort) Report(err error)                   { g.checks.Report(err) }
