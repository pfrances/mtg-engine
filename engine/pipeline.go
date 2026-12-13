package engine

// PROTOTYPE (explore/cast-pipeline): whether, how and for what a player can cast a card, as one pipeline (see model/castrules.go):
//
//  1. permissions ([Game.permits]): the permission the player casts it through allows it, from the zone it is in, for the cost they chose,
//     with its mana value (601.3);
//  2. timing ([timing]): as a sorcery, or any time for an instant or a spell with flash, read off the spell (117.1a, 702.8a),
//     or as though it had flash, which a rule in force or the optional cost paid allows (601.3b-c);
//  3. prohibitions ([forbiddingRules]): none applies (101.2, 601.3), for the values of X the permission allows too ([spellX], 601.3a);
//  4. cost ([Game.costToCast]): 601.2f in its order, then what applies to the total cost;
//  5. payment ([Game.payable]): what mana can pay it (609.4b).
//
// The sequence is the same when an effect has a player cast a spell as another resolves (608.2g, [castMode]): the player needs no priority, stage 2 doesn't apply,
// and no player receives priority after it; the permission is the one the instruction gives, and stages 3 to 5 apply as they do.
//
// A [Proposal] is the choices the player makes as they cast: the way, with the form the card is cast in (a half, its Adventure, prototyped:
// the spell is evaluated as that form only, 601.3e), the permission, the optional costs, X. The engine chooses none of them.
// [Game.propose] checks the choices once made (601.2e). [Game.canBegin] lists, for [Game.Actions], what the player may begin to cast (601.3):
// every way, permission and optional cost there is, as there are few, with the values of X it may be cast with.
// The rules say the mana values they cover as data ([model.Numbers]) and the rest as filters, which don't read X: the engine solves for X (601.3a).

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

var (
	// ErrNoPermission is returned when no rule allows the player to cast the card from the zone it is in, as they cast it (601.3):
	// none covers it, or none allows its mana value.
	ErrNoPermission = errors.New("no rule allows casting this card from where it is")
	// ErrProhibited is returned when an effect prohibits the player from casting the spell (101.2, 601.3).
	ErrProhibited = errors.New("an effect prohibits casting this spell")
	// ErrWhichPermission is returned when a player doesn't say which permission they cast a card through, and several allow the way they cast it.
	ErrWhichPermission = errors.New("several permissions allow casting it that way: say which")
)

// CastStage is a stage of casting a spell, in the order the engine checks them (601.2, 601.3).
type CastStage int

const (
	// CastStagePermission is whether a permission allows casting the card from the zone it is in, the way it is cast, with its mana value
	// (601.2a-b, 601.3).
	CastStagePermission CastStage = iota + 1
	// CastStageTiming is whether the player may cast the spell now (117.1a, 601.3b-c).
	CastStageTiming
	// CastStageProhibition is whether a rule prohibits casting the spell, with the values of X it could be cast with (305.9, 601.3, 601.3a).
	CastStageProhibition
	// CastStageCost is its total cost, with the value of X chosen (107.3, 601.2f).
	CastStageCost
	// CastStagePayment is whether the player can pay that cost (601.2g-h).
	CastStagePayment
)

func (s CastStage) String() string {
	switch s {
	case CastStagePermission:
		return "permission"
	case CastStageTiming:
		return "timing"
	case CastStageProhibition:
		return "prohibition"
	case CastStageCost:
		return "cost"
	case CastStagePayment:
		return "payment"
	default:
		return fmt.Sprintf("CastStage(%d)", int(s))
	}
}

// CastError is why a player can't cast a spell, and the stage of casting it failed at. Err is the reason: a sentinel such as [ErrNoPermission],
// or a [*ProhibitedError], which [errors.Is] and [errors.AsType] reach through it.
type CastError struct {
	Stage CastStage
	Err   error
}

func (e *CastError) Error() string { return e.Stage.String() + ": " + e.Err.Error() }

// Unwrap returns the reason.
func (e *CastError) Unwrap() error { return e.Err }

// refused returns err as a [CastError] at that stage.
func refused(stage CastStage, err error) error { return &CastError{Stage: stage, Err: err} }

// stageOf returns the stage err says casting failed at, or 0 if it says none.
func stageOf(err error) CastStage {
	if e, ok := errors.AsType[*CastError](err); ok {
		return e.Stage
	}
	return 0
}

// ProhibitedError is [ErrProhibited] with the rules that prohibit casting the spell.
type ProhibitedError struct {
	By []Prohibition
}

// Prohibition is a rule that prohibits casting a spell: the object it comes from, 0 for the rules of the game, and its text.
type Prohibition struct {
	Source ObjectID
	Text   string
}

func (e *ProhibitedError) Error() string {
	texts := make([]string, len(e.By))
	for i, r := range e.By {
		texts[i] = r.Text
	}
	return "prohibited: " + strings.Join(texts, "; ")
}

// Is makes a ProhibitedError match [ErrProhibited].
func (e *ProhibitedError) Is(target error) bool { return target == ErrProhibited }

func prohibitedBy(fs []forbidding) error {
	e := &ProhibitedError{By: make([]Prohibition, len(fs))}
	for i, f := range fs {
		e.By[i] = Prohibition{Source: f.r.ref.source, Text: f.r.mod.Text}
	}
	return e
}

// origin is who holds a rule in force.
type origin int

const (
	originRules       origin = iota + 1 // the rules of the game: the hand (601.3), warp (702.185b), the command zone (903.8)
	originOwn                           // the card itself (113.6e-f)
	originStatic                        // a static ability of a permanent on the battlefield (611.3)
	originKeyword                       // a keyword ability of a permanent on the battlefield, one instance of which counts (113.3d, 702.9c); its ref names the permanent only
	originEffect                        // a continuous effect a resolving spell or ability created (611.2)
	originInstruction                   // the instruction of a resolving spell or ability that has a player cast a card, for that one cast only (608.2g)
)

// ruleRef names a rule in force, of any kind: who holds it, and which of the rules of that kind its source has it is.
type ruleRef struct {
	origin origin
	source ObjectID            // the card or the permanent it is on, or what created it; 0 for the rules
	effect cardtext.EffectID   // the id of the continuous effect it is in
	key    cardtext.AbilityKey // the static ability it is of, which its permanent has (113.2c): two of them that hold the same rule hold two
	index  int                 // its place among the rules of its kind its source has, in the static ability for a permanent
	form   model.Form          // for the card's own, the form it counts for: only the face cast counts (712.8c); the back face for one to cast it transformed (712.8d)
}

// ofOtherFace reports whether the rule is a card's own, of a face other than the form as the card is cast in (712.8c).
func (r ruleRef) ofOtherFace(form model.Form) bool { return r.origin == originOwn && r.form != form }

// Permission names a permission to cast spells in force (601.3), the one a player casts a spell through: they choose it, as it has consequences
// (Kess exiles the spell, Lurrus is used up for the turn). The zero Permission is "the only one that allows it".
type Permission struct{ ref ruleRef }

// Source returns the object the permission comes from: the card itself, a permanent, the spell or ability that created it; 0 for the rules of the game.
func (p Permission) Source() ObjectID { return p.ref.source }

// castingRules are the rules about casting that are in force, of each kind: those that permit or prohibit casting (601.3), those that change what a spell costs (601.2f),
// and those about how its caster may spend mana to pay it (609.4b).
// [Game.castingRulesIn] returns the rules of some effects, whichever card they cover: the one collection a call makes for every card it asks about.
// [Game.castingRulesFor] returns those of one card: the game's, its own, and those of the first that cover it.
type castingRules struct {
	perms   []rule[model.CastPermission]
	prohibs []rule[model.CastProhibition]
	flash   []rule[model.AsThoughFlash]  // "you may cast ... as though they had flash" (601.3b)
	lands   []rule[model.LandPermission] // "you may play lands from ..." (116.2a), read by [Game.landFaces]
	costs   []rule[model.SpellCostEffect]
	totals  []rule[model.TotalCostEffect]
	// spends is the rules about how players spend mana (609.4b), which are about players and cover every card: [Game.payable] reads them for the one who casts.
	// It holds the rules rather than how the player may spend mana, as the collection ([Game.castingRulesIn]) is for no player.
	spends []rule[model.SpendMana]
}

// castCtx is what a call that casts a card, or lists how it may be cast, reads of the game once for the card and the player who would cast it,
// and every stage then reads rather than compute it again: the rules in force, and the card's characteristics in each form it would be cast in.
// The game doesn't change while a call uses it.
// It pays for itself, measured with go test ./engine -bench UnderDressDown -benchmem -run '^$' -count 3 (go1.27.3, 8 threads), the battlefield cached,
// per op: BenchmarkActionsUnderDressDown went from ~397 µs, 801,919 B and 1,404 allocs to ~222 µs, 426,636 B and 1,156 allocs;
// BenchmarkCastSpellUnderDressDown from ~88 µs, 196,034 B and 282 allocs to ~49 µs, 119,265 B and 178 allocs.
// Reading the forms the card may be cast in once too took BenchmarkActionsMidGame (-benchtime 8x -cpu 1) from 645 to 615 allocs/op.
type castCtx struct {
	p  PlayerID
	id ObjectID
	in *castingRules // for the card; nil until read
	// shared is the rules of the effects in force, whichever card they cover: [Game.Actions] collects them once for every card it asks about; nil until read, for a call that asks about one.
	shared *castingRules
	spells []spellAs
	// forms are the forms the card may be cast in ([Game.spellForms]), once formsRead reports they were read.
	forms     []model.Form
	formsRead bool
	// modes and targets are those the player chose (601.2b-c), which the legality check and the total cost read (601.2e-f);
	// nil before, as for [Game.Actions], which lists what the player may begin to cast (601.3).
	modes   []int
	targets []Target
	mode    castMode
}

// castMode is where in the game a player casts: the one 601.2 sequence is the same in both, but for the two things only having priority gives (117.1).
// Its zero value is with priority.
type castMode struct {
	// duringResolution reports whether an effect has the player cast the spell as a spell or ability resolves (608.2g): they need no priority,
	// no timing restriction applies (117.1a), and none receives priority after the spell is cast. Every rule that prohibits it and every cost still applies.
	duringResolution bool
	// granted is the permission the instruction gives for the one cast, which the spell is cast through and no other (608.2g): nil with priority.
	granted *rule[model.CastPermission]
}

// spellAs is the characteristics of a card in a state it would be cast in (601.3d-e, 702.103d).
type spellAs struct {
	st layers.ObjectState
	c  layers.Characteristics
}

func newCastCtx(p PlayerID, id ObjectID) *castCtx { return &castCtx{p: p, id: id} }

// newCastCtxIn is [newCastCtx] for a spell cast in the mode.
func newCastCtxIn(p PlayerID, id ObjectID, mode castMode) *castCtx {
	return &castCtx{p: p, id: id, mode: mode}
}

// rules returns the rules in force about casting the card ([Game.castingRulesFor]), read once, with the permission the instruction gives, if one does (608.2g).
// A call that collected the rules of the effects in force already gave them to the context; otherwise it walks them now, which a context that never reads them doesn't.
func (g *Game) rules(cc *castCtx) *castingRules {
	if cc.in == nil {
		if cc.shared == nil {
			var buf [32]rulesEffect
			cc.shared = g.castingRulesIn(g.rulesEffectsInto(buf[:0]))
		}
		cc.in = g.castingRulesFor(cc)
		if cc.mode.granted != nil {
			cc.in.perms = append(cc.in.perms, *cc.mode.granted)
		}
	}
	return cc.in
}

// castAs returns the card's characteristics as the spell it would be, cast that way ([Game.castState]), computed once.
func (g *Game) castAs(cc *castCtx, way CastWay) layers.Characteristics {
	st := g.castState(cc.id, cc.p, way)
	if i := slices.IndexFunc(cc.spells, func(s spellAs) bool { return s.st == st }); i >= 0 {
		return cc.spells[i].c
	}
	c := g.characteristicsIn(cc.id, st)
	cc.spells = append(cc.spells, spellAs{st: st, c: c})
	return c
}

// castState returns the state of the spell player p would cast the card as, that way: on the stack, under their control (601.2a), in the form (601.3e),
// and what the alternative cost makes it (702.103b). It is what the spell is evaluated as before it is cast (601.3d-e, 702.103d), and what it is once it is ([Game.putOnStack]).
func (g *Game) castState(id ObjectID, p PlayerID, way CastWay) layers.ObjectState {
	st := layers.ObjectState{Zone: zoneStack, Form: way.Form, Controller: p}
	def := g.layers.Copiable((*layerInput)(g), id, way.Form)
	// TODO(#185): the way names the cost by its kind alone, which finds its becomes only because the catalog rejects two alternative costs of one kind on a face
	// (the check of [model.OracleCard]); lifting that limit must make the way name the cost by more than its kind.
	if i := slices.IndexFunc(def.AlternativeCosts, func(a model.AlternativeCost) bool { return a.Kind() == way.AlternativeCost }); way.AlternativeCost != 0 && i >= 0 {
		st.Becomes = def.Becomes[i]
	}
	return st
}

// castingRulesIn returns the rules about casting among the effects, which come from one walk ([Game.rulesEffectsInto]): the seven kinds, each in the order of its effects (613.11).
// They are those of the effects in force whichever card they cover, and the game's and a card's own aren't among them.
func (g *Game) castingRulesIn(effects []rulesEffect) *castingRules {
	return &castingRules{
		perms:   rulesOf[model.CastPermission](g, effects),
		prohibs: rulesOf[model.CastProhibition](g, effects),
		flash:   rulesOf[model.AsThoughFlash](g, effects),
		lands:   rulesOf[model.LandPermission](g, effects),
		costs:   rulesOf[model.SpellCostEffect](g, effects),
		totals:  rulesOf[model.TotalCostEffect](g, effects),
		spends:  rulesOf[model.SpendMana](g, effects),
	}
}

// castingRulesFor returns the rules about casting the card that are in force: the rules of the game's, the card's own, those continuous effects hold,
// and those of the static abilities in force (604.2), which apply after the layers (613.11), granted ones too, whose "you" is the controller of the permanent that has them.
// The last two are those of cc.shared that cover the card, which the caller has set ([Game.rules]).
func (g *Game) castingRulesFor(cc *castCtx) *castingRules {
	id, p := cc.id, cc.p
	var in castingRules
	addHeldRules(&in, g.viewValue(0, p), ruleRef{origin: originRules}, &gameRules)
	addOwn := func(form model.Form) {
		addHeldRules(&in, g.viewValue(id, p), ruleRef{origin: originOwn, source: id, form: form}, &g.layers.Copiable((*layerInput)(g), id, form).Own) // its "you" is who would cast it (109.5)
	}
	addOwn(model.FormNormal)
	for _, f := range g.objects.cards[g.objects.byID[id].card].entry.Forms {
		addOwn(f.Form)
	}
	card := g.lazyObject(id)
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

// addHeldRules appends to the rules about casting the rules the game or a card holds itself, which cover whatever card they are asked about: each field by itself, with the place of each in it.
func addHeldRules(in *castingRules, v view, ref ruleRef, rs *model.CastRules) {
	first := len(in.perms)
	in.perms = appendCastRules(in.perms, v, ref, rs.Permissions)
	for i := first; i < len(in.perms); i++ {
		if r := &in.perms[i]; r.mod.Transformed && ref.origin == originOwn {
			r.ref.form = model.FormBackFace // the front face's ability to cast it transformed is the back face's to cast it through (712.8d)
		}
	}
	in.prohibs = appendCastRules(in.prohibs, v, ref, rs.Prohibitions)
	in.flash = appendCastRules(in.flash, v, ref, rs.AsThoughFlash)
	in.lands = appendCastRules(in.lands, v, ref, rs.PlayLands)
}

// appendCastRules appends the rules, each of the holder with the view its filters read, named by its place among the rules of its kind the holder has.
func appendCastRules[T any](dst []rule[T], v view, ref ruleRef, rs []T) []rule[T] {
	for i, m := range rs {
		r := ref
		r.index = i
		dst = append(dst, rule[T]{ref: r, view: v, mod: m})
	}
	return dst
}

// appendCovering appends to dst the rules whose scope covers the object, as the view of each rule's source reads it (611.2c).
// The rules are copied, as a card's own and the game's are, so that a pointer into the result stays valid for the call.
func appendCovering[T any](dst, rules []rule[T], obj *lazyObject) []rule[T] {
	for i := range rules {
		if r := &rules[i]; obj.covers(&r.view, r.scope) {
			dst = append(dst, *r)
		}
	}
	return dst
}

// castRules returns the rules in force as the rules about casting they are, without whom they hold for.
func (in *castingRules) castRules() model.CastRules {
	return model.CastRules{Permissions: ruleValues(in.perms), Prohibitions: ruleValues(in.prohibs), AsThoughFlash: ruleValues(in.flash), PlayLands: ruleValues(in.lands)}
}

// ruleValues returns what the rules are.
func ruleValues[T any](rules []rule[T]) []T {
	values := make([]T, len(rules))
	for i := range rules {
		values[i] = rules[i].mod
	}
	return values
}

// gameRules are the permissions the rules of the game give at all times: casting a card from one's hand (601.3), one's commander from the command zone,
// with the commander tax (903.8). Those that follow a card's resolution, a warped card's (702.185a) or an Adventure's (716.3d), are effects that resolution creates.
// They are the same in every game, and only read: each card's rules in force start from them ([Game.castingRulesFor]).
var gameRules = model.CastRules{ //nolint:gochecknoglobals // read-only, the rules of the game
	PlayLands: []model.LandPermission{{From: zoneHand, Lands: model.AnyCard}},
	Permissions: []model.CastPermission{
		{From: zoneHand, Spells: model.AnySpell},
		{From: zoneCommand, Spells: func(_ model.View, c model.Casting) bool { return c.Spell.Commander && c.Spell.Owner == c.Player }, Tax: commanderTax},
	},
}

// candidate is a spell a player could propose to cast, with the choices they make as they do (601.2a-b): the [Proposal], with the rule of its permission
// and the alternative cost its way names, and X, which is set once a candidate matches the choices; xs is, once [Game.canBegin] checked it, the values of X it may be cast with.
type candidate struct {
	Proposal

	id   ObjectID
	perm *rule[model.CastPermission] // Via is its ref; a pointer into the card's rules in force ([Game.castingRulesFor]), valid for the call that read them
	alt  model.AlternativeCost       // the one Way.AlternativeCost names, resolved as the candidate is built (118.9); zero for the mana cost
	x    int
	xs   XValues
}

// castCandidates returns the spells the player could propose by casting the card from the zone it is in, before any is checked and with X still 0:
// each way each permission in force that is theirs gives, with each set of the optional costs.
func (g *Game) castCandidates(cc *castCtx) []candidate {
	p, id, in := cc.p, cc.id, g.rules(cc)
	o := &g.objects.byID[id]
	forms, transformed := g.spellForms(cc), g.transformedForms(cc)
	var cands []candidate
	for i := range in.perms {
		perm := &in.perms[i]
		if perm.mod.From != o.Zone || perm.view.you != p || !g.availableTo(id, p) {
			continue // "you may cast": a permission is for its "you", the would-be controller for the card's own (109.5)
		}
		faces := forms
		if perm.mod.Transformed {
			faces = transformed // 712.8a
		}
		for _, form := range faces {
			if perm.ref.ofOtherFace(form) {
				continue // 712.8c
			}
			for _, way := range g.waysThrough(id, form, perm.mod) {
				for _, opt := range subsets(len(g.layers.Copiable((*layerInput)(g), id, form).OptionalCosts)) {
					cands = append(cands, candidate{Way: way.CastWay, Via: Permission{perm.ref}, Optional: opt, id: id, perm: perm, alt: way.alt})
				}
			}
		}
	}
	return cands
}

// formsFrom returns the forms the card may be cast in from the zone it is in (601.3e): its normal one, unless it is a split card (709.3),
// then each form it has, fused from the hand only (702.102a), but for the back face of a nonmodal double-faced card, which is cast only transformed (712.8).
func (g *Game) formsFrom(id ObjectID) []model.Form {
	e := g.objects.cards[g.objects.byID[id].card].entry
	var forms []model.Form
	if e.Layout.CastAsItself() {
		forms = append(forms, model.FormNormal)
	}
	for _, f := range e.Forms {
		castTransformedOnly := f.Form == model.FormBackFace && e.Layout.BackFaceTransformedOnly() // 712.8a
		if !castTransformedOnly && (f.Form != model.FormFused || g.objects.byID[id].Zone == zoneHand) {
			forms = append(forms, f.Form)
		}
	}
	return forms
}

// spellForms returns the forms the card may be cast in from the zone it is in, as [Game.formsFrom] does, but for those that are lands:
// only the form is evaluated (601.3e, 709.3a, 716.3a), and a land can't be cast (305.9).
// They are read once for the context, which [Game.canBegin] and [Game.castCandidates] both ask.
func (g *Game) spellForms(cc *castCtx) []model.Form {
	if !cc.formsRead {
		cc.forms = slices.DeleteFunc(g.formsFrom(cc.id), func(form model.Form) bool { return g.castAs(cc, CastWay{Form: form}).Types.Has(CardTypeLand) })
		cc.formsRead = true
	}
	return cc.forms
}

// transformedForms returns the back faces of the nonmodal double-faced card that it may be cast with up "transformed", but for those that are lands (712.8a, 305.9).
func (g *Game) transformedForms(cc *castCtx) []model.Form {
	e := g.objects.cards[g.objects.byID[cc.id].card].entry
	if !e.Layout.BackFaceTransformedOnly() || g.castAs(cc, CastWay{Form: model.FormBackFace}).Types.Has(CardTypeLand) {
		return nil
	}
	return []model.Form{model.FormBackFace}
}

// availableTo reports whether player p may use a permission "from" the zone the card is in, whether to cast it or to play it: it is in a zone of theirs, if each player has one
// ("your hand", "your graveyard", "your library": a card is in its owner's, 400.3), and of the library it is the top card, "from the top of your library".
func (g *Game) availableTo(id ObjectID, p PlayerID) bool {
	z := g.objects.byID[id].Zone
	return (z.IsShared() || g.objects.owner(id) == p) && (z != zoneLibrary || g.objects.onTopOfLibrary(id))
}

// subsets returns the sets of indices below n, the empty one first.
func subsets(n int) [][]int {
	sets := [][]int{nil}
	for i := range n {
		for _, s := range sets {
			sets = append(sets, append(slices.Clone(s), i))
		}
	}
	return sets
}

// costedWay is a way to cast a card, with the alternative cost it names: zero for the mana cost (118.9).
type costedWay struct {
	CastWay

	alt model.AlternativeCost
}

// waysThrough returns the ways the permission lets the card be cast in the form as, one for each cost [model.CopiableValues.CostsThrough] gives (118.9, 601.2b).
// The values are those of the form cast: an Adventure's costs, not its card's (716.3a), and a face's own permissions give nothing to another face (712.8c):
// each face of a modal double-faced card with warp is cast for its own warp cost.
func (g *Game) waysThrough(id ObjectID, form model.Form, perm model.CastPermission) []costedWay {
	var ways []costedWay
	for _, alt := range g.layers.Copiable((*layerInput)(g), id, form).CostsThrough(perm) {
		ways = append(ways, costedWay{CastWay{From: perm.From, AlternativeCost: alt.Kind(), Form: form}, alt})
	}
	return ways
}

// casting returns the candidate as the rules about casting see it: the card as it would be on the stack, with its X (601.3a-b),
// and the modes and targets chosen, once they are (601.2b-c).
// Its keywords are the card's where it is, as the layers make them: Teferi, Mage of Zhalfir's flash is the card's in the hand (613.1f, 702.8a), and so is the flash a spell would have only if a condition holds, if it holds as the player begins to cast it (601.3d).
func (g *Game) casting(cc *castCtx, cand candidate) model.Casting {
	p := cc.p
	as := g.castAs(cc, cand.Way)
	spell := g.objects.objectIn(cand.id, &as, g.castState(cand.id, p, cand.Way))
	spell.X = cand.x
	return model.Casting{
		Player: p, Spell: spell, From: cand.Way.From, AlternativeCost: cand.Way.AlternativeCost, Modes: cc.modes, Targets: cc.targets,
		Active: g.turn.Active(), Turn: g.turn.Number(), Step: g.turn.Step(), SorceryTiming: g.turn.CanActAtSorcerySpeed((*turnPort)(g), p),
	}
}

// permits reports whether the permission allows the casting (stage 1, 601.3), but for the mana values it allows ([permissionLimit]):
// whose turn it is, its filter, and how many spells were cast through it this turn.
func (g *Game) permits(perm *rule[model.CastPermission], c model.Casting) bool {
	if perm.mod.OnYourTurn && c.Active != perm.view.you {
		return false
	}
	if perm.mod.AfterTurn > 0 && c.Turn <= perm.mod.AfterTurn {
		return false
	}
	if !perm.mod.Spells(&perm.view, c) {
		return false
	}
	if perm.mod.PerTurn == 0 {
		return true
	}
	used := 0
	for _, cast := range g.castThisTurn {
		if cast.via == perm.ref {
			used++
		}
	}
	return used < perm.mod.PerTurn
}

// permissionLimit returns the mana values the permission allows, as Lurrus's "mana value 2 or less", or nil for every one.
func permissionLimit(perm *rule[model.CastPermission], c model.Casting) *model.Numbers {
	if perm.mod.ManaValue == nil {
		return nil
	}
	n := perm.mod.ManaValue(&perm.view, c)
	return &n
}

// timing reports whether the player may cast the spell now (stage 2): at sorcery speed, or any time if it is an instant or has flash (117.1a, 702.8a),
// read off the spell as it would be on the stack, or if they may cast it as though it had flash (601.3b-c).
func timing(c model.Casting, asThoughFlash bool) bool {
	return c.SorceryTiming || c.Spell.Types.Has(CardTypeInstant) || c.Spell.Keywords.Has(model.KeywordFlash) || asThoughFlash
}

// asThoughFlash reports whether player p may cast the candidate as though it had flash: an optional cost they pay allows it (601.3c),
// or a rule in force whose "you" they are covers the casting (601.3b). The spell doesn't have flash for that.
func asThoughFlash(p PlayerID, cand candidate, def *cardtext.Face, c model.Casting, flash []rule[model.AsThoughFlash]) bool {
	for _, i := range cand.Optional {
		if def.OptionalCosts[i].AsThoughFlash {
			return true
		}
	}
	for i := range flash {
		if r := &flash[i]; !r.ref.ofOtherFace(c.Spell.Form) && r.view.you == p && r.mod.Spells(&r.view, c) {
			return true
		}
	}
	return false
}

// forbidding is a prohibition in force whose filter covers the spell (stage 3), with the mana values it forbids: nil for every one.
type forbidding struct {
	r  *rule[model.CastProhibition]
	mv *model.Numbers
}

// forbiddingRules returns the prohibitions in force whose filter covers the casting, whatever its mana value.
func forbiddingRules(prohibs []rule[model.CastProhibition], c model.Casting) []forbidding {
	var fs []forbidding
	for i := range prohibs {
		r := &prohibs[i]
		if r.ref.ofOtherFace(c.Spell.Form) || !r.mod.Spells(&r.view, c) {
			continue
		}
		f := forbidding{r: r}
		if r.mod.ManaValue != nil {
			n := r.mod.ManaValue(&r.view, c)
			f.mv = &n
		}
		fs = append(fs, f)
	}
	return fs
}

// manaValuesOf returns the mana values each of fs forbids.
func manaValuesOf(fs []forbidding) []*model.Numbers {
	mvs := make([]*model.Numbers, len(fs))
	for i, f := range fs {
		mvs[i] = f.mv
	}
	return mvs
}

// prohibited returns the refusal that names the rules of fs.
func prohibited(fs []forbidding) error {
	return refused(CastStageProhibition, prohibitedBy(fs))
}

// checkBeginning returns why the player can't begin to cast the candidate (601.3), through stages 1 to 3, as a [CastError], or nil.
// X isn't chosen yet: xs is the values of X that the permission's mana values allow and no prohibition's forbids (601.3a), and the candidate may begin
// if there is one. With X 0 by the rules (107.3b), or a cost without X, it is checked as [Game.checkChosen] does.
func (g *Game) checkBeginning(cc *castCtx, cand candidate) (XValues, error) {
	c := g.casting(cc, cand)
	s := chosenX(cand, c)
	s.choosing = c.Spell.ManaCost.X > 0 && !xIsZero(cand, c) // 601.3a: X isn't chosen yet
	k, err := g.checkStages(cc, cand, c, s)
	if err != nil || !s.choosing {
		return k.chosen(err)
	}
	allowed := func(fs []forbidding) XValues { return s.allowed(k.limit, manaValuesOf(fs)) }
	xs := allowed(k.forbids)
	if xs.None() {
		return xs, prohibited(leavingNoX(k.forbids, func(fs []forbidding) bool { return allowed(fs).None() }))
	}
	return xs, nil
}

// checkChosen returns why the player can't cast the candidate with the value of X they chose, through stages 1 to 3, as a [CastError], or nil (601.2e);
// xs is then that value, for a cost with X.
func (g *Game) checkChosen(cc *castCtx, cand candidate) (XValues, error) {
	c := g.casting(cc, cand)
	k, err := g.checkStages(cc, cand, c, chosenX(cand, c))
	return k.chosen(err)
}

// candidateCheck is a candidate past stages 1 and 2: its X as the rules see it, the mana values its permission allows, and the prohibitions that would forbid it.
type candidateCheck struct {
	s       spellX
	limit   *model.Numbers
	forbids []forbidding
	withX   bool // its cost has X
}

// chosen returns what [Game.checkChosen] does of the check: the error, or every rule that forbids the value of X chosen (601.2e), or that value.
func (k candidateCheck) chosen(err error) (XValues, error) {
	if err != nil {
		return XValues{}, err
	}
	mv := k.s.manaValue(k.s.x)
	if fs := slices.DeleteFunc(slices.Clone(k.forbids), func(f forbidding) bool { return !covers(f.mv, mv) }); len(fs) > 0 {
		return XValues{}, prohibited(fs)
	}
	if !k.withX {
		return XValues{}, nil
	}
	return onlyX(k.s.x), nil
}

// chosenX returns the spell's X as the rules see it once the value is chosen (601.2b): the value chosen, or 0 when it is the only legal one (107.3b).
func chosenX(cand candidate, c model.Casting) spellX {
	s := spellX{manaValue: manaValueWithX(c.Spell), x: cand.x}
	if xIsZero(cand, c) {
		s.x = 0 // 107.3b
	}
	return s
}

// checkStages checks the candidate, the spell c with its X as s has it, through the stages 1 and 2 of 601.3: the permission ([Game.permits]) with
// the mana values it allows, for the value of X chosen or, X still to be chosen, for some value; then the timing ([timing]).
// It returns the prohibitions that would forbid it, for stage 3.
func (g *Game) checkStages(cc *castCtx, cand candidate, c model.Casting, s spellX) (candidateCheck, error) {
	in := g.rules(cc)
	k := candidateCheck{s: s, limit: permissionLimit(cand.perm, c), withX: c.Spell.ManaCost.X > 0}
	switch {
	case !g.permits(cand.perm, c) || !s.allows(k.limit):
		return k, refused(CastStagePermission, ErrNoPermission)
	case !cc.mode.duringResolution && !timing(c, asThoughFlash(cc.p, cand, g.layers.Copiable((*layerInput)(g), cand.id, cand.Way.Form), c, in.flash)):
		return k, refused(CastStageTiming, ErrCantCastNow)
	case cand.x > 0 && xIsZero(cand, c):
		return k, refused(CastStageCost, ErrIllegalX) // 107.3b
	}
	k.forbids = forbiddingRules(in.prohibs, c)
	return k, nil
}

// manaValueWithX returns the spell's mana value for each value of X (202.3e).
func manaValueWithX(spell model.Object) func(x int) int {
	return func(x int) int {
		spell.X = x
		return spell.ManaValue()
	}
}

// xIsZero reports whether the only legal value of X in the spell's mana cost is 0: they pay neither its mana cost nor an alternative cost with X (107.3b).
func xIsZero(cand candidate, c model.Casting) bool {
	return c.Spell.ManaCost.X > 0 && cand.alt.Cost(c.Spell).Mana.X == 0
}

// canBegin returns what the player may begin to cast the card as (601.3): every candidate that passes stages 1 to 3 for some value of X, with those values;
// err is why, from the stage furthest along, if none does.
func (g *Game) canBegin(cc *castCtx) (cands []candidate, err error) {
	if len(g.spellForms(cc)) == 0 {
		return nil, refused(CastStageProhibition, ErrCantCastLand) // 305.9: it is a land in every form it could be cast in
	}
	var furthest CastStage
	for _, cand := range g.castCandidates(cc) {
		xs, e := g.checkBeginning(cc, cand)
		if e == nil {
			cand.xs = xs
			cands = append(cands, cand)
		} else if stage := stageOf(e); stage > furthest {
			furthest, err = stage, e
		}
	}
	if len(cands) > 0 {
		return cands, nil
	}
	return nil, orNoPermission(err)
}

// orNoPermission returns the refusal of the stage furthest along, err, or, if no stage refused the spell, that no permission allows it (601.3):
// built only once the spell is refused, as [Game.Actions] asks about every card and drops why one can't be cast.
func orNoPermission(err error) error {
	if err != nil {
		return err
	}
	return refused(CastStagePermission, ErrNoPermission)
}

// propose returns the spell the player proposes with the choices they made, with the modes and targets as the spell keeps them, once checked,
// or why it can't be cast, in the order of 601.2: whether they may begin to cast it (601.3), with the value of X they announce legal for the cost
// they chose (107.3b, 601.2b); then the modes and targets (601.2b-c), which cc keeps for the rest of the casting; then whether it can legally be cast,
// with them and X (601.2e). The candidates are matched on the way, the optional costs and the permission; without a permission named,
// it is the only one that allows the way they cast it.
func (g *Game) propose(cc *castCtx, choices CastChoices) (candidate, CastChoices, error) {
	if choices.X < 0 {
		return candidate{}, CastChoices{}, refused(CastStageCost, ErrIllegalX) // 107.1b, 107.3a
	}
	way := choices.Way
	if way.fromWhereItIs() {
		way.From = g.objects.byID[cc.id].Zone
	}
	if g.castAs(cc, CastWay{Form: way.Form}).Types.Has(CardTypeLand) {
		return candidate{}, CastChoices{}, refused(CastStageProhibition, ErrCantCastLand) // 305.9, of the form chosen (601.3e)
	}
	var err error
	matched := false
	var furthest CastStage
	note := func(e error) {
		if stage := stageOf(e); stage > furthest {
			furthest, err = stage, e
		}
	}
	var begun []candidate
	cands := g.castCandidates(cc)
	for _, cand := range cands {
		if cand.Way != way || !slices.Equal(cand.Optional, choices.Optional) || (choices.Via != Permission{} && cand.Via != choices.Via) {
			continue
		}
		matched = true
		cand.x = choices.X
		if _, e := g.checkBeginning(cc, cand); e != nil {
			if stageOf(e) == CastStageProhibition { // no value of X gets around it: the refusal names every rule that forbids the one chosen (601.2e)
				if _, chosen := g.checkChosen(cc, cand); chosen != nil {
					e = chosen
				}
			}
			note(e)
			continue
		}
		begun = append(begun, cand)
	}
	if len(begun) == 0 {
		if !matched && len(cands) > 0 {
			return candidate{}, CastChoices{}, refused(CastStagePermission, ErrNoSuchWay) // a permission allows the card from here, but not that way
		}
		return candidate{}, CastChoices{}, orNoPermission(err)
	}
	announced, e := g.announce(cc.id, targetingIn(g.castAs(cc, way)), choices, cc.p)
	if e != nil {
		return candidate{}, CastChoices{}, e
	}
	cc.modes, cc.targets = announced.Modes, slices.Concat(announced.Targets...)
	var legal []candidate
	for _, cand := range begun {
		if _, e := g.checkChosen(cc, cand); e != nil {
			note(e)
			continue
		}
		legal = append(legal, cand)
	}
	switch len(legal) {
	case 0:
		return candidate{}, CastChoices{}, orNoPermission(err)
	case 1:
		return legal[0], announced, nil
	default:
		return candidate{}, CastChoices{}, refused(CastStagePermission, ErrWhichPermission)
	}
}

// costToCast returns the total cost of the candidate (stage 4, 601.2f), in this order: the mana cost, or the alternative cost (the one the permission gives,
// or the card's own), which the card's Cast changes (118.9d); plus the additional costs: the card's, the optional ones paid, the commander tax;
// plus and minus what the rules in force add and take (Thalia), in the order [costEffects] says; floored at {0}; then what applies to the total cost (Trinisphere).
// It is the total cost of the spell, as it would be on the stack in the form chosen (601.3e): each step reads that spell, not the card where it sits.
// It also returns the effects of resolutions whose cost effect applied, whether or not it changed the cost: it only reports them, and ends none, so that listing and costing what can be cast uses nothing up.
func (g *Game) costToCast(cc *castCtx, cand candidate) (Cost, appliedEffects) {
	id := cand.id
	c := g.casting(cc, cand)
	def := g.layers.Copiable((*layerInput)(g), id, cand.Way.Form)
	v := g.view(id, cc.p)
	base := cand.alt.Cost(c.Spell) // 118.9: the mana cost, or the alternative cost
	if def.Cast != nil {
		base = def.Cast(v, c, base) // 118.9d
	}
	base.Mana = base.Mana.Plus(def.AdditionalCost.Mana)
	for _, i := range cand.Optional {
		base.Mana = base.Mana.Plus(def.OptionalCosts[i].Extra)
	}
	if tax := cand.perm.mod.Tax; tax > 0 {
		base.Mana.Generic += tax * g.objects.cards[g.objects.byID[id].card].commandZoneCasts // 903.8
	}
	in := g.rules(cc)
	var effects costEffects
	var fromResolutions appliedEffects
	for i := range in.costs {
		if r := &in.costs[i]; r.mod.Spells(&r.view, c) {
			effects.add(r.mod.CostChange)
			if r.ref.origin == originEffect {
				fromResolutions.add(r.ref.effect)
			}
		}
	}
	base.Mana = countingX(base.Mana, cand.x)
	base.Mana = effects.apply(base.Mana) // 601.2f: never below {0}
	base = totalCostEffects(in, c, base)
	base.Mana = leavingX(base.Mana, cand.x)
	total := def.Additional // with its X life, if it has one, which the cost's life adds to
	total.Mana = base.Mana
	if base.Life > 0 {
		total.Life = total.Life.Plus(base.Life) // 601.2f: X life, if it has it, and the life of the cost, 118.9
	}
	return total, fromResolutions
}

// totalCostEffects applies to the total cost of the spell being cast what applies to it once it is determined (601.2f):
// Trinisphere raises it to a mana value of three with generic mana.
func totalCostEffects(in *castingRules, c model.Casting, cost model.Cost) model.Cost {
	for i := range in.totals {
		if r := &in.totals[i]; r.mod.Spells(&r.view, c) {
			cost.Mana.Generic += max(r.mod.Minimum-cost.Mana.ManaValue(), 0)
		}
	}
	return cost
}

// payable returns the cost as the player who casts the spell pays it (601.2h): with the mana the permission it is cast through lets them spend to cast it, Hostage Taker's,
// and the mana the rules in force about them let them spend, Chromatic Orrery's (609.4b); each applies (609.4a), so the broader says how they may spend it.
// [Game.Actions] and [Game.CastSpell] both read it, so a spell listed as payable is one the player can pay.
func (g *Game) payable(cc *castCtx, c Cost, cand candidate) payment {
	return paying(c, cand.perm.mod.Spend.Or(spending(g.rules(cc).spends, cc.p)))
}

// turnSpells lists the spells cast this turn, in the order they became cast (601.2i).
type turnSpells []spellCast

// reset forgets the spells cast, as a turn begins.
func (s *turnSpells) reset() { *s = (*s)[:0] }

// spellCast is a spell cast this turn (601.2i): who cast it, what it was as it became cast, and the permission it was cast through.
// The counts read it: Lurrus's once each turn, Rule of Law, and what Ethersworn Canonist or Muldrotha would ask.
type spellCast struct {
	player PlayerID
	spell  model.Object
	via    ruleRef
}

// spellsCast returns how many spells player p cast this turn.
func (g *Game) spellsCast(p PlayerID) int {
	n := 0
	for _, s := range g.castThisTurn {
		if s.player == p {
			n++
		}
	}
	return n
}
