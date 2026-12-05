package engine

// PROTOTYPE (explore/cast-pipeline): whether, how and for what a player can cast a card, as one pipeline (see model/castrules.go):
//
//  1. permissions ([Game.covers]): the permission the player casts it through allows it, from the zone it is in, for the cost they chose (601.3);
//  2. timing ([timing]): as a sorcery, or any time for an instant or a spell with flash, read off the spell (117.1a, 702.8a),
//     or as though it had flash, which a rule in force or the optional cost paid allows (601.3b-c);
//  3. prohibitions ([prohibited]): none applies (101.2, 601.3);
//  4. cost ([Game.totalCost]): 601.2f in its order, then what applies to the total cost;
//  5. payment ([payable]): what mana can pay it (609.4b).
//
// A [proposal] is the choices the player makes as they cast: the way, with the form the card is cast in (a half, its Adventure, prototyped:
// the spell is evaluated as that form only, 601.3e), the permission, the optional costs, X. The engine chooses none of them.
// [Game.propose] checks the choices once made (601.2e). [Game.canBegin] lists, for [Game.Actions], what the player may begin to cast (601.3):
// every way, permission and optional cost there is, as there are few, with the values of X it may be cast with.
// The rules say the mana values they cover as data ([model.Numbers]) and the rest as filters, which don't read X: the engine solves for X (601.3a).

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"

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

func prohibitedBy(rs []rule[model.CastProhibition]) error {
	e := &ProhibitedError{By: make([]Prohibition, len(rs))}
	for i, r := range rs {
		e.By[i] = Prohibition{Source: r.ref.source, Text: r.r.Text}
	}
	return e
}

// origin is who holds a rule about casting.
type origin int

const (
	originRules  origin = iota + 1 // the rules of the game: the hand (601.3), warp (702.185b), the command zone (903.8)
	originOwn                      // the card itself (113.6e-f)
	originStatic                   // a static ability of a permanent on the battlefield (611.3)
	originEffect                   // a continuous effect a resolving spell or ability created (611.2)
)

// Permission names a permission to cast spells in force (601.3), the one a player casts a spell through: they choose it, as it has consequences
// (Kess exiles the spell, Lurrus is used up for the turn). The zero Permission is "the only one that allows it".
type Permission struct {
	origin origin
	source ObjectID // the card or the permanent it is on, or what created it; 0 for the rules
	effect int      // the id of the continuous effect it is in
	index  int
}

// Source returns the object the permission comes from: the card itself, a permanent, the spell or ability that created it; 0 for the rules of the game.
func (p Permission) Source() ObjectID { return p.source }

// rule is a rule in force, with the view its filter reads: from its source, for its controller.
type rule[T any] struct {
	ref  Permission
	view *view
	r    T
}

// inForce are the rules about casting a card that are in force, of each kind, and the permanents that have their abilities ([Game.withAbilities]),
// whose static abilities also change what the spell costs (601.2f).
type inForce struct {
	perms   []rule[model.CastPermission]
	prohibs []rule[model.CastProhibition]
	flash   []rule[model.CastFilter] // "you may cast ... as though they had flash" (601.3b)
	abled   []ObjectID
}

// castCtx is what a call that casts a card, or lists how it may be cast, reads of the game once for the card and the player who would cast it,
// and every stage then reads rather than compute it again: the rules in force, and the card's characteristics in each form it would be cast in.
// The game doesn't change while a call uses it.
// It pays for itself, measured with go test ./engine -bench UnderDressDown -benchmem -run '^$' -count 3 (go1.27.3, 8 threads), the battlefield cached,
// per op: BenchmarkActionsUnderDressDown went from ~397 µs, 801,919 B and 1,404 allocs to ~222 µs, 426,636 B and 1,156 allocs;
// BenchmarkCastSpellUnderDressDown from ~88 µs, 196,034 B and 282 allocs to ~49 µs, 119,265 B and 178 allocs.
type castCtx struct {
	p      PlayerID
	id     ObjectID
	in     *inForce // nil until read
	spells []spellAs
}

// spellAs is the characteristics of a card in a form it would be cast in (601.3e).
type spellAs struct {
	as string
	c  characteristics
}

func newCastCtx(p PlayerID, id ObjectID) *castCtx { return &castCtx{p: p, id: id} }

// rules returns the rules in force about casting the card ([Game.rulesInForce]), read once.
func (g *Game) rules(cc *castCtx) *inForce {
	if cc.in == nil {
		in := g.rulesInForce(cc.id, cc.p)
		cc.in = &in
	}
	return cc.in
}

// spell returns the card's characteristics in the form as ([Game.characteristicsAs]), computed once.
func (g *Game) spell(cc *castCtx, as string) characteristics {
	if i := slices.IndexFunc(cc.spells, func(s spellAs) bool { return s.as == as }); i >= 0 {
		return cc.spells[i].c
	}
	c := g.characteristicsAs(cc.id, as)
	cc.spells = append(cc.spells, spellAs{as: as, c: c})
	return c
}

// rulesInForce returns the rules about casting the card that are in force: the rules of the game's, the card's own, those continuous effects hold,
// and the static abilities of permanents.
func (g *Game) rulesInForce(id ObjectID, p PlayerID) inForce {
	var in inForce
	add := func(ref Permission, v *view, rs model.CastRules) {
		for i, r := range rs.Permissions {
			ref.index = i
			in.perms = append(in.perms, rule[model.CastPermission]{ref, v, r})
		}
		for _, r := range rs.Prohibitions {
			in.prohibs = append(in.prohibs, rule[model.CastProhibition]{ref, v, r})
		}
		for _, r := range rs.AsThoughFlash {
			in.flash = append(in.flash, rule[model.CastFilter]{ref, v, r})
		}
	}
	add(Permission{origin: originRules}, g.view(0, p), g.gameRules())
	add(Permission{origin: originOwn, source: id}, g.view(id, p), g.cards[g.objects[id].card].def.Own) // its "you" is who would cast it (109.5)
	for _, e := range g.effects {
		if e.cast != nil {
			add(Permission{origin: originEffect, source: e.source, effect: e.id}, g.view(e.source, e.you), *e.cast)
		}
	}
	in.abled = g.withAbilities()
	for _, perm := range in.abled {
		add(Permission{origin: originStatic, source: perm}, g.view(perm, g.controller(perm)), g.cards[g.objects[perm].card].def.Statics.Cast)
	}
	return in
}

// gameRules are the permissions the rules of the game give: casting a card from one's hand (601.3), a warped card from exile on a later turn (702.185b),
// a card exiled as the Adventure one cast resolved, as itself (716.3d), and one's commander from the command zone, with the commander tax (903.8).
func (g *Game) gameRules() model.CastRules {
	warped := func(_ model.View, c model.Casting) bool {
		o := &g.objects[c.Spell.ID]
		return o.warped && o.enteredTurn < g.turn
	}
	commander := func(_ model.View, c model.Casting) bool {
		return g.isCommander(c.Spell.ID) && c.Spell.Owner == c.Player
	}
	adventured := func(_ model.View, c model.Casting) bool { // not as an Adventure again
		o := &g.objects[c.Spell.ID]
		return o.adventured && o.adventurer == c.Player && c.Spell.As == ""
	}
	return model.CastRules{Permissions: []model.CastPermission{
		{From: zoneHand, Spells: model.AnySpell},
		{From: zoneExile, Spells: warped},
		{From: zoneExile, Spells: adventured},
		{From: zoneCommand, Spells: commander, Tax: commanderTax},
	}}
}

// proposal is a spell a player proposes to cast, with the choices they make as they do (601.2a-b): the way, the permission, the optional costs paid
// (indices into the card's), and X, which is set once a proposal matches the choices; xs is, once [Game.canBegin] checked it, the values of X it may be cast with.
type proposal struct {
	id       ObjectID
	way      CastWay
	perm     rule[model.CastPermission]
	optional []int
	x        int
	xs       XValues
}

// proposals returns the spells the player could propose by casting the card from the zone it is in, before any is checked and with X still 0:
// each way each permission in force that is theirs gives, with each set of the optional costs.
func (g *Game) proposals(cc *castCtx) []proposal {
	p, id, in := cc.p, cc.id, g.rules(cc)
	o := &g.objects[id]
	forms := g.spellForms(cc)
	var props []proposal
	for _, perm := range in.perms {
		if perm.r.From != o.zone || perm.view.you != p {
			continue // "you may cast": a permission is for its "you", the would-be controller for the card's own (109.5)
		}
		if personal(o.zone) && g.owner(id) != p {
			continue // "your hand", "your graveyard", "your library": a card is in its owner's (400.3)
		}
		for _, as := range forms {
			for _, way := range g.waysThrough(id, as, perm.r, in) {
				for _, opt := range subsets(len(g.copiable(id, as).OptionalCosts)) {
					props = append(props, proposal{id: id, way: way, perm: perm, optional: opt})
				}
			}
		}
	}
	return props
}

// formsFrom returns the forms the card may be cast in from the zone it is in, "" for itself (601.3e): itself, unless it is a split card (709.3),
// then each form it has, fused from the hand only (702.102a).
func (g *Game) formsFrom(id ObjectID) []string {
	def := g.cards[g.objects[id].card].def
	var forms []string
	if !def.formsOnly {
		forms = append(forms, "")
	}
	for _, f := range def.forms {
		if !f.fromHand || g.objects[id].zone == zoneHand {
			forms = append(forms, f.name)
		}
	}
	return forms
}

// spellForms returns the forms the card may be cast in from the zone it is in, as [Game.formsFrom] does, but for those that are lands:
// only the form is evaluated (601.3e, 709.3a, 716.3a), and a land can't be cast (305.9).
func (g *Game) spellForms(cc *castCtx) []string {
	return slices.DeleteFunc(g.formsFrom(cc.id), func(as string) bool { return g.spell(cc, as).types.Has(CardTypeLand) })
}

// personal reports whether each player has a zone of that kind of their own (400.1): a permission from one names its "you"'s.
func personal(z model.Zone) bool { return z == zoneHand || z == zoneLibrary || z == zoneGraveyard }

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

// waysThrough returns the ways the permission lets the card be cast in the form as: the cost it gives, if it gives one; otherwise the form's own costs,
// or the one it names, if a permission in force gives it or the form has it (118.9, 601.2b). The form's are those of the spell it would be:
// an Adventure's, not its card's (716.3a).
func (g *Game) waysThrough(id ObjectID, as string, perm model.CastPermission, in *inForce) []CastWay {
	if perm.Instead.Name != "" {
		return []CastWay{{From: perm.From, Cost: perm.Instead.Name, As: as}}
	}
	alts := g.copiable(id, as).AlternativeCosts
	if perm.Using != "" {
		given := slices.ContainsFunc(in.perms, func(r rule[model.CastPermission]) bool { return r.r.Instead.Name == perm.Using })
		if !given && !slices.ContainsFunc(alts, func(a model.AlternativeCost) bool { return a.Name == perm.Using }) {
			return nil
		}
		return []CastWay{{From: perm.From, Cost: perm.Using, As: as}}
	}
	ways := []CastWay{{From: perm.From, As: as}}
	for _, alt := range alts {
		ways = append(ways, CastWay{From: perm.From, Cost: alt.Name, As: as})
	}
	return ways
}

// casting returns the proposal as the rules about casting see it: the card as it would be on the stack, with its X (601.3a-b).
// Its keywords are the card's where it is, as the layers make them: Teferi, Mage of Zhalfir's flash is the card's in the hand (613.1f, 702.8a).
func (g *Game) casting(cc *castCtx, pr proposal) model.Casting {
	p := cc.p
	spell := g.objectWith(pr.id, g.spell(cc, pr.way.As))
	spell.Zone, spell.X, spell.Controller, spell.As = zoneStack, pr.x, p, pr.way.As
	return model.Casting{Player: p, Spell: spell, From: pr.way.From, Cost: pr.way.Cost, Active: g.active, Step: g.step, SorceryTiming: g.canActAtSorcerySpeed(p)}
}

// covers reports whether the permission allows the casting (stage 1), but for its mana value: whose turn it is, its filter,
// and how many spells were cast through it this turn.
func (g *Game) covers(perm rule[model.CastPermission], c model.Casting) bool {
	if perm.r.OnYourTurn && c.Active != perm.view.you {
		return false
	}
	if !blindToX(c, func(c model.Casting) bool { return perm.r.Spells(perm.view, c) }) {
		return false
	}
	if perm.r.PerTurn == 0 {
		return true
	}
	used := 0
	for _, s := range g.castThisTurn {
		if s.via == perm.ref {
			used++
		}
	}
	return used < perm.r.PerTurn
}

// timing reports whether the player may cast the spell now (stage 2): at sorcery speed, or any time if it is an instant or has flash (117.1a, 702.8a),
// read off the spell as it would be on the stack, or if they may cast it as though it had flash (601.3b-c).
func timing(c model.Casting, asThoughFlash bool) bool {
	return c.SorceryTiming || c.Spell.Types.Has(CardTypeInstant) || c.Spell.Keywords.Has(model.KeywordFlash) || asThoughFlash
}

// asThoughFlash reports whether player p may cast the proposal as though it had flash: an optional cost they pay allows it (601.3c),
// or a rule in force whose "you" they are covers the casting (601.3b). The spell doesn't have flash for that.
func asThoughFlash(p PlayerID, pr proposal, def *CardDef, c model.Casting, flash []rule[model.CastFilter]) bool {
	for _, i := range pr.optional {
		if def.OptionalCosts[i].AsThoughFlash {
			return true
		}
	}
	return slices.ContainsFunc(flash, func(r rule[model.CastFilter]) bool { return r.view.you == p && r.r(r.view, c) })
}

// checkProposal returns why the player can't cast the proposal, through stages 1 to 3, as a [CastError], or nil.
// When beginning, X isn't chosen yet: xs is the values of X that the permission's mana values allow and no prohibition's forbids (601.3a),
// and the proposal may begin if there is one. Otherwise xs is the value chosen, if it is legal (601.2e).
func (g *Game) checkProposal(cc *castCtx, pr proposal, beginning bool) (XValues, error) {
	p, in := cc.p, g.rules(cc)
	c := g.casting(cc, pr)
	zero := g.xIsZero(cc, pr, c)
	def := g.copiable(pr.id, pr.way.As)
	switch {
	case !g.covers(pr.perm, c):
		return XValues{}, refused(CastStagePermission, ErrNoPermission)
	case !timing(c, asThoughFlash(p, pr, def, c, in.flash)):
		return XValues{}, refused(CastStageTiming, ErrCantCastNow)
	case pr.x > 0 && zero:
		return XValues{}, refused(CastStageCost, ErrIllegalX) // 107.3b
	}
	// The mana values each rule covers, then which values of X give one: a threshold is passed or not past it, and a parity alternates.
	bound := 0
	var permits *model.Numbers
	if f := pr.perm.r.ManaValue; f != nil {
		n := blindToX(c, func(c model.Casting) model.Numbers { return f(pr.perm.view, c) })
		permits, bound = &n, max(bound, n.Bound())
	}
	type forbidding struct {
		r  rule[model.CastProhibition]
		mv *model.Numbers // nil: every mana value
	}
	var forbids []forbidding
	for _, r := range in.prohibs {
		if !blindToX(c, func(c model.Casting) bool { return r.r.Spells(r.view, c) }) {
			continue
		}
		f := forbidding{r: r}
		if r.r.ManaValue != nil {
			n := blindToX(c, func(c model.Casting) model.Numbers { return r.r.ManaValue(r.view, c) })
			f.mv, bound = &n, max(bound, n.Bound())
		}
		forbids = append(forbids, f)
	}
	mv := func(x int) int { s := c.Spell; s.X = x; return s.ManaValue() }
	permitted := func(x int) bool { return permits == nil || permits.Has(mv(x)) }
	forbidsX := func(f forbidding, x int) bool { return f.mv == nil || f.mv.Has(mv(x)) }
	// prohibited returns the refusal that names the rules of fs.
	prohibited := func(fs []forbidding) error {
		rs := make([]rule[model.CastProhibition], len(fs))
		for i, f := range fs {
			rs[i] = f.r
		}
		return refused(CastStageProhibition, prohibitedBy(rs))
	}
	if !beginning || c.Spell.ManaCost.X == 0 || zero {
		x := pr.x
		if !permitted(x) {
			return XValues{}, refused(CastStagePermission, ErrNoPermission)
		}
		if fs := slices.DeleteFunc(slices.Clone(forbids), func(f forbidding) bool { return !forbidsX(f, x) }); len(fs) > 0 {
			return XValues{}, prohibited(fs) // every rule that forbids the value chosen (601.2e)
		}
		if c.Spell.ManaCost.X == 0 {
			return XValues{}, nil
		}
		return onlyX(x), nil
	}
	if solveX(permitted, bound).None() {
		return XValues{}, refused(CastStagePermission, ErrNoPermission)
	}
	// allowed returns the values of X the permission allows and none of fs forbids.
	allowed := func(fs []forbidding) XValues {
		return solveX(func(x int) bool {
			return permitted(x) && !slices.ContainsFunc(fs, func(f forbidding) bool { return forbidsX(f, x) })
		}, bound)
	}
	xs := allowed(forbids)
	if xs.None() {
		return xs, prohibited(leavingNoX(forbids, func(fs []forbidding) bool { return allowed(fs).None() }))
	}
	return xs, nil
}

// leavingNoX returns the rules a refusal to begin to cast a spell names, out of fs, which together leave no value of X (601.3a), as none says:
// each rule that alone leaves none, as with a value chosen (601.2e); if none does, fs without each rule the others left already cover,
// tried from the last.
func leavingNoX[F any](fs []F, leaveNone func([]F) bool) []F {
	var alone []F
	for _, f := range fs {
		if leaveNone([]F{f}) {
			alone = append(alone, f)
		}
	}
	if len(alone) > 0 {
		return alone
	}
	kept := slices.Clone(fs)
	for i := range slices.Backward(fs) {
		if without := slices.Delete(slices.Clone(kept), i, i+1); leaveNone(without) {
			kept = without
		}
	}
	return kept
}

// xIsZero reports whether the only legal value of X in the spell's mana cost is 0: they pay neither its mana cost nor an alternative cost with X (107.3b).
func (g *Game) xIsZero(cc *castCtx, pr proposal, c model.Casting) bool {
	return c.Spell.ManaCost.X > 0 && pr.way.Cost != "" && g.namedCost(cc, c.Spell, pr.way.Cost).Mana.X == 0
}

// testHookXRead, if set, is called when a rule's filter, or the mana values it names, read X: a card written wrong, which tests set it to catch.
var testHookXRead func(c model.Casting) //nolint:gochecknoglobals // a test seam: only the tests set it, once, before any game

// blindToX returns what f says of the casting, and, if [testHookXRead] is set and the spell has X, checks that f says the same of every value of X:
// of 0 and 1, for a parity, and of two past any threshold a card prints or counts to, 1<<30 and the next (an XX spell's mana value is then
// still an int).
func blindToX[T any](c model.Casting, f func(model.Casting) T) T {
	got := f(c)
	if testHookXRead == nil || c.Spell.ManaCost.X == 0 {
		return got
	}
	for _, x := range []int{0, 1, 1 << 30, 1<<30 + 1} {
		other := c
		other.Spell.X = x
		if !reflect.DeepEqual(f(other), got) {
			testHookXRead(c)
		}
	}
	return got
}

// canBegin returns what the player may begin to cast the card as (601.3): every proposal that passes stages 1 to 3 for some value of X, with those values;
// err is why, from the stage furthest along, if none does.
func (g *Game) canBegin(cc *castCtx) (props []proposal, err error) {
	if len(g.spellForms(cc)) == 0 {
		return nil, refused(CastStageProhibition, ErrCantCastLand) // 305.9: it is a land in every form it could be cast in
	}
	err = refused(CastStagePermission, ErrNoPermission)
	var furthest CastStage
	for _, pr := range g.proposals(cc) {
		xs, e := g.checkProposal(cc, pr, true)
		if e == nil {
			pr.xs = xs
			props = append(props, pr)
		} else if stage := stageOf(e); stage > furthest {
			furthest, err = stage, e
		}
	}
	if len(props) > 0 {
		err = nil
	}
	return props, err
}

// propose returns the spell the player proposes with the choices they made, once checked (601.2e), or why it can't be cast.
// Without a permission named, it is the only one that allows the way they cast it. The proposals are matched on the way, the optional costs
// and the permission; the value of X chosen is then the matched one's.
func (g *Game) propose(cc *castCtx, choices CastChoices) (proposal, error) {
	if choices.X < 0 {
		return proposal{}, refused(CastStageCost, ErrIllegalX) // 107.1b, 107.3a
	}
	if g.spell(cc, choices.As).types.Has(CardTypeLand) {
		return proposal{}, refused(CastStageProhibition, ErrCantCastLand) // 305.9, of the form chosen (601.3e)
	}
	way := CastWay{From: g.objects[cc.id].zone, Cost: choices.Cost, As: choices.As}
	var legal []proposal
	err, matched := refused(CastStagePermission, ErrNoPermission), false
	var furthest CastStage
	props := g.proposals(cc)
	for _, pr := range props {
		if pr.way != way || !slices.Equal(pr.optional, choices.Optional) || (choices.Via != Permission{} && pr.perm.ref != choices.Via) {
			continue
		}
		matched = true
		pr.x = choices.X
		_, e := g.checkProposal(cc, pr, false)
		if e == nil {
			legal = append(legal, pr)
		} else if stage := stageOf(e); stage > furthest {
			furthest, err = stage, e
		}
	}
	switch {
	case len(legal) == 1:
		return legal[0], nil
	case len(legal) > 1:
		return proposal{}, refused(CastStagePermission, ErrWhichPermission)
	case !matched && len(props) > 0:
		return proposal{}, refused(CastStagePermission, ErrNoSuchWay) // a permission allows the card from here, but not that way
	}
	return proposal{}, err
}

// totalCost returns the total cost of the proposal (stage 4, 601.2f), in this order: the mana cost, or the alternative cost (the one the permission gives,
// or the card's own), which the card's Cast changes (118.9d); plus the additional costs: the card's, the optional ones paid, the commander tax;
// plus and minus what the static abilities of permanents add and take (Thalia); floored at {0}; then what applies to the total cost (Trinisphere).
// It is the total cost of the spell, as it would be on the stack in the form chosen (601.3e): each step reads that spell, not the card where it sits.
func (g *Game) totalCost(cc *castCtx, pr proposal) Cost {
	id := pr.id
	c := g.casting(cc, pr)
	def := g.copiable(id, pr.way.As)
	v := g.view(id, cc.p)
	base := model.Cost{Mana: c.Spell.ManaCost}
	if pr.way.Cost != "" {
		base = g.namedCost(cc, c.Spell, pr.way.Cost) // 118.9
	}
	if def.Cast != nil {
		base = def.Cast(v, base) // 118.9d
	}
	base.Mana = base.Mana.Plus(def.AdditionalCost.Mana)
	for _, i := range pr.optional {
		base.Mana = base.Mana.Plus(def.OptionalCosts[i].Extra)
	}
	if tax := pr.perm.r.Tax; tax > 0 {
		base.Mana.Generic += tax * g.cards[g.objects[id].card].commandZoneCasts // 903.8
	}
	abled := g.rules(cc).abled
	base = g.costEffects(abled, c, base)
	base = base.Total() // 601.2f: never below {0}
	base = g.totalCostEffects(abled, c, base)
	total := def.AdditionalCost // with its X life, if it has one, which the cost's life adds to
	total.Mana = base.Mana
	if base.Life > 0 {
		total.Life = Fixed(total.Life.n + base.Life)
	}
	return total
}

// namedCost returns the alternative cost of that name the spell may be cast for (118.9): one a permission in force gives, as the card's own warp does,
// or one of the alternative costs of the form it is cast in (716.3a).
func (g *Game) namedCost(cc *castCtx, spell model.Object, name string) model.Cost {
	for _, perm := range g.rules(cc).perms {
		if perm.r.Instead.Name == name {
			return perm.r.Instead.Of(spell)
		}
	}
	alts := g.copiable(spell.ID, spell.As).AlternativeCosts
	i := slices.IndexFunc(alts, func(a model.AlternativeCost) bool { return a.Name == name })
	return alts[i].Of(spell)
}

// costEffects adds what the static abilities of the permanents that have them add to the cost of the spell being cast (611.3, 601.2f):
// Thalia's {1} more. Each reads the casting, as the other rules about casting do.
func (g *Game) costEffects(abled []ObjectID, c model.Casting, cost model.Cost) model.Cost {
	for _, id := range abled {
		v := g.view(id, g.controller(id))
		for _, e := range g.cards[g.objects[id].card].def.Statics.Costs {
			if blindToX(c, func(cast model.Casting) bool { return e.Spells(v, cast) }) {
				cost = cost.More(model.Generic(e.Generic))
			}
		}
	}
	return cost
}

// totalCostEffects applies to the total cost of the spell being cast what applies to it once it is determined (601.2f):
// Trinisphere raises it to a mana value of three with generic mana.
func (g *Game) totalCostEffects(abled []ObjectID, c model.Casting, cost model.Cost) model.Cost {
	for _, id := range abled {
		v := g.view(id, g.controller(id))
		for _, e := range g.cards[g.objects[id].card].def.Statics.TotalCosts {
			if blindToX(c, func(cast model.Casting) bool { return e.Spells(v, cast) }) {
				cost.Mana.Generic += max(e.Minimum-cost.Mana.ManaValue(), 0)
			}
		}
	}
	return cost
}

// payable returns the cost as the player's mana pays it (stage 5): if mana of any type can be spent to cast the spell, every symbol is paid as generic mana is,
// though the cost doesn't change (609.4b).
func payable(c Cost, pr proposal) Cost {
	if pr.perm.r.AnyMana {
		c.Mana = ManaCost{Generic: c.Mana.ManaValue(), X: c.Mana.X}
	}
	return c
}

// castRecord is a spell cast this turn (601.2i): who cast it, what it was as it became cast, and the permission it was cast through.
// The counts read it: Lurrus's once each turn, Rule of Law, and what Ethersworn Canonist or Muldrotha would ask.
type castRecord struct {
	player PlayerID
	spell  model.Object
	via    Permission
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

// Allow creates a continuous effect that holds the rules about casting, which lasts as long as until says (611.2a).
func (r *resolution) Allow(rules model.CastRules, until model.Until) {
	if !r.g.checkCasting(r.source, &rules) {
		return
	}
	d := map[model.Until]duration{
		model.UntilEndOfTurn: durationEndOfTurn, model.UntilEndOfYourNextTurn: durationEndOfYourNextTurn, model.UntilObjectsChange: durationObjects,
	}[until]
	r.g.addEffect(continuousEffect{source: r.source, you: r.you, cast: &rules, duration: d})
}
