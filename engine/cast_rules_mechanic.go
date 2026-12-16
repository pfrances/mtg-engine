package engine

import (
	"cmp"
	"fmt"
	"iter"
	"slices"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// Cast rules collect the rules in force about casting spells and playing lands (601.3, 116.2a, 613.11),
// enumerate a card's castable forms, ways, and additional-cost candidates (601.3e, 118.8, 118.9),
// and check permission limits and commander-zone casting (903.8).
// The mechanic keeps nothing: it asks the game for each thing that is another's, through the interfaces below.

// castViews is what collecting the rules in force of one kind asks (613.11).
type castViews interface {
	View(source ObjectID, you PlayerID) model.View
}

// castZoneListing is what listing the cards a player might cast from their zones and exile asks (601.3).
type castZoneListing interface {
	Hand(p PlayerID) []ObjectID
	Graveyard(p PlayerID) []ObjectID
	CommandZone(p PlayerID) []ObjectID
	Exiled() []ObjectID
	Library(p PlayerID) []ObjectID
}

// copiableReading is what reading a card's copiable values in a form asks (601.3e, 118.8, 118.9).
type copiableReading interface {
	Copiable(id ObjectID, form model.Form) *cardtext.Face
}

// spellReading is what reading a card as the spell it would be, cast in a way, asks (601.3e).
type spellReading interface {
	copiableReading
	CharacteristicsIn(id ObjectID, st layers.ObjectState) layers.Characteristics
}

// formChoosing is what having a player choose which form of a card to cast asks (601.3e).
type formChoosing interface {
	copiableReading
	Choose(c Choice) []Option
}

// castFormReading is what reading a card's forms and zone asks (601.3e, 702.102a, 712.8).
type castFormReading interface {
	Entry(id ObjectID) *cardtext.Entry
	Zone(id ObjectID) model.Zone
}

// zoneAvailability is what checking whether a card is in a zone a player may use a permission from asks (400.3).
type zoneAvailability interface {
	Zone(id ObjectID) model.Zone
	Owner(id ObjectID) PlayerID
	OnTopOfLibrary(id ObjectID) bool
}

// turnCastReading is what checking how many spells were cast through a permission this turn asks (601.3).
type turnCastReading interface {
	CastThisTurn() []spellCast
}

// castRuleCollecting is what collecting the rules about casting one card asks (604.2, 613.11).
type castRuleCollecting interface {
	castViews
	copiableReading
	GameView(you PlayerID) view // the view the game's own rules are read through, as a value, which [castingRules] holds so that they cost no allocation of their own
	Entry(id ObjectID) *cardtext.Entry
	Lazy(id ObjectID) rules.LazyObject
}

// castRuleReading is what reading the rules in force about casting a card, walking the effects if needed, asks (601.3).
type castRuleReading interface {
	castRuleCollecting
	RulesEffectsInto(dst []rules.Effect) []rules.Effect
}

// castTypesReading is what reading the types of a card as the spell it would be cast asks (305.9, 712.8a).
type castTypesReading interface {
	Entry(id ObjectID) *cardtext.Entry
	CastAs(cc *castCtx, way CastWay) layers.Characteristics
}

// spellFormReading is what filtering a card's castable forms against land types asks (305.9, 601.3e, 712.8a).
type spellFormReading interface {
	castFormReading
	castTypesReading
}

// choosableListing is what finding objects a player may choose for a spell's additional cost asks (118.8).
type choosableListing interface {
	Matcher(source ObjectID, you PlayerID) func(*ObjectFilter, ObjectID) bool
	Battlefield() []ObjectID
	Exiled() []ObjectID
}

// paidListing is what listing and validating objects named for a spell's additional cost asks (118.8, 601.2b).
type paidListing interface {
	copiableReading
	choosableListing
	SacrificeCandidates(p PlayerID, source ObjectID, c Cost) []ObjectID
}

// commanderCasting is what checking and casting a player's commander from the command zone asks (903.8, 117.1).
type commanderCasting interface {
	CheckInGame(p PlayerID) error
	HasPriority(p PlayerID) bool
	InCommandZone(id ObjectID, p PlayerID) bool
	IsCommander(id ObjectID) bool
	Owner(id ObjectID) PlayerID
	Label(id ObjectID) string
	CastSpell(p PlayerID, id ObjectID, choices CastChoices, mode castMode) error
}

// landTiming is what reading the current turn, step and sorcery-speed timing for land-play rules asks (116.2a, 305.1).
type landTiming interface {
	Active() PlayerID
	Number() int
	Step() Step
	CanActAtSorcerySpeed(p PlayerID) bool
}

// landObjectReading is what checking whether an object can be played as a land and building its view asks (116.2a, 712.9).
type landObjectReading interface {
	Gone(id ObjectID) bool
	ObjectWith(id ObjectID, c layers.Characteristics) model.Object
}

// castRules is the collection and evaluation of rules about casting spells and playing lands.
type castRules struct{}

// checkCasting reports whether the rule the source creates as it resolves can be applied, which no catalog could check: one about casting may not be (601.3),
// and the game leaves it out of the effect, checked or not, and creates the rest; if the game checks cards ([Checks.Cards]), it tells why it can't.
func (cr castRules) checkCasting(g interface {
	castViews
	ChecksCards() bool
	Name(id ObjectID) string
	Report(err error)
}, source ObjectID, r model.ScopedRulesMod) bool {
	about := cr.castingRulesIn(g, []rules.Effect{{Mods: []model.ScopedRulesMod{r}}}).castRules() // the rule alone, if it is one about casting; none if it isn't
	err := about.Check()
	if err != nil && g.ChecksCards() {
		g.Report(fmt.Errorf("creating rules about casting of %s: %w", g.Name(source), err))
	}
	return err == nil
}

// landFaces returns the faces of the card that player p may play as a land now but for the timing and the land drop: those that are lands,
// when a rule lets them play lands from the zone it is in, for the card it is (116.2a, 712.9). A land is a face the engine doesn't cast (305.9).
func (cr castRules) landFaces(g interface {
	castRuleReading
	spellFormReading
	zoneAvailability
	landTiming
	landObjectReading
}, cc *castCtx) []model.Form {
	if g.Gone(cc.id) {
		return nil
	}
	var faces []model.Form
	for _, face := range cr.formsFrom(g, cc.id) {
		if g.CastAs(cc, CastWay{Form: face}).Types.Has(CardTypeLand) {
			faces = append(faces, face)
		}
	}
	if len(faces) == 0 || !cr.availableTo(g, cc.id, cc.p) {
		return nil // most cards: don't read the rules in force
	}
	in := cr.rules(g, cc)
	z := g.Zone(cc.id)
	active, turnNum, step, sorcery := g.Active(), g.Number(), g.Step(), g.CanActAtSorcerySpeed(cc.p)
	return slices.DeleteFunc(faces, func(face model.Form) bool {
		land := g.ObjectWith(cc.id, g.CastAs(cc, CastWay{Form: face}))
		land.Form = face
		c := model.Casting{
			Player: cc.p, Spell: land, From: z, Active: active, Turn: turnNum, Step: step, SorceryTiming: sorcery,
		}
		for i := range in.lands {
			if perm := &in.lands[i]; perm.Mod.From == z && perm.View.You() == cc.p && !perm.Ref.OfOtherFace(face) && perm.Mod.Lands(perm.View, c) {
				return false
			}
		}
		return true
	})
}

// availableTo reports whether player p may use a permission "from" the zone the card is in, whether to cast it or to play it: it is in a zone of theirs, if each player has one
// ("your hand", "your graveyard", "your library": a card is in its owner's, 400.3), and of the library it is the top card, "from the top of your library".
func (castRules) availableTo(g zoneAvailability, id ObjectID, p PlayerID) bool {
	z := g.Zone(id)
	return (z.IsShared() || g.Owner(id) == p) && (z != zoneLibrary || g.OnTopOfLibrary(id))
}

// rules returns the rules in force about casting the card ([castRules.castingRulesFor]), read once, with the permission the instruction gives, if one does (608.2g).
// A call that collected the rules of the effects in force already gave them to the context; otherwise it walks them now, which a context that never reads them doesn't.
func (cr castRules) rules(g castRuleReading, cc *castCtx) *castingRules {
	if cc.in == nil {
		if cc.shared == nil {
			var buf [32]rules.Effect
			cc.shared = cr.castingRulesIn(g, g.RulesEffectsInto(buf[:0]))
		}
		cc.in = cr.castingRulesFor(g, cc)
		if cc.mode.granted != nil {
			cc.in.perms = append(cc.in.perms, *cc.mode.granted)
		}
	}
	return cc.in
}

// castingRulesIn returns the rules about casting among the effects, which come from one walk ([Game.rulesEffectsInto]): the seven kinds, each in the order of its effects (613.11).
// They are those of the effects in force whichever card they cover, and the game's and a card's own aren't among them.
func (castRules) castingRulesIn(g castViews, effects []rules.Effect) *castingRules {
	return &castingRules{
		perms:   rules.Of[model.CastPermission](g, effects),
		prohibs: rules.Of[model.CastProhibition](g, effects),
		flash:   rules.Of[model.AsThoughFlash](g, effects),
		lands:   rules.Of[model.LandPermission](g, effects),
		costs:   rules.Of[model.SpellCostEffect](g, effects),
		totals:  rules.Of[model.TotalCostEffect](g, effects),
		spends:  rules.Of[model.SpendMana](g, effects),
	}
}

// castingRulesFor returns the rules about casting the card that are in force: the rules of the game's, the card's own, those continuous effects hold,
// and those of the static abilities in force (604.2), which apply after the layers (613.11), granted ones too, whose "you" is the controller of the permanent that has them.
// The last two are those of cc.shared that cover the card, which the caller has set ([castRules.rules]).
func (castRules) castingRulesFor(g castRuleCollecting, cc *castCtx) *castingRules {
	id, p := cc.id, cc.p
	var in castingRules
	in.game = g.GameView(p)
	addHeldRules(&in, &in.game, rules.Ref{Origin: rules.OriginRules}, &gameRules)
	addOwn := func(form model.Form) {
		own := &g.Copiable(id, form).Own
		if holdsRules(own) { // a view is built only for a card that holds some
			addHeldRules(&in, g.View(id, p), rules.Ref{Origin: rules.OriginOwn, Source: id, Form: form}, own) // its "you" is who would cast it (109.5)
		}
	}
	addOwn(model.FormNormal)
	for _, f := range g.Entry(id).Forms {
		addOwn(f.Form)
	}
	card := g.Lazy(id)
	shared := cc.shared
	in.perms = appendCovering(in.perms, shared.perms, &card)
	in.prohibs = appendCovering(in.prohibs, shared.prohibs, &card)
	in.flash = appendCovering(in.flash, shared.flash, &card)
	in.lands = appendCovering(in.lands, shared.lands, &card)
	in.costs = appendCovering(in.costs, shared.costs, &card)
	in.totals = appendCovering(in.totals, shared.totals, &card)
	in.spends = shared.spends
	return &in
}

// spellForms returns the forms the card may be cast in from the zone it is in, as [castRules.formsFrom] does, but for those that are lands:
// only the form is evaluated (601.3e, 709.3a, 716.3a), and a land can't be cast (305.9).
// They are read once for the context, which [spellCasting.canBegin] and [spellCasting.castCandidates] both ask.
func (cr castRules) spellForms(g spellFormReading, cc *castCtx) []model.Form {
	if !cc.formsRead {
		cc.forms = slices.DeleteFunc(cr.formsFrom(g, cc.id), func(form model.Form) bool { return g.CastAs(cc, CastWay{Form: form}).Types.Has(CardTypeLand) })
		cc.formsRead = true
	}
	return cc.forms
}

// formsFrom returns the forms the card may be cast in from the zone it is in (601.3e): its normal one, unless it is a split card (709.3),
// then each form it has, fused from the hand only (702.102a), but for the back face of a nonmodal double-faced card, which is cast only transformed (712.8).
func (castRules) formsFrom(g castFormReading, id ObjectID) []model.Form {
	e := g.Entry(id)
	var forms []model.Form
	if e.Layout.CastAsItself() {
		forms = append(forms, model.FormNormal)
	}
	for _, f := range e.Forms {
		castTransformedOnly := f.Form == model.FormBackFace && e.Layout.BackFaceTransformedOnly() // 712.8a
		if !castTransformedOnly && (f.Form != model.FormFused || g.Zone(id) == zoneHand) {
			forms = append(forms, f.Form)
		}
	}
	return forms
}

// transformedForms returns the back faces of the nonmodal double-faced card that it may be cast with up "transformed", but for those that are lands (712.8a, 305.9).
func (castRules) transformedForms(g castTypesReading, cc *castCtx) []model.Form {
	e := g.Entry(cc.id)
	if !e.Layout.BackFaceTransformedOnly() || g.CastAs(cc, CastWay{Form: model.FormBackFace}).Types.Has(CardTypeLand) {
		return nil
	}
	return []model.Form{model.FormBackFace}
}

// castable returns the cards player p might cast from where they are, which [spellCasting.canBegin] then narrows: their hand, their graveyard, the top of their library,
// their command zone, and every card in exile, as an effect may let them cast another player's (Hostage Taker).
func (castRules) castable(g castZoneListing, p PlayerID) []ObjectID {
	ids := slices.Concat(g.Hand(p), g.Graveyard(p), g.CommandZone(p), g.Exiled())
	if library := g.Library(p); len(library) > 0 {
		ids = append(ids, library[len(library)-1])
	}
	return ids
}

// castCommander has player p cast their commander from the command zone (903.8, 601.2) with the choices they make for it, as [spellCasting.castSpell] does,
// paying its mana cost, with the value announced for X, plus the commander tax.
func (castRules) castCommander(g commanderCasting, p PlayerID, id ObjectID, choices CastChoices) error {
	if err := g.CheckInGame(p); err != nil {
		return fmt.Errorf("casting commander: %w", err)
	}
	if !g.HasPriority(p) {
		return fmt.Errorf("casting commander: %w", ErrNoPriority) // 117.1
	}
	if !g.InCommandZone(id, p) || !g.IsCommander(id) || g.Owner(id) != p { // 903.8: a commander they own
		return fmt.Errorf("casting %s: %w", g.Label(id), ErrNotInCommandZone)
	}
	return g.CastSpell(p, id, choices, castMode{}) // 903.8: a permission of the rules, with the tax
}

// chooseForm has the player choose the form the card is cast in among those it may be, 601.3e: itself, or a half or an Adventure.
func (castRules) chooseForm(g formChoosing, p PlayerID, begin []candidate, resolving ObjectID) CastWay {
	var ways []CastWay
	for _, c := range begin {
		if !slices.Contains(ways, c.Way) {
			ways = append(ways, c.Way)
		}
	}
	slices.SortStableFunc(ways, func(a, b CastWay) int { return cmp.Compare(a.Form, b.Form) })
	if len(ways) == 1 {
		return ways[0]
	}
	options := make([]Option, len(ways))
	for i, w := range ways {
		options[i] = Option{Kind: OptionKindForm, Number: i, Form: w.Form, Text: g.Copiable(begin[0].id, w.Form).Name}
	}
	chosen := g.Choose(Choice{Player: p, Object: resolving, Purpose: model.Purpose{Action: model.ActionCast}, Options: options, Least: 1, Most: 1})
	return ways[chosen[0].Number]
}

// castAs returns the card's characteristics as the spell it would be, cast that way ([castRules.castState]), computed once.
func (cr castRules) castAs(g spellReading, cc *castCtx, way CastWay) layers.Characteristics {
	st := cr.castState(g, cc.id, cc.p, way)
	if i := slices.IndexFunc(cc.spells, func(s spellAs) bool { return s.st == st }); i >= 0 {
		return cc.spells[i].c
	}
	c := g.CharacteristicsIn(cc.id, st)
	cc.spells = append(cc.spells, spellAs{st: st, c: c})
	return c
}

// castState returns the state of the spell player p would cast the card as, that way: on the stack, under their control (601.2a), in the form (601.3e),
// and what the alternative cost makes it (702.103b). It is what the spell is evaluated as before it is cast (601.3d-e, 702.103d), and what it is once it is ([spellCasting.putOnStack]).
func (castRules) castState(g copiableReading, id ObjectID, p PlayerID, way CastWay) layers.ObjectState {
	st := layers.ObjectState{Zone: zoneStack, Form: way.Form, Controller: p}
	def := g.Copiable(id, way.Form)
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
func (castRules) waysThrough(g copiableReading, id ObjectID, form model.Form, perm model.CastPermission) []costedWay {
	var ways []costedWay
	for _, alt := range g.Copiable(id, form).CostsThrough(perm) {
		ways = append(ways, costedWay{CastWay{From: perm.From, AlternativeCost: alt.Kind(), Form: form}, alt})
	}
	return ways
}

// permits reports whether the permission allows the casting (stage 1, 601.3), but for the mana values it allows ([permissionLimit]):
// whose turn it is, its filter, and how many spells were cast through it this turn.
func (castRules) permits(g turnCastReading, perm *rules.Rule[model.CastPermission], c model.Casting) bool {
	if perm.Mod.OnYourTurn && c.Active != perm.View.You() {
		return false
	}
	if perm.Mod.AfterTurn > 0 && c.Turn <= perm.Mod.AfterTurn {
		return false
	}
	if !perm.Mod.Spells(perm.View, c) {
		return false
	}
	if perm.Mod.PerTurn == 0 {
		return true
	}
	used := 0
	for _, cast := range g.CastThisTurn() {
		if cast.via == perm.Ref {
			used++
		}
	}
	return used < perm.Mod.PerTurn
}

// checkPaid returns why what player p names for the additional cost of the card isn't legal, if it isn't.
func (cr castRules) checkPaid(g paidListing, p PlayerID, id ObjectID, form model.Form, paid []ObjectID) error {
	c := g.Copiable(id, form).Additional
	if c.SacrificeN.N == 0 && c.Choose == nil {
		if len(paid) != 0 {
			return ErrIllegalPaid
		}
		return nil
	}
	if len(paid) != 1 || !slices.Contains(cr.paidCandidates(g, p, id, form), paid[0]) {
		return ErrIllegalPaid
	}
	return nil
}

// paidCandidates returns what player p may name for the additional cost of the card, in the form it is cast in: the permanents they control that match what they must sacrifice,
// or the permanents and cards in exile that match what they must choose; none for a card without either (118.8).
func (cr castRules) paidCandidates(g paidListing, p PlayerID, id ObjectID, form model.Form) []ObjectID {
	c := g.Copiable(id, form).Additional
	if c.SacrificeN.N > 0 {
		return g.SacrificeCandidates(p, id, c)
	}
	return slices.Collect(cr.choosable(g, p, id, c))
}

// choosable yields what player p may choose for the additional cost c of the spell: the permanents and cards in exile that match; nothing for a cost that chooses none (118.8).
// It is a sequence so that [costs.canAfford], which needs only the first, builds no slice of them.
func (castRules) choosable(g choosableListing, p PlayerID, id ObjectID, c Cost) iter.Seq[ObjectID] {
	return func(yield func(ObjectID) bool) {
		if c.Choose == nil {
			return
		}
		matches := g.Matcher(id, p)
		for _, pool := range [2][]ObjectID{g.Battlefield(), g.Exiled()} {
			for _, o := range pool {
				if matches(c.Choose, o) && !yield(o) {
					return
				}
			}
		}
	}
}
