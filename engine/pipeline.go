package engine

// Whether, how and for what a player can cast a card, as one pipeline (see model/castrules.go):
//
//  1. permissions ([castRules.permits]): the permission the player casts it through allows it, from the zone it is in, for the cost they chose,
//     with its mana value (601.3);
//  2. timing ([timing]): as a sorcery, or any time for an instant or a spell with flash, read off the spell (117.1a, 702.8a),
//     or as though it had flash, which a rule in force or the optional cost paid allows (601.3b-c);
//     TODO(#443): a rule in force is read before the modes, targets and X are chosen, where 601.3b considers the choices to come;
//  3. prohibitions ([forbiddingRules]): none applies (101.2, 601.3), for the values of X the permission allows too ([spellX], 601.3a);
//  4. cost ([spellCasting.costToCast]): 601.2f in its order, then what applies to the total cost;
//  5. payment ([spellCasting.payable]): what mana can pay it (609.4b).
//
// The sequence is the same when an effect has a player cast a spell as another resolves (608.2g, [castMode]): the player needs no priority, stage 2 doesn't apply,
// and the turn gives no player priority after it ([turn.Turn.GivePriority]); the permission is the one the instruction gives, and stages 3 to 5 apply as they do.
//
// A [Proposal] is the choices the player makes as they cast: the way, with the form the card is cast in (a half, its Adventure, prototyped:
// the spell is evaluated as that form only, 601.3e), the permission, the optional costs, X. The engine chooses none of them.
// [spellCasting.propose] checks the choices once made (601.2e). [spellCasting.canBegin] lists, for [Game.Actions], what the player may begin to cast (601.3):
// every way, permission and optional cost there is, as there are few, with the values of X it may be cast with.
// The rules say the mana values they cover as data ([model.Numbers]) and the rest as filters, which don't read X: the engine solves for X (601.3a).

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/pricing"
	"mtg-engine/engine/internal/rules"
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
// An activated ability is refused with one too when its cost can't be paid, at the stages of a spell's cost and payment (602.2b).
type CastError struct {
	Stage CastStage
	Err   error
}

func (e *CastError) Error() string { return e.Stage.String() + ": " + e.Err.Error() }

// Unwrap returns the reason.
func (e *CastError) Unwrap() error { return e.Err }

// refused returns err as a [CastError] at that stage.
func refused(stage CastStage, err error) error { return &CastError{Stage: stage, Err: err} }

// refusedCost returns err, why a player can't pay the total cost of what they cast or activate ([paying.CheckAffordable], [paying.ReadyProposal]), as a [CastError] at the stage it is refused at:
// the cost for a value of X it doesn't have (107.3), the payment for the rest (601.2g-h, 602.2b).
func refusedCost(err error) error {
	if errors.Is(err, ErrIllegalX) {
		return refused(CastStageCost, err)
	}
	return refused(CastStagePayment, err)
}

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
	Source model.ObjectID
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
		e.By[i] = Prohibition{Source: f.r.Ref.Source, Text: f.r.Mod.Text}
	}
	return e
}

// Permission names a permission to cast spells in force (601.3), the one a player casts a spell through: they choose it, as it has consequences
// (Kess exiles the spell, Lurrus is used up for the turn). The zero Permission is "the only one that allows it".
type Permission struct{ ref rules.Ref }

// Source returns the object the permission comes from: the card itself, a permanent, the spell or ability that created it; 0 for the rules of the game.
func (p Permission) Source() model.ObjectID { return p.ref.Source }

// castingRules are the rules about casting that are in force, of each kind: those that permit or prohibit casting (601.3), those that change what a spell costs (601.2f),
// and those about how its caster may spend mana to pay it (609.4b).
// [castRules.castingRulesIn] returns the rules of some effects, whichever card they cover: the one collection a call makes for every card it asks about.
// [castRules.castingRulesFor] returns those of one card: the game's, its own, and those of the first that cover it.
type castingRules struct {
	permissions  []rules.Rule[model.CastPermission]
	prohibitions []rules.Rule[model.CastProhibition]
	flash        []rules.Rule[model.AsThoughFlash]  // "you may cast ... as though they had flash" (601.3b)
	lands        []rules.Rule[model.LandPermission] // "you may play lands from ..." (116.2a), read by [castRules.landFaces]
	costs        []rules.Rule[model.SpellCostEffect]
	totals       []rules.Rule[model.TotalCostEffect]
	// spends is the rules about how players spend mana (609.4b), which are about players and cover every card: [spellCasting.payable] reads them for the one who casts.
	// It holds the rules rather than how the player may spend mana, as the collection ([castRules.castingRulesIn]) is for no player.
	spends []rules.Rule[model.SpendMana]
	// game is the view the game's own rules are read through, in the rules of one card ([castRules.castingRulesFor]). It is held here so that they cost no allocation of their own.
	game view
}

// castCtx is what a call that casts a card, or lists how it may be cast, reads of the game once for the card and the player who would cast it,
// and every stage then reads rather than compute it again: the rules in force, and the card's characteristics in each form it would be cast in.
// The game doesn't change while a call uses it.
// It pays for itself, measured with go test ./engine -bench UnderDressDown -benchmem -run '^$' -count 3 (go1.27.3, 8 threads), the battlefield cached,
// per op: BenchmarkActionsUnderDressDown went from ~397 µs, 801,919 B and 1,404 allocs to ~222 µs, 426,636 B and 1,156 allocs;
// BenchmarkCastSpellUnderDressDown from ~88 µs, 196,034 B and 282 allocs to ~49 µs, 119,265 B and 178 allocs.
// Reading the forms the card may be cast in once too took BenchmarkActionsMidGame (-benchtime 8x -cpu 1) from 645 to 615 allocs/op.
type castCtx struct {
	p  model.PlayerID
	id model.ObjectID
	in *castingRules // for the card; nil until read
	// shared is the rules of the effects in force, whichever card they cover: [Game.Actions] collects them once for every card it asks about; nil until read, for a call that asks about one.
	shared *castingRules
	spells []spellAs
	// forms are the forms the card may be cast in ([castRules.spellForms]), once formsRead reports they were read.
	forms     []model.Form
	formsRead bool
	// modes and targets are those the player chose (601.2b-c), which the legality check and the total cost read (601.2e-f);
	// nil before, as for [Game.Actions], which lists what the player may begin to cast (601.3).
	modes   []int
	targets []model.Target
	mode    castMode
}

// castMode is where in the game a player casts: the one 601.2 sequence is the same in both, but for the two things only having priority gives (117.1).
// Its zero value is with priority.
type castMode struct {
	// duringResolution reports whether an effect has the player cast the spell as a spell or ability resolves (608.2g): they need no priority,
	// and no timing restriction applies (117.1a). It is the turn that gives no player priority after it ([turn.Turn.GivePriority]).
	// Every rule that prohibits it and every cost still applies.
	duringResolution bool
	// granted is the permission the instruction gives for the one cast, which the spell is cast through and no other (608.2g): nil with priority.
	granted *rules.Rule[model.CastPermission]
}

// spellAs is the characteristics of a card in a state it would be cast in (601.3d-e, 702.103d).
type spellAs struct {
	st layers.ObjectState
	c  layers.Characteristics
}

func newCastCtx(p model.PlayerID, id model.ObjectID) *castCtx { return &castCtx{p: p, id: id} }

// newCastCtxIn is [newCastCtx] for a spell cast in the mode.
func newCastCtxIn(p model.PlayerID, id model.ObjectID, mode castMode) *castCtx {
	return &castCtx{p: p, id: id, mode: mode}
}

// addHeldRules appends to the rules about casting the rules the game or a card holds itself, which cover whatever card they are asked about: each field by itself, with the place of each in it.
func addHeldRules(in *castingRules, v model.View, ref rules.Ref, rs *model.CastRules) {
	first := len(in.permissions)
	in.permissions = appendCastRules(in.permissions, v, ref, rs.Permissions)
	for i := first; i < len(in.permissions); i++ {
		if r := &in.permissions[i]; r.Mod.Transformed && ref.Origin == rules.OriginOwn {
			r.Ref.Form = model.FormBackFace // the front face's ability to cast it transformed is the back face's to cast it through (712.8d)
		}
	}
	in.prohibitions = appendCastRules(in.prohibitions, v, ref, rs.Prohibitions)
	in.flash = appendCastRules(in.flash, v, ref, rs.AsThoughFlash)
	in.lands = appendCastRules(in.lands, v, ref, rs.PlayLands)
}

// holdsRules reports whether [addHeldRules] has a rule of rs to append: it reads each field that one walks.
func holdsRules(rs *model.CastRules) bool {
	return len(rs.Permissions)+len(rs.Prohibitions)+len(rs.AsThoughFlash)+len(rs.PlayLands) > 0
}

// appendCastRules appends the rules, each of the holder with the view its filters read, named by its place among the rules of its kind the holder has.
func appendCastRules[T any](dst []rules.Rule[T], v model.View, ref rules.Ref, rs []T) []rules.Rule[T] {
	for i, m := range rs {
		r := ref
		r.Index = i
		dst = append(dst, rules.Rule[T]{Ref: r, View: v, Mod: m})
	}
	return dst
}

// appendCovering appends to dst the rules whose scope covers the object, as the view of each rule's source reads it (611.2c).
// The rules are copied, as a card's own and the game's are, so that a pointer into the result stays valid for the call.
func appendCovering[T any](dst, shared []rules.Rule[T], obj *rules.LazyObject) []rules.Rule[T] {
	for i := range shared {
		if r := &shared[i]; obj.CoveredBy(r.View, r.Scope) {
			dst = append(dst, *r)
		}
	}
	return dst
}

// castRules returns the rules in force as the rules about casting they are, without whom they hold for.
func (in *castingRules) castRules() model.CastRules {
	return model.CastRules{Permissions: ruleValues(in.permissions), Prohibitions: ruleValues(in.prohibitions), AsThoughFlash: ruleValues(in.flash), PlayLands: ruleValues(in.lands)}
}

// ruleValues returns what the rules are.
func ruleValues[T any](rs []rules.Rule[T]) []T {
	values := make([]T, len(rs))
	for i := range rs {
		values[i] = rs[i].Mod
	}
	return values
}

// gameRules are the permissions the rules of the game give at all times: casting a card from one's hand (601.3), one's commander from the command zone,
// with the commander tax (903.8). Those that follow a card's resolution, a warped card's (702.185a) or an Adventure's (716.3d), are effects that resolution creates.
// They are the same in every game, and only read: each card's rules in force start from them ([castRules.castingRulesFor]).
var gameRules = model.CastRules{ //nolint:gochecknoglobals // read-only, the rules of the game
	PlayLands: []model.LandPermission{{From: model.ZoneHand, Lands: model.AnyCard}},
	Permissions: []model.CastPermission{
		{From: model.ZoneHand, Spells: model.AnySpell},
		{From: model.ZoneCommand, Spells: func(_ model.View, c model.Casting) bool { return c.Spell.Commander && c.Spell.Owner == c.Player }, Tax: commanderTax},
	},
}

// candidate is a spell a player could propose to cast, with the choices they make as they do (601.2a-b): the [Proposal], with the rule of its permission
// and the alternative cost its way names, and X, which is set once a candidate matches the choices; xs is, once [spellCasting.canBegin] checked it, the values of X it may be cast with.
type candidate struct {
	Proposal

	id         model.ObjectID
	permission *rules.Rule[model.CastPermission] // Via is its ref; a pointer into the card's rules in force ([castRules.castingRulesFor]), valid for the call that read them
	alt        model.AlternativeCost             // the one Way.AlternativeCost names, resolved as the candidate is built (118.9); zero for the mana cost
	x          int
	xs         pricing.XValues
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

// permissionLimit returns the mana values the permission allows, as Lurrus's "mana value 2 or less", or nil for every one.
func permissionLimit(permission *rules.Rule[model.CastPermission], c model.Casting) *model.Numbers {
	if permission.Mod.ManaValue == nil {
		return nil
	}
	n := permission.Mod.ManaValue(permission.View, c)
	return &n
}

// timing reports whether the player may cast the spell now (stage 2): at sorcery speed, or any time if it is an instant or has flash (117.1a, 702.8a),
// read off the spell as it would be on the stack, or if they may cast it as though it had flash (601.3b-c).
func timing(c model.Casting, asThoughFlash bool) bool {
	return c.SorceryTiming || c.Spell.Types.Has(model.CardTypeInstant) || c.Spell.Keywords.Has(model.KeywordFlash) || asThoughFlash
}

// asThoughFlash reports whether player p may cast the candidate as though it had flash: an optional cost they pay allows it (601.3c),
// or a rule in force whose "you" they are covers the casting (601.3b). The spell doesn't have flash for that.
func asThoughFlash(p model.PlayerID, cand candidate, def *cardtext.Face, c model.Casting, flash []rules.Rule[model.AsThoughFlash]) bool {
	for _, i := range cand.Optional {
		if def.OptionalCosts[i].AsThoughFlash {
			return true
		}
	}
	for i := range flash {
		if r := &flash[i]; !r.Ref.OfOtherFace(c.Spell.Form) && r.View.You() == p && r.Mod.Spells(r.View, c) {
			return true
		}
	}
	return false
}

// forbidding is a prohibition in force whose filter covers the spell (stage 3), with the mana values it forbids: nil for every one.
type forbidding struct {
	r  *rules.Rule[model.CastProhibition]
	mv *model.Numbers
}

// forbiddingRules returns the prohibitions in force whose filter covers the casting, whatever its mana value.
func forbiddingRules(prohibitions []rules.Rule[model.CastProhibition], c model.Casting) []forbidding {
	var fs []forbidding
	for i := range prohibitions {
		r := &prohibitions[i]
		if r.Ref.OfOtherFace(c.Spell.Form) || !r.Mod.Spells(r.View, c) {
			continue
		}
		f := forbidding{r: r}
		if r.Mod.ManaValue != nil {
			n := r.Mod.ManaValue(r.View, c)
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

// candidateCheck is a candidate past stages 1 and 2: its X as the rules see it, the mana values its permission allows, and the prohibitions that would forbid it.
type candidateCheck struct {
	s       spellX
	limit   *model.Numbers
	forbids []forbidding
	withX   bool // its cost has X
}

// chosen returns what [spellCasting.checkChosen] does of the check: the error, or every rule that forbids the value of X chosen (601.2e), or that value.
func (k candidateCheck) chosen(err error) (pricing.XValues, error) {
	if err != nil {
		return pricing.XValues{}, err
	}
	mv := k.s.manaValue(k.s.x)
	if fs := slices.DeleteFunc(slices.Clone(k.forbids), func(f forbidding) bool { return !covers(f.mv, mv) }); len(fs) > 0 {
		return pricing.XValues{}, prohibited(fs)
	}
	if !k.withX {
		return pricing.XValues{}, nil
	}
	return pricing.OnlyX(k.s.x), nil
}

// chosenX returns the spell's X as the rules see it once the value is chosen (601.2b): the value chosen, or 0 when it is the only legal one (107.3b).
func chosenX(cand candidate, c model.Casting) spellX {
	s := spellX{manaValue: manaValueWithX(c.Spell), x: cand.x}
	if xIsZero(cand, c) {
		s.x = 0 // 107.3b
	}
	return s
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

// orNoPermission returns the refusal of the stage furthest along, err, or, if no stage refused the spell, that no permission allows it (601.3):
// built only once the spell is refused, as [Game.Actions] asks about every card and drops why one can't be cast.
func orNoPermission(err error) error {
	if err != nil {
		return err
	}
	return refused(CastStagePermission, ErrNoPermission)
}

// totalCostEffects applies to the total cost of the spell being cast what applies to it once it is determined (601.2f):
// Trinisphere raises it to a mana value of three with generic mana.
func totalCostEffects(in *castingRules, c model.Casting, cost model.Cost) model.Cost {
	for i := range in.totals {
		if r := &in.totals[i]; r.Mod.Spells(r.View, c) {
			cost.Mana.Generic += max(r.Mod.Minimum-cost.Mana.ManaValue(), 0)
		}
	}
	return cost
}

// turnSpells lists the spells cast this turn, in the order they became cast (601.2i).
type turnSpells []spellCast

// reset forgets the spells cast, as a turn begins.
func (s *turnSpells) reset() { *s = (*s)[:0] }

// spellCast is a spell cast this turn (601.2i): who cast it, what it was as it became cast, and the permission it was cast through.
// The counts read it: Lurrus's once each turn, Rule of Law, and what Ethersworn Canonist or Muldrotha would ask.
type spellCast struct {
	player model.PlayerID
	spell  model.Object
	via    rules.Ref
}
