package engine

import (
	"cmp"
	"encoding/hex"
	"slices"
	"strconv"

	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// Fingerprint is a check of determinism: what a game has come to, written so that two games compare. A game and its clone have the same, and keep it as they play on
// with the same acts and answers; a game that came to another fingerprint than its twin didn't play deterministically. It isn't equality: it leaves out what the game is made of
// beyond what it has come to (its catalog, its chooser), and holds the state of its random source, so two games alike at the table may have different ones.
// The zero Fingerprint is no game's.
type Fingerprint struct{ s string }

// String returns the fingerprint as text, for a person reading a difference: its form isn't promised.
func (f Fingerprint) String() string { return f.s }

// Fingerprint returns the fingerprint of all the game has come to.
func (g *Game) Fingerprint() Fingerprint { return Fingerprint{string(g.fingerprint(nil))} }

// fingerprint appends to b all the game has come to, a line for each player, card and object and for each other part of the game,
// and returns the extended buffer. Two games that have come to the same have the same fingerprint, which is what [Checks.Replay] compares ([Game.replay]).
//
// It writes the game's state field by field. It leaves out what the game is made of that isn't what it has come to: its catalog, its chooser, its replay driver (the journal, how it keeps itself, the act being done), the room it keeps for last known information,
// how it is being played, and what the layers have computed of it, which they compute again from the rest.
// A definition, a value made from a card's data or by its code that nothing changes once made, a face, an ability, a triggering, is written as its data,
// with the numbers of modes and targets as the object it is of sees them; it leaves out:
//   - code: what an effect does, a trigger condition, an "if" clause, a replacement effect, a filter's condition and which spells or lands a rule is about,
//     a cost worked out, a power and toughness that isn't fixed;
//   - what follows from the rest: the abilities a face compiles to, the ability an object on the stack is, the sample a triggering is checked against,
//     the paragraph a triggered ability's text is, why a definition isn't one;
//   - costs and casting: an ability's cost, a card's forms, its alternative costs' costs, additional and optional costs, cast rules, self grants and partner abilities;
//   - the reflexive triggered abilities an effect can create, a static ability's replacement effects, and the ability a static ability grants, written as what grants it;
//   - a card's definition, but for a token's: it is the catalog's, which its name tells apart.
//
// A divergence confined to what is left out is told only once it decides something written, an object affected or a choice offered,
// which doing the acts again compares too ([Game.ask]), and only within the acts done again from the game last kept ([actsKept]): a divergence that decides nothing
// written before the game is kept again is in the game kept, and never told. Each of these is code, or data a card's code makes along with what is written,
// so a card whose code isn't deterministic shows it in what is written too, unless its nondeterminism lands only there.
func (g *Game) fingerprint(b []byte) []byte {
	w := writer{b: b, g: g}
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
	w.num(int(g.clock))
	w.flag(g.resolving)
	w.flag(g.unsettled)
	for _, kinds := range g.triggerKinds {
		w.bits(uint64(kinds))
	}
	var buf [32]byte
	state, _ := g.pcg.AppendBinary(buf[:0]) // the state of the random source, which never fails to append
	w.b = hex.AppendEncode(w.b, state)      // in hex, as the fingerprint is text
	w.b = append(w.b, ' ')
	for p := range g.players {
		w.lineOf("players", p)
		w.ownedZones(&g.objects.byOwner[p])
		w.player(&g.players[p])
	}
	for c := range g.objects.cards {
		w.lineOf("cards", c)
		w.card(&g.objects.cards[c])
	}
	for id := range g.objects.byID {
		w.lineOf("objects", id)
		w.object(ObjectID(id), &g.objects.byID[id])
	}
	w.line("zones")
	ints(&w, g.objects.battlefield)
	ints(&w, g.objects.phasedOut)
	ints(&w, g.objects.stack)
	ints(&w, g.objects.exile)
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
	w.line("designations")
	for _, d := range sortedDesignations(g.designations) {
		w.designation(&d)
	}
	w.line("controlledByEffects")
	for _, c := range g.controlledByEffects {
		w.num(int(c.id))
		w.num(int(c.by))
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
type writer struct {
	b []byte
	g *Game
	// v is the game as the object whose parts are being written sees it, which works out the numbers of modes and targets an effect has ([writer.seenBy]).
	v view
}

// seenBy has the numbers the parts written next have be worked out as the source sees them, for the player.
func (w *writer) seenBy(source ObjectID, you PlayerID) { w.v = view{g: w.g, source: source, you: you} }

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

// counters writes the counters, each kind there is with its number.
func (w *writer) counters(c model.Counters) {
	w.open()
	for kind, n := range c.All() {
		w.num(int(kind))
		w.num(n)
	}
	w.close()
}

// ownedZones writes the lists of the zones the game keeps for a player.
func (w *writer) ownedZones(own *ownedZones) {
	ints(w, own.library)
	ints(w, own.hand)
	ints(w, own.graveyard)
	ints(w, own.commandZone)
}

func (w *writer) player(p *player) {
	w.num(p.landsPlayed)
	ints(w, p.pool[:])
	w.num(p.life)
	w.counters(p.counters)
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
		w.seenBy(0, c.owner)
		w.face(&c.entry.Face)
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
func (w *writer) object(id ObjectID, o *object) {
	w.seenBy(id, o.controller)
	w.num(int(o.zone))
	w.num(int(o.form))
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
	w.num(int(o.alternativeCost))
	ints(w, o.paid)
	w.num(o.lifeSymbols)
	w.moveReplacements(o.replacements)
	w.num(int(o.card))
	w.num(int(o.source))
	w.triggering(o.triggering)
	w.flag(o.warped)
	w.flag(o.gone)
	w.flag(o.tapped)
	w.num(o.loyaltyActivatedTurn)
	w.num(o.damage)
	w.flag(o.deathtouched)
	w.counters(o.counters)
	w.open()
	for _, s := range o.keywordStamps {
		w.num(int(s.kind))
		w.num(int(s.at))
	}
	w.close()
	w.flag(o.stayedOutOfCommandZone)
	w.num(o.enteredTurn)
	w.num(int(o.timestamp))
	w.characteristics(o.lastKnown)
	w.num(int(o.attachedTo))
	w.num(o.turnedOver)
	w.num(o.sourceTurnedOver)
	w.num(int(o.phased.under))
	w.num(int(o.phased.inUntapStepOf))
	w.flag(o.phased.indirectly)
}

func (w *writer) targets(targets []Target) {
	w.open()
	for _, t := range targets {
		w.num(int(t.Object))
		w.num(int(t.Player))
	}
	w.close()
}

// face writes the face as its copiable values and whether it watches itself, but not its costs and rules of casting, nor their code: see [Game.fingerprint].
func (w *writer) face(f *cardtext.Face) {
	if absent(w, f) {
		return
	}
	v := &f.CopiableValues
	w.printed(&v.Characteristics)
	w.text(v.Oracle)
	w.open()
	for _, a := range v.Abilities {
		w.ability(a)
	}
	w.close()
	w.open()
	for i := range v.AlternativeCosts {
		w.alternativeCost(&v.AlternativeCosts[i])
	}
	w.close()
	w.filter(v.Enchant)
	w.flag(f.WatchesItself)
}

// ability writes the ability as its kind, what is chosen for its effect as it is put on the stack and what its kind has besides, but not its cost nor its code.
func (w *writer) ability(a model.Ability) {
	switch a := a.(type) {
	case model.ManaAbility:
		w.text("mana")
		w.num(int(a.Kind))
		ints(w, a.Mana[:])
		w.num(a.Damage)
	case model.ActivatedAbility:
		w.text("activated")
		w.flag(a.SorcerySpeed)
		w.flag(a.Loyalty)
		w.announcement(a.Effect.Announcement())
		w.num(int(a.Keyword))
	case model.TriggeredAbility:
		w.text("triggered")
		w.triggeredAbility(&a)
	case model.Static:
		w.text("static")
		w.bits(uint64(a.Zones))
		w.flag(a.CharacteristicDefining)
		w.scope(a.Effect.Objects)
		w.modelMods(a.Effect.Mods)
		w.rules(a.Effect.Rules)
	case model.SpellAbility:
		w.text("spell")
		w.announcement(a.Effect.Announcement())
	case model.ParameterizedKeyword:
		w.text("parameterized")
		w.num(int(a.Keyword))
		w.num(a.N)
		w.bits(uint64(a.From))
	}
}

// triggeredAbility writes the triggered ability as its text, the kinds of events it triggers on, its zones, what is chosen for its effect and the keyword it is, but not its code.
func (w *writer) triggeredAbility(a *model.TriggeredAbility) {
	w.text(a.String())
	w.bits(uint64(a.Kinds()))
	w.bits(uint64(a.Zones()))
	w.announcement(a.Announcement())
	w.num(int(a.Keyword()))
}

// announcement writes what is chosen for an effect as it is put on the stack, the numbers as the object being written sees them.
func (w *writer) announcement(a model.Announcement) {
	w.flag(a.Modal)
	w.flag(a.MoreThanOnce)
	least, most := a.Number(&w.v)
	w.num(least)
	w.num(most)
	w.open()
	for _, m := range a.Modes {
		w.text(m.Text)
		w.open()
		for _, t := range m.Targets {
			least, most := t.Number(&w.v)
			w.num(least)
			w.num(most)
			w.open()
			for i := range t.AnyOf {
				s := &t.AnyOf[i]
				w.num(int(s.Kind))
				w.filter(&s.Filter)
				w.num(int(s.Zone))
				w.num(int(s.Player))
			}
			w.close()
		}
		w.close()
	}
	w.close()
}

// alternativeCost writes the alternative cost as its kind and what it makes the spell become, but not the cost, which is code.
func (w *writer) alternativeCost(a *model.AlternativeCost) {
	w.num(int(a.Kind()))
	w.modelMods(a.Becomes())
}

// printed writes characteristics as a card or its copiable values have them.
func (w *writer) printed(c *model.Characteristics) {
	w.text(c.Name)
	w.manaCost(&c.ManaCost)
	w.bits(uint64(c.Supertypes))
	w.bits(uint64(c.Types))
	w.list(c.Subtypes)
	w.bits(uint64(c.Keywords))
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
	w.bits(uint64(f.Colors))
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
func (w *writer) parts(p *cardtext.Parts) {
	if absent(w, p) {
		return
	}
	w.open()
	for _, m := range p.Mods {
		w.mod(m)
	}
	w.close()
	w.bits(uint64(p.Layers))
	w.bits(uint64(p.Reads))
	w.flag(p.Loses)
	w.flag(p.Grants)
	w.flag(p.GrantsStatics)
	w.bits(uint64(p.GrantsTriggers))
}

// mod writes the modification, a grant as its place among the modifications of its effect: see [Game.fingerprint].
func (w *writer) mod(m cardtext.Mod) {
	switch m := m.(type) {
	case cardtext.CopyOf:
		w.text("copy")
		w.face(m.Values)
	case cardtext.Control:
		w.text("control")
	case cardtext.SetTypes:
		w.text("setTypes")
		w.bits(uint64(m.Types.Types))
		w.list(m.Types.Subtypes)
	case cardtext.SetCreatureTypes:
		w.text("setCreatureTypes")
		w.list(m.Types)
	case cardtext.AddTypes:
		w.text("addTypes")
		w.bits(uint64(m.Types))
	case cardtext.AddSubtypes:
		w.text("addSubtypes")
		w.list(m.Subtypes)
	case cardtext.LoseAll:
		w.text("loseAll")
	case cardtext.AddKeywords:
		w.text("addKeywords")
		w.bits(uint64(m.Keywords))
	case cardtext.LoseKeywords:
		w.text("loseKeywords")
		w.bits(uint64(m.Keywords))
	case cardtext.Grant:
		w.text("grant")
		w.num(m.Index)
	case cardtext.AddEnchant:
		w.text("addEnchant")
		w.filter(m.Enchants)
	case cardtext.SetPT:
		w.text("setPT")
		pt, fixed := m.PT.Fixed()
		w.flag(fixed)
		w.num(pt.Power)
		w.num(pt.Toughness)
		w.flag(m.Reads)
		w.flag(m.Defining)
	case cardtext.ModifyPT:
		w.text("modifyPT")
		w.num(m.PT.Power)
		w.num(m.PT.Toughness)
	}
}

// moveReplacements writes the replacement effects of zone changes that came with an object, each with its source and its controller, but for its code.
func (w *writer) moveReplacements(rs []replacementOf[model.ProposedMove]) {
	w.open()
	for i := range rs {
		writeReplacement(w, &rs[i].r)
		w.num(int(rs[i].source))
		w.num(int(rs[i].you))
		w.num(int(rs[i].from))
	}
	w.close()
}

// inForce writes the replacement effects in force, each with its source and its controller, but for its code.
func (w *writer) inForce(rs []inForce) {
	w.open()
	for i := range rs {
		w.inForceOne(&rs[i])
	}
	w.close()
}

func (w *writer) inForceOne(r *inForce) {
	w.replacementEffect(r.effect)
	w.num(int(r.source))
	w.num(int(r.you))
	w.num(int(r.from))
}

// replacementEffect writes the replacement effect as the type of event it watches for and what it is but for its code.
// Each type of [model.Proposed] has its case. No linter sees a generic type's instantiations: TestFingerprintKnowsEveryVariant, which wants its list of variants to have one for each type
// that implements Affected, checks in its place that none is missing from the fingerprint.
func (w *writer) replacementEffect(e model.ReplacementEffect) {
	switch r := e.(type) {
	case model.Replacement[model.ProposedMove]:
		w.text("move")
		writeReplacement(w, &r)
	case model.Replacement[model.ProposedCounters]:
		w.text("counters")
		writeReplacement(w, &r)
	case model.Replacement[model.ProposedProliferate]:
		w.text("proliferate")
		writeReplacement(w, &r)
	case model.Replacement[model.ProposedDamage]:
		w.text("damage")
		writeReplacement(w, &r)
	}
}

// writeReplacement writes the replacement effect but for its code.
func writeReplacement[E model.Proposed](w *writer, r *model.Replacement[E]) {
	w.text(r.Text)
	w.num(int(r.Kind))
	w.num(int(r.May))
	w.flag(r.This)
}

// resolutionReplacements writes the replacement effects of resolutions in force: the objects they watch, then each as [writer.inForce] writes it.
func (w *writer) resolutionReplacements(rs []resolutionReplacement) {
	w.open()
	for i := range rs {
		ints(w, rs[i].affected)
		ints(w, rs[i].players)
		w.inForceOne(&rs[i].r)
	}
	w.close()
}

// scopedReplacements writes the replacement effects of an effect: the objects each watches, then the effect as what it is but for its code.
func (w *writer) scopedReplacements(rs []model.ScopedReplacement) {
	w.open()
	for _, r := range rs {
		ints(w, r.Affected)
		ints(w, r.Players)
		w.replacementEffect(r.Effect)
		w.num(r.Shield)
	}
	w.close()
}

// triggering writes the time an ability triggered as its first event, its causes and what is chosen for its effect, but not the code of its effect and its "if" clause.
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
	if e := t.Effect(); !absent(w, e) {
		w.announcement(e.Announcement())
	}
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
	ints(w, c.removedBlockers)
	ints(w, c.removedAttacked)
	w.num(int(c.damageStep))
	ints(w, c.struckFirst)
}

func (w *writer) before(b *beforeEvent) {
	if absent(w, b) {
		return
	}
	w.inForce(b.statics)
	w.inForce(b.own)
	w.resolutionReplacements(b.resolutions)
	ints(w, b.battlefield)
}

// pending writes the triggered ability waiting to be put on the stack, but not the ability it is, which its source's abilities tell.
func (w *writer) pending(p *pendingTrigger) {
	w.seenBy(p.Source, p.controller)
	w.num(int(p.Source))
	w.num(p.Ability)
	w.num(p.ID)
	w.text(p.Condition)
	w.triggering(p.triggering)
	w.num(int(p.controller))
}

func (w *writer) delayed(d *delayedTriggeredAbility) {
	w.seenBy(d.source, d.controller)
	w.num(int(d.source))
	w.num(int(d.controller))
	w.triggeredAbility(&d.ability)
}

func (w *writer) effect(e *effect) {
	w.seenBy(e.source, e.you)
	w.num(int(e.id))
	w.num(int(e.timestamp))
	w.num(int(e.source))
	w.num(int(e.you))
	ints(w, e.objects)
	w.parts(&e.parts)
	w.rules(e.rules)
	w.scopedReplacements(e.replacements)
	w.num(e.shield)
	w.duration(&e.until)
}

// sortedDesignations returns the designations by holder, who gave them, then kind: the order they were given in is no part of the game,
// so that two histories that come to the same game have the same fingerprint.
func sortedDesignations(ds []designation) []designation {
	if len(ds) < 2 {
		return ds
	}
	sorted := slices.Clone(ds)
	slices.SortFunc(sorted, func(a, b designation) int {
		return cmp.Or(cmp.Compare(a.holder, b.holder), cmp.Compare(a.by, b.by), cmp.Compare(a.kind, b.kind))
	})
	return sorted
}

func (w *writer) designation(d *designation) {
	w.num(int(d.kind))
	w.num(int(d.holder))
	w.num(int(d.by))
	w.duration(&d.until)
}

// duration writes the point of a duration, and whose turn and which turn it is about: not its condition, which is code.
func (w *writer) duration(d *duration) {
	w.num(int(d.point))
	w.num(int(d.player))
	w.num(d.turn)
	w.flag(d.next)
}

func (w *writer) rules(rs []model.ScopedRulesMod) {
	w.open()
	for _, r := range rs {
		w.scope(r.Scope)
		w.rulesMod(r.Mod)
	}
	w.close()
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

// rulesMod writes the modification of the rules but for what its code decides, and a permission's alternative cost as its kind: see [Game.fingerprint].
func (w *writer) rulesMod(m model.RulesMod) {
	switch m := m.(type) {
	case model.CastPermission:
		w.text("castPermission")
		w.num(int(m.From))
		w.num(int(m.Using))
		w.alternativeCost(&m.Instead)
		w.num(m.PerTurn)
		w.flag(m.OnYourTurn)
		w.num(int(m.Spend))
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
	case model.CantBeBlocked:
		w.text("cantBeBlocked")
		w.filter(&m.By)
	case model.CantBlock:
		w.text("cantBlock")
		w.filter(&m.Attackers)
	case model.MinimumBlockers:
		w.text("minimumBlockers")
		w.num(m.N)
	case model.SpellCostEffect:
		w.text("spellCostEffect")
		w.num(m.Generic)
		w.num(m.LeastMana)
	case model.ActivationCostEffect:
		w.text("activationCostEffect")
		w.num(m.Generic)
		w.num(m.LeastMana)
	case model.DoesntUntap:
		w.text("doesntUntap")
	case model.ActivationProhibition:
		w.text("activationProhibition")
		w.text(m.Text)
	case model.TotalCostEffect:
		w.text("totalCostEffect")
		w.num(m.Minimum)
	case model.NoMaximumHandSize:
		w.text("noMaximumHandSize")
		w.num(int(m.Players))
	case model.SetMaximumHandSize:
		w.text("setMaximumHandSize")
		w.num(int(m.Players))
		w.num(m.N)
	case model.ModifyMaximumHandSize:
		w.text("modifyMaximumHandSize")
		w.num(int(m.Players))
		w.num(m.By)
	case model.CantGainLife:
		w.text("cantGainLife")
		w.num(int(m.Players))
	case model.CantLoseLife:
		w.text("cantLoseLife")
		w.num(int(m.Players))
	case model.CantGetCounters:
		w.text("cantGetCounters")
		w.num(int(m.Players))
		w.num(int(m.Kind))
	case model.CantHaveCountersPut:
		w.text("cantHaveCountersPut")
		w.num(int(m.Kind))
	case model.PlayerKeywords:
		w.text("playerKeywords")
		w.num(int(m.Players))
		w.bits(uint64(m.Keywords))
	case model.CantBeCountered:
		w.text("cantBeCountered")
	case model.DamageCantBePrevented:
		w.text("damageCantBePrevented")
	case model.SpendMana:
		w.text("spendMana")
		w.num(int(m.Players))
		w.num(int(m.AsThough))
	}
}

// modelMods writes the modifications of characteristics an ability or an alternative cost makes, but for what the code of a value decides, and a granted ability as what grants it.
func (w *writer) modelMods(ms []model.Mod) {
	w.open()
	for _, m := range ms {
		switch m := m.(type) {
		case model.SetTypes:
			w.text("setTypes")
			w.bits(uint64(m.Types.Types))
			w.list(m.Types.Subtypes)
		case model.SetCreatureTypes:
			w.text("setCreatureTypes")
			w.list(m.Types)
		case model.AddTypes:
			w.text("addTypes")
			w.bits(uint64(m.Types))
		case model.AddSubtypes:
			w.text("addSubtypes")
			w.list(m.Subtypes)
		case model.LoseKeywords:
			w.text("loseKeywords")
			w.bits(uint64(m.Keywords))
		case model.GainControl:
			w.text("gainControl")
		case model.LoseAll:
			w.text("loseAll")
		case model.AddKeywords:
			w.text("addKeywords")
			w.bits(uint64(m.Keywords))
		case model.AddEnchant:
			w.text("addEnchant")
			w.filter(&m.Enchants)
		case model.SetPT:
			w.text("setPT")
			pt, fixed := m.PT.Fixed()
			w.flag(fixed)
			w.num(pt.Power)
			w.num(pt.Toughness)
		case model.ModifyPT:
			w.text("modifyPT")
			w.num(m.PT.Power)
			w.num(m.PT.Toughness)
		case model.GrantAbility:
			w.text("grantAbility")
		}
	}
	w.close()
}

// spellCast writes the spell cast this turn as it was as it became cast, and the rule it was cast through.
func (w *writer) spellCast(s *spellCast) {
	w.seenBy(s.spell.ID, s.player)
	w.num(int(s.player))
	o := &s.spell
	w.printed(&o.Characteristics)
	w.num(int(o.ID))
	w.num(int(o.Kind))
	w.flag(o.Token)
	w.num(int(o.Zone))
	w.num(int(o.Owner))
	w.num(int(o.Controller))
	w.counters(o.Counters)
	w.flag(o.Tapped)
	w.flag(o.Commander)
	w.flag(o.Warped)
	w.num(int(o.AlternativeCost))
	w.num(o.X)
	w.num(int(o.Form))
	w.flag(o.Transformed)
	w.manaCost(&o.FrontCost)
	w.num(int(o.AttachedTo))
	r := &s.via
	w.num(int(r.origin))
	w.num(int(r.source))
	w.num(int(r.effect))
	w.face(r.key.Face)
	w.num(int(r.key.Grantor))
	w.num(int(r.key.Effect))
	w.num(r.key.Part)
	w.num(r.key.Mod)
	w.num(r.index)
	w.num(int(r.form))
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
		w.num(int(o.Form))
		w.text(o.Text)
	}
	w.close()
	w.num(c.Least)
	w.num(c.Most)
	w.flag(c.MoreThanOnce)
	w.flag(c.Ordered)
}
