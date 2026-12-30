package engine

import (
	"mtg-engine/engine/choices"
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

// castingPort is the game as its casting asks it.
type castingPort Game

func (g *castingPort) Exists(id model.ObjectID) bool     { return g.world.Objects.Exists(id) }
func (g *castingPort) Zone(id model.ObjectID) model.Zone { return g.world.Zone(id) }
func (g *castingPort) CommandZoneCasts(id model.ObjectID) int {
	return g.world.Objects.CommandZoneCasts(id)
}
func (g *castingPort) CountCommandZoneCast(id model.ObjectID) {
	g.world.Objects.CountCommandZoneCast(id)
}
func (g *castingPort) ObjectIn(id model.ObjectID, c *layers.Characteristics, st layers.ObjectState) model.Object {
	return g.world.ObjectIn(id, c, st)
}

func (g *castingPort) Copiable(id model.ObjectID, form model.Form) *cardtext.Face {
	return g.world.Layers.Copiable((*layersPort)(g), id, form)
}

func (g *castingPort) View(source model.ObjectID, you model.PlayerID) model.View {
	return (*Game)(g).view(source, you)
}

func (g *castingPort) Active() model.PlayerID { return g.world.Turn.Active() }
func (g *castingPort) Number() int            { return g.world.Turn.Number() }
func (g *castingPort) Step() model.Step       { return g.world.Turn.Step() }
func (g *castingPort) HasPriority(p model.PlayerID) bool {
	return g.world.Turn.HasPriority((*turnPort)(g), p)
}
func (g *castingPort) CanActAtSorcerySpeed(p model.PlayerID) bool {
	return g.world.Turn.CanActAtSorcerySpeed((*turnPort)(g), p)
}
func (g *castingPort) RetainPriority()                    { (*Game)(g).retainPriority() }
func (g *castingPort) CheckInGame(p model.PlayerID) error { return (*Game)(g).checkInGame(p) }
func (g *castingPort) Label(id model.ObjectID) string {
	return label((*Game)(g), id)
}
func (g *castingPort) Choose(c choices.Choice) []choices.Option { return (*Game)(g).choose(c) }

func (g *castingPort) AnnounceNamedToPay(p model.PlayerID, id model.ObjectID, pay payment.Payment, x int, about model.ObjectID) []model.ObjectID {
	return paying.AnnounceNamedToPay((*payingPort)(g), p, id, pay, x, about)
}

func (g *castingPort) TargetingIn(c layers.Characteristics) objects.OnStack { return targetingIn(c) }

func (g *castingPort) ChooseX(p model.PlayerID, id model.ObjectID, values []int, least int) int {
	return chooseX((*Game)(g).choose, p, id, values, least)
}

func (g *castingPort) AnnounceSpell(id model.ObjectID, as layers.ObjectState, ability objects.OnStack, x int, modes []int, targets [][]model.Target, division [][]int, p model.PlayerID) ([]int, error) {
	return targeting.Announce((*targetingPort)(g), id, as, ability, x, modes, targets, division, p)
}

func (g *castingPort) SpellOptions(a model.Announcement, source model.ObjectID, as layers.ObjectState, you model.PlayerID, x int) choices.Options {
	return targeting.Options((*targetingPort)(g), a, source, as, you, x)
}

func (g *castingPort) IsAbility(id model.ObjectID) bool { return g.world.Objects.IsAbility(id) }

func (g *castingPort) NameableToPay(p model.PlayerID, id model.ObjectID, cost payment.Payment, x int) []model.ObjectID {
	return paying.NameableToPay((*payingPort)(g), p, id, cost, x)
}

func (g *castingPort) ChooseAnnounced(id model.ObjectID, o choices.Options, p model.PlayerID) (modes []int, targets [][]model.Target, division [][]int, ok bool) {
	return targeting.ChooseAnnounced((*targetingPort)(g), id, o, p)
}

func (g *castingPort) RecordTargeted(id model.ObjectID) {
	targeting.RecordTargeted((*targetingPort)(g), id)
}

func (g *castingPort) Affording(p model.PlayerID) func(id model.ObjectID, pay payment.Payment, x int) bool {
	return paying.Affording((*payingPort)(g), p)
}

func (g *castingPort) AffordingUpTo(p model.PlayerID) (affords func(id model.ObjectID, pay payment.Payment, x int) bool, mana int) {
	return paying.AffordingUpTo((*payingPort)(g), p)
}

func (g *castingPort) PayableLife(p model.PlayerID) int {
	return g.world.Players.PayableLife((*playersPort)(g), p)
}

func (g *castingPort) CheckAffordable(p model.PlayerID, id model.ObjectID, cost payment.Payment, x int) error {
	return paying.CheckAffordable((*payingPort)(g), p, id, cost, x)
}

func (g *castingPort) ReadyProposal(p model.PlayerID, id model.ObjectID, cost payment.Payment, x int) (payment.Payment, error) {
	return paying.ReadyProposal((*payingPort)(g), p, id, cost, x)
}

func (g *castingPort) PaySpellCost(p model.PlayerID, id model.ObjectID, cost payment.Payment, x int) {
	paying.PaySpellCost((*payingPort)(g), p, id, cost, x)
}

func (g *castingPort) Move(m objects.ZoneChange) model.LeftZone {
	return zonechange.Move(&g.world, (*asks)(g), m)
}

func (g *castingPort) UseUp(effect cardtext.EffectID) {
	g.world.Effects.EndAt((*effectsPort)(g), continuous.UsedUp(effect))
}

func (g *castingPort) Record(e model.Event)                   { g.world.Record(e, (*asks)(g)) }
func (g *castingPort) Hand(p model.PlayerID) []model.ObjectID { return g.world.Objects.Hand(p) }
func (g *castingPort) Graveyard(p model.PlayerID) []model.ObjectID {
	return g.world.Graveyard(p)
}

func (g *castingPort) CommandZone(p model.PlayerID) []model.ObjectID {
	return g.world.Objects.CommandZone(p)
}

func (g *castingPort) Exiled() []model.ObjectID                  { return g.world.Objects.Exiled() }
func (g *castingPort) Library(p model.PlayerID) []model.ObjectID { return g.world.Objects.Library(p) }
func (g *castingPort) Entry(id model.ObjectID) *cardtext.Entry   { return g.world.Objects.Entry(id) }
func (g *castingPort) Owner(id model.ObjectID) model.PlayerID    { return g.world.Owner(id) }
func (g *castingPort) OnTopOfLibrary(id model.ObjectID) bool {
	return g.world.Objects.OnTopOfLibrary(id)
}

func (g *castingPort) CeasedToExist(id model.ObjectID) bool {
	return g.world.Objects.Object(id).CeasedToExist
}

func (g *castingPort) CharacteristicsIn(id model.ObjectID, st layers.ObjectState) layers.Characteristics {
	return (*Game)(g).characteristicsIn(id, st)
}

func (g *castingPort) RulesEffects() []rules.Effect { return rules.EffectsInForce((*rulesPort)(g)) }

func (g *castingPort) Lazy(id model.ObjectID) rules.LazyObject {
	return rules.Lazy((*rulesPort)(g), id)
}

func (g *castingPort) ObjectWith(id model.ObjectID, c layers.Characteristics) model.Object {
	return g.world.ObjectWith(id, c)
}

func (g *castingPort) SpellsCastChanged()            { g.world.Layers.ChangedIfRead(layers.SpellsCast) }
func (g *castingPort) Name(id model.ObjectID) string { return (*Game)(g).name(id) }
func (g *castingPort) ChecksCards() bool             { return g.checks.Cards }
func (g *castingPort) Report(err error)              { g.checks.Report(err) }

func (g *castingPort) FaceDown(id model.ObjectID) bool {
	return g.world.Objects.Object(id).Facing != layers.FaceUp
}
