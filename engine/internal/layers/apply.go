package layers

import (
	"slices"

	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// applyLayers modifies the characteristics of the objects, each row of the table one object's, from those printed on their cards (613.1):
// it applies every layer in order, each to the whole table before the next one does, and in layer 7c, counters (613.4c).
// The effects of a layer are those of resolutions, and those of the static abilities each object of the table has in its zone (604.2, 113.6), which are generated
// once layer 1 has given it the abilities it copies (613.2); see [Layers.applyLayer].
func (l *Layers) applyLayers(g tableGame, table []Row) {
	effects := l.layeredEffects(g, table)
	// The game as a card sees it, made by the first static ability read and filled again for each one after: each reads it and keeps nothing of it.
	var view model.View
	l.applyLayer(g, cardtext.LayerCopy, table, &effects, &view)
	turnFaceDown(table)
	effects = l.addStatics(g, table, effects)
	slices.SortStableFunc(effects, byStamp)
	for layer := cardtext.LayerControl; layer <= cardtext.LayerPTSwitch; layer++ {
		// The effects of the static abilities granted in layer 6 stay where it appended them: their parts in layer 7c add up in any order,
		// and [model.OracleCard.Check] rejects a granted static ability with a part in layer 7a, 7b or 7d.
		// TODO(#186): sort the effects again by timestamp once layer 6 has applied (613.7a), when that rejection is lifted.
		l.applyLayer(g, layer, table, &effects, &view)
		if layer == cardtext.LayerType {
			removeNoncreaturePT(table) // 208.3
		}
		if layer == cardtext.LayerPTModify {
			l.applyCounters(g, table)
		}
	}
}

// applyResolutionLayers is [Layers.applyLayers] while no permanent on the battlefield, nor emblem or graveyard card, has a static ability that applies in a layer: only the effects of resolutions apply,
// in the order they were created, which is their timestamp order (613.7b), and none depends on another: each affects the objects it was created for (611.2c).
// Nothing it calls keeps the table, which may then be on the caller's stack. It pays for itself: through applyLayers, whose layers store the table in a view
// on the heap, escape analysis moved the table to the heap, and BenchmarkCharacteristics went from 0 B/op to 24,960 B/op and 240 allocs/op, about 7× slower.
func (l *Layers) applyResolutionLayers(g interface {
	board
	resolutions
}, table []Row) {
	// Those that affect an object of the table, asked for once rather than in each layer.
	var room [8]*Effect
	effects := room[:0]
	for i := range g.EffectCount() {
		if e := g.Effect(i); slices.ContainsFunc(table, func(r Row) bool { return slices.Contains(e.Objects, r.ID) }) {
			effects = append(effects, e)
		}
	}
	for layer := cardtext.LayerCopy; layer <= cardtext.LayerPTSwitch; layer++ {
		for _, e := range effects {
			if e.Parts.In(layer) {
				applyEffect(e, layer, table)
			}
		}
		if layer == cardtext.LayerCopy {
			turnFaceDown(table)
		}
		if layer == cardtext.LayerType {
			removeNoncreaturePT(table) // 208.3
		}
		if layer == cardtext.LayerPTModify {
			l.applyCounters(g, table)
		}
	}
}

// applyCounters applies the counters that modify power and toughness (613.4c).
func (l *Layers) applyCounters(g board, table []Row) {
	for i := range table {
		if noncreaturePermanent(table[i].State, table[i].Characteristics) {
			continue // 208.3a: its counters show once it is a creature
		}
		c := g.Layered(table[i].ID).Counters
		n := c.Of(model.CounterKindPlusOnePlusOne) - c.Of(model.CounterKindMinusOneMinusOne)
		table[i].Characteristics.Power += n
		table[i].Characteristics.Toughness += n
	}
}

// layeredEffects returns the effects that apply to the table that come from no ability, in timestamp order (613.7): those of resolutions, and each row's own that its state
// generates, what its cast made it (702.103b), what it entered as a copy of (707.5), and its keyword counters (613.1f). Those of static abilities are added once layer 1 has applied ([Layers.addStatics]).
func (l *Layers) layeredEffects(g interface {
	board
	resolutions
}, table []Row) []layeredEffect {
	var effects []layeredEffect
	for i := range g.EffectCount() {
		e := g.Effect(i)
		// What a resolution's effect affects is fixed as it began (611.2c), so it has started.
		affected := make([]bool, len(table))
		for j, r := range table {
			affected[j] = slices.Contains(e.Objects, r.ID)
		}
		effects = append(effects, layeredEffect{stamp: EffectStamp(e.Timestamp), parts: &e.Parts, source: -1, you: e.You, effect: e.ID, started: true, exists: true, affected: affected})
	}
	for i, r := range table {
		o := g.Layered(r.ID)
		if o.CeasedToExist || o.IsAbility {
			continue
		}
		if r.State.Becomes != nil {
			effects = append(effects, becoming(r.State.Becomes, o.Timestamp, i, len(table)))
		}
		if r.State.CopiedFace != nil {
			p := cardtext.NewParts(cardtext.CopyOf{Values: r.State.CopiedFace}) // 613.2a, 707.5
			// Before any a resolution creates, whatever timestamp the permanent takes as it becomes attached or transforms (613.7e, 613.7g).
			effects = append(effects, becoming(&p, 0, i, len(table)))
		}
		effects = append(effects, keywordCounterEffects(o.KeywordStamps, i, len(table))...)
	}
	slices.SortStableFunc(effects, byStamp)
	return effects
}

// addStatics returns the effects with those the static abilities generate that each object of the table has, as the layers have made it so far, in the zone it is in
// (604.2, 113.6): the abilities of the face it has up (712.6e), or the face a spell is cast as (712.8c), or those it copies (613.2), on the battlefield, and its grants to itself
// on the stack, where the spell a player would cast is (113.6e, 601.3d); and those granted to it in layer 6 as they are (613.1f), each stamped with its grant (613.7a).
// It adds no effect that is already there, so that once the effects hold those of every row, what it adds is what a part granted since; it leaves the order of the effects to its caller.
func (l *Layers) addStatics(g board, table []Row, effects []layeredEffect) []layeredEffect {
	for i, r := range table {
		o := g.Layered(r.ID)
		if o.CeasedToExist || o.IsAbility {
			continue
		}
		for ab, s := range StaticsIn(r.Characteristics, r.State.Zone) {
			if len(s.Effect.Parts.Mods) == 0 || slices.ContainsFunc(effects, func(e layeredEffect) bool { return e.source == i && e.key == ab.Key }) {
				continue
			}
			at := StaticStamp(o.Timestamp, ab.GrantedAt, s.CharacteristicDefining)
			effects = append(effects, layeredEffect{stamp: at, source: i, key: ab.Key, parts: &s.Effect.Parts, objects: s.Effect.Objects})
		}
	}
	return effects
}

// applyLayer applies the layer to the table: the part each effect has in it, in timestamp order (613.7), except that an effect waits for those it
// depends on (613.8): see [Layers.nextToApply]. In layer 6, the effects of the static abilities a part grants are generated as it applies (613.1f, 613.7a):
// those of them with a part in layer 6 apply there too, in their place in timestamp order.
// The effects are in timestamp order as it begins, but for those of the static abilities layer 6 granted, which it appends and which come after in layer 7c (see [Layers.applyLayers]).
func (l *Layers) applyLayer(g interface {
	board
	seats
	views
}, layer cardtext.Layer, table []Row, effects *[]layeredEffect, view *model.View) {
	var small [8]int
	pending := small[:0]
	for i := range *effects {
		(*effects)[i].looked = false // the previous layer changed the table
		if (*effects)[i].parts.In(layer) {
			pending = append(pending, i)
		}
	}
	for len(pending) > 0 {
		k := 0
		if len(pending) > 1 {
			k = l.nextToApply(g, layer, *effects, pending, table, view)
		}
		e := pending[k]
		pending = slices.Delete(pending, k, k+1)
		l.applyPart(g, &(*effects)[e], layer, table, view)
		if layer == cardtext.LayerAbility && (*effects)[e].parts.GrantsStatics != 0 {
			n := len(*effects)
			*effects = l.addStatics(g, table, *effects)
			for added := n; added < len(*effects); added++ {
				if (*effects)[added].parts.In(layer) {
					pending = append(pending, added)
				}
			}
			slices.SortStableFunc(pending, func(a, b int) int { return byStamp((*effects)[a], (*effects)[b]) })
		}
		for _, p := range pending {
			(*effects)[p].looked = false // the table changed
		}
	}
}

// reachOn is [Layers.reach] for the table as it is, which it keeps until a part applies to it.
func (l *Layers) reachOn(g interface {
	board
	views
}, e *layeredEffect, table []Row, view *model.View) reach {
	if !e.looked {
		e.seen, e.looked = l.reach(g, e, table, view), true
	}
	return e.seen
}

// nextToApply returns the index of the effect to apply of the pending ones, which are in timestamp order: the first that depends on none of the others,
// which is evaluated again after each one applies (613.8b-c). It looks only as far as it must: an effect that can't depend on any is taken at once, and
// the table with another's part applied is made once, and only if that part affects a row. When each depends on another, there is a dependency loop; the first of those in a loop
// is the one that applies then, so that they apply in timestamp order (613.8b), the effects that depend on them waiting.
func (l *Layers) nextToApply(g interface {
	board
	seats
	views
}, layer cardtext.Layer, effects []layeredEffect, pending []int, table []Row, view *model.View) int {
	n := len(pending)
	type applied struct {
		done  bool
		table []Row // nil if the part changes nothing
	}
	hypotheticals := make([]applied, n)
	depends := func(i, j int) bool {
		if !hypotheticals[j].done {
			hypotheticals[j] = applied{done: true, table: l.applied(g, &effects[pending[j]], layer, table, view)}
		}
		return hypotheticals[j].table != nil && l.dependsOn(g, &effects[pending[i]], &effects[pending[j]], layer, table, hypotheticals[j].table, view)
	}
	for i, k := range pending {
		if !effects[k].canDepend(layer) {
			return i
		}
		waits := false
		for j := 0; j < n && !waits; j++ {
			waits = j != i && depends(i, j)
		}
		if !waits {
			return i
		}
	}
	// reaches[i*n+j]: pending[i] depends on pending[j], through others perhaps.
	reaches := make([]bool, n*n)
	for i := range n {
		for j := range n {
			reaches[i*n+j] = i != j && depends(i, j)
		}
	}
	for k := range n {
		for i := range n {
			for j := range n {
				reaches[i*n+j] = reaches[i*n+j] || reaches[i*n+k] && reaches[k*n+j]
			}
		}
	}
	for i := range pending {
		if reaches[i*n+i] {
			return i
		}
	}
	return 0
}

// applied returns the table with the effect's part in the layer applied, to see what that changes (613.8a): the effect itself and the table stay as they are.
// Only the rows the effect applies to are copied. It returns nil if there is none.
func (l *Layers) applied(g interface {
	board
	seats
	views
}, e *layeredEffect, layer cardtext.Layer, table []Row, view *model.View) []Row {
	r := l.reachOn(g, e, table, view)
	if !r.exists || !slices.Contains(r.affected, true) {
		return nil
	}
	copied := slices.Clone(table)
	rows := make([]Characteristics, 0, countTrue(r.affected)) // one allocation, which no row of copied outgrows
	for i := range copied {
		if r.affected[i] {
			rows = append(rows, *table[i].Characteristics)
			copied[i].Characteristics = &rows[len(rows)-1]
		}
	}
	l.modify(g, e, layer, table, copied, r.affected, view)
	return copied
}

// dependsOn reports whether the effect a depends on the effect b, both having a part in the layer (613.8a): applying b, which gives the hypothetical table,
// would change the existence of a, what it applies to, or what it does to the things it applies to: for a static ability that gives control, who "you" is, its permanent's controller. An effect that has started applies to the same
// objects and exists as it did (613.6): only what a [model.Dynamic] value returns may change then. An effect of a characteristic-defining ability depends
// only on another such one, and another effect not on one (613.8a(c)).
func (l *Layers) dependsOn(g interface {
	board
	views
}, a, b *layeredEffect, layer cardtext.Layer, table, hypothetical []Row, view *model.View) bool {
	if !a.canDepend(layer) || a.stamp.characteristicDefining != b.stamp.characteristicDefining {
		return false
	}
	before := l.reachOn(g, a, table, view)
	existed, affected := before.exists, before.affected
	after := l.reach(g, a, hypothetical, view)
	exists, affectedAfter := after.exists, after.affected
	if existed != exists {
		return true
	}
	if !exists {
		return false
	}
	if !slices.Equal(affected, affectedAfter) {
		return true
	}
	if layer == cardtext.LayerControl && a.source >= 0 && a.parts.In(cardtext.LayerControl) && table[a.source].State.Controller != hypothetical[a.source].State.Controller {
		return true // what it does: it gives control to its permanent's controller, "you" (613.8a(b), 109.5)
	}
	for _, m := range a.parts.Mods {
		value, reads := cardtext.Reading(m)
		if !reads || m.Layer() != layer {
			continue
		}
		before, after := l.readValues(g, a, value, table, affected, view), l.readValues(g, a, value, hypothetical, affected, view)
		for i := range affected {
			if affected[i] && before[i] != after[i] {
				return true
			}
		}
	}
	return false
}

// reach returns whether the effect exists and the objects it applies to, as the table is: those it started with once it has (613.6),
// otherwise those its text indicates (611.3a), which a static ability's does while its permanent has the ability (604.2). It changes nothing.
func (l *Layers) reach(g interface {
	board
	views
}, e *layeredEffect, table []Row, view *model.View) reach {
	if e.started {
		return reach{e.exists, e.affected}
	}
	if !slices.ContainsFunc(table[e.source].Characteristics.Abilities, func(ab cardtext.Ability) bool { return ab.Key == e.key }) {
		return reach{}
	}
	// "you" is the controller of the effect's object as the layers have made it so far (613.1b, 613.8a(b), 109.5): the controller of a permanent or a spell,
	// the would-be caster of a spell being cast (601.3e), the owner of a card elsewhere (108.4a).
	*view = g.ViewOfTable(*view, table[e.source].ID, table[e.source].State.Controller, table)
	affected := make([]bool, len(table))
	for i, r := range table {
		affected[i] = g.Indicates(e.objects, *view, r.ID, r.Characteristics, r.State)
	}
	return reach{true, affected}
}

// readValues returns by row of the table what the part reads for each object it applies to, the rows affected, as the table is: the power and toughness a [model.Dynamic] value gives.
// The other rows are left zero, as nothing reads them, and a value may cost much to read: Harmonious Grovestrider's counts the lands on the battlefield each time.
func (l *Layers) readValues(g interface {
	board
	views
}, e *layeredEffect, value model.Value[model.PT], table []Row, affected []bool, view *model.View) []model.PT {
	*view = g.ViewOfTable(*view, table[e.source].ID, table[e.source].State.Controller, table)
	values := make([]model.PT, len(table))
	for i, r := range table {
		if affected[i] {
			values[i] = value.At(*view, g.ObjectIn(r.ID, r.Characteristics, r.State))
		}
	}
	return values
}

// applyPart applies the effect's part in the layer to the table, starting the effect if it hasn't (613.6).
func (l *Layers) applyPart(g interface {
	board
	seats
	views
}, e *layeredEffect, layer cardtext.Layer, table []Row, view *model.View) {
	if !e.started {
		r := l.reachOn(g, e, table, view)
		e.exists, e.affected, e.started = r.exists, r.affected, true
	}
	if e.exists {
		l.modify(g, e, layer, table, table, e.affected, view)
	}
}

// modify applies the effect's parts in the layer to the rows of the target table that it applies to, as the rows of the table are (611.3a), one part after another
// in the order given (613.6): a part reads the whole table before it modifies any row, so that what it does to a row changes none of the rows it affects.
func (l *Layers) modify(g interface {
	board
	seats
	views
}, e *layeredEffect, layer cardtext.Layer, table, target []Row, affected []bool, view *model.View) {
	by := e.appliedBy(table)
	for _, m := range e.parts.Mods {
		if m.Layer() != layer {
			continue
		}
		if c, gives := m.(cardtext.ControlMod); gives && !g.InGame(c.Gainer(by.you)) {
			continue // control doesn't go to a player who has left the game (800.4a, 800.4b)
		}
		var read []model.PT
		if value, reads := cardtext.Reading(m); reads {
			read = l.readValues(g, e, value, table, affected, view)
		}
		for i := range target {
			if !affected[i] {
				continue
			}
			if read != nil {
				applyMod(cardtext.Bound(m, read[i]), &target[i].State, target[i].Characteristics, by)
			} else {
				applyMod(m, &target[i].State, target[i].Characteristics, by)
			}
		}
	}
}
