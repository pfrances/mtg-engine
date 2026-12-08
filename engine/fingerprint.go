package engine

import (
	"encoding/hex"
	"strconv"

	"mtg-engine/model"
)

// fingerprint appends to b all the game has come to, a line for each player, card and object and for each other part of the game,
// and returns the extended buffer. Two games that have come to the same have the same fingerprint, which is what [Game.verify] compares.
//
// It writes the game's state field by field. It leaves out what the game is made of that isn't what it has come to: its catalog, its chooser, its journal,
// how it is being played, and what the layers have computed of it, which they compute again from the rest.
// A definition, a value made from a card's data or by its code that nothing changes once made, is written as what tells it apart from another, not as all it holds:
//   - a face as its characteristics and its Oracle text, not its abilities, costs and rules: a face is a card's, or a copy's (707.2), whose parts follow from the face it copies;
//   - an ability not at all: an object's abilities follow from its faces and the effects that grant them, all written;
//   - a triggering as the event that made the ability trigger first and its causes (603.2), not its effect, which the card's code makes from them and the game checks against the card's sample
//     ([Game.checkTriggering]); a delayed triggered ability as its text, the kinds of events it triggers on and its zones;
//   - an alternative cost a permission gives as its name.
//
// A divergence that changes only what is left out of a definition shows as soon as the definition decides something the fingerprint writes:
// an object it affects, a choice it offers, which doing the acts again compares too ([Game.ask]).
func (g *Game) fingerprint(b []byte) []byte {
	w := writer{b: b}
	w.line("game")
	w.num(int(g.format))
	w.num(int(g.active))
	w.num(int(g.priority))
	w.num(g.passes)
	w.num(int(g.step))
	w.num(g.turn)
	w.flag(g.over)
	w.num(int(g.winner))
	w.num(g.simultaneousDepth)
	w.num(g.triggerings)
	w.num(g.effectsMade)
	w.num(g.clock)
	w.flag(g.resolving)
	for _, kinds := range g.triggerKinds {
		w.bits(uint64(kinds))
	}
	var buf [32]byte
	state, _ := g.pcg.AppendBinary(buf[:0]) // the state of the random source, which never fails to append
	w.b = hex.AppendEncode(w.b, state)      // in hex, as the fingerprint is text
	w.b = append(w.b, ' ')
	for p := range g.players {
		w.lineOf("players", p)
		w.player(&g.players[p])
	}
	for c := range g.cards {
		w.lineOf("cards", c)
		w.card(&g.cards[c])
	}
	for id := range g.objects {
		w.lineOf("objects", id)
		w.object(&g.objects[id])
	}
	w.line("zones")
	ints(&w, g.battlefield)
	ints(&w, g.stack)
	ints(&w, g.exile)
	ints(&w, g.leftHosts)
	w.line("combat")
	w.combat(&g.combat)
	w.line("events")
	for _, e := range g.events {
		w.event(e)
	}
	w.line("before")
	w.before(g.before)
	for i := range g.pending {
		w.lineOf("pending", i)
		w.pending(&g.pending[i])
	}
	for i := range g.delayed {
		w.lineOf("delayed", i)
		w.delayed(&g.delayed[i])
	}
	for i := range g.effects {
		w.lineOf("effects", i)
		w.effect(&g.effects[i])
	}
	for i := range g.castThisTurn {
		w.lineOf("castThisTurn", i)
		w.spellCast(&g.castThisTurn[i])
	}
	w.line("waiting")
	w.choice(g.waiting)
	w.b = append(w.b, '\n')
	return w.b
}

// writer appends the parts of a game to its buffer, each value followed by a space.
type writer struct{ b []byte }

// line begins the line of the part; lineOf that of the part's element of the index.
func (w *writer) line(part string) {
	if len(w.b) > 0 {
		w.b = append(w.b, '\n')
	}
	w.b = append(w.b, part...)
	w.b = append(w.b, ' ')
}

func (w *writer) lineOf(part string, index int) {
	w.line(part)
	w.b = strconv.AppendInt(w.b[:len(w.b)-1], int64(index), 10)
	w.b = append(w.b, ' ')
}

func (w *writer) num(n int) {
	w.b = strconv.AppendInt(w.b, int64(n), 10)
	w.b = append(w.b, ' ')
}

// bits writes a set, by its bits.
func (w *writer) bits(s uint64) {
	w.b = strconv.AppendUint(w.b, s, 10)
	w.b = append(w.b, ' ')
}

func (w *writer) flag(v bool) {
	if v {
		w.b = append(w.b, "t "...)
	} else {
		w.b = append(w.b, "f "...)
	}
}

func (w *writer) text(s string) {
	w.b = strconv.AppendQuote(w.b, s)
	w.b = append(w.b, ' ')
}

// open and close bracket a list or a value that may be absent.
func (w *writer) open()  { w.b = append(w.b, '[') }
func (w *writer) close() { w.b = append(w.b, "] "...) }

// absent writes that a value isn't there and reports whether it isn't.
func absent[T any](w *writer, v *T) bool {
	if v == nil {
		w.b = append(w.b, "nil "...)
	}
	return v == nil
}

// ints writes the numbers, as a list.
func ints[T ~int](w *writer, s []T) {
	w.open()
	for _, n := range s {
		w.num(int(n))
	}
	w.close()
}

func (w *writer) player(p *player) {
	ints(w, p.library)
	ints(w, p.hand)
	ints(w, p.graveyard)
	ints(w, p.commandZone)
	w.num(p.landsPlayed)
	ints(w, p.pool[:])
	w.num(p.life)
	ints(w, p.counters[:])
	w.open()
	for _, d := range p.commanderDamage {
		w.num(int(d.commander))
		w.num(d.amount)
	}
	w.close()
	w.num(p.turnBegan)
	w.flag(p.drewFromEmpty)
	w.flag(p.left)
}

// card writes the card's definition as its name, which tells the catalog's apart, and a token's as its face: the card's code makes it as it creates the token (111.3).
func (w *writer) card(c *card) {
	switch {
	case absent(w, c.entry):
	case c.token:
		w.face(&c.entry.face)
	default:
		w.text(c.entry.Name)
	}
	w.num(int(c.owner))
	w.flag(c.commander)
	w.flag(c.token)
	w.flag(c.copy)
	w.bits(uint64(c.triggerZones))
	w.bits(uint64(c.triggerKinds))
	w.num(c.commandZoneCasts)
}

// object writes the object, but not the ability it is on the stack, which its source's abilities, or its triggering, tell.
func (w *writer) object(o *object) {
	w.num(int(o.zone))
	w.text(string(o.form))
	w.num(int(o.controller))
	w.parts(o.becomes)
	w.face(o.copiedFace)
	ints(w, o.modes)
	w.open()
	for _, targets := range o.targets {
		w.targets(targets)
	}
	w.close()
	w.num(o.x)
	w.text(o.altCost)
	ints(w, o.paid)
	w.num(o.lifeSymbols)
	w.replacements(o.replacements)
	w.num(int(o.card))
	w.num(int(o.source))
	w.triggering(o.triggering)
	w.flag(o.warped)
	w.flag(o.gone)
	w.flag(o.tapped)
	w.num(o.loyaltyActivatedTurn)
	w.num(o.damage)
	w.flag(o.deathtouched)
	ints(w, o.counters[:])
	ints(w, o.counterStamps[:])
	w.bits(uint64(o.goadedBy))
	w.flag(o.stayedOutOfCommandZone)
	w.num(o.enteredTurn)
	w.num(o.timestamp)
	w.characteristics(o.lastKnown)
	w.num(int(o.attachedTo))
	w.num(o.turnedOver)
	w.num(o.sourceTurnedOver)
}

func (w *writer) targets(targets []Target) {
	w.open()
	for _, t := range targets {
		w.num(int(t.Object))
		w.num(int(t.Player))
	}
	w.close()
}

// face writes the face as its characteristics and Oracle text: see [Game.fingerprint].
func (w *writer) face(f *face) {
	if absent(w, f) {
		return
	}
	w.printed(&f.Characteristics)
	w.text(f.Oracle)
}

// printed writes characteristics as a card or its copiable values have them.
func (w *writer) printed(c *model.Characteristics) {
	w.text(c.Name)
	w.manaCost(&c.ManaCost)
	w.bits(uint64(c.Supertypes))
	w.bits(uint64(c.Types))
	w.list(c.Subtypes)
	w.bits(uint64(c.Keywords))
	w.num(c.Toxic)
	w.bits(uint64(c.Restrictions))
	w.num(c.Power)
	w.num(c.Toughness)
	w.num(c.Loyalty)
	w.bits(uint64(c.ColorIndicator))
}

func (w *writer) manaCost(c *model.ManaCost) {
	ints(w, c.Symbols[:])
	ints(w, c.Phyrexian[:])
	w.num(c.Generic)
	w.num(c.X)
}

func (w *writer) list(l model.List[string]) {
	w.open()
	for s := range l.All {
		w.text(s)
	}
	w.close()
}

// characteristics writes the characteristics the layers computed, as an object's last known information holds them, but not its abilities: see [Game.fingerprint].
func (w *writer) characteristics(c *characteristics) {
	if absent(w, c) {
		return
	}
	w.face(c.values)
	w.num(int(c.mv))
	w.text(c.name)
	w.manaCost(&c.cost)
	w.bits(uint64(c.supertypes))
	w.bits(uint64(c.types))
	w.list(c.subtypes)
	w.bits(uint64(c.keywords))
	w.num(c.toxic)
	w.bits(uint64(c.hexproofFrom))
	w.bits(uint64(c.restrictions))
	w.num(c.power)
	w.num(c.toughness)
	w.bits(uint64(c.colorIndicator))
	w.filter(c.enchant)
}

// filter writes what the filter matches, but not the condition its code adds.
func (w *writer) filter(f *model.ObjectFilter) {
	if absent(w, f) {
		return
	}
	w.bits(uint64(f.Types))
	w.bits(uint64(f.ExcludedTypes))
	w.bits(uint64(f.Supertypes))
	w.bits(uint64(f.ExcludedSupertypes))
	w.list(f.Subtypes)
	w.list(f.ExcludedSubtypes)
	w.bits(uint64(f.Keywords))
	w.bits(uint64(f.ExcludedKeywords))
	w.flag(f.Token)
	w.flag(f.Nontoken)
	w.flag(f.This)
	w.flag(f.Another)
	w.flag(f.AttachedToSource)
	w.num(int(f.Controller))
}

// parts writes the modifications of an effect.
func (w *writer) parts(p *parts) {
	if absent(w, p) {
		return
	}
	w.open()
	for _, m := range p.mods {
		w.mod(m)
	}
	w.close()
	w.bits(uint64(p.layers))
	w.bits(uint64(p.reads))
	w.flag(p.loses)
	w.flag(p.grants)
	w.flag(p.grantsStatics)
}

// mod writes the modification, a grant as its place among the modifications of its effect: see [Game.fingerprint].
func (w *writer) mod(m mod) {
	switch m := m.(type) {
	case copyOf:
		w.text("copy")
		w.face(m.values)
	case control:
		w.text("control")
		w.num(int(m.by))
	case setTypes:
		w.text("setTypes")
		w.bits(uint64(m.types.Types))
		w.list(m.types.Subtypes)
	case setCreatureTypes:
		w.text("setCreatureTypes")
		w.list(m.types)
	case addTypes:
		w.text("addTypes")
		w.bits(uint64(m.types))
	case addSubtypes:
		w.text("addSubtypes")
		w.list(m.subtypes)
	case loseAll:
		w.text("loseAll")
	case addKeywords:
		w.text("addKeywords")
		w.bits(uint64(m.keywords))
	case loseKeywords:
		w.text("loseKeywords")
		w.bits(uint64(m.keywords))
	case addToxic:
		w.text("addToxic")
		w.num(m.n)
	case addHexproofFrom:
		w.text("addHexproofFrom")
		w.bits(uint64(m.colors))
	case grant:
		w.text("grant")
		w.num(m.index)
	case addEnchant:
		w.text("addEnchant")
		w.filter(m.enchants)
	case setPT:
		w.text("setPT")
		pt, fixed := m.pt.Fixed()
		w.flag(fixed)
		w.num(pt.Power)
		w.num(pt.Toughness)
		w.flag(m.reads)
		w.flag(m.defining)
	case modifyPT:
		w.text("modifyPT")
		w.num(m.pt.Power)
		w.num(m.pt.Toughness)
	}
}

func (w *writer) replacements(rs []replacementOf) {
	w.open()
	for _, r := range rs {
		w.text(r.r.Text)
		w.num(int(r.r.Kind))
		w.num(int(r.r.May))
		w.num(int(r.source))
		w.num(int(r.you))
	}
	w.close()
}

// triggering writes the time an ability triggered as its first event and its causes: see [Game.fingerprint].
func (w *writer) triggering(t *model.Triggering) {
	if absent(w, t) {
		return
	}
	w.num(t.First())
	w.open()
	for _, e := range t.Causes() {
		w.event(e)
	}
	w.close()
}

func (w *writer) event(e model.Event) {
	switch e := e.(type) {
	case model.StepBegan:
		w.text("stepBegan")
		w.num(int(e.Step))
		w.num(int(e.Active))
	case model.LeftZone:
		w.text("leftZone")
		w.num(int(e.Object))
		w.num(int(e.Became))
		w.num(int(e.From))
		w.num(int(e.To))
	case model.EnteredZone:
		w.text("enteredZone")
		w.num(int(e.Object))
		w.num(int(e.Was))
		w.num(int(e.From))
		w.num(int(e.To))
	case model.Transformed:
		w.text("transformed")
		w.num(int(e.Object))
	case model.DamageDealt:
		w.text("damageDealt")
		w.num(int(e.Source))
		w.num(e.Amount)
		w.recipient(e.To)
		w.flag(e.Combat)
	case model.CombatDamage:
		w.text("combatDamage")
		w.event(e.DamageDealt)
		w.num(int(e.Controller))
	case model.BecameTarget:
		w.text("becameTarget")
		w.num(int(e.Object))
		w.num(int(e.Of))
	case model.SpellCast:
		w.text("spellCast")
		w.num(int(e.Spell))
	case model.Proliferated:
		w.text("proliferated")
		w.num(int(e.Player))
	case model.Scried:
		w.text("scried")
		w.num(int(e.Player))
	case model.Surveilled:
		w.text("surveilled")
		w.num(int(e.Player))
	case model.AttackerDeclared:
		w.text("attackerDeclared")
		w.num(int(e.Attacker))
		w.num(int(e.Player))
		w.recipient(e.Attacked)
		w.num(int(e.Defending))
	case model.TappedForMana:
		w.text("tappedForMana")
		w.num(int(e.Permanent))
		w.num(int(e.Player))
	}
}

func (w *writer) recipient(r model.Recipient) {
	p, isPlayer := r.Player()
	id, _ := r.Object()
	w.flag(isPlayer)
	w.num(int(p))
	w.num(int(id))
}

func (w *writer) combat(c *combat) {
	ints(w, c.declaring)
	w.open()
	for _, a := range c.attacks {
		w.num(int(a.Attacker))
		w.num(int(a.Defender))
		w.num(int(a.Planeswalker))
	}
	w.close()
	w.open()
	for _, b := range c.blocks {
		w.num(int(b.Blocker))
		w.num(int(b.Attacker))
	}
	w.close()
	ints(w, c.removed)
	w.num(int(c.damageStep))
	ints(w, c.struckFirst)
}

func (w *writer) before(b *beforeEvent) {
	if absent(w, b) {
		return
	}
	w.replacements(b.statics)
	w.replacements(b.own)
	ints(w, b.battlefield)
}

// pending writes the triggered ability waiting to be put on the stack, but not the ability it is, which its source's abilities tell.
func (w *writer) pending(p *pendingTrigger) {
	w.num(int(p.Source))
	w.num(p.Ability)
	w.num(p.ID)
	w.text(p.Condition)
	w.triggering(p.triggering)
	w.num(int(p.controller))
}

// delayed writes the delayed triggered ability as its text, the kinds of events it triggers on and its zones: see [Game.fingerprint].
func (w *writer) delayed(d *delayedTriggeredAbility) {
	w.num(int(d.source))
	w.num(int(d.controller))
	w.text(d.ability.String())
	w.bits(uint64(d.ability.Kinds()))
	w.bits(uint64(d.ability.Zones()))
}

func (w *writer) effect(e *effect) {
	w.num(int(e.id))
	w.num(e.timestamp)
	w.num(int(e.source))
	w.num(int(e.you))
	w.num(e.turn)
	ints(w, e.objects)
	w.parts(&e.parts)
	w.open()
	for _, r := range e.rules {
		w.scope(r.Scope)
		w.rulesMod(r.Mod)
	}
	w.close()
	w.num(int(e.until.point))
	w.num(int(e.until.player))
}

func (w *writer) scope(s model.Scope) {
	switch s := s.(type) {
	case nil:
		w.text("everything")
	case model.TheseObjects:
		w.text("these")
		ints(w, s)
	case model.Matching:
		w.text("matching")
		w.bits(uint64(s.Zones))
		w.filter(&s.Filter)
	}
}

// rulesMod writes the modification of the rules but for what its code decides, and a permission's alternative cost as its name: see [Game.fingerprint].
func (w *writer) rulesMod(m model.RulesMod) {
	switch m := m.(type) {
	case model.CastPermission:
		w.text("castPermission")
		w.num(int(m.From))
		w.text(m.Using)
		w.text(m.Instead.Name)
		w.num(m.PerTurn)
		w.flag(m.OnYourTurn)
		w.flag(m.AnyMana)
		w.flag(m.ExileInstead)
		w.num(m.Tax)
		w.num(m.AfterTurn)
		w.flag(m.Transformed)
	case model.CastProhibition:
		w.text("castProhibition")
		w.text(m.Text)
	case model.AsThoughFlash:
		w.text("asThoughFlash")
	case model.LandPermission:
		w.text("landPermission")
		w.num(int(m.From))
	case model.CantBeBlockedBy:
		w.text("cantBeBlockedBy")
		w.bits(uint64(m.Colors))
	case model.SpellCostEffect:
		w.text("spellCostEffect")
		w.num(m.Generic)
	case model.TotalCostEffect:
		w.text("totalCostEffect")
		w.num(m.Minimum)
	case model.NoMaximumHandSize:
		w.text("noMaximumHandSize")
	}
}

// spellCast writes the spell cast this turn as it was as it became cast, and the rule it was cast through.
func (w *writer) spellCast(s *spellCast) {
	w.num(int(s.player))
	o := &s.spell
	w.printed(&o.Characteristics)
	w.num(int(o.ID))
	w.num(int(o.Kind))
	w.flag(o.Token)
	w.num(int(o.Zone))
	w.num(int(o.Owner))
	w.num(int(o.Controller))
	ints(w, o.Counters[:])
	w.flag(o.Tapped)
	w.flag(o.Commander)
	w.flag(o.Warped)
	w.text(o.AlternativeCost)
	w.num(o.X)
	w.text(string(o.Form))
	w.flag(o.Transformed)
	w.manaCost(&o.FrontCost)
	w.num(int(o.AttachedTo))
	r := &s.via
	w.num(int(r.origin))
	w.num(int(r.source))
	w.num(int(r.effect))
	w.face(r.key.face)
	w.num(int(r.key.grantor))
	w.num(int(r.key.effect))
	w.num(r.key.part)
	w.num(r.key.mod)
	w.num(r.index)
	w.text(string(r.form))
}

func (w *writer) choice(c *Choice) {
	if absent(w, c) {
		return
	}
	w.num(int(c.Player))
	w.num(int(c.Object))
	w.num(int(c.Purpose.Action))
	w.num(int(c.Purpose.Counter))
	w.text(c.Text)
	w.open()
	for _, o := range c.Options {
		w.num(int(o.Kind))
		w.num(int(o.Object))
		w.num(int(o.Player))
		w.num(o.Number)
		w.num(int(o.Color))
		w.num(int(o.Counter))
		w.text(o.Text)
	}
	w.close()
	w.num(c.Least)
	w.num(c.Most)
	w.flag(c.MoreThanOnce)
	w.flag(c.Ordered)
}
