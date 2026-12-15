package engine

import (
	"iter"
	"math/rand/v2"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/replacement"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// A port is the game, or the writer of its fingerprint, as a mechanic asks it: each method makes one call, or one read of the game's own state, with no branch, loop or write, as a rule belongs to a mechanic (docs/engine.md).

// playersPort is the game as its players ask it about the rules in force (119.7, 119.8).
type playersPort Game

func (g *playersPort) CantGainLife(p PlayerID) bool {
	return isRuledFor[model.CantGainLife]((*Game)(g), p)
}

func (g *playersPort) CantLoseLife(p PlayerID) bool {
	return isRuledFor[model.CantLoseLife]((*Game)(g), p)
}

// rulesPort is the game as the rules in force are read from it.
type rulesPort Game

func (g *rulesPort) View(source ObjectID, you PlayerID) model.View {
	return (*Game)(g).view(source, you)
}
func (g *rulesPort) Zone(id ObjectID) model.Zone     { return g.objects.Object(id).Zone }
func (g *rulesPort) Object(id ObjectID) model.Object { return (*Game)(g).objectOf(id) }

// replacementPort is the game as the replacement of an event asks it.
type replacementPort Game

func (g *replacementPort) Kept() *replacement.Before  { return g.batch.readBefore() }
func (g *replacementPort) Keep(b *replacement.Before) { g.batch.keepBefore(b) }
func (g *replacementPort) Battlefield() []ObjectID    { return g.objects.Battlefield() }

func (g *replacementPort) AppendResolutions(rs []replacement.Scoped) []replacement.Scoped {
	return g.effects.appendReplacements(rs)
}

func (g *replacementPort) Zone(id ObjectID) model.Zone { return g.objects.Object(id).Zone }
func (g *replacementPort) State(id ObjectID) layers.ObjectState {
	return g.objects.Object(id).ObjectState
}
func (g *replacementPort) Owner(id ObjectID) PlayerID   { return g.objects.Owner(id) }
func (g *replacementPort) IsCommander(id ObjectID) bool { return g.objects.IsCommander(id) }
func (g *replacementPort) CastReplacements(id ObjectID) []replacement.Of[model.ProposedMove] {
	return g.objects.Object(id).Cast().Replacements
}

func (g *replacementPort) CharacteristicsIn(id ObjectID, st layers.ObjectState) layers.Characteristics {
	return (*Game)(g).characteristicsIn(id, st)
}

func (g *replacementPort) WatchesItselfIn(id ObjectID, form model.Form) bool {
	return g.layers.Copiable((*layerInput)(g), id, form).WatchesItself
}

func (g *replacementPort) CopiedFace(as *model.EntersAsCopy) *cardtext.Face {
	return (*Game)(g).copiedFace(as)
}

func (g *replacementPort) WatchesItself(id ObjectID) bool {
	return g.layers.Copiable((*layerInput)(g), id, g.objects.Object(id).Form).WatchesItself
}

func (g *replacementPort) Characteristics(id ObjectID) layers.Characteristics {
	return (*Game)(g).characteristics(id)
}
func (g *replacementPort) Controller(id ObjectID) PlayerID { return (*Game)(g).controller(id) }

func (g *replacementPort) Active() PlayerID                 { return g.turn.Active() }
func (g *replacementPort) APNAPRank(active, p PlayerID) int { return g.players.APNAPRank(active, p) }

func (g *replacementPort) View(source ObjectID, you PlayerID) model.View {
	return (*Game)(g).view(source, you)
}

func (g *replacementPort) Replacing(source ObjectID, you PlayerID, affected ObjectID) model.Replacing {
	return &applying{view: (*Game)(g).viewValue(source, you), affected: affected}
}

func (g *replacementPort) Chosen(c Choice) []int { return (*Game)(g).chosen(c) }

func (g *replacementPort) HasEffect(id cardtext.EffectID) bool {
	_, ok := g.effects.effectIndex(id)
	return ok
}
func (g *replacementPort) ShieldLeft(from cardtext.EffectID) int { return g.effects.shieldLeft(from) }
func (g *replacementPort) ReduceShield(from cardtext.EffectID, n int) {
	g.effects.reduceShield((*effectsPort)(g), from, n)
}

// mechanicWriter is the fingerprint's writer as the mechanics write their state in it, a method for each kind of value.
type mechanicWriter writer

func (w *mechanicWriter) Num(n int)                     { (*writer)(w).num(n) }
func (w *mechanicWriter) Flag(v bool)                   { (*writer)(w).flag(v) }
func (w *mechanicWriter) Mana(m Mana)                   { ints((*writer)(w), m[:]) }
func (w *mechanicWriter) Counters(c model.Counters)     { (*writer)(w).counters(c) }
func (w *mechanicWriter) Open()                         { (*writer)(w).open() }
func (w *mechanicWriter) Close()                        { (*writer)(w).close() }
func (w *mechanicWriter) Line(part string)              { (*writer)(w).line(part) }
func (w *mechanicWriter) LineOf(part string, index int) { (*writer)(w).lineOf(part, index) }
func (w *mechanicWriter) Effect(e *effect)              { (*writer)(w).effect(e) }
func (w *mechanicWriter) Designation(d *designation)    { (*writer)(w).designation(d) }
func (w *mechanicWriter) Bits(s uint64)                 { (*writer)(w).bits(s) }
func (w *mechanicWriter) Pending(p *pendingTrigger)     { (*writer)(w).pending(p) }
func (w *mechanicWriter) Delayed(d *delayedTriggeredAbility) {
	(*writer)(w).delayed(d)
}
func (w *mechanicWriter) Event(e model.Event)          { (*writer)(w).event(e) }
func (w *mechanicWriter) Before(b *replacement.Before) { (*writer)(w).before(b) }
func (w *mechanicWriter) PlayerIDs(ids []PlayerID)     { ints((*writer)(w), ids) }
func (w *mechanicWriter) ObjectIDs(ids []ObjectID)     { ints((*writer)(w), ids) }
func (w *mechanicWriter) Ints(ns []int)                { ints((*writer)(w), ns) }
func (w *mechanicWriter) Text(s string)                { (*writer)(w).text(s) }
func (w *mechanicWriter) SeenBy(source ObjectID, you PlayerID) {
	(*writer)(w).seenBy(source, you)
}
func (w *mechanicWriter) Face(f *cardtext.Face)    { (*writer)(w).face(f) }
func (w *mechanicWriter) Parts(p *cardtext.Parts)  { (*writer)(w).parts(p) }
func (w *mechanicWriter) Targets(targets []Target) { (*writer)(w).targets(targets) }
func (w *mechanicWriter) MoveReplacements(rs []replacement.Of[model.ProposedMove]) {
	(*writer)(w).moveReplacements(rs)
}
func (w *mechanicWriter) Triggering(t *model.Triggering) { (*writer)(w).triggering(t) }
func (w *mechanicWriter) Characteristics(c *layers.Characteristics) {
	(*writer)(w).characteristics(c)
}

// turnPort is the game as its turn asks it.
type turnPort Game

func (g *turnPort) Count() PlayerID                { return g.players.Count() }
func (g *turnPort) InGame(p PlayerID) bool         { return g.players.InGame(p) }
func (g *turnPort) InGameCount() int               { return g.players.InGameCount() }
func (g *turnPort) SeatAfter(p PlayerID) PlayerID  { return g.players.SeatAfter(p) }
func (g *turnPort) NextInGame(p PlayerID) PlayerID { return g.players.NextInGame(p) }

func (g *turnPort) Over() bool      { return g.sba.isOver() }
func (g *turnPort) Waiting() bool   { return g.waiting != nil }
func (g *turnPort) Declaring() bool { return g.combat.AwaitsDeclaration() }

func (g *turnPort) Resolving() bool  { return g.resolving }
func (g *turnPort) ResolveTop()      { (*Game)(g).resolveTop() }
func (g *turnPort) StackEmpty() bool { return g.objects.StackEmpty() }

func (g *turnPort) BeforePriority() (acted, restart bool) {
	return g.sba.beforePriority((*stateBasedActionsPort)(g))
}

func (g *turnPort) ResetLandsPlayed(p PlayerID)    { g.players.ResetLandsPlayed(p) }
func (g *turnPort) TurnBegan(p PlayerID, turn int) { g.players.TurnBegan(p, turn) }
func (g *turnPort) EmptyPools()                    { g.players.EmptyPools() }
func (g *turnPort) ResetSpellsCast()               { g.castThisTurn.reset() }
func (g *turnPort) LayersChanged()                 { g.settling.layersChanged((*settlingPort)(g)) }
func (g *turnPort) StepBegan(s Step, active PlayerID) {
	g.batch.record((*batchPort)(g), model.StepBegan{Step: s, Active: active})
}

func (g *turnPort) TurnWouldHaveBegun(p PlayerID) {
	g.effects.endAt((*effectsPort)(g), turnWouldHaveBegun(p))
}
func (g *turnPort) TurnBegins(p PlayerID) { g.effects.endAt((*effectsPort)(g), turnBegins(p)) }
func (g *turnPort) Cleanup(active PlayerID, turn int) {
	g.effects.endAt((*effectsPort)(g), cleanupOf(active, turn))
}

func (g *turnPort) PhaseInAfterLeft(left, next PlayerID) { g.objects.PhaseInAfterLeft(left, next) }
func (g *turnPort) PhaseInUnder(p PlayerID)              { g.phasing.phaseInUnder((*phasingPort)(g), p) }

func (g *turnPort) BeginSimultaneous() { g.batch.begin() }
func (g *turnPort) EndSimultaneous()   { g.batch.end((*batchPort)(g)) }

func (g *turnPort) BeginAttackDeclaration() { g.combat.BeginAttackDeclaration((*combatPort)(g)) }
func (g *turnPort) BeginBlockDeclaration()  { g.combat.BeginBlockDeclaration((*combatPort)(g)) }
func (g *turnPort) BeginDamageStep()        { g.combat.BeginDamageStep((*combatPort)(g)) }
func (g *turnPort) DealCombatDamage()       { g.combat.DealCombatDamage((*combatPort)(g)) }
func (g *turnPort) EndCombat()              { g.combat.End() }
func (g *turnPort) HasAttackers() bool      { return g.combat.HasAttackers() }
func (g *turnPort) InFirstDamageStep() bool { return g.combat.InFirstDamageStep() }

func (g *turnPort) Untap(p PlayerID) { g.permanents.untap((*permanentsPort)(g), p) }
func (g *turnPort) Draw(p PlayerID)  { g.library.draw((*libraryPort)(g), p) }
func (g *turnPort) DiscardToHandSize(p PlayerID) {
	g.library.discardToMaximumHandSize((*libraryPort)(g), p)
}
func (g *turnPort) RemoveDamage() { g.objects.RemoveDamage() }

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

// countersPort is the game as its counters ask it.
type countersPort Game

func (g *countersPort) Known(id ObjectID) bool                { return g.objects.Known(id) }
func (g *countersPort) IsPlayer(p PlayerID) bool              { return g.players.IsPlayer(p) }
func (g *countersPort) Battlefield() []ObjectID               { return g.objects.Battlefield() }
func (g *countersPort) CountersOn(id ObjectID) model.Counters { return g.objects.Object(id).Counters }
func (g *countersPort) SetCounters(id ObjectID, kind CounterKind, n int) {
	g.objects.SetCounters(id, kind, n)
}
func (g *countersPort) StampKeywordCounters(id ObjectID, kind CounterKind, at cardtext.Timestamp) {
	g.objects.StampCounters(id, kind, at)
}
func (g *countersPort) UnstampKeywordCounters(id ObjectID, kind CounterKind) {
	g.objects.UnstampCounters(id, kind)
}

func (g *countersPort) Count() PlayerID                    { return g.players.Count() }
func (g *countersPort) InGame(p PlayerID) bool             { return g.players.InGame(p) }
func (g *countersPort) Counters(p PlayerID) model.Counters { return g.players.Counters(p) }
func (g *countersPort) AddCounters(p PlayerID, kind CounterKind, n int) {
	g.players.AddCounters(p, kind, n)
}

func (g *countersPort) Tick() cardtext.Timestamp { return g.layers.Tick() }
func (g *countersPort) LayersChanged()           { g.settling.layersChanged((*settlingPort)(g)) }

func (g *countersPort) BeginSimultaneous()   { g.batch.begin() }
func (g *countersPort) EndSimultaneous()     { g.batch.end((*batchPort)(g)) }
func (g *countersPort) Record(e model.Event) { g.batch.record((*batchPort)(g), e) }

func (g *countersPort) Replacements(p model.ProposedCounters) []replacement.Of[model.ProposedCounters] {
	return replacement.For((*replacementPort)(g), p)
}

func (g *countersPort) Replace(r replacement.Process[model.ProposedCounters]) model.ProposedCounters {
	return replacement.Replace((*replacementPort)(g), r)
}

func (g *countersPort) ReplaceAll(rs []replacement.Process[model.ProposedCounters]) {
	replacement.ReplaceAll((*replacementPort)(g), rs)
}

func (g *countersPort) ProliferateReplacements(p model.ProposedProliferate) []replacement.Of[model.ProposedProliferate] {
	return replacement.For((*replacementPort)(g), p)
}

func (g *countersPort) ReplaceProliferate(r replacement.Process[model.ProposedProliferate]) model.ProposedProliferate {
	return replacement.Replace((*replacementPort)(g), r)
}

func (g *countersPort) CantGetCountersRules() []rules.Rule[model.CantGetCounters] {
	return rulesInForceOf[model.CantGetCounters]((*Game)(g))
}

func (g *countersPort) CantHaveCountersPutRules() []rules.Rule[model.CantHaveCountersPut] {
	return rulesInForceOf[model.CantHaveCountersPut]((*Game)(g))
}

func (g *countersPort) Object(id ObjectID) model.Object { return (*Game)(g).objectOf(id) }
func (g *countersPort) Choose(c Choice) []Option        { return (*Game)(g).choose(c) }

// damagePort is the game as its damage asks it.
type damagePort Game

func (g *damagePort) HasLeft(p PlayerID) bool { return g.players.HasLeft(p) }
func (g *damagePort) InGame(p PlayerID) bool  { return g.players.InGame(p) }
func (g *damagePort) GainLife(p PlayerID, n int) {
	g.players.GainLife((*playersPort)(g), p, n)
}

func (g *damagePort) LoseLife(p PlayerID, n int) {
	g.players.LoseLife((*playersPort)(g), p, n)
}

func (g *damagePort) AddCommanderDamage(p PlayerID, commander CardID, n int) {
	g.players.AddCommanderDamage(p, commander, n)
}

func (g *damagePort) IsCommander(id ObjectID) bool          { return g.objects.IsCommander(id) }
func (g *damagePort) Card(id ObjectID) CardID               { return g.objects.Object(id).Card() }
func (g *damagePort) CountersOn(id ObjectID) model.Counters { return g.objects.Object(id).Counters }
func (g *damagePort) MarkDamage(id ObjectID, n int)         { g.objects.MarkDamage(id, n) }
func (g *damagePort) MarkDeathtouched(id ObjectID)          { g.objects.MarkDeathtouched(id) }

func (g *damagePort) Keywords(id ObjectID) model.KeywordSet {
	return (*Game)(g).characteristics(id).Keywords
}
func (g *damagePort) Toxic(id ObjectID) int           { return (*Game)(g).totalToxic(id) }
func (g *damagePort) Controller(id ObjectID) PlayerID { return (*Game)(g).controller(id) }
func (g *damagePort) Types(id ObjectID) TypeSet       { return (*Game)(g).characteristics(id).Types }
func (g *damagePort) IsCreature(id ObjectID) bool     { return (*Game)(g).isCreature(id) }

func (g *damagePort) GiveCounters(putter, p PlayerID, c model.Counters) {
	g.counters.giveCounters((*countersPort)(g), putter, p, c)
}

func (g *damagePort) PutCountersOn(putter PlayerID, id ObjectID, c model.Counters) {
	g.counters.putCountersOn((*countersPort)(g), putter, id, c)
}

func (g *damagePort) RemoveCounters(id ObjectID, kind CounterKind, n int) {
	g.counters.removeCounters((*countersPort)(g), id, kind, n)
}

func (g *damagePort) BeginSimultaneous()   { g.batch.begin() }
func (g *damagePort) EndSimultaneous()     { g.batch.end((*batchPort)(g)) }
func (g *damagePort) Record(e model.Event) { g.batch.record((*batchPort)(g), e) }

func (g *damagePort) Replacements(d model.ProposedDamage) []replacement.Of[model.ProposedDamage] {
	return replacement.For((*replacementPort)(g), d)
}

func (g *damagePort) ReplaceAll(rs []replacement.Process[model.ProposedDamage]) {
	replacement.ReplaceAll((*replacementPort)(g), rs)
}

func (g *damagePort) CantBePreventedRules() []rules.Rule[model.DamageCantBePrevented] {
	return rulesInForceOf[model.DamageCantBePrevented]((*Game)(g))
}

func (g *damagePort) ChooseShielded(events []replacement.Process[model.ProposedDamage]) {
	g.effects.chooseShielded((*effectsPort)(g), events)
}

// batchPort is the game as its batch of events asks it.
type batchPort Game

func (g *batchPort) Unwinding() bool { return g.driver.stopping }
func (g *batchPort) CollectTriggered(events []model.Event) {
	g.triggers.collectTriggered((*triggersPort)(g), events)
}
func (g *batchPort) UnattachFrom(hosts []ObjectID) {
	g.attachment.unattachFrom((*attachmentPort)(g), hosts)
}
func (g *batchPort) Unsettled() bool { return g.settling.isUnsettled() }
func (g *batchPort) Settle()         { g.settling.settle((*settlingPort)(g)) }

// settlingPort is the game as settling asks it.
type settlingPort Game

func (g *settlingPort) BeginSimultaneous() { g.batch.begin() }
func (g *settlingPort) EndSimultaneous()   { g.batch.end((*batchPort)(g)) }

func (g *settlingPort) Changed()     { g.layers.Changed() }
func (g *settlingPort) BatchCloses() { g.effects.endAt((*effectsPort)(g), batchCloses()) }

func (g *settlingPort) ControlChanged() bool { return g.layers.Summary((*layerInput)(g)).Control }
func (g *settlingPort) RecomputeControl(what string) {
	g.layers.RecomputeControl((*layerInput)(g), what)
}

func (g *settlingPort) BattlefieldLayers() []layers.Row {
	return g.layers.BattlefieldLayers((*layerInput)(g))
}

func (g *settlingPort) GivenWhilePhasedOut(id ObjectID) (PlayerID, bool) {
	return g.layers.GivenWhilePhasedOut((*layerInput)(g), id)
}

func (g *settlingPort) Controller(id ObjectID) PlayerID { return (*Game)(g).controller(id) }
func (g *settlingPort) PhasedOutController(id ObjectID) PlayerID {
	return g.layers.PhasedOutController((*layerInput)(g), id)
}

func (g *settlingPort) IsPermanent(id ObjectID) bool       { return g.objects.Permanent(id) != nil }
func (g *settlingPort) IsPhasedOut(id ObjectID) bool       { return g.objects.IsPhasedOut(id) }
func (g *settlingPort) RawController(id ObjectID) PlayerID { return g.objects.Object(id).Controller }
func (g *settlingPort) SetEnteredTurn(id ObjectID, turn int) {
	g.objects.SetEnteredTurn(id, turn)
}

func (g *settlingPort) HasLeft(p PlayerID) bool      { return g.players.HasLeft(p) }
func (g *settlingPort) Number() int                  { return g.turn.Number() }
func (g *settlingPort) RemoveFromCombat(id ObjectID) { g.combat.RemoveFromCombat(id) }
func (g *settlingPort) RemoveWhatStoppedBeing()      { g.combat.RemoveWhatStoppedBeing((*combatPort)(g)) }

func (g *settlingPort) RecomputesControlChanges() bool {
	return (*Game)(g).recomputes(&g.sampled.controlChanges)
}

func (g *settlingPort) KnowTogether(ids []ObjectID) {
	g.zoneChanges.knowTogether((*zoneChangesPort)(g), ids)
}
func (g *settlingPort) Exile(id ObjectID) {
	g.zoneChanges.move((*zoneChangesPort)(g), objects.ZoneMove{ID: id, Enters: layers.ObjectState{Zone: zoneExile}})
}

func (g *settlingPort) ExilePhasedOut(id ObjectID) {
	g.zoneChanges.move((*zoneChangesPort)(g), objects.ZoneMove{ID: id, Enters: layers.ObjectState{Zone: zoneExile}, OfPhasedOut: true})
}

// layerInput is the game as its layers ask it.
type layerInput Game

func (g *layerInput) Battlefield() []ObjectID           { return g.objects.Battlefield() }
func (g *layerInput) PhasedOut() []ObjectID             { return g.objects.PhasedOut() }
func (g *layerInput) Object(id ObjectID) *layers.Object { return &g.objects.Object(id).Object }
func (g *layerInput) Owner(id ObjectID) PlayerID        { return g.objects.Owner(id) }
func (g *layerInput) EffectCount() int                  { return g.effects.count() }
func (g *layerInput) Effect(i int) *layers.Effect       { return g.effects.layered(i) }
func (g *layerInput) InGame(p PlayerID) bool            { return g.players.InGame(p) }
func (g *layerInput) Checks() (int, func(err error))    { return g.checks.RecomputeEvery, g.checks.Report }

func (g *layerInput) ObjectIn(id ObjectID, c *layers.Characteristics, st layers.ObjectState) model.Object {
	return g.objects.ObjectIn(id, c, st)
}

func (g *layerInput) Indicates(filter func(v model.View, o model.Object) bool, v model.View, id ObjectID, c *layers.Characteristics, st layers.ObjectState) bool {
	return g.objects.Indicates(filter, v, id, c, st)
}

func (g *layerInput) View(v model.View, source ObjectID, you PlayerID, table []layers.Row) model.View {
	return (*Game)(g).viewOfTable(v, source, you, table)
}

// effectsPort is the game as its effects ask it.
type effectsPort Game

func (g *effectsPort) Exists(id ObjectID) bool      { return g.objects.Exists(id) }
func (g *effectsPort) IsPermanent(id ObjectID) bool { return g.objects.Permanent(id) != nil }
func (g *effectsPort) IDs() ObjectID                { return g.objects.IDs() }
func (g *effectsPort) Zone(id ObjectID) model.Zone  { return g.objects.Object(id).Zone }
func (g *effectsPort) Matcher(source ObjectID, you PlayerID) scopeMatcher {
	return (*effectsView)((*Game)(g).view(source, you))
}

func (g *effectsPort) Number() int { return g.turn.Number() }
func (g *effectsPort) CanApply(source ObjectID, r model.ScopedRulesMod) bool {
	return (*Game)(g).checkCasting(source, r)
}
func (g *effectsPort) Tick() cardtext.Timestamp { return g.layers.Tick() }

func (g *effectsPort) LayersChanged()     { g.settling.layersChanged((*settlingPort)(g)) }
func (g *effectsPort) BeginSimultaneous() { g.batch.begin() }
func (g *effectsPort) EndSimultaneous()   { g.batch.end((*batchPort)(g)) }

func (g *effectsPort) BattlefieldLayers() []layers.Row {
	return g.layers.BattlefieldLayers((*layerInput)(g))
}

func (g *effectsPort) ViewOfTable(source ObjectID, you PlayerID, table []layers.Row) model.View {
	return (*Game)(g).viewOfTable(nil, source, you, table)
}

func (g *effectsPort) View(source ObjectID, you PlayerID) model.View {
	return (*Game)(g).view(source, you)
}
func (g *effectsPort) Controller(id ObjectID) PlayerID  { return (*Game)(g).controller(id) }
func (g *effectsPort) Active() PlayerID                 { return g.turn.Active() }
func (g *effectsPort) APNAPRank(active, p PlayerID) int { return g.players.APNAPRank(active, p) }
func (g *effectsPort) Chosen(c Choice) []int            { return (*Game)(g).chosen(c) }

func (g *effectsPort) HandSizeRules() []rules.Rule[model.HandSizeRule] {
	return rulesInForceOf[model.HandSizeRule]((*Game)(g))
}

func (g *effectsPort) PlayerKeywordRules() []rules.Rule[model.PlayerKeywords] {
	return rulesInForceOf[model.PlayerKeywords]((*Game)(g))
}

func (g *effectsPort) SpendManaRules() []rules.Rule[model.SpendMana] {
	return rulesInForceOf[model.SpendMana]((*Game)(g))
}

// effectsView is a view as the effects ask it: a type of its own, so that the views cards are given have no such method.
type effectsView view

func (v *effectsView) Matches(f *ObjectFilter, id ObjectID) bool { return (*view)(v).matches(f, id) }

// attachmentPort is the game as the attaching of Auras and Equipment asks it.
type attachmentPort Game

func (g *attachmentPort) IsPermanent(id ObjectID) bool    { return g.objects.Permanent(id) != nil }
func (g *attachmentPort) AttachedTo(id ObjectID) ObjectID { return g.objects.Object(id).AttachedTo }
func (g *attachmentPort) Battlefield() []ObjectID         { return g.objects.Battlefield() }
func (g *attachmentPort) Zone(id ObjectID) model.Zone     { return g.objects.Object(id).Zone }
func (g *attachmentPort) State(id ObjectID) layers.ObjectState {
	return g.objects.Object(id).ObjectState
}

func (g *attachmentPort) AlternativeCost(id ObjectID) model.AlternativeCostKind {
	return g.objects.Object(id).Cast().AlternativeCost
}
func (g *attachmentPort) SetAttachedTo(id, to ObjectID) { g.objects.SetAttachedTo(id, to) }
func (g *attachmentPort) EndBestow(id ObjectID)         { g.objects.EndBestow(id) }
func (g *attachmentPort) Restamp(id ObjectID)           { (*Game)(g).restamp(id) }

func (g *attachmentPort) Controller(id ObjectID) PlayerID { return (*Game)(g).controller(id) }
func (g *attachmentPort) Types(id ObjectID) TypeSet       { return (*Game)(g).characteristics(id).Types }
func (g *attachmentPort) Characteristics(id ObjectID) layers.Characteristics {
	return (*Game)(g).characteristics(id)
}

func (g *attachmentPort) CharacteristicsIn(id ObjectID, st layers.ObjectState) layers.Characteristics {
	return (*Game)(g).characteristicsIn(id, st)
}

func (g *attachmentPort) Matcher(source ObjectID, you PlayerID) enchantMatcher {
	return (*attachmentView)((*Game)(g).view(source, you))
}

func (g *attachmentPort) ChangingLayers() func() {
	return g.settling.changingLayers((*settlingPort)(g))
}
func (g *attachmentPort) Before() *replacement.Before {
	return replacement.BeforeEvent((*replacementPort)(g))
}
func (g *attachmentPort) Choose(c Choice) []Option { return (*Game)(g).choose(c) }
func (g *attachmentPort) Move(m objects.ZoneMove) model.LeftZone {
	return g.zoneChanges.move((*zoneChangesPort)(g), m)
}

// attachmentView is a view as the attaching asks it: a type of its own, so that the views cards are given have no such method.
type attachmentView view

func (v *attachmentView) AllowsEnchanting(f *ObjectFilter, id ObjectID) bool {
	return (*view)(v).matches(f, id)
}

// triggersPort is the game as its triggered abilities ask it.
type triggersPort Game

func (g *triggersPort) ChecksCards() bool       { return g.checks.Cards }
func (g *triggersPort) Name(id ObjectID) string { return (*Game)(g).Name(id) }
func (g *triggersPort) Report(err error)        { g.checks.Report(err) }

func (g *triggersPort) View(source ObjectID, you PlayerID) model.View {
	return (*Game)(g).view(source, you)
}

func (g *triggersPort) Zone(id ObjectID) model.Zone { return g.objects.Object(id).Zone }
func (g *triggersPort) CardTriggers(id ObjectID) (model.ZoneSet, model.EventKinds) {
	return g.objects.CardTriggers(id)
}
func (g *triggersPort) LastKnown(id ObjectID) *layers.Characteristics {
	return g.objects.Object(id).LastKnown
}

func (g *triggersPort) Table() []layers.Row { return g.layers.Table((*layerInput)(g), nil) }
func (g *triggersPort) IDs() ObjectID       { return g.objects.IDs() }
func (g *triggersPort) GrantedTriggers() model.EventKinds {
	return g.layers.Summary((*layerInput)(g)).GrantedTriggers
}
func (g *triggersPort) Count() PlayerID { return g.players.Count() }
func (g *triggersPort) Listed(z model.Zone, owner PlayerID) []ObjectID {
	return g.objects.Listed(z, owner)
}
func (g *triggersPort) Recomputes() bool { return (*Game)(g).recomputes(&g.sampled.sources) }

func (g *triggersPort) Abilities(id ObjectID) []cardtext.Held {
	return (*Game)(g).characteristics(id).Abilities
}
func (g *triggersPort) Controller(id ObjectID) PlayerID { return (*Game)(g).controller(id) }

func (g *triggersPort) XOf(id ObjectID) int { return g.objects.Object(id).Cast().X }
func (g *triggersPort) PutAbility(source ObjectID, ability objects.OnStack, controller PlayerID) ObjectID {
	return g.zoneChanges.putAbility((*zoneChangesPort)(g), source, ability, controller)
}
func (g *triggersPort) SetTriggered(id ObjectID, t *model.Triggering, x int) {
	g.objects.SetTriggered(id, t, x)
}
func (g *triggersPort) Options(id ObjectID, a model.Announcement) Options {
	return g.targeting.options((*targetingPort)(g), a, (*targetingView)((*Game)(g).viewOf(id)), id)
}
func (g *triggersPort) ChooseAnnounced(id ObjectID, o Options, p PlayerID) (modes []int, targets [][]Target, ok bool) {
	return g.targeting.chooseAnnounced((*targetingPort)(g), id, o, p)
}
func (g *triggersPort) SetChoices(id ObjectID, modes []int, targets [][]Target) {
	(*Game)(g).setChoices(id, modes, targets)
}
func (g *triggersPort) RemoveObject(id ObjectID) {
	g.zoneChanges.removeObject((*zoneChangesPort)(g), id)
}

func (g *triggersPort) InGame(p PlayerID) bool   { return g.players.InGame(p) }
func (g *triggersPort) Choose(c Choice) []Option { return (*Game)(g).choose(c) }

// libraryPort is the game as the drawing, arranging, searching and shuffling of libraries ask it.
type libraryPort Game

func (g *libraryPort) LibraryOf(p PlayerID) []ObjectID { return g.objects.Library(p) }
func (g *libraryPort) HandOf(p PlayerID) []ObjectID    { return g.objects.Hand(p) }
func (g *libraryPort) IsPlayer(p PlayerID) bool        { return g.players.IsPlayer(p) }
func (g *libraryPort) NoteDrawFromEmpty(p PlayerID)    { g.players.NoteDrawFromEmpty(p) }
func (g *libraryPort) Random() *rand.Rand              { return g.rng }
func (g *libraryPort) Move(m objects.ZoneMove) model.LeftZone {
	return g.zoneChanges.move((*zoneChangesPort)(g), m)
}
func (g *libraryPort) Choose(c Choice) []Option { return (*Game)(g).choose(c) }
func (g *libraryPort) MoveAll(ms []objects.ZoneMove) []model.LeftZone {
	return g.zoneChanges.moveAll((*zoneChangesPort)(g), ms)
}

func (g *libraryPort) View(source ObjectID, you PlayerID) model.View {
	return (*Game)(g).view(source, you)
}

func (g *libraryPort) MaximumHandSize(p PlayerID) model.HandSize {
	return g.effects.maximumHandSize((*effectsPort)(g), p)
}

func (g *libraryPort) BeginSimultaneous() { g.batch.begin() }
func (g *libraryPort) EndSimultaneous()   { g.batch.end((*batchPort)(g)) }

// permanentsPort is the game as the destroying, sacrificing and untapping of permanents ask it.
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
	return (*Game)(g).hasKeyword(id, k)
}
func (g *permanentsPort) Controller(id ObjectID) PlayerID { return (*Game)(g).controller(id) }
func (g *permanentsPort) EnteredTurn(id ObjectID) int     { return g.objects.Object(id).EnteredTurn() }
func (g *permanentsPort) ControlledSinceTurnBegan(p PlayerID, enteredTurn int) bool {
	return g.players.ControlledSinceTurnBegan(p, enteredTurn)
}
func (g *permanentsPort) IsPermanent(id ObjectID) bool { return g.objects.Permanent(id) != nil }
func (g *permanentsPort) Tapped(id ObjectID) bool      { return g.objects.Object(id).Tapped() }

// phasingPort is the game as the phasing of permanents asks it.
type phasingPort Game

func (g *phasingPort) Exists(id ObjectID) bool      { return g.objects.Exists(id) }
func (g *phasingPort) IsPermanent(id ObjectID) bool { return g.objects.Permanent(id) != nil }
func (g *phasingPort) Zone(id ObjectID) model.Zone  { return g.objects.Object(id).Zone }
func (g *phasingPort) Battlefield() []ObjectID      { return g.objects.Battlefield() }
func (g *phasingPort) PhasedOut() []ObjectID        { return g.objects.PhasedOut() }
func (g *phasingPort) PhasedStatus(id ObjectID) objects.PhasedOutStatus {
	return g.objects.Object(id).Phased()
}
func (g *phasingPort) AttachedTo(id ObjectID) ObjectID                  { return g.objects.Object(id).AttachedTo }
func (g *phasingPort) Controller(id ObjectID) PlayerID                  { return (*Game)(g).controller(id) }
func (g *phasingPort) PhaseOut(id ObjectID)                             { g.objects.PhaseOut([]ObjectID{id}) }
func (g *phasingPort) PhaseIn(id ObjectID)                              { g.objects.PhaseIn([]ObjectID{id}) }
func (g *phasingPort) SetPhased(id ObjectID, s objects.PhasedOutStatus) { g.objects.SetPhased(id, s) }
func (g *phasingPort) RemoveFromCombat(id ObjectID)                     { g.combat.RemoveFromCombat(id) }
func (g *phasingPort) Unattach(id ObjectID)                             { g.attachment.unattach((*attachmentPort)(g), id) }
func (g *phasingPort) BeginSimultaneous()                               { g.batch.begin() }
func (g *phasingPort) LayersChanged()                                   { g.settling.layersChanged((*settlingPort)(g)) }
func (g *phasingPort) EndSimultaneous()                                 { g.batch.end((*batchPort)(g)) }

// facesPort is the game as the turning over of double-faced permanents asks it.
type facesPort Game

func (g *facesPort) IsPermanent(id ObjectID) bool { return g.objects.Permanent(id) != nil }
func (g *facesPort) Entry(id ObjectID) *cardtext.Entry {
	return g.objects.Entry(id)
}
func (g *facesPort) Form(id ObjectID) model.Form          { return g.objects.Object(id).Form }
func (g *facesPort) SetForm(id ObjectID, form model.Form) { g.objects.SetForm(id, form) }
func (g *facesPort) Restamp(id ObjectID)                  { (*Game)(g).restamp(id) }
func (g *facesPort) CountTransformation(id ObjectID)      { g.objects.CountTransformation(id) }
func (g *facesPort) Record(e model.Event)                 { g.batch.record((*batchPort)(g), e) }
func (g *facesPort) BeginSimultaneous()                   { g.batch.begin() }
func (g *facesPort) LayersChanged()                       { g.settling.layersChanged((*settlingPort)(g)) }
func (g *facesPort) EndSimultaneous()                     { g.batch.end((*batchPort)(g)) }

// targetingPort is the game as its targeting asks it.
type targetingPort Game

func (g *targetingPort) Sight(source ObjectID, you PlayerID, x int) targetSight {
	return &targetingView{g: (*Game)(g), source: source, you: you, x: x}
}

func (g *targetingPort) Exists(id ObjectID) bool      { return g.objects.Exists(id) }
func (g *targetingPort) IsPermanent(id ObjectID) bool { return g.objects.Permanent(id) != nil }
func (g *targetingPort) IsOnStack(id ObjectID) bool   { return g.objects.InZone(id, zoneStack, 0) }
func (g *targetingPort) IsAbility(id ObjectID) bool   { return g.objects.IsAbility(id) }
func (g *targetingPort) Zone(id ObjectID) model.Zone  { return g.objects.Object(id).Zone }
func (g *targetingPort) InGame(p PlayerID) bool       { return g.players.InGame(p) }

func (g *targetingPort) Characteristics(id ObjectID) layers.Characteristics {
	return (*Game)(g).characteristics(id)
}
func (g *targetingPort) Controller(id ObjectID) PlayerID   { return (*Game)(g).controller(id) }
func (g *targetingPort) ColorsOf(id ObjectID) model.Colors { return (*Game)(g).colorsOf(id) }
func (g *targetingPort) PlayerKeywords(p PlayerID) model.KeywordSet {
	return g.effects.playerKeywords((*effectsPort)(g), p)
}

func (g *targetingPort) Count() PlayerID                 { return g.players.Count() }
func (g *targetingPort) Battlefield() []ObjectID         { return g.objects.Battlefield() }
func (g *targetingPort) Stack() []ObjectID               { return g.objects.Stack() }
func (g *targetingPort) Graveyard(p PlayerID) []ObjectID { return g.objects.Graveyard(p) }
func (g *targetingPort) Exiled() []ObjectID              { return g.objects.Exiled() }

func (g *targetingPort) Choose(c Choice) []Option { return (*Game)(g).choose(c) }
func (g *targetingPort) Name(id ObjectID) string  { return (*Game)(g).Name(id) }

func (g *targetingPort) ChosenTargets(id ObjectID) [][]Target {
	return g.objects.Object(id).Cast().Targets
}
func (g *targetingPort) ChosenModes(id ObjectID) []int       { return g.objects.Object(id).Cast().Modes }
func (g *targetingPort) Ability(id ObjectID) objects.OnStack { return g.objects.Object(id).Ability() }
func (g *targetingPort) Triggering(id ObjectID) *model.Triggering {
	return g.objects.Object(id).Triggering()
}

func (g *targetingPort) CastAs(p PlayerID, id ObjectID, way CastWay) layers.Characteristics {
	return (*Game)(g).castAs(&castCtx{p: p, id: id}, way)
}

func (g *targetingPort) PaidCandidates(p PlayerID, id ObjectID, form model.Form) []ObjectID {
	return (*Game)(g).paidCandidates(p, id, form)
}

func (g *targetingPort) TapCandidates(p PlayerID, source ObjectID, a *cardtext.ActivatedDef) []ObjectID {
	return g.costs.tapCandidates((*costsPort)(g), p, source, a.Cost)
}

func (g *targetingPort) SacrificeCandidates(p PlayerID, source ObjectID, a *cardtext.ActivatedDef) []ObjectID {
	return g.costs.sacrificeCandidates((*costsPort)(g), p, source, a.Cost)
}

// targetingView is a view as targeting asks it: a type of its own, so that the views cards are given have no such method.
type targetingView view

func (v *targetingView) Cards() model.View { return (*view)(v) }
func (v *targetingView) Matches(f *ObjectFilter, id ObjectID) bool {
	return (*view)(v).matches(f, id)
}

// zoneChangesPort is the game as its zone changes ask it.
type zoneChangesPort Game

func (g *zoneChangesPort) BeginSimultaneous()   { g.batch.begin() }
func (g *zoneChangesPort) EndSimultaneous()     { g.batch.end((*batchPort)(g)) }
func (g *zoneChangesPort) Record(e model.Event) { g.batch.record((*batchPort)(g), e) }
func (g *zoneChangesPort) HostLeft(id ObjectID) { g.batch.hostLeft(id) }

func (g *zoneChangesPort) NoteTriggers(c objects.Card, f *cardtext.Face) objects.Card {
	g.triggers.noteTriggers(&c, f)
	return c
}

func (g *zoneChangesPort) NoteTriggersOn(c CardID, f *cardtext.Face) {
	g.triggers.noteTriggers(g.objects.Card(c), f)
}

func (g *zoneChangesPort) AddCard(c objects.Card) CardID { return g.objects.AddCard(c) }
func (g *zoneChangesPort) Add(o objects.Spec) ObjectID   { return g.objects.Add(o) }
func (g *zoneChangesPort) Remove(id ObjectID)            { g.objects.Remove(id) }
func (g *zoneChangesPort) PutOnBottom(id ObjectID)       { g.objects.PutOnBottom(id) }
func (g *zoneChangesPort) MarkToken(c CardID)            { g.objects.MarkToken(c) }
func (g *zoneChangesPort) MarkCopy(c CardID)             { g.objects.MarkCopy(c) }
func (g *zoneChangesPort) BecomeToken(id ObjectID)       { g.objects.BecomeToken(id) }
func (g *zoneChangesPort) Exists(id ObjectID) bool       { return g.objects.Exists(id) }
func (g *zoneChangesPort) IsToken(id ObjectID) bool      { return g.objects.IsToken(id) }
func (g *zoneChangesPort) IsCopy(id ObjectID) bool       { return g.objects.IsCopy(id) }

func (g *zoneChangesPort) Zone(id ObjectID) model.Zone { return g.objects.Object(id).Zone }
func (g *zoneChangesPort) State(id ObjectID) layers.ObjectState {
	return g.objects.Object(id).ObjectState
}
func (g *zoneChangesPort) Owner(id ObjectID) PlayerID { return g.objects.Owner(id) }
func (g *zoneChangesPort) CardOf(id ObjectID) CardID  { return g.objects.Object(id).Card() }
func (g *zoneChangesPort) IsAbility(id ObjectID) bool { return g.objects.IsAbility(id) }
func (g *zoneChangesPort) HasLastKnown(id ObjectID) bool {
	return g.objects.Object(id).LastKnown != nil
}
func (g *zoneChangesPort) TurnedOver(id ObjectID) int { return g.objects.Object(id).TurnedOver() }
func (g *zoneChangesPort) LifeSymbols(id ObjectID) int {
	return g.objects.Object(id).Cast().LifeSymbols
}
func (g *zoneChangesPort) Entry(id ObjectID) *cardtext.Entry {
	return g.objects.Entry(id)
}

func (g *zoneChangesPort) SetController(id ObjectID, p PlayerID) { g.objects.SetController(id, p) }
func (g *zoneChangesPort) SetTapped(id ObjectID, tapped bool)    { g.objects.SetTapped(id, tapped) }
func (g *zoneChangesPort) KeepLastKnown(id ObjectID, c layers.Characteristics) {
	g.objects.KeepLastKnownOf(id, c)
}
func (g *zoneChangesPort) ForgetThoseThatStayed(ids []ObjectID) { g.objects.ForgetThoseThatStayed(ids) }

func (g *zoneChangesPort) Tick() cardtext.Timestamp { return g.layers.Tick() }
func (g *zoneChangesPort) Number() int              { return g.turn.Number() }
func (g *zoneChangesPort) LayersChanged()           { g.settling.layersChanged((*settlingPort)(g)) }
func (g *zoneChangesPort) RemoveFromCombat(id ObjectID) {
	g.combat.RemoveFromCombat(id)
}

func (g *zoneChangesPort) Characteristics(id ObjectID) layers.Characteristics {
	return (*Game)(g).characteristics(id)
}
func (g *zoneChangesPort) Controller(id ObjectID) PlayerID { return (*Game)(g).controller(id) }
func (g *zoneChangesPort) HasKeyword(id ObjectID, k Keyword) bool {
	return (*Game)(g).hasKeyword(id, k)
}
func (g *zoneChangesPort) PhasedOutController(id ObjectID) PlayerID {
	return g.layers.PhasedOutController((*layerInput)(g), id)
}
func (g *zoneChangesPort) ControllerIn(id ObjectID, z model.Zone, controller PlayerID) PlayerID {
	return g.layers.ControllerIn((*layerInput)(g), id, z, controller)
}
func (g *zoneChangesPort) FaceUp(id ObjectID) *cardtext.Face {
	return g.layers.FaceUp((*layerInput)(g), id)
}
func (g *zoneChangesPort) CopiedFace(as *model.EntersAsCopy) *cardtext.Face {
	return (*Game)(g).copiedFace(as)
}
func (g *zoneChangesPort) Alone(id ObjectID, st layers.ObjectState) bool {
	return g.layers.Alone((*layerInput)(g), id, st)
}
func (g *zoneChangesPort) Table(others []ObjectID) []layers.Row {
	return g.layers.Table((*layerInput)(g), others)
}
func (g *zoneChangesPort) TableIn(id ObjectID, st layers.ObjectState) []layers.Row {
	return g.layers.TableIn((*layerInput)(g), id, st)
}

func (g *zoneChangesPort) Recomputes() bool { return (*Game)(g).recomputes(&g.sampled.together) }
func (g *zoneChangesPort) Report(err error) { g.checks.Report(err) }

func (g *zoneChangesPort) NewMoveProcess(e model.ProposedMove, enters layers.ObjectState) replacement.Process[model.ProposedMove] {
	return replacement.NewMoveProcess((*replacementPort)(g), e, enters)
}

func (g *zoneChangesPort) Replace(r replacement.Process[model.ProposedMove]) model.ProposedMove {
	return replacement.Replace((*replacementPort)(g), r)
}

func (g *zoneChangesPort) ReplaceAll(rs []replacement.Process[model.ProposedMove]) {
	replacement.ReplaceAll((*replacementPort)(g), rs)
}

func (g *zoneChangesPort) AttachingAsItEnters(m objects.ZoneMove) (attachTo ObjectID, left model.LeftZone, enters bool) {
	left, enters = g.attachment.attachingAsItEnters((*attachmentPort)(g), &m)
	return m.AttachTo, left, enters
}

func (g *zoneChangesPort) Attach(id, to ObjectID) {
	g.attachment.attach((*attachmentPort)(g), id, to)
}

func (g *zoneChangesPort) PutCountersOn(putter PlayerID, id ObjectID, c model.Counters) {
	g.counters.putCountersOn((*countersPort)(g), putter, id, c)
}

// stateBasedActionsPort is the game as its state-based actions, and the players leaving, ask it.
type stateBasedActionsPort Game

func (g *stateBasedActionsPort) Count() PlayerID        { return g.players.Count() }
func (g *stateBasedActionsPort) InGame(p PlayerID) bool { return g.players.InGame(p) }
func (g *stateBasedActionsPort) InGameCount() int       { return g.players.InGameCount() }

func (g *stateBasedActionsPort) HasLeft(p PlayerID) bool       { return g.players.HasLeft(p) }
func (g *stateBasedActionsPort) Life(p PlayerID) int           { return g.players.Life(p) }
func (g *stateBasedActionsPort) DrewFromEmpty(p PlayerID) bool { return g.players.DrewFromEmpty(p) }
func (g *stateBasedActionsPort) Counters(p PlayerID) model.Counters {
	return g.players.Counters(p)
}

func (g *stateBasedActionsPort) MostCommanderDamage(p PlayerID) int {
	return g.players.MostCommanderDamage(p)
}
func (g *stateBasedActionsPort) Format() Format { return g.format }
func (g *stateBasedActionsPort) ForgetDrawFromEmpty(p PlayerID) {
	g.players.ForgetDrawFromEmpty(p)
}
func (g *stateBasedActionsPort) Leave(p PlayerID) { g.players.Leave(p) }

func (g *stateBasedActionsPort) Active() PlayerID { return g.turn.Active() }
func (g *stateBasedActionsPort) InAPNAPOrder(active PlayerID) []PlayerID {
	return g.players.InAPNAPOrder(active)
}

func (g *stateBasedActionsPort) Battlefield() []ObjectID       { return g.objects.Battlefield() }
func (g *stateBasedActionsPort) PhasedOut() []ObjectID         { return g.objects.PhasedOut() }
func (g *stateBasedActionsPort) Stack() []ObjectID             { return g.objects.Stack() }
func (g *stateBasedActionsPort) Exiled() []ObjectID            { return g.objects.Exiled() }
func (g *stateBasedActionsPort) Library(p PlayerID) []ObjectID { return g.objects.Library(p) }
func (g *stateBasedActionsPort) Hand(p PlayerID) []ObjectID    { return g.objects.Hand(p) }
func (g *stateBasedActionsPort) Graveyard(p PlayerID) []ObjectID {
	return g.objects.Graveyard(p)
}

func (g *stateBasedActionsPort) CommandZone(p PlayerID) []ObjectID {
	return g.objects.CommandZone(p)
}

func (g *stateBasedActionsPort) Zone(id ObjectID) model.Zone  { return g.objects.Object(id).Zone }
func (g *stateBasedActionsPort) Owner(id ObjectID) PlayerID   { return g.objects.Owner(id) }
func (g *stateBasedActionsPort) IsAbility(id ObjectID) bool   { return g.objects.IsAbility(id) }
func (g *stateBasedActionsPort) IsToken(id ObjectID) bool     { return g.objects.IsToken(id) }
func (g *stateBasedActionsPort) IsCopy(id ObjectID) bool      { return g.objects.IsCopy(id) }
func (g *stateBasedActionsPort) IsCommander(id ObjectID) bool { return g.objects.IsCommander(id) }
func (g *stateBasedActionsPort) StayedOutOfCommandZone(id ObjectID) bool {
	return g.objects.Object(id).StayedOutOfCommandZone()
}

func (g *stateBasedActionsPort) SetStayedOutOfCommandZone(id ObjectID) {
	g.objects.SetStayedOutOfCommandZone(id, true)
}

func (g *stateBasedActionsPort) Characteristics(id ObjectID) layers.Characteristics {
	return (*Game)(g).characteristics(id)
}
func (g *stateBasedActionsPort) Controller(id ObjectID) PlayerID { return (*Game)(g).controller(id) }
func (g *stateBasedActionsPort) ControlledBy(p PlayerID) []ObjectID {
	return (*Game)(g).permanentsControlledBy(p)
}

func (g *stateBasedActionsPort) PhasedOutController(id ObjectID) PlayerID {
	return g.layers.PhasedOutController((*layerInput)(g), id)
}

func (g *stateBasedActionsPort) CountersOn(id ObjectID) model.Counters {
	return g.objects.Object(id).Counters
}
func (g *stateBasedActionsPort) Damage(id ObjectID) int { return g.objects.Object(id).Damage() }
func (g *stateBasedActionsPort) Deathtouched(id ObjectID) bool {
	return g.objects.Object(id).Deathtouched()
}
func (g *stateBasedActionsPort) ClearDeathtouched(id ObjectID) { g.objects.ClearDeathtouched(id) }

func (g *stateBasedActionsPort) CanBeDestroyed(id ObjectID) bool {
	return g.permanents.canBeDestroyed((*permanentsPort)(g), id)
}

func (g *stateBasedActionsPort) Destroying(ms []objects.ZoneMove, ids ...ObjectID) []objects.ZoneMove {
	return g.permanents.destroying((*permanentsPort)(g), ms, ids...)
}

func (g *stateBasedActionsPort) IllegalAttachments() (graveyard, unattached []ObjectID) {
	return g.attachment.illegalAttachments((*attachmentPort)(g))
}

func (g *stateBasedActionsPort) Unattach(id ObjectID) {
	g.attachment.unattach((*attachmentPort)(g), id)
}

func (g *stateBasedActionsPort) Choose(c Choice) []Option { return (*Game)(g).choose(c) }
func (g *stateBasedActionsPort) Chosen(c Choice) []int    { return (*Game)(g).chosen(c) }

func (g *stateBasedActionsPort) BeginSimultaneous() { g.batch.begin() }
func (g *stateBasedActionsPort) EndSimultaneous()   { g.batch.end((*batchPort)(g)) }

func (g *stateBasedActionsPort) RemoveCounters(id ObjectID, kind CounterKind, n int) {
	g.counters.removeCounters((*countersPort)(g), id, kind, n)
}

func (g *stateBasedActionsPort) RemoveObject(id ObjectID) {
	g.zoneChanges.removeObject((*zoneChangesPort)(g), id)
}
func (g *stateBasedActionsPort) Move(m objects.ZoneMove) model.LeftZone {
	return g.zoneChanges.move((*zoneChangesPort)(g), m)
}

func (g *stateBasedActionsPort) MoveAll(ms []objects.ZoneMove) []model.LeftZone {
	return g.zoneChanges.moveAll((*zoneChangesPort)(g), ms)
}
func (g *stateBasedActionsPort) KnowTogether(ids []ObjectID) {
	g.zoneChanges.knowTogether((*zoneChangesPort)(g), ids)
}

func (g *stateBasedActionsPort) EndEffectsOfLeaving(p PlayerID) {
	g.effects.endAt((*effectsPort)(g), leftGame(p))
}
func (g *stateBasedActionsPort) LayersChanged() { g.settling.layersChanged((*settlingPort)(g)) }

func (g *stateBasedActionsPort) PutTriggersOnStack(order []PlayerID) bool {
	return g.triggers.putTriggersOnStack((*triggersPort)(g), order)
}

// costsPort is the game as its costs and mana abilities ask it.
type costsPort Game

func (g *costsPort) InGame(p PlayerID) bool                { return g.players.InGame(p) }
func (g *costsPort) Pool(p PlayerID) Mana                  { return g.players.Pool(p) }
func (g *costsPort) CanPay(p PlayerID, c ManaCost) bool    { return g.players.CanPay(p, c) }
func (g *costsPort) PayableLife(p PlayerID) int            { return g.players.PayableLife((*playersPort)(g), p) }
func (g *costsPort) AddMana(p PlayerID, m Mana)            { g.players.AddMana(p, m) }
func (g *costsPort) SpendMana(p PlayerID, m Mana)          { g.players.SpendMana(p, m) }
func (g *costsPort) RestorePool(p PlayerID, pool Mana)     { g.players.RestorePool(p, pool) }
func (g *costsPort) LoseLife(p PlayerID, n int)            { g.players.LoseLife((*playersPort)(g), p, n) }
func (g *costsPort) Battlefield() []ObjectID               { return g.objects.Battlefield() }
func (g *costsPort) Tapped(id ObjectID) bool               { return g.objects.Object(id).Tapped() }
func (g *costsPort) CountersOn(id ObjectID) model.Counters { return g.objects.Object(id).Counters }
func (g *costsPort) CardCopiable(c CardID) model.CopiableValues {
	return g.objects.Card(c).Entry().CopiableValues
}

func (g *costsPort) Characteristics(id ObjectID) layers.Characteristics {
	return (*Game)(g).characteristics(id)
}
func (g *costsPort) Controller(id ObjectID) PlayerID { return (*Game)(g).controller(id) }
func (g *costsPort) Controls(p PlayerID, id ObjectID) bool {
	return (*Game)(g).permanentControlledBy(p, id) != nil
}
func (g *costsPort) Commanders(p PlayerID) []CardID { return (*Game)(g).Commanders(p) }
func (g *costsPort) Matcher(source ObjectID, you PlayerID) func(*ObjectFilter, ObjectID) bool {
	return (*Game)(g).view(source, you).matches
}

func (g *costsPort) HasPriority(p PlayerID) bool { return g.turn.HasPriority((*turnPort)(g), p) }
func (g *costsPort) RetainPriority()             { g.turn.RetainPriority((*turnPort)(g)) }

func (g *costsPort) BeginSimultaneous()   { g.batch.begin() }
func (g *costsPort) EndSimultaneous()     { g.batch.end((*batchPort)(g)) }
func (g *costsPort) Record(e model.Event) { g.batch.record((*batchPort)(g), e) }

func (g *costsPort) SetTapped(id ObjectID, tapped bool) {
	g.zoneChanges.setTapped((*zoneChangesPort)(g), id, tapped)
}

func (g *costsPort) IsSummoningSick(id ObjectID) bool {
	return g.permanents.isSummoningSick((*permanentsPort)(g), id)
}
func (g *costsPort) Sacrifice(id ObjectID) model.LeftZone {
	return g.permanents.sacrifice((*permanentsPort)(g), id)
}

func (g *costsPort) Puttable(p model.ProposedCounters) model.Counters {
	return g.counters.puttable((*countersPort)(g), p)
}

func (g *costsPort) PutCountersOn(putter PlayerID, id ObjectID, c model.Counters) {
	g.counters.putCountersOn((*countersPort)(g), putter, id, c)
}

func (g *costsPort) RemoveCounters(id ObjectID, kind CounterKind, n int) {
	g.counters.removeCounters((*countersPort)(g), id, kind, n)
}

func (g *costsPort) DealDamage(dealt []model.ProposedDamage) {
	g.damage.dealDamage((*damagePort)(g), dealt)
}

func (g *costsPort) WaitingTriggers() int         { return g.triggers.waitingCount() }
func (g *costsPort) ForgetTriggersSince(n int)    { g.triggers.forgetSince(n) }
func (g *costsPort) Label(id ObjectID) string     { return g.targeting.label((*targetingPort)(g), id) }
func (g *costsPort) CheckInGame(p PlayerID) error { return (*Game)(g).checkInGame(p) }
func (g *costsPort) Choose(c Choice) []Option     { return (*Game)(g).choose(c) }
func (g *costsPort) Choosable(p PlayerID, id ObjectID, c Cost) iter.Seq[ObjectID] {
	return (*Game)(g).choosable(p, id, c)
}

func (g *costsPort) ActivationAllowance(p PlayerID) func(ObjectID) bool {
	activations := (*Game)(g).activationRulesNow(p)
	return activations.allows
}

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
	return g.layers.Copiable((*layerInput)(g), id, form)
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
