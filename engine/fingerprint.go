package engine

import (
	"encoding/hex"
	"fmt"
	"strconv"

	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/replacement"
	"mtg-engine/engine/internal/rules"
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
func (g *Game) Fingerprint() Fingerprint { return Fingerprint{string(appendFingerprint(nil, g))} }

// appendFingerprint appends to b all the game has come to ([writer.game]), and returns the extended buffer.
// Two games that have come to the same have the same fingerprint, which is what [Checks.Replay] compares ([Game.replay]).
func appendFingerprint(b []byte, g *Game) []byte {
	w := writer{b: b, g: g}
	w.game()
	return w.b
}

// writer appends the parts of a game to its buffer, each value followed by a space.
type writer struct {
	b []byte
	g *Game
	// v is the game as the object whose parts are being written sees it, which works out the numbers of modes and targets an effect has ([writer.seenBy]).
	v view
}

// game writes all the game has come to, a line for each player, card and object and for each other part of the game.
//
// It writes the game's state field by field. It leaves out what the game is made of that isn't what it has come to: its catalog, its replay driver (its chooser, the journal, how it keeps itself, the act being done, its fault), the room it keeps for last known information,
// how it is being played, how many changes the layers were told of, and what they have computed of it, which they compute again from the rest.
// The object table writes its cards, objects and zones, and what its cards' abilities can trigger on ([objects.Table.Fingerprint], [objects.Table.FingerprintTriggerKinds]).
// Its counters, damage, zone changes, leaving and state-based actions mechanics hold nothing.
// A definition, a value made from a card's data or by its code that nothing changes once made, a face, an ability, a triggering, is written as its data,
// with the numbers of modes and targets as the object it is of sees them; it leaves out:
//   - code: what an effect does, a trigger condition, an "if" clause, a replacement effect, a filter's condition and which spells or lands a rule is about,
//     what mana may be spent on and what spending it triggers, a cost worked out, a power and toughness that isn't fixed;
//   - what follows from the rest: the abilities a face compiles to, the ability an object on the stack is, the sample a triggering is checked against,
//     the paragraph a triggered ability's text is, why a definition isn't one;
//   - costs and casting: an ability's cost, a card's forms, its alternative costs' costs, additional and optional costs, cast rules, self grants, partner abilities and beginning the game on the battlefield;
//   - the reflexive triggered abilities an effect can create, a static ability's replacement effects, and the ability a static ability grants, written as what grants it;
//   - a card's definition, but for a token's: it is the catalog's, which its name tells apart;
//   - what reversing an illegal action takes back of a triggered ability (734.1), and which ability of its source a waiting one is: they follow from the acts played,
//     and show in what is written once used.
//
// A divergence confined to what is left out is told only once it decides something written, an object affected or a choice offered,
// which doing the acts again compares too ([Game.ask]), and only within the acts done again from the game last kept ([actsKept]): a divergence that decides nothing
// written before the game is kept again is in the game kept, and never told. Each of these is code, or data a card's code makes along with what is written,
// so a card whose code isn't deterministic shows it in what is written too, unless its nondeterminism lands only there.
func (w *writer) game() {
	g := w.g
	w.line("game")
	w.num(int(g.format))
	g.world.Turn.Fingerprint((*mechanicWriter)(w))
	g.outcome.Fingerprint((*mechanicWriter)(w))
	g.world.Batch.FingerprintDepth((*mechanicWriter)(w))
	g.triggers.FingerprintTriggerings((*mechanicWriter)(w))
	g.world.Effects.FingerprintMade((*mechanicWriter)(w))
	g.world.Layers.Fingerprint((*mechanicWriter)(w))
	g.stackResolving.Fingerprint((*mechanicWriter)(w))
	g.monarch.Fingerprint((*mechanicWriter)(w))
	g.world.Batch.FingerprintUnsettled((*mechanicWriter)(w), g.world.Layers.Changes())
	g.world.Objects.FingerprintTriggerKinds((*mechanicWriter)(w))
	var buf [32]byte
	state, _ := g.pcg.AppendBinary(buf[:0]) // the state of the random source, which never fails to append
	w.b = hex.AppendEncode(w.b, state)      // in hex, as the fingerprint is text
	w.b = append(w.b, ' ')
	for p := range g.world.Players.Count() {
		w.lineOf("players", int(p))
		g.world.Objects.FingerprintOwned((*mechanicWriter)(w), p)
		g.world.Players.Fingerprint((*mechanicWriter)(w), p)
	}
	g.world.Objects.Fingerprint((*mechanicWriter)(w))
	w.line("zones")
	g.world.Objects.FingerprintZones((*mechanicWriter)(w))
	w.line("combat")
	g.combat.Fingerprint((*mechanicWriter)(w))
	g.world.Batch.FingerprintEvents((*mechanicWriter)(w))
	g.triggers.Fingerprint((*mechanicWriter)(w))
	g.world.Effects.Fingerprint((*mechanicWriter)(w))
	g.knowledge.Fingerprint((*mechanicWriter)(w))
	g.permanents.Fingerprint((*mechanicWriter)(w))
	g.casting.Fingerprint((*mechanicWriter)(w))
	w.line("waiting")
	w.choice(g.waiting)
	w.b = append(w.b, '\n')
}

// seenBy has the numbers the parts written next have be worked out as the source sees them, for the player.
func (w *writer) seenBy(source model.ObjectID, you model.PlayerID) {
	w.v = view{g: w.g, source: source, you: you}
}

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
func ints[T ~int | ~uint8](w *writer, s []T) {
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

func (w *writer) targets(targets []model.Target) {
	w.open()
	for _, t := range targets {
		w.num(int(t.Object))
		w.num(int(t.Player))
	}
	w.close()
}

// face writes the face as its copiable values and whether it watches itself, but not its costs and rules of casting, nor their code: see [writer.game].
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
	w.playerFilter(v.EnchantPlayer)
	w.flag(f.WatchesItself)
}

// ability writes the ability as its kind, what is chosen for its effect as it is put on the stack and what its kind has besides, but not its cost nor its code.
func (w *writer) ability(a model.Ability) {
	switch a := a.(type) {
	case model.ManaAbility:
		w.text("mana")
		w.num(int(a.Kind))
		ints(w, a.Mana[:])
		if a.Among != nil {
			w.filter(a.Among)
		}
		w.num(a.Damage)
	case model.TriggeredManaAbility:
		w.text("triggered mana")
		w.num(int(a.TapsFor))
		ints(w, a.Adds[:])
	case model.ActivatedAbility:
		w.text("activated")
		w.flag(a.SorcerySpeed)
		w.flag(a.Loyalty)
		w.flag(a.OncePerTurn)
		w.announcement(a.Effect.Announcement())
		w.num(int(a.Keyword))
		if a.FromGraveyard {
			w.text("fromGraveyard")
		}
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
		w.manaCost(&a.Cost)
		if a.Quality != nil {
			w.filter(a.Quality)
		}
	}
}

// triggeredAbility writes the triggered ability as its text, the kinds of events it triggers on, its zones, what is chosen for its effect, the keyword it is and its chapter number, but not its code.
func (w *writer) triggeredAbility(a *model.TriggeredAbility) {
	w.text(a.String())
	w.bits(uint64(a.Kinds()))
	w.bits(uint64(a.Zones()))
	w.announcement(a.Announcement())
	w.num(int(a.Keyword()))
	if cost, _ := a.ReplicateCost(); cost.Extra != (model.ManaCost{}) {
		w.manaCost(&cost.Extra)
	}
	if a.IsTriggeredOnceEachTurn() {
		w.text("once each turn")
	}
	if a.IsDoneOnceEachTurn() {
		w.text("done once")
	}
	if a.CountsResolutions() {
		w.text("counts resolutions")
	}
	if n := a.Chapter(); n > 0 {
		w.text("chapter")
		w.num(n)
	}
}

// announcement writes what is chosen for an effect as it is put on the stack, the numbers as the object being written sees them.
func (w *writer) announcement(a model.Announcement) {
	w.flag(a.Modal)
	w.flag(a.MoreThanOnce)
	w.flag(a.Limit == model.ModeLimitOncePerTurn)
	if a.Limit == model.ModeLimitOnce {
		w.text("modes chosen once")
	}
	if a.ModesAtRandom(&w.v) {
		w.text("modes at random")
	}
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
			w.flag(t.ForEachOpponent)
			if t.Other() {
				w.text("other")
			}
			if t.AtRandom() {
				w.text("at random")
			}
			if t.NeedsGift() {
				w.text("needs gift")
			}
			if amount, divided := t.Divided(&w.v); divided {
				w.text("divided")
				w.num(amount)
			}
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

// alternativeCost writes the alternative cost as its kind, what it makes the spell become and the replacement effects it comes with, but not the cost, which is code.
func (w *writer) alternativeCost(a *model.AlternativeCost) {
	w.num(int(a.Kind()))
	w.modelMods(a.Becomes())
	w.open()
	for _, r := range a.Replaces() {
		writeReplacement(w, &r)
	}
	w.close()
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

// colors writes the colors of an object if they aren't those its mana cost and color indicator give it (202.2, 204.2), which are written as such: an effect's (105.3).
func (w *writer) colors(colors, printed model.Colors) {
	if colors != printed {
		w.text("colors")
		w.bits(uint64(colors))
	}
}

func (w *writer) manaCost(c *model.ManaCost) {
	ints(w, c.Symbols[:])
	ints(w, c.Phyrexian[:])
	ints(w, c.Hybrid[:])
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

// characteristics writes the characteristics the layers computed, as an object's last known information holds them, but not its abilities, nor whether it lost them all: see [writer.game].
func (w *writer) characteristics(c *layers.Characteristics) {
	if absent(w, c) {
		return
	}
	w.face(c.Values)
	w.num(int(c.MV))
	w.text(c.Name)
	w.manaCost(&c.Cost)
	w.bits(uint64(c.Supertypes))
	w.bits(uint64(c.Types))
	w.list(c.Subtypes)
	w.bits(uint64(c.Keywords))
	w.bits(uint64(c.Restrictions))
	w.num(c.Power)
	w.num(c.Toughness)
	w.colors(c.Colors, c.Cost.Colors()|c.ColorIndicator)
	w.bits(uint64(c.ColorIndicator))
	w.filter(c.Enchant)
	w.playerFilter(c.EnchantPlayer)
}

// playerFilter writes which players an enchant ability says, or that there is none.
func (w *writer) playerFilter(f *model.PlayerFilter) {
	if absent(w, f) {
		return
	}
	w.num(int(*f))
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
	w.bits(uint64(f.ExcludedColors))
	w.bits(uint64(f.Keywords))
	w.bits(uint64(f.ExcludedKeywords))
	w.flag(f.Token)
	w.flag(f.Nontoken)
	w.flag(f.This)
	w.flag(f.Another)
	w.flag(f.AttachedToSource)
	w.flag(f.Attacking)
	w.flag(f.Goaded)
	w.num(int(f.Controller))
	// The fields below are written only when set, each under its name: a state whose filters set none of them doesn't change with the fields a filter has.
	w.named("tapped", f.Tapped)
	w.named("untapped", f.Untapped)
	w.named("attached to a permanent", f.AttachedToPermanent)
	if f.Counter != 0 {
		w.text("counter")
		w.num(int(f.Counter))
	}
	w.named("any counter", f.AnyCounter)
	w.named("no counters", f.NoCounters)
	if f.ManaValue != (model.Numbers{}) {
		w.text("mana value")
		w.b = fmt.Appendf(w.b, "%#v ", f.ManaValue) // every part of it, which only model names
	}
}

// named writes the name of a field that is set.
func (w *writer) named(name string, set bool) {
	if set {
		w.text(name)
	}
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
	w.flag(p.GrantsStatics != 0) // the zones follow from the granted definitions, written as what grants them
	w.bits(uint64(p.GrantsTriggers))
}

// mod writes the modification, a grant as its place among the modifications of its effect: see [writer.game].
func (w *writer) mod(m cardtext.Mod) {
	switch m := m.(type) {
	case cardtext.CopyOf:
		w.text("copy")
		w.face(m.Values)
	case cardtext.Control:
		w.text("control")
	case cardtext.ControlOf:
		w.text("controlOf")
		w.num(int(m.Player))
	case cardtext.SetTypes:
		w.text("setTypes")
		w.bits(uint64(m.Types.Types))
		w.list(m.Types.Subtypes)
	case cardtext.SetCreatureTypes:
		w.text("setCreatureTypes")
		types, fixed := m.Types.Fixed()
		w.flag(fixed)
		w.list(types)
		w.flag(m.Reads)
	case cardtext.AddTypes:
		w.text("addTypes")
		w.bits(uint64(m.Types))
	case cardtext.NotACreature:
		w.text("notACreature")
	case cardtext.AddSubtypes:
		w.text("addSubtypes")
		w.list(m.Subtypes)
	case cardtext.AddChosenType:
		w.text("addChosenType")
	case cardtext.SetColors:
		w.text("setColors")
		w.bits(uint64(m.Colors))
	case cardtext.AddColors:
		w.text("addColors")
		w.bits(uint64(m.Colors))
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
	case cardtext.ProtectionFromChosenCardType:
		w.text("protectionFromChosenCardType")
		w.num(m.Index)
	case cardtext.SpellText:
		w.text("spellText")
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
		if m.Reads {
			w.text("reads")
		}
		pt, _ := m.PT.Fixed()
		w.num(pt.Power)
		w.num(pt.Toughness)
	}
}

// zoneChangeReplacements writes the replacement effects of zone changes that came with an object, each with its source and its controller, but for its code.
func (w *writer) zoneChangeReplacements(rs []replacement.Of[model.ProposedZoneChange]) {
	w.open()
	for i := range rs {
		writeReplacement(w, &rs[i].Replacement)
		w.num(int(rs[i].Source))
		w.num(int(rs[i].You))
		w.num(int(rs[i].From))
	}
	w.close()
}

// inForce writes the replacement effects in force, each with its source and its controller, but for its code.
func (w *writer) inForce(rs []replacement.InForce) {
	w.open()
	for i := range rs {
		w.inForceOne(&rs[i])
	}
	w.close()
}

func (w *writer) inForceOne(r *replacement.InForce) {
	w.replacementEffect(r.Effect)
	w.num(int(r.Source))
	w.num(int(r.You))
	w.num(int(r.From))
}

// replacementEffect writes the replacement effect as the type of event it watches for and what it is but for its code.
// Each type of [model.Proposed] has its case. No linter sees a generic type's instantiations: TestFingerprintKnowsEveryVariant, which wants its list of variants to have one for each type
// that implements Affected, checks in its place that none is missing from the fingerprint.
func (w *writer) replacementEffect(e model.ReplacementEffect) {
	switch r := e.(type) {
	case model.Replacement[model.ProposedZoneChange]:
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
	case model.Replacement[model.ProposedStep]:
		w.text("step")
		writeReplacement(w, &r)
	case model.Replacement[model.ProposedLifeGain]:
		w.text("lifeGain")
		writeReplacement(w, &r)
	case model.Replacement[model.ProposedLifeLoss]:
		w.text("lifeLoss")
		writeReplacement(w, &r)
	case model.Replacement[model.ProposedDraw]:
		w.text("draw")
		writeReplacement(w, &r)
	case model.Replacement[model.ProposedTokens]:
		w.text("tokens")
		writeReplacement(w, &r)
	}
}

// writeReplacement writes the replacement effect but for its code, and for PreventsAll, which says what that code does.
func writeReplacement[E model.Proposed](w *writer, r *model.Replacement[E]) {
	w.text(r.Text)
	w.num(int(r.Kind))
	w.num(int(r.May))
	w.flag(r.This)
}

// resolutionReplacements writes the replacement effects of resolutions in force: the objects they watch, then each as [writer.inForce] writes it.
func (w *writer) resolutionReplacements(rs []replacement.Scoped) {
	w.open()
	for i := range rs {
		ints(w, rs[i].Affected)
		ints(w, rs[i].Players)
		w.inForceOne(&rs[i].InForce)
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

// triggering writes the time an ability triggered as its first event, whether its source stays revealed, its causes and what is chosen for its effect, but not the code of its effect and its "if" clause.
func (w *writer) triggering(t *model.Triggering) {
	if absent(w, t) {
		return
	}
	w.num(t.First())
	if t.KeepsSourceRevealed() {
		w.text("keepsSourceRevealed")
	}
	w.open()
	for _, e := range t.Causes() {
		w.event(e)
	}
	w.close()
	if e := t.Effect(); !absent(w, e) {
		w.announcement(e.Announcement())
	}
}

//nolint:gocyclo // one case for each type of event, a flat list gochecksumtype checks is whole
func (w *writer) event(e model.Event) {
	switch e := e.(type) {
	case model.StepBegan:
		w.text("stepBegan")
		w.num(int(e.Step))
		w.num(int(e.Active))
		w.num(int(e.Added))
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
	case model.Tapped:
		w.text("tapped")
		w.num(int(e.Object))
		w.flag(e.First)
	case model.Exerted:
		w.text("exerted")
		w.num(int(e.Object))
		w.num(int(e.Player))
	case model.Untapped:
		w.text("untapped")
		w.num(int(e.Object))
		w.num(int(e.Step))
		w.num(int(e.Active))
	case model.Transformed:
		w.text("transformed")
		w.num(int(e.Object))
	case model.CountersRemoved:
		w.text("countersRemoved")
		w.num(int(e.Object))
		w.num(int(e.Kind))
		w.num(e.Had)
		w.num(e.Has)
	case model.DamageDealt:
		w.text("damageDealt")
		w.num(int(e.Source))
		w.num(e.Amount)
		w.recipient(e.To)
		w.flag(e.Combat)
		w.flag(e.First)
	case model.CombatDamage:
		w.text("combatDamage")
		w.event(e.DamageDealt)
		w.num(int(e.Controller))
	case model.BecameTarget:
		w.text("becameTarget")
		w.num(int(e.Object))
		w.num(int(e.Of))
	case model.Resolved:
		w.text("resolved")
		w.num(int(e.Object))
	case model.Countered:
		w.text("countered")
		w.num(int(e.Object))
	case model.ManaSpent:
		w.text("manaSpent")
		w.num(int(e.Player))
		w.num(int(e.Object))
		for _, n := range e.Mana {
			w.num(n)
		}
	case model.SpellCast:
		w.text("spellCast")
		w.num(int(e.Spell))
	case model.CardPlayed:
		w.text("cardPlayed")
		w.num(int(e.Player))
		w.num(int(e.Card))
		w.num(int(e.From))
	case model.Proliferated:
		w.text("proliferated")
		w.num(int(e.Player))
	case model.Connived:
		w.text("connived")
		w.num(int(e.Object))
	case model.Scried:
		w.text("scried")
		w.num(int(e.Player))
	case model.Surveilled:
		w.text("surveilled")
		w.num(int(e.Player))
	case model.TokenCreated:
		w.text("tokenCreated")
		w.num(int(e.Player))
		w.num(int(e.Token))
	case model.Cycled:
		w.text("cycled")
		w.num(int(e.Player))
		w.num(int(e.Card))
		w.num(e.X)
	case model.Discarded:
		w.text("discarded")
		w.num(int(e.Player))
		w.num(int(e.Object))
		w.num(int(e.To))
		w.flag(e.ExiledThisWay)
	case model.Drawn:
		w.text("drawn")
		w.num(int(e.Player))
		w.num(e.Nth)
		w.num(int(e.Card))
	case model.GainedLife:
		w.text("gainedLife")
		w.num(int(e.Player))
		w.num(e.Amount)
		w.num(e.Nth)
	case model.LostLife:
		w.text("lostLife")
		w.num(int(e.Player))
		w.num(e.Amount)
	case model.Sacrificed:
		w.text("sacrificed")
		w.num(int(e.Player))
		w.num(int(e.Object))
	case model.PlayerLost:
		w.text("playerLost")
		w.num(int(e.Player))
	case model.AttackerDeclared:
		w.text("attackerDeclared")
		w.num(int(e.Attacker))
		w.num(int(e.Player))
		w.recipient(e.Attacked)
		w.num(int(e.Defending))
		w.num(e.Nth)
	case model.BlockerDeclared:
		w.text("blockerDeclared")
		w.num(int(e.Blocker))
		w.num(int(e.Attacker))
		w.recipient(e.Attacked)
		w.num(int(e.Defending))
	case model.BecameUnblocked:
		w.text("becameUnblocked")
		w.num(int(e.Attacker))
		w.num(int(e.Defending))
	case model.CountersPut:
		w.text("countersPut")
		w.num(int(e.Object))
		w.num(int(e.Putter))
		w.num(int(e.Kind))
		w.num(e.Had)
		w.num(e.Has)
		w.flag(e.EnteredThisTurn)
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

func (w *writer) before(b *replacement.Before) {
	if absent(w, b) {
		return
	}
	w.inForce(b.Statics)
	w.inForce(b.Own)
	w.resolutionReplacements(b.Resolutions)
	ints(w, b.Battlefield)
	ints(w, b.Graveyards)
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

// rulesMod writes the modification of the rules but for what its code decides, and a permission's alternative cost as its kind: see [writer.game].
//
//nolint:gocyclo // one case for each modification of the rules, a flat list gochecksumtype checks is whole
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
		if m.Gains != 0 { // written only when set, as a new field is
			w.bits(uint64(m.Gains))
		}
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
		w.filter(m.WhileDefendingPlayerControls)
	case model.AdditionalTriggerOnEntering:
		w.text("additionalTriggerOnEntering")
		w.filter(&m.Entering)
	case model.AdditionalTriggerOnAttacking:
		w.text("additionalTriggerOnAttacking")
	case model.AdditionalTriggerOfAny:
		w.text("additionalTriggerOfAny")
	case model.CantAttack:
		w.text("cantAttack")
	case model.CantAttackYou:
		w.text("cantAttackYou")
		w.flag(m.OnlyPlayer)
	case model.CantAttackPlaneswalkers:
		w.text("cantAttackPlaneswalkers")
		w.filter(&m.Planeswalkers)
	case model.CantAttackYouUnlessPaid:
		w.text("cantAttackYouUnlessPaid")
		w.manaCost(&m.Mana)
		w.flag(m.OnlyPlayer)
	case model.AttacksIfAble:
		w.text("attacksIfAble")
	case model.AttacksOpponentWithMostLifeIfAble:
		w.text("attacksOpponentWithMostLifeIfAble")
	case model.Goaded:
		w.text("goaded")
	case model.AttacksPlayerIfAble:
		w.text("attacksPlayerIfAble")
		w.num(int(m.Player))
	case model.CantBlock:
		w.text("cantBlock")
		w.filter(&m.Attackers)
	case model.CantBlockUnlessPaid:
		w.text("cantBlockUnlessPaid")
		w.manaCost(&m.Mana)
	case model.MinimumBlockers:
		w.text("minimumBlockers")
		w.num(m.N)
	case model.MaximumBlockers:
		w.text("maximumBlockers")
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
		w.flag(m.InYourUntapStep)
	case model.MayExert:
		w.text("mayExert")
		w.flag(m.UnlessExerted)
	case model.UntapsInOtherUntapSteps:
		w.text("untapsInOtherUntapSteps")
	case model.ActivationProhibition:
		w.text("activationProhibition")
		w.text(m.Text)
		w.flag(m.LoyaltyAbilities)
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
	case model.AdditionalLandPlays:
		w.text("additionalLandPlays")
		w.num(int(m.Players))
		w.num(m.N)
	case model.MayLookAtTopCard:
		w.text("mayLookAtTopCard")
		w.num(int(m.Players))
	case model.TopCardRevealed:
		w.text("topCardRevealed")
		w.num(int(m.Players))
	case model.CantGainLife:
		w.text("cantGainLife")
		w.num(int(m.Players))
	case model.CantLoseLife:
		w.text("cantLoseLife")
		w.num(int(m.Players))
	case model.CantLoseGame:
		w.text("cantLoseGame")
		w.num(int(m.Players))
	case model.CantWinGame:
		w.text("cantWinGame")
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
	case model.PlayerProtection:
		w.text("playerProtection")
		w.num(int(m.Players))
		w.filter(&m.Quality)
	case model.CantBeCountered:
		w.text("cantBeCountered")
	case model.LegendRuleDoesntApply:
		w.text("legendRuleDoesntApply")
	case model.CantBeSacrificed:
		w.text("cantBeSacrificed")
	case model.DamageCantBePrevented:
		w.text("damageCantBePrevented")
	case model.SpendMana:
		w.text("spendMana")
		w.num(int(m.Players))
		w.num(int(m.AsThough))
	case model.KeepUnspentMana:
		w.text("keepUnspentMana")
		w.num(int(m.Players))
		w.num(int(m.Color))
	case model.UnspentManaBecomesColorless:
		w.text("unspentManaBecomesColorless")
		w.num(int(m.Players))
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
			types, fixed := m.Types.Fixed()
			w.flag(fixed)
			w.list(types)
		case model.AddTypes:
			w.text("addTypes")
			w.bits(uint64(m.Types))
		case model.NotACreature:
			w.text("notACreature")
		case model.AddSubtypes:
			w.text("addSubtypes")
			w.list(m.Subtypes)
		case model.AddChosenType:
			w.text("addChosenType")
		case model.ProtectionFromChosenCardType:
			w.text("protectionFromChosenCardType")
		case model.SetColors:
			w.text("setColors")
			w.bits(uint64(m.Colors))
		case model.AddColors:
			w.text("addColors")
			w.bits(uint64(m.Colors))
		case model.LoseKeywords:
			w.text("loseKeywords")
			w.bits(uint64(m.Keywords))
		case model.GainControl:
			w.text("gainControl")
		case model.PlayerGainsControl:
			w.text("playerGainsControl")
			w.num(int(m.Player))
		case model.LoseAll:
			w.text("loseAll")
		case model.AddKeywords:
			w.text("addKeywords")
			w.bits(uint64(m.Keywords))
		case model.OverloadedText:
			w.text("overloadedText")
			w.announcement(m.Each().Announcement())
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
			pt, fixed := m.PT.Fixed()
			if !fixed {
				w.text("reads")
			}
			w.num(pt.Power)
			w.num(pt.Toughness)
		case model.GrantAbility:
			w.text("grantAbility")
		}
	}
	w.close()
}

// object writes an object as it was, which the game keeps for what looks back (608.2i).
func (w *writer) object(o *model.Object) {
	w.printed(&o.Characteristics)
	w.colors(o.Colors, o.ManaCost.Colors()|o.ColorIndicator)
	w.num(int(o.ID))
	w.num(int(o.Kind))
	w.flag(o.Token)
	w.num(int(o.Zone))
	w.num(int(o.Owner))
	w.num(int(o.Controller))
	w.counters(o.Counters)
	w.flag(o.Tapped)
	w.flag(o.Monstrous)
	w.flag(o.Commander)
	w.num(o.CommandZoneCasts)
	w.flag(o.Warped)
	w.num(o.DiscardedTurn)
	w.num(int(o.AlternativeCost))
	if o.OptionalPaid != (model.OptionalPaid{}) {
		w.text("optional")
		w.num(o.OptionalPaid.Kicked)
		w.num(o.OptionalPaid.Squad)
		w.num(int(o.OptionalPaid.Gift))
		w.num(int(o.OptionalPaid.GiftTo))
	}
	if o.CastBy != 0 {
		w.text("castBy")
		w.num(int(o.CastBy))
	}
	if o.ColorsSpent != 0 {
		w.text("spent")
		w.num(int(o.ColorsSpent))
	}
	w.num(o.X)
	w.num(int(o.Form))
	w.flag(o.Transformed)
	w.manaCost(&o.FrontCost)
	w.num(int(o.AttachedTo))
	w.recipient(o.AttachedPlayer)
	if o.Chosen != (model.Chosen{}) {
		w.text(o.Chosen.CreatureType)
		w.num(int(o.Chosen.Color))
		w.text(o.Chosen.Word)
		w.num(int(o.Chosen.CardType))
	}
}

// spellCast writes the spell cast this turn as it was as it became cast, and the rule it was cast through.
func (w *writer) spellCast(o *model.Object, via rules.Ref) {
	w.seenBy(o.ID, o.Controller)
	w.num(int(o.Controller))
	w.object(o)
	r := &via
	w.num(int(r.Origin))
	w.num(int(r.Source))
	w.num(int(r.Effect))
	w.face(r.Key.Face)
	w.num(int(r.Key.Grantor))
	w.num(int(r.Key.Effect))
	w.num(r.Key.Part)
	w.num(r.Key.Mod)
	w.num(r.Index)
	w.num(int(r.Form))
}

func (w *writer) choice(c *choices.Choice) {
	if absent(w, c) {
		return
	}
	w.num(int(c.Player))
	w.num(int(c.Object))
	w.num(int(c.Purpose.Action))
	w.num(int(c.Purpose.Counter))
	w.text(c.Text)
	w.manaCost(&c.Cost.Extra)
	w.flag(c.Cost.AsThoughFlash)
	w.num(int(c.Cost.Kind))
	w.flag(c.Cost.AnyNumber)
	w.num(int(c.Cost.Gift))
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
		if o.Mana != (model.Mana{}) { // a combination offered
			w.text("mana")
			ints(w, o.Mana[:])
		}
	}
	w.close()
	w.num(c.Least)
	w.num(c.Most)
	w.flag(c.MoreThanOnce)
	w.open()
	for _, opponent := range c.Opponents {
		w.num(int(opponent))
	}
	w.close()
	w.num(c.LeastTotal)
	w.open()
	for _, i := range c.Among {
		w.num(i)
	}
	w.close()
	w.num(c.LeastAmong)
	w.flag(c.Ordered)
}
