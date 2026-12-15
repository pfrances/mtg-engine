package engine

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/rules"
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
	return g.targeting.label((*targetingPort)(g), id)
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

func (g *spellCastingPort) CheckPaid(p PlayerID, id ObjectID, form model.Form, paid []ObjectID) error {
	return g.castRules.checkPaid((*castRulesPort)(g), p, id, form, paid)
}

func (g *spellCastingPort) PaidCandidates(p PlayerID, id ObjectID, form model.Form) []ObjectID {
	return g.castRules.paidCandidates((*castRulesPort)(g), p, id, form)
}

func (g *spellCastingPort) ChooseForm(p PlayerID, begin []candidate, resolving ObjectID) CastWay {
	return g.castRules.chooseForm((*castRulesPort)(g), p, begin, resolving)
}

func (g *spellCastingPort) Sight(source ObjectID, you PlayerID, x int) targetSight {
	return &targetingView{g: (*Game)(g), source: source, you: you, x: x}
}

func (g *spellCastingPort) Announce(id ObjectID, ability objects.OnStack, choices CastChoices, p PlayerID) (CastChoices, error) {
	return g.targeting.announce((*targetingPort)(g), id, ability, choices, p)
}

func (g *spellCastingPort) Options(a model.Announcement, v targetSight, spell ObjectID) Options {
	return g.targeting.options((*targetingPort)(g), a, v, spell)
}

func (g *spellCastingPort) ChooseAnnounced(id ObjectID, o Options, p PlayerID) (modes []int, targets [][]Target, ok bool) {
	return g.targeting.chooseAnnounced((*targetingPort)(g), id, o, p)
}

func (g *spellCastingPort) RecordTargeted(id ObjectID) {
	g.targeting.recordTargeted((*targetingPort)(g), id)
}

func (g *spellCastingPort) ManaAvailable(p PlayerID) []manaSource {
	return g.mana.manaAvailable((*costsPort)(g), p)
}

func (g *spellCastingPort) CheckCost(p PlayerID, id ObjectID, pay payment, x int, sources []manaSource) error {
	return g.costs.checkCost((*costsPort)(g), p, id, pay, x, sources)
}

func (g *spellCastingPort) CanAfford(p PlayerID, id ObjectID, pay payment, x int, sources []manaSource) bool {
	return g.costs.canAfford((*costsPort)(g), p, id, pay, x, sources)
}

func (g *spellCastingPort) CheckAffordable(p PlayerID, id ObjectID, cost payment, x int) error {
	return g.mana.checkAffordable((*costsPort)(g), p, id, cost, x)
}

func (g *spellCastingPort) PayWithManaAbilities(p PlayerID, id ObjectID, cost payment, x int, irreversibleToo bool) (payment, error) {
	return g.mana.payWithManaAbilities((*costsPort)(g), p, id, cost, x, irreversibleToo)
}

func (g *spellCastingPort) PayCost(p PlayerID, id ObjectID, cost payment, x int) {
	g.costs.payCost((*costsPort)(g), p, id, cost, x)
}

func (g *spellCastingPort) SacrificeAsCost(ids ...ObjectID) {
	g.costs.sacrificeAsCost((*costsPort)(g), ids...)
}

func (g *spellCastingPort) Move(m objects.ZoneMove) model.LeftZone {
	return g.zoneChanges.move((*zoneChangesPort)(g), m)
}

func (g *spellCastingPort) UseUp(effect cardtext.EffectID) {
	g.effects.endAt((*effectsPort)(g), usedUp(effect))
}

func (g *spellCastingPort) Record(e model.Event) { g.batch.record((*batchPort)(g), e) }
