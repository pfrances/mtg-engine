package casting

import (
	"errors"
	"slices"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/pricing"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/engine/spellcast"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

var (
	// ErrNoPermission is returned when no rule allows the player to cast the card from the zone it is in, as they cast it (601.3):
	// none covers it, or none allows its mana value.
	ErrNoPermission = errors.New("no rule allows casting this card from where it is")
	// ErrWhichPermission is returned when a player doesn't say which permission they cast a card through, and several allow the way they cast it.
	ErrWhichPermission = errors.New("several permissions allow casting it that way: say which")
	// ErrNoSuchWay is returned when a player casts a card in a way it can't be cast now: from the zone it is in, for the cost they name (601.2a-b).
	ErrNoSuchWay = errors.New("the card can't be cast that way")
	// ErrCantCastNow is returned when a player casts a noninstant spell outside a main phase of their turn or while the stack isn't empty (117.1a).
	ErrCantCastNow = errors.New("can't cast this spell now")
	// ErrCantCastLand is returned when a player tries to cast a land card, which is played instead (305.1, 305.9).
	ErrCantCastLand = errors.New("a land can't be cast")
	// ErrNotAnOpponent is returned when a player casting a spell with gift chooses for it one who isn't an opponent of theirs in the game (702.174a).
	ErrNotAnOpponent = errors.New("not an opponent of the player's")
)

// refused returns err as a [spellcast.Error] at that stage.
func refused(stage spellcast.Stage, err error) error { return &spellcast.Error{Stage: stage, Err: err} }

// stageOf returns the stage err says casting failed at, or 0 if it says none.
func stageOf(err error) spellcast.Stage {
	if e, ok := errors.AsType[*spellcast.Error](err); ok {
		return e.Stage
	}
	return 0
}

func prohibitedBy(fs []forbidding) error {
	e := &spellcast.ProhibitedError{By: make([]spellcast.Prohibition, len(fs))}
	for i, f := range fs {
		e.By[i] = spellcast.Prohibition{Source: f.r.Ref.Source, Text: f.r.Mod.Text}
	}
	return e
}

// castingRules are the rules about casting that are in force, of each kind: those that permit or prohibit casting (601.3), those that change what a spell costs (601.2f),
// and those about how its caster may spend mana to pay it (609.4b).
// [Casting.castingRulesIn] returns the rules of some effects, whichever card they cover: the one collection a call makes for every card it asks about.
// [Casting.castingRulesFor] returns those of one card: the game's, its own, and those of the first that cover it.
type castingRules struct {
	permissions  []rules.Rule[model.CastPermission]
	prohibitions []rules.Rule[model.CastProhibition]
	flash        []rules.Rule[model.AsThoughFlash]  // "you may cast ... as though they had flash" (601.3b)
	lands        []rules.Rule[model.LandPermission] // "you may play lands from ..." (116.2a), read by [Casting.landFaces]
	costs        []rules.Rule[model.SpellCostEffect]
	totals       []rules.Rule[model.TotalCostEffect]
	// spends is the rules about how players spend mana (609.4b), which are about players and cover every card: [Casting.payable] reads them for the one who casts.
	// It holds the rules rather than how the player may spend mana, as the collection ([Casting.castingRulesIn]) is for no player.
	spends []rules.Rule[model.SpendMana]
}

// castCtx is what a call that casts a card, or lists how it may be cast, reads of the game once for the card and the player who would cast it,
// and every stage then reads rather than compute it again: the rules in force, and the card's characteristics in each form it would be cast in.
// The game doesn't change while a call uses it.
// It pays for itself, measured with go test ./engine -bench UnderDressDown -benchmem -run '^$' -count 3 (go1.27.3, 8 threads), the battlefield cached,
// per op: BenchmarkActionsUnderDressDown went from ~397 µs, 801,919 B and 1,404 allocs to ~222 µs, 426,636 B and 1,156 allocs;
// BenchmarkCastSpellUnderDressDown from ~88 µs, 196,034 B and 282 allocs to ~49 µs, 119,265 B and 178 allocs.
// Reading the forms the card may be cast in once too took BenchmarkActionsMidGame (-benchtime 8x -cpu 1) from 645 to 615 allocs/op.
type castCtx struct {
	spell model.Object // the card as it would be on the stack, as its total cost was last determined, which restrictions on spending mana read (601.2f, 106.6)
	p     model.PlayerID
	id    model.ObjectID
	in    *castingRules // for the card; nil until read
	// shared is the rules of the effects in force, whichever card they cover: [Casting.List] collects them once for every card it lists; nil until read, for a call that asks about one.
	shared *castingRules
	// game is the view p reads the game's own rules through, which is the same for every card: [Casting.List] takes it once for every card it lists; nil until read, for a call that asks about one.
	game   model.View
	spells []spellAs
	// forms are the forms the card may be cast in ([Casting.spellForms]), once formsRead reports they were read.
	forms     []model.Form
	formsRead bool
	// modes and targets are those the player chose (601.2b-c), which the legality check and the total cost read (601.2e-f);
	// nil before, as for [Casting.Spells], which lists what the player may begin to cast (601.3).
	modes   []int
	targets []model.Target
	// times is how many times they pay each optional cost paid any number of times ([Casting.repeatedCosts], 601.2b), which every total cost counts (601.2f);
	// nil before they announce it.
	times []int
	// giftTo is the opponent they promise the gift of the spell to (702.174a), which what is recorded of the cast keeps.
	giftTo model.PlayerID
	// granted is the permission an instruction gives for the one cast, which the spell is cast through and no other (608.2g): nil with priority.
	granted *rules.Rule[model.CastPermission]
}

// spellAs is the characteristics of a card in a state it would be cast in (601.3d-e, 702.103d).
type spellAs struct {
	st layers.ObjectState
	c  layers.Characteristics
}

// duringResolution reports whether an effect has the player cast the spell as a spell or ability resolves (608.2g). The one 601.2 sequence is the same
// as with priority but for the two things only having priority gives (117.1): the player needs none and no timing restriction applies (117.1a),
// and no player receives priority after it (priority.Give). Every rule that prohibits it and every cost still applies.
func (cc *castCtx) duringResolution() bool { return cc.granted != nil }

func newCastCtx(p model.PlayerID, id model.ObjectID) *castCtx { return &castCtx{p: p, id: id} }

// newCastCtxIn is [newCastCtx] for a spell cast through the permission granted as another resolves (608.2g), or with priority if it is nil.
func newCastCtxIn(p model.PlayerID, id model.ObjectID, granted *rules.Rule[model.CastPermission]) *castCtx {
	return &castCtx{p: p, id: id, granted: granted}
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

// commanderTax is the additional generic mana a commander costs for each previous time its owner cast it from the command zone (903.8).
const commanderTax = 2

// gameRules are the permissions the rules of the game give at all times: casting a card from one's hand (601.3), one's commander from the command zone,
// with the commander tax (903.8). Those that follow a card's resolution, a warped card's (702.185a) or an Adventure's (716.3d), are effects that resolution creates.
// They are the same in every game, and only read: each card's rules in force start from them ([Casting.castingRulesFor]).
var gameRules = model.CastRules{ //nolint:gochecknoglobals // read-only, the rules of the game
	PlayLands: []model.LandPermission{{From: model.ZoneHand, Lands: model.AnyCard}},
	Permissions: []model.CastPermission{
		{From: model.ZoneHand, Spells: model.AnySpell},
		{From: model.ZoneCommand, Spells: func(_ model.View, c model.Casting) bool { return c.Spell.Commander && c.Spell.Owner == c.Player }, Tax: commanderTax},
	},
}

// candidate is a spell a player could propose to cast, with the choices they make as they do (601.2a-b): the [spellcast.Proposal], with the rule of its permission
// and the alternative cost its way names, and X, which is set once a candidate matches the choices; xs is, once [Casting.canBegin] checked it, the values of X it may be cast with.
type candidate struct {
	spellcast.Proposal

	id         model.ObjectID
	permission *rules.Rule[model.CastPermission] // Via is its ref; a pointer into the card's rules in force ([Casting.castingRulesFor]), valid for the call that read them
	alt        model.AlternativeCost             // the one Way.AlternativeCost names, resolved as the candidate is built (118.9); zero for the mana cost
	x          int
	xs         pricing.XValues
	// costs is what [Casting.readCosts] read, once, for every stage to read.
	costs candidateCosts
}

// matches reports whether the candidate is one the proposal names, cast the way given: its additional cost, its optional costs paid once and, if the proposal
// names one, its permission.
func (cand *candidate) matches(way spellcast.Way, proposal spellcast.Proposal) bool {
	return cand.Way == way && cand.AdditionalChoice == proposal.AdditionalChoice && slices.Equal(cand.Optional, proposal.Optional) &&
		(proposal.Via == spellcast.Permission{} || cand.Via == proposal.Via)
}

// candidateCosts is the cost of a candidate: its mana cost or alternative cost (118.9), as the card or the permission has it, paid with its additional cost and the permission's (118.8, 118.9d),
// but for their mana, as the card's Cast changes its own cost alone ([Casting.ownCost]); or, as unpayable, why the engine can't have a spell pay the two
// together ([model.Cost.Plus]). ownHasX reports whether the mana cost or alternative cost has X (107.3b).
type candidateCosts struct {
	read      bool
	paid      model.Cost
	ownHasX   bool
	unpayable error
}

// subsets returns the sets of the indices, the empty one first.
func subsets(indices []int) [][]int {
	sets := [][]int{nil}
	for _, i := range indices {
		for _, s := range sets {
			sets = append(sets, append(slices.Clone(s), i))
		}
	}
	return sets
}

// costedWay is a way to cast a card, with the alternative cost it names: zero for the mana cost (118.9).
type costedWay struct {
	spellcast.Way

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
		if coversAsThoughFlash(p, c, &flash[i]) {
			return true
		}
	}
	return false
}

// coversAsThoughFlash reports whether the rule in force lets p cast the spell as though it had flash (601.3b).
func coversAsThoughFlash(p model.PlayerID, c model.Casting, r *rules.Rule[model.AsThoughFlash]) bool {
	return !r.Ref.OfOtherFace(c.Spell.Form) && r.View.You() == p && r.Mod.Spells(r.View, c)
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
	return refused(spellcast.StageProhibition, prohibitedBy(fs))
}

// candidateCheck is a candidate past stages 1 and 2: its X as the rules see it, the mana values its permission allows, and the prohibitions that would forbid it.
type candidateCheck struct {
	s       spellX
	limit   *model.Numbers
	forbids []forbidding
	withX   bool // its cost has X
}

// chosen returns what [Casting.checkChosen] does of the check: the error, or every rule that forbids the value of X chosen (601.2e), or that value.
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
func chosenX(cand candidate, c model.AnnouncedCasting) spellX {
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
func xIsZero(cand candidate, c model.AnnouncedCasting) bool {
	return c.Spell.ManaCost.X > 0 && !cand.costs.ownHasX
}

// orNoPermission returns the refusal of the stage furthest along, err, or, if no stage refused the spell, that no permission allows it (601.3):
// built only once the spell is refused, as [Casting.Spells] asks about every card and drops why one can't be cast.
func orNoPermission(err error) error {
	if err != nil {
		return err
	}
	return refused(spellcast.StagePermission, ErrNoPermission)
}

// totalCostEffects applies to the total cost of the spell being cast what applies to it once it is determined (601.2f):
// Trinisphere raises it to a mana value of three with generic mana.
func totalCostEffects(in *castingRules, c model.AnnouncedCasting, cost model.Cost) model.Cost {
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

// spellCast is a spell cast this turn (601.2i): what it was as it became cast (its Controller is who cast it, 601.2a), and the permission it was cast through.
// The counts read it: Lurrus's once each turn, Rule of Law, and what Ethersworn Canonist or Muldrotha would ask.
type spellCast struct {
	spell model.Object
	via   rules.Ref
}
