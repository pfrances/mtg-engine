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
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// spellCastingPort is the game as its casting of spells asks it.
type spellCastingPort Game

func (g *spellCastingPort) Exists(id ObjectID) bool     { return g.objects.Exists(id) }
func (g *spellCastingPort) Zone(id ObjectID) model.Zone { return g.objects.Object(id).Zone }
func (g *spellCastingPort) CommandZoneCasts(id ObjectID) int {
	return g.objects.CommandZoneCasts(id)
}
func (g *spellCastingPort) CountCommandZoneCast(id ObjectID) { g.objects.CountCommandZoneCast(id) }
func (g *spellCastingPort) ObjectIn(id ObjectID, c *layers.Characteristics, st layers.ObjectState) model.Object {
	return g.objects.ObjectIn(id, c, st)
}

func (g *spellCastingPort) Copiable(id ObjectID, form model.Form) *cardtext.Face {
	return g.layers.Copiable((*layersPort)(g), id, form)
}

func (g *spellCastingPort) View(source ObjectID, you PlayerID) model.View {
	return (*Game)(g).view(source, you)
}

func (g *spellCastingPort) Active() PlayerID            { return g.turn.Active() }
func (g *spellCastingPort) Number() int                 { return g.turn.Number() }
func (g *spellCastingPort) Step() Step                  { return g.turn.Step() }
func (g *spellCastingPort) HasPriority(p PlayerID) bool { return g.turn.HasPriority((*turnPort)(g), p) }
func (g *spellCastingPort) CanActAtSorcerySpeed(p PlayerID) bool {
	return g.turn.CanActAtSorcerySpeed((*turnPort)(g), p)
}
func (g *spellCastingPort) RetainPriority() { g.turn.RetainPriority((*turnPort)(g)) }

func (g *spellCastingPort) CheckInGame(p PlayerID) error { return (*Game)(g).checkInGame(p) }
func (g *spellCastingPort) Label(id ObjectID) string {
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

func (g *spellCastingPort) AvailableTo(id ObjectID, p PlayerID) bool {
	return g.castRules.availableTo((*castRulesPort)(g), id, p)
}

func (g *spellCastingPort) WaysThrough(id ObjectID, form model.Form, perm model.CastPermission) []costedWay {
	return g.castRules.waysThrough((*castRulesPort)(g), id, form, perm)
}

func (g *spellCastingPort) Permits(perm *rules.Rule[model.CastPermission], c model.Casting) bool {
	return g.castRules.permits((*castRulesPort)(g), perm, c)
}

func (g *spellCastingPort) CastAs(cc *castCtx, way CastWay) layers.Characteristics {
	return g.castRules.castAs((*castRulesPort)(g), cc, way)
}

func (g *spellCastingPort) CastState(id ObjectID, p PlayerID, way CastWay) layers.ObjectState {
	return g.castRules.castState((*castRulesPort)(g), id, p, way)
}

func (g *spellCastingPort) AnnounceNamed(p PlayerID, id ObjectID, cost Cost, resolving ObjectID) []ObjectID {
	return paying.AnnounceNamed((*payingPort)(g), p, id, cost, resolving)
}

func (g *spellCastingPort) ChooseForm(p PlayerID, begin []candidate, resolving ObjectID) CastWay {
	return g.castRules.chooseForm((*castRulesPort)(g), p, begin, resolving)
}

func (g *spellCastingPort) Announce(id ObjectID, ability objects.OnStack, x int, modes []int, targets [][]Target, p PlayerID) ([]int, error) {
	return targeting.Announce((*targetingPort)(g), id, ability, x, modes, targets, p)
}

func (g *spellCastingPort) Options(a model.Announcement, source ObjectID, you PlayerID, x int) Options {
	return targeting.Options((*targetingPort)(g), a, source, you, x)
}

func (g *spellCastingPort) IsAbility(id ObjectID) bool { return g.objects.IsAbility(id) }

func (g *spellCastingPort) Nameable(p PlayerID, source ObjectID, cost Cost) []ObjectID {
	return paying.Nameable((*payingPort)(g), p, source, cost)
}

func (g *spellCastingPort) ChooseAnnounced(id ObjectID, o Options, p PlayerID) (modes []int, targets [][]Target, ok bool) {
	return targeting.ChooseAnnounced((*targetingPort)(g), id, o, p)
}

func (g *spellCastingPort) RecordTargeted(id ObjectID) {
	targeting.RecordTargeted((*targetingPort)(g), id)
}

func (g *spellCastingPort) Affording(p PlayerID) func(id ObjectID, pay payment.Payment, x int) bool {
	return paying.Affording((*payingPort)(g), p)
}

func (g *spellCastingPort) CheckAffordable(p PlayerID, id ObjectID, cost payment.Payment, x int) error {
	return paying.CheckAffordable((*payingPort)(g), p, id, cost, x)
}

func (g *spellCastingPort) ReadyProposal(p PlayerID, id ObjectID, cost payment.Payment, x int) (payment.Payment, error) {
	return paying.ReadyProposal((*payingPort)(g), p, id, cost, x)
}

func (g *spellCastingPort) PayCost(p PlayerID, id ObjectID, cost payment.Payment, x int) {
	paying.PayCost((*payingPort)(g), p, id, cost, x)
}

func (g *spellCastingPort) Move(m objects.ZoneMove) model.LeftZone {
	return zonechange.Move((*zoneChangesPort)(g), m)
}

func (g *spellCastingPort) UseUp(effect cardtext.EffectID) {
	g.effects.EndAt((*effectsPort)(g), continuous.UsedUp(effect))
}

func (g *spellCastingPort) Record(e model.Event) { g.batch.Record((*batchPort)(g), e) }
