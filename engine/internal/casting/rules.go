package casting

// The casting collects the rules in force about casting spells and playing lands (601.3, 116.2a, 613.11),
// enumerates a card's castable forms, ways, and additional-cost candidates (601.3e, 118.8, 118.9),
// and checks permission limits. It reads and writes the state the mechanics share ([world.State]), and asks for what is another's through [Asks].

import (
	"cmp"
	"fmt"
	"slices"

	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/engine/internal/world"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

// CheckRule reports whether the rule the source creates as it resolves can be applied, which no catalog could check: one about casting may not be (601.3),
// and the game leaves it out of the effect, checked or not, and creates the rest; if the game checks cards, it tells why it can't.
func (c *Casting) CheckRule(w *world.State, g Asks, source model.ObjectID, r model.ScopedRulesMod) bool {
	about := c.castingRulesIn(w, []rules.Effect{{Mods: []model.ScopedRulesMod{r}}}).castRules() // the rule alone, if it is one about casting; none if it isn't
	err := about.Check()
	if err != nil && g.ChecksCards() {
		w.Checks.Report(fmt.Errorf("creating rules about casting of %s: %w", w.Name(source), err))
	}
	return err == nil
}

// MayPlayLand reports whether a rule in force among the effects lets player p play that face of the card as a land, but for the timing
// and the land drop (116.2a, 305.1, 712.9).
func (c *Casting) MayPlayLand(w *world.State, g Looking, p model.PlayerID, id model.ObjectID, face model.Form, effects []rules.Effect) bool {
	cc := newCastCtx(p, id)
	cc.shared = c.castingRulesIn(w, effects)
	return slices.Contains(c.landFaces(w, g, cc), face)
}

// landFaces returns the faces of the card that player p may play as a land now but for the timing and the land drop: those that are lands,
// when a rule lets them play lands from the zone it is in, for the card it is (116.2a, 712.9). A land is a face the engine doesn't cast (305.9).
func (c *Casting) landFaces(w *world.State, g Looking, cc *castCtx) []model.Form {
	if w.Objects.Object(cc.id).CeasedToExist || HiddenFrom(w, g, cc.p, cc.id) {
		return nil
	}
	var faces []model.Form
	for _, face := range c.FormsFrom(w, cc.id) {
		if c.castAs(w, cc, spellcast.Way{Form: face}).Types.Has(model.CardTypeLand) {
			faces = append(faces, face)
		}
	}
	if len(faces) == 0 || !c.availableTo(w, cc.id, cc.p) {
		return nil // most cards: don't read the rules in force
	}
	in := c.rules(w, cc)
	z := w.Zone(cc.id)
	active, turnNum, step, sorcery := w.Turn.Active(), w.Turn.Number(), w.Turn.Step(), w.CanActAtSorcerySpeed(cc.p)
	return slices.DeleteFunc(faces, func(face model.Form) bool {
		land := w.ObjectWith(cc.id, c.castAs(w, cc, spellcast.Way{Form: face}))
		land.Form = face
		playing := model.Casting{
			Player: cc.p, Spell: land.SpellQualities(), From: z, Active: active, Turn: turnNum, Step: step, SorceryTiming: sorcery,
		}
		for i := range in.lands {
			if permission := &in.lands[i]; permission.Mod.From == z && permission.View.You() == cc.p && !permission.Ref.OfOtherFace(face) && permission.Mod.Lands(permission.View, playing) {
				return false
			}
		}
		return true
	})
}

// HiddenFrom reports whether the card is face down in exile and player p may not look at it, so that they can't play it (406.3b, 601.3f). What they are told
// is the same whatever the card is.
func HiddenFrom(w *world.State, g Looking, p model.PlayerID, id model.ObjectID) bool {
	return w.Objects.Object(id).Facing == layers.ExiledFaceDown && !g.MayLookAt(p, id)
}

// availableTo reports whether player p may use a permission "from" the zone the card is in, whether to cast it or to play it: it is in a zone of theirs, if each player has one
// ("your hand", "your graveyard", "your library": a card is in its owner's, 400.3), and of the library it is the top card, "from the top of your library".
func (*Casting) availableTo(w *world.State, id model.ObjectID, p model.PlayerID) bool {
	z := w.Zone(id)
	return (z.IsShared() || w.Owner(id) == p) && (z != model.ZoneLibrary || w.Objects.OnTopOfLibrary(id))
}

// rules returns the rules in force about casting the card ([Casting.castingRulesFor]), read once, with the permission the instruction gives, if one does (608.2g).
// A call that collected the rules of the effects in force already gave them to the context; otherwise it walks them now, which a context that never reads them doesn't.
func (c *Casting) rules(w *world.State, cc *castCtx) *castingRules {
	if cc.in == nil {
		if cc.shared == nil {
			cc.shared = c.castingRulesIn(w, rules.EffectsInForce(w))
		}
		if cc.game == nil {
			cc.game = w.View(0, cc.p)
		}
		cc.in = c.castingRulesFor(w, cc)
		if cc.granted != nil {
			cc.in.permissions = append(cc.in.permissions, *cc.granted)
		}
	}
	return cc.in
}

// castingRulesIn returns the rules about casting among the effects, which come from one walk ([rules.EffectsInForce]): the seven kinds, each in the order of its effects (613.11).
// They are those of the effects in force whichever card they cover, and the game's and a card's own aren't among them.
func (*Casting) castingRulesIn(w *world.State, effects []rules.Effect) *castingRules {
	return &castingRules{
		permissions:  rules.Of[model.CastPermission](w, effects),
		prohibitions: rules.Of[model.CastProhibition](w, effects),
		flash:        rules.Of[model.AsThoughFlash](w, effects),
		lands:        rules.Of[model.LandPermission](w, effects),
		costs:        rules.Of[model.SpellCostEffect](w, effects),
		totals:       rules.Of[model.TotalCostEffect](w, effects),
		spends:       rules.Of[model.SpendMana](w, effects),
	}
}

// castingRulesFor returns the rules about casting the card that are in force: the rules of the game's, the card's own, those continuous effects hold,
// and those of the static abilities in force (604.2), which apply after the layers (613.11), granted ones too, whose "you" is the controller of the permanent that has them.
// The last two are those of cc.shared that cover the card. The caller has set cc.shared and cc.game ([Casting.rules]).
func (*Casting) castingRulesFor(w *world.State, cc *castCtx) *castingRules {
	id, p := cc.id, cc.p
	var in castingRules
	addHeldRules(&in, cc.game, rules.Ref{Origin: rules.OriginRules}, &gameRules)
	addOwn := func(form model.Form) {
		own := &ownText(w, id, form).Own
		if holdsRules(own) { // a view is built only for a card that holds some
			addHeldRules(&in, w.View(id, p), rules.Ref{Origin: rules.OriginOwn, Source: id, Form: form}, own) // its "you" is who would cast it (109.5)
		}
	}
	addOwn(model.FormNormal)
	for _, f := range w.Objects.Entry(id).Forms {
		addOwn(f.Form)
	}
	card := rules.Lazy(w, id)
	shared := cc.shared
	in.permissions = appendCovering(in.permissions, shared.permissions, &card)
	in.prohibitions = appendCovering(in.prohibitions, shared.prohibitions, &card)
	in.flash = appendCovering(in.flash, shared.flash, &card)
	in.lands = appendCovering(in.lands, shared.lands, &card)
	in.costs = appendCovering(in.costs, shared.costs, &card)
	in.totals = appendCovering(in.totals, shared.totals, &card)
	in.spends = shared.spends
	return &in
}

// spellForms returns the forms the card may be cast in from the zone it is in, as [Casting.FormsFrom] does, but for those that are lands:
// only the form is evaluated (601.3e, 709.3a, 716.3a), and a land can't be cast (305.9).
// They are read once for the context, which [Casting.canBegin] and [Casting.castCandidates] both ask.
func (c *Casting) spellForms(w *world.State, cc *castCtx) []model.Form {
	if !cc.formsRead {
		cc.forms = slices.DeleteFunc(c.FormsFrom(w, cc.id), func(form model.Form) bool {
			return c.castAs(w, cc, spellcast.Way{Form: form}).Types.Has(model.CardTypeLand)
		})
		cc.formsRead = true
	}
	return cc.forms
}

// FormsFrom returns the forms the card may be cast in from the zone it is in (601.3e): its normal one, unless it is a split card (709.3),
// then each form it has, fused from the hand only (702.102a), but for the back face of a nonmodal double-faced card, which is cast only transformed (712.8).
// A card face down in exile has them for the player who may look at it (406.3a, [HiddenFrom]).
func (*Casting) FormsFrom(w *world.State, id model.ObjectID) []model.Form {
	e := w.Objects.Entry(id)
	var forms []model.Form
	if e.Layout.CastAsItself() {
		forms = append(forms, model.FormNormal)
	}
	for _, f := range e.Forms {
		castTransformedOnly := f.Form == model.FormBackFace && e.Layout.BackFaceTransformedOnly() // 712.8a
		if !castTransformedOnly && (f.Form != model.FormFused || w.Zone(id) == model.ZoneHand) {
			forms = append(forms, f.Form)
		}
	}
	return forms
}

// transformedForms returns the back faces of the nonmodal double-faced card that it may be cast with up "transformed", but for those that are lands (712.8a, 305.9).
func (c *Casting) transformedForms(w *world.State, cc *castCtx) []model.Form {
	e := w.Objects.Entry(cc.id)
	if !e.Layout.BackFaceTransformedOnly() || c.castAs(w, cc, spellcast.Way{Form: model.FormBackFace}).Types.Has(model.CardTypeLand) {
		return nil
	}
	return []model.Form{model.FormBackFace}
}

// castable returns the cards player p might cast from where they are, which [Casting.canBegin] then narrows: their hand, their graveyard, the top of their library,
// their command zone, and every card in exile, as an effect may let them cast another player's (Hostage Taker).
func (*Casting) castable(w *world.State, p model.PlayerID) []model.ObjectID {
	ids := slices.Concat(w.Objects.Hand(p), w.Graveyard(p), w.Objects.CommandZone(p), w.Objects.Exiled())
	if library := w.Objects.Library(p); len(library) > 0 {
		ids = append(ids, library[len(library)-1])
	}
	return ids
}

// chooseForm has the player choose the form the card is cast in among those it may be, 601.3e: itself, or a half or an Adventure.
func (*Casting) chooseForm(w *world.State, g Asks, p model.PlayerID, begin []candidate, resolving model.ObjectID) spellcast.Way {
	var ways []spellcast.Way
	for _, c := range begin {
		if !slices.Contains(ways, c.Way) {
			ways = append(ways, c.Way)
		}
	}
	slices.SortStableFunc(ways, func(a, b spellcast.Way) int { return cmp.Compare(a.Form, b.Form) })
	if len(ways) == 1 {
		return ways[0]
	}
	options := make([]choices.Option, len(ways))
	for i, way := range ways {
		options[i] = choices.Option{Kind: choices.OptionKindForm, Number: i, Form: way.Form, Text: spellFace(w, begin[0].id, way).Name}
	}
	chosen := g.Choose(choices.Choice{Player: p, Object: resolving, Purpose: model.Purpose{Action: model.ActionCast}, Options: options, Least: 1, Most: 1})
	return ways[chosen[0].Number]
}

// castAs returns the card's characteristics as the spell it would be, cast that way ([Casting.castState]), computed once.
func (c *Casting) castAs(w *world.State, cc *castCtx, way spellcast.Way) layers.Characteristics {
	st := c.castState(w, cc.id, cc.p, way)
	if i := slices.IndexFunc(cc.spells, func(s spellAs) bool { return s.st == st }); i >= 0 {
		return cc.spells[i].c
	}
	spell := w.CharacteristicsIn(cc.id, st)
	cc.spells = append(cc.spells, spellAs{st: st, c: spell})
	return spell
}

// castState returns the state of the spell player p would cast the card as, that way: on the stack, under their control (601.2a), in the form (601.3e),
// and what the alternative cost makes it (702.103b). It is what the spell is evaluated as before it is cast (601.3d-e, 702.103d), and what it is once it is ([Casting.putOnStack]).
func (*Casting) castState(w *world.State, id model.ObjectID, p model.PlayerID, way spellcast.Way) layers.ObjectState {
	st := layers.ObjectState{Zone: model.ZoneStack, Form: way.Form, Controller: p, Facing: facingOf(way)}
	def := spellFace(w, id, way)
	// TODO(#185): the way names the cost by its kind alone, which finds its becomes only because the catalog rejects two alternative costs of one kind on a face
	// (the check of [model.OracleCard]); lifting that limit must make the way name the cost by more than its kind.
	if i := slices.IndexFunc(def.AlternativeCosts, func(a model.AlternativeCost) bool { return a.Kind() == way.AlternativeCost }); way.AlternativeCost != 0 && i >= 0 {
		st.Becomes = def.Becomes[i]
	}
	return st
}

// waysThrough returns the ways the permission lets the card be cast in the form as, one for each cost [model.CopiableValues.CostsThrough] gives (118.9, 601.2b).
// The values are those of the form cast: an Adventure's costs, not its card's (716.3a), and a face's own permissions give nothing to another face (712.8c):
// each face of a modal double-faced card with warp is cast for its own warp cost.
func (*Casting) waysThrough(w *world.State, id model.ObjectID, form model.Form, permission model.CastPermission) []costedWay {
	var ways []costedWay
	for _, alt := range ownText(w, id, form).CostsThrough(permission) {
		ways = append(ways, costedWay{spellcast.Way{From: permission.From, AlternativeCost: alt.Kind(), Form: form}, alt})
	}
	return ways
}

// permits reports whether the permission allows the casting (stage 1, 601.3), but for the mana values it allows ([permissionLimit]):
// whose turn it is, its filter, and how many spells were cast through it this turn.
func (c *Casting) permits(permission *rules.Rule[model.CastPermission], casting model.Casting) bool {
	if permission.Mod.OnYourTurn && casting.Active != permission.View.You() {
		return false
	}
	if permission.Mod.AfterTurn > 0 && casting.Turn <= permission.Mod.AfterTurn {
		return false
	}
	if !permission.Mod.Spells(permission.View, casting) {
		return false
	}
	if permission.Mod.PerTurn == 0 {
		return true
	}
	used := 0
	for _, cast := range c.castThisTurn {
		if cast.via == permission.Ref {
			used++
		}
	}
	return used < permission.Mod.PerTurn
}
