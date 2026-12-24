package engine

import (
	"mtg-engine/engine/internal/continuous"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/paying"
	"mtg-engine/engine/internal/payment"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/engine/internal/targeting"
	"mtg-engine/engine/internal/zonechange"
	"mtg-engine/engine/spellcast"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// spellCastingPort is the game as its casting of spells asks it.
type spellCastingPort Game

func (g *spellCastingPort) Exists(id model.ObjectID) bool     { return g.objects.Exists(id) }
func (g *spellCastingPort) Zone(id model.ObjectID) model.Zone { return g.objects.Object(id).Zone }
func (g *spellCastingPort) CommandZoneCasts(id model.ObjectID) int {
	return g.objects.CommandZoneCasts(id)
}
func (g *spellCastingPort) CountCommandZoneCast(id model.ObjectID) {
	g.objects.CountCommandZoneCast(id)
}
func (g *spellCastingPort) ObjectIn(id model.ObjectID, c *layers.Characteristics, st layers.ObjectState) model.Object {
	return g.objects.ObjectIn(id, c, st)
}

func (g *spellCastingPort) Copiable(id model.ObjectID, form model.Form) *cardtext.Face {
	return g.layers.Copiable((*layersPort)(g), id, form)
}

func (g *spellCastingPort) View(source model.ObjectID, you model.PlayerID) model.View {
	return (*Game)(g).view(source, you)
}

func (g *spellCastingPort) Active() model.PlayerID { return g.turn.Active() }
func (g *spellCastingPort) Number() int            { return g.turn.Number() }
func (g *spellCastingPort) Step() model.Step       { return g.turn.Step() }
func (g *spellCastingPort) HasPriority(p model.PlayerID) bool {
	return g.turn.HasPriority((*turnPort)(g), p)
}
func (g *spellCastingPort) CanActAtSorcerySpeed(p model.PlayerID) bool {
	return g.turn.CanActAtSorcerySpeed((*turnPort)(g), p)
}
func (g *spellCastingPort) RetainPriority() { g.turn.RetainPriority((*turnPort)(g)) }

func (g *spellCastingPort) CheckInGame(p model.PlayerID) error { return (*Game)(g).checkInGame(p) }
func (g *spellCastingPort) Label(id model.ObjectID) string {
	return label((*Game)(g), id)
}
func (g *spellCastingPort) Choose(c Choice) []Option { return (*Game)(g).choose(c) }

func (g *spellCastingPort) Rules(cc *castCtx) *castingRules {
	return g.castRules.rules((*castRulesPort)(g), cc)
}

func (g *spellCastingPort) SpellForms(cc *castCtx) []model.Form {
	return g.castRules.spellForms((*castRulesPort)(g), cc)
}

func (g *spellCastingPort) TransformedForms(cc *castCtx) []model.Form {
	return g.castRules.transformedForms((*castRulesPort)(g), cc)
}

func (g *spellCastingPort) AvailableTo(id model.ObjectID, p model.PlayerID) bool {
	return g.castRules.availableTo((*castRulesPort)(g), id, p)
}

func (g *spellCastingPort) WaysThrough(id model.ObjectID, form model.Form, permission model.CastPermission) []costedWay {
	return g.castRules.waysThrough((*castRulesPort)(g), id, form, permission)
}

func (g *spellCastingPort) Permits(permission *rules.Rule[model.CastPermission], c model.Casting) bool {
	return g.castRules.permits((*castRulesPort)(g), permission, c)
}

func (g *spellCastingPort) CastAs(cc *castCtx, way spellcast.Way) layers.Characteristics {
	return g.castRules.castAs((*castRulesPort)(g), cc, way)
}

func (g *spellCastingPort) CastState(id model.ObjectID, p model.PlayerID, way spellcast.Way) layers.ObjectState {
	return g.castRules.castState((*castRulesPort)(g), id, p, way)
}

func (g *spellCastingPort) AnnounceNamed(p model.PlayerID, id model.ObjectID, cost Cost, resolving model.ObjectID) []model.ObjectID {
	return paying.AnnounceNamed((*payingPort)(g), p, id, cost, resolving)
}

func (g *spellCastingPort) ChooseForm(p model.PlayerID, begin []candidate, resolving model.ObjectID) spellcast.Way {
	return g.castRules.chooseForm((*castRulesPort)(g), p, begin, resolving)
}

func (g *spellCastingPort) AnnounceSpell(id model.ObjectID, as layers.ObjectState, ability objects.OnStack, x int, modes []int, targets [][]model.Target, division [][]int, p model.PlayerID) ([]int, error) {
	return targeting.Announce((*targetingPort)(g), id, as, ability, x, modes, targets, division, p)
}

func (g *spellCastingPort) SpellOptions(a model.Announcement, source model.ObjectID, as layers.ObjectState, you model.PlayerID, x int) Options {
	return targeting.Options((*targetingPort)(g), a, source, as, you, x)
}

func (g *spellCastingPort) IsAbility(id model.ObjectID) bool { return g.objects.IsAbility(id) }

func (g *spellCastingPort) Nameable(p model.PlayerID, source model.ObjectID, cost Cost) []model.ObjectID {
	return paying.Nameable((*payingPort)(g), p, source, cost)
}

func (g *spellCastingPort) ChooseAnnounced(id model.ObjectID, o Options, p model.PlayerID) (modes []int, targets [][]model.Target, division [][]int, ok bool) {
	return targeting.ChooseAnnounced((*targetingPort)(g), id, o, p)
}

func (g *spellCastingPort) RecordTargeted(id model.ObjectID) {
	targeting.RecordTargeted((*targetingPort)(g), id)
}

func (g *spellCastingPort) Affording(p model.PlayerID) func(id model.ObjectID, pay payment.Payment, x int) bool {
	return paying.Affording((*payingPort)(g), p)
}

func (g *spellCastingPort) AffordingUpTo(p model.PlayerID) (affords func(id model.ObjectID, pay payment.Payment, x int) bool, mana int) {
	return paying.AffordingUpTo((*payingPort)(g), p)
}

func (g *spellCastingPort) PayableLife(p model.PlayerID) int {
	return g.players.PayableLife((*playersPort)(g), p)
}

func (g *spellCastingPort) CheckAffordable(p model.PlayerID, id model.ObjectID, cost payment.Payment, x int) error {
	return paying.CheckAffordable((*payingPort)(g), p, id, cost, x)
}

func (g *spellCastingPort) ReadyProposal(p model.PlayerID, id model.ObjectID, cost payment.Payment, x int) (payment.Payment, error) {
	return paying.ReadyProposal((*payingPort)(g), p, id, cost, x)
}

func (g *spellCastingPort) PayCost(p model.PlayerID, id model.ObjectID, cost payment.Payment, x int) {
	paying.PayCost((*payingPort)(g), p, id, cost, x)
}

func (g *spellCastingPort) Move(m objects.ZoneChange) model.LeftZone {
	return zonechange.Move((*zoneChangesPort)(g), m)
}

func (g *spellCastingPort) UseUp(effect cardtext.EffectID) {
	g.effects.EndAt((*effectsPort)(g), continuous.UsedUp(effect))
}

func (g *spellCastingPort) Record(e model.Event) { g.batch.Record((*batchPort)(g), e) }
