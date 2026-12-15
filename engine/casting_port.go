package engine

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// castingPort is the game as its cast rules and activation mechanics ask it.
type castingPort Game

func (g *castingPort) Hand(p PlayerID) []ObjectID        { return g.objects.Hand(p) }
func (g *castingPort) Graveyard(p PlayerID) []ObjectID   { return g.objects.Graveyard(p) }
func (g *castingPort) CommandZone(p PlayerID) []ObjectID { return g.objects.CommandZone(p) }
func (g *castingPort) Exiled() []ObjectID                { return g.objects.Exiled() }
func (g *castingPort) Library(p PlayerID) []ObjectID     { return g.objects.Library(p) }
func (g *castingPort) Battlefield() []ObjectID           { return g.objects.Battlefield() }
func (g *castingPort) Entry(id ObjectID) *cardtext.Entry { return g.objects.Entry(id) }
func (g *castingPort) Zone(id ObjectID) model.Zone       { return g.objects.Object(id).Zone }
func (g *castingPort) Owner(id ObjectID) PlayerID        { return g.objects.Owner(id) }
func (g *castingPort) OnTopOfLibrary(id ObjectID) bool   { return g.objects.OnTopOfLibrary(id) }
func (g *castingPort) InCommandZone(id ObjectID, p PlayerID) bool {
	return g.objects.InZone(id, zoneCommand, p)
}
func (g *castingPort) IsCommander(id ObjectID) bool { return g.objects.IsCommander(id) }
func (g *castingPort) Gone(id ObjectID) bool        { return g.objects.Object(id).Gone }
func (g *castingPort) IsAbility(id ObjectID) bool   { return g.objects.IsAbility(id) }
func (g *castingPort) LoyaltyActivatedTurn(id ObjectID) int {
	return g.objects.Object(id).LoyaltyActivatedTurn()
}

func (g *castingPort) SetLoyaltyActivatedTurn(id ObjectID, turn int) {
	g.objects.SetLoyaltyActivatedTurn(id, turn)
}
func (g *castingPort) SetX(id ObjectID, x int)              { g.objects.SetX(id, x) }
func (g *castingPort) SetPaid(id ObjectID, paid []ObjectID) { g.objects.SetPaid(id, paid) }

func (g *castingPort) Copiable(id ObjectID, form model.Form) *cardtext.Face {
	return g.layers.Copiable((*layersPort)(g), id, form)
}

func (g *castingPort) Characteristics(id ObjectID) layers.Characteristics {
	return (*Game)(g).characteristics(id)
}

func (g *castingPort) CharacteristicsIn(id ObjectID, st layers.ObjectState) layers.Characteristics {
	return (*Game)(g).characteristicsIn(id, st)
}
func (g *castingPort) Controller(id ObjectID) PlayerID { return (*Game)(g).controller(id) }
func (g *castingPort) Controls(p PlayerID, id ObjectID) bool {
	return (*Game)(g).permanentControlledBy(p, id) != nil
}

func (g *castingPort) LandsPlayed(p PlayerID) int { return g.players.LandsPlayed(p) }
func (g *castingPort) PlayedLand(p PlayerID)      { g.players.PlayedLand(p) }

func (g *castingPort) Active() PlayerID            { return g.turn.Active() }
func (g *castingPort) Number() int                 { return g.turn.Number() }
func (g *castingPort) Step() Step                  { return g.turn.Step() }
func (g *castingPort) HasPriority(p PlayerID) bool { return g.turn.HasPriority((*turnPort)(g), p) }
func (g *castingPort) CanActAtSorcerySpeed(p PlayerID) bool {
	return g.turn.CanActAtSorcerySpeed((*turnPort)(g), p)
}
func (g *castingPort) RetainPriority() { g.turn.RetainPriority((*turnPort)(g)) }

func (g *castingPort) PutAbility(source ObjectID, ability objects.OnStack, controller PlayerID) ObjectID {
	return g.zoneChanges.putAbility((*zoneChangesPort)(g), source, ability, controller)
}

func (g *castingPort) SetTapped(id ObjectID, tapped bool) {
	g.zoneChanges.setTapped((*zoneChangesPort)(g), id, tapped)
}

func (g *castingPort) Move(m objects.ZoneMove) model.LeftZone {
	return g.zoneChanges.move((*zoneChangesPort)(g), m)
}

func (g *castingPort) Label(id ObjectID) string { return g.targeting.label((*targetingPort)(g), id) }
func (g *castingPort) Announce(source ObjectID, a *cardtext.ActivatedDef, choices CastChoices, p PlayerID) (CastChoices, error) {
	return g.targeting.announce((*targetingPort)(g), source, a, choices, p)
}

func (g *castingPort) SacrificeCandidates(p PlayerID, source ObjectID, c Cost) []ObjectID {
	return g.costs.sacrificeCandidates((*costsPort)(g), p, source, c)
}

func (g *castingPort) CheckNamed(p PlayerID, source ObjectID, cost Cost, paid []ObjectID) error {
	return g.costs.checkNamed((*costsPort)(g), p, source, cost, paid)
}

func (g *castingPort) CheckAffordable(p PlayerID, id ObjectID, cost payment, x int) error {
	return g.mana.checkAffordable((*costsPort)(g), p, id, cost, x)
}

func (g *castingPort) AnnounceCounters(p PlayerID, id ObjectID, cost payment) payment {
	return g.costs.announceCounters((*costsPort)(g), p, id, cost)
}

func (g *castingPort) PayWithManaAbilities(p PlayerID, id ObjectID, cost payment, x int, irreversibleToo bool) (payment, error) {
	return g.mana.payWithManaAbilities((*costsPort)(g), p, id, cost, x, irreversibleToo)
}

func (g *castingPort) PayCost(p PlayerID, id ObjectID, cost payment, x int) {
	g.costs.payCost((*costsPort)(g), p, id, cost, x)
}

func (g *castingPort) SacrificeAsCost(ids ...ObjectID) {
	g.costs.sacrificeAsCost((*costsPort)(g), ids...)
}

func (g *castingPort) CastThisTurn() []spellCast { return g.castThisTurn }
func (g *castingPort) CastAs(cc *castCtx, way CastWay) layers.Characteristics {
	return (*Game)(g).castAs(cc, way)
}

func (g *castingPort) LandFaces(cc *castCtx) []model.Form { return g.castRules.landFaces(g, cc) }
func (g *castingPort) FormsFrom(id ObjectID) []model.Form { return g.castRules.formsFrom(g, id) }

func (g *castingPort) CastSpell(p PlayerID, id ObjectID, choices CastChoices, mode castMode) error {
	return (*Game)(g).castSpell(p, id, choices, mode)
}

func (g *castingPort) SetChoices(id ObjectID, modes []int, targets [][]Target) {
	(*Game)(g).setChoices(id, modes, targets)
}

func (g *castingPort) RulesEffectsInto(dst []rules.Effect) []rules.Effect {
	return (*Game)(g).rulesEffectsInto(dst)
}

func (g *castingPort) View(source ObjectID, you PlayerID) model.View {
	return (*Game)(g).view(source, you)
}

func (g *castingPort) GameView(you PlayerID) view { return (*Game)(g).viewValue(0, you) }

func (g *castingPort) Matcher(source ObjectID, you PlayerID) func(*ObjectFilter, ObjectID) bool {
	return (*Game)(g).view(source, you).matches
}
func (g *castingPort) Lazy(id ObjectID) rules.LazyObject { return (*Game)(g).lazyObject(id) }
func (g *castingPort) ObjectWith(id ObjectID, c layers.Characteristics) model.Object {
	return (*Game)(g).objectWith(id, c)
}
func (g *castingPort) CheckInGame(p PlayerID) error { return (*Game)(g).checkInGame(p) }
func (g *castingPort) Choose(c Choice) []Option     { return (*Game)(g).choose(c) }
func (g *castingPort) Name(id ObjectID) string      { return (*Game)(g).Name(id) }
func (g *castingPort) ChecksCards() bool            { return g.checks.Cards }
func (g *castingPort) Report(err error)             { g.checks.Report(err) }
