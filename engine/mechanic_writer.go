package engine

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/replacement"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// mechanicWriter is the fingerprint's writer as the mechanics write their state in it, a method for each kind of value.
type mechanicWriter writer

func (w *mechanicWriter) Num(n int)                       { (*writer)(w).num(n) }
func (w *mechanicWriter) Flag(v bool)                     { (*writer)(w).flag(v) }
func (w *mechanicWriter) Mana(m model.Mana)               { ints((*writer)(w), m[:]) }
func (w *mechanicWriter) Counters(c model.Counters)       { (*writer)(w).counters(c) }
func (w *mechanicWriter) Open()                           { (*writer)(w).open() }
func (w *mechanicWriter) Recipient(r model.Recipient)     { (*writer)(w).recipient(r) }
func (w *mechanicWriter) Close()                          { (*writer)(w).close() }
func (w *mechanicWriter) Line(part string)                { (*writer)(w).line(part) }
func (w *mechanicWriter) LineOf(part string, index int)   { (*writer)(w).lineOf(part, index) }
func (w *mechanicWriter) Rules(rs []model.ScopedRulesMod) { (*writer)(w).rules(rs) }
func (w *mechanicWriter) ScopedReplacements(rs []model.ScopedReplacement) {
	(*writer)(w).scopedReplacements(rs)
}
func (w *mechanicWriter) Bits(s uint64) { (*writer)(w).bits(s) }
func (w *mechanicWriter) TriggeredAbility(a *model.TriggeredAbility) {
	(*writer)(w).triggeredAbility(a)
}
func (w *mechanicWriter) Event(e model.Event)            { (*writer)(w).event(e) }
func (w *mechanicWriter) Before(b *replacement.Before)   { (*writer)(w).before(b) }
func (w *mechanicWriter) PlayerIDs(ids []model.PlayerID) { ints((*writer)(w), ids) }
func (w *mechanicWriter) Scope(s model.Scope)            { (*writer)(w).scope(s) }
func (w *mechanicWriter) ObjectIDs(ids []model.ObjectID) { ints((*writer)(w), ids) }
func (w *mechanicWriter) Ints(ns []int)                  { ints((*writer)(w), ns) }
func (w *mechanicWriter) Text(s string)                  { (*writer)(w).text(s) }
func (w *mechanicWriter) SeenBy(source model.ObjectID, you model.PlayerID) {
	(*writer)(w).seenBy(source, you)
}
func (w *mechanicWriter) Face(f *cardtext.Face)          { (*writer)(w).face(f) }
func (w *mechanicWriter) Parts(p *cardtext.Parts)        { (*writer)(w).parts(p) }
func (w *mechanicWriter) Targets(targets []model.Target) { (*writer)(w).targets(targets) }
func (w *mechanicWriter) ZoneChangeReplacements(rs []replacement.Of[model.ProposedZoneChange]) {
	(*writer)(w).zoneChangeReplacements(rs)
}
func (w *mechanicWriter) SpellCast(p model.PlayerID, spell *model.Object, via rules.Ref) {
	(*writer)(w).spellCast(p, spell, via)
}
func (w *mechanicWriter) Object(o *model.Object) {
	(*writer)(w).seenBy(o.ID, o.Controller)
	(*writer)(w).object(o)
}
func (w *mechanicWriter) Triggering(t *model.Triggering) { (*writer)(w).triggering(t) }
func (w *mechanicWriter) Characteristics(c *layers.Characteristics) {
	(*writer)(w).characteristics(c)
}
