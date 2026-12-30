package casting

import (
	"fmt"
	"slices"

	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/choosing"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/payment"
	"mtg-engine/engine/internal/pricing"
	"mtg-engine/engine/internal/replacement"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/engine/spellcast"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// castingReading is what reading a candidate as the rules about casting see it asks (601.3a-b): the spell, with the turn it would be cast in.
type castingReading interface {
	spellReading
	ObjectIn(id model.ObjectID, c *layers.Characteristics, st layers.ObjectState) model.Object
	turnReading
}

// candidateListing is what listing the spells a player could propose by casting a card asks (601.2a-b, 601.3, 712.8a).
type candidateListing interface {
	ruleReading
	formReading
	zoneAvailability
}

// candidateChecking is what checking a candidate through the stages 1 to 3 of 601.3 asks.
type candidateChecking interface {
	castingReading
	ruleReading
	ChecksCards() bool
	Report(err error)
}

// beginning is what listing what a player may begin to cast a card as asks (601.3).
type beginning interface {
	candidateListing
	candidateChecking
}

// proposing is what matching the choices a player makes with a spell they may cast, and checking them, asks (601.2a-e).
type proposing interface {
	beginning
	// AnnounceSpell checks the modes, targets and division of the card as the spell in the state (601.2b-d), and returns the modes as kept.
	AnnounceSpell(id model.ObjectID, as layers.ObjectState, ability objects.OnStack, x int, modes []int, targets [][]model.Target, division [][]int, p model.PlayerID) ([]int, error)
	TargetingIn(c layers.Characteristics) objects.OnStack
}

// costDetermining is what determining the total cost of a spell asks (601.2f, 118.9, 903.8).
type costDetermining interface {
	castingReading
	ruleReading
	CommandZoneCasts(id model.ObjectID) int
}

// payableChecking is what checking whether a player can pay the total cost of a spell, with their mana abilities too, asks (601.2g, 608.2d).
type payableChecking interface {
	costDetermining
	Affording(p model.PlayerID) func(id model.ObjectID, pay payment.Payment, x int) bool
}

// castRecording is what telling the game of a spell cast asks: the events of the game, and the layers, which an effect counting the spells cast may make compute again.
type castRecording interface {
	SpellsCastChanged() // told to the layers only if they read the spells cast (layers.Layers.ChangedIfRead)
	Record(e model.Event)
}

// spellPlacing is what moving a spell onto the stack, paying its cost and recording it as cast asks (601.2a, 601.2c, 601.2h-i, 611.2f, 903.8).
type spellPlacing interface {
	views
	spellReading
	PaySpellCost(p model.PlayerID, id model.ObjectID, cost payment.Payment, x int)
	CountCommandZoneCast(id model.ObjectID)
	Move(m objects.ZoneChange) model.LeftZone
	RecordTargeted(id model.ObjectID)
	UseUp(effect cardtext.EffectID)
	castRecording
	RetainPriority()
}

// castBeginning is what the guards of casting a spell ask (117.1, 800.4).
type castBeginning interface {
	CheckInGame(p model.PlayerID) error
	HasPriority(p model.PlayerID) bool
	Exists(id model.ObjectID) bool
	Label(id model.ObjectID) string
}

// paymentChecking is what checking that the cost can be paid, and making the payment ready, asks (601.2g-h).
type paymentChecking interface {
	CheckAffordable(p model.PlayerID, id model.ObjectID, cost payment.Payment, x int) error
	ReadyProposal(p model.PlayerID, id model.ObjectID, cost payment.Payment, x int) (payment.Payment, error)
}

// Begun is what a player may begin to cast a card as through the permission an instruction gives (601.3, 608.2g), to choose among with [Casting.Choose].
type Begun struct {
	cc         *castCtx
	candidates []candidate
}

// CanBegin returns what player p may begin to cast the card as through the permission granted, as another resolves (608.2g); err is why not.
func (c *Casting) CanBegin(g beginning, p model.PlayerID, id model.ObjectID, granted *rules.Rule[model.CastPermission]) (Begun, error) {
	cc := newCastCtxIn(p, id, granted)
	candidates, err := c.canBegin(g, cc)
	return Begun{cc: cc, candidates: candidates}, err
}

// canBegin returns what the player may begin to cast the card as (601.3): every candidate that passes stages 1 to 3 for some value of X, with those values;
// err is why, from the stage furthest along, if none does.
func (c *Casting) canBegin(g beginning, cc *castCtx) (candidates []candidate, err error) {
	if len(c.spellForms(g, cc)) == 0 {
		return nil, refused(spellcast.StageProhibition, ErrCantCastLand) // 305.9: it is a land in every form it could be cast in
	}
	var furthest spellcast.Stage
	for _, cand := range c.castCandidates(g, cc) {
		xs, e := c.checkBeginning(g, cc, &cand)
		if e == nil {
			cand.xs = xs
			candidates = append(candidates, cand)
		} else if stage := stageOf(e); stage > furthest {
			furthest, err = stage, e
		}
	}
	if len(candidates) > 0 {
		return candidates, nil
	}
	return nil, orNoPermission(err)
}

// Cost returns the total cost of the card if player p cast it with the proposal and what is announced (601.2f), and whether p can pay it, with their mana abilities too (601.2g).
// It checks them as [Casting.Cast] does (601.2a-e), but not priority, and changes nothing.
func (c *Casting) Cost(g interface {
	CheckInGame(p model.PlayerID) error
	Exists(id model.ObjectID) bool
	Label(id model.ObjectID) string
	proposing
	payableChecking
}, p model.PlayerID, id model.ObjectID, proposal spellcast.Proposal, announced spellcast.Announced) (total model.Cost, payable bool, err error) {
	if err := g.CheckInGame(p); err != nil {
		return model.Cost{}, false, fmt.Errorf("costing %s: %w", g.Label(id), err)
	}
	if !g.Exists(id) {
		return model.Cost{}, false, fmt.Errorf("costing %s: %w", g.Label(id), refused(spellcast.StagePermission, ErrNoPermission))
	}
	cc := newCastCtx(p, id)
	cand, _, err := c.propose(g, cc, proposal, announced) // 601.3, 601.2b-e
	if err != nil {
		return model.Cost{}, false, fmt.Errorf("costing %s: %w", g.Label(id), err)
	}
	cost, spell, _ := c.costToCast(g, cc, cand) // 601.2f
	if !cost.LegalX(announced.X) {
		return model.Cost{}, false, fmt.Errorf("costing %s: %w", g.Label(id), payment.Refused(rules.ErrIllegalX)) // X for a total cost without X (107.3, 118.9d)
	}
	return cost, c.canAffordCast(g, cc, cand, cost, spell, g.Affording(p)), nil
}

// Perform casts the card as proposed, with priority ([Casting.Cast]), having the player choose X, the modes, targets and divisions and what they name for the total cost
// (601.2b-d) if they may begin to cast it so (601.3); one who may not is asked nothing, and the cast says why.
// X is chosen first, as the modes and targets that are legal may depend on it, among every value the rules allow up to the most they could pay ([Casting.announceableX]).
func (c *Casting) Perform(g interface {
	castBeginning
	proposing
	spellPlacing
	xListing
	spellAnnouncing
	choiceAsking
	paymentChecking
	payableChecking
	ChooseX(p model.PlayerID, id model.ObjectID, values []int, least int) int
}, p model.PlayerID, id model.ObjectID, proposal spellcast.Proposal) error {
	var announced spellcast.Announced
	if g.HasPriority(p) && g.Exists(id) {
		cc := newCastCtx(p, id)
		if begun, _, _ := c.matching(g, cc, proposal, 0); len(begun) > 0 {
			announced.Times = c.chooseTimes(g, cc, begun[0], id)
			announced.X = g.ChooseX(p, id, c.announceableX(g, cc, proposal), begun[0].xs.Min())
			c.chooseAnnounced(g, cc, begun[0], &announced, id)
		}
	}
	_, err := c.Cast(g, p, id, nil, proposal, announced)
	return err
}

// payableNow reports whether the player can pay, with their mana abilities too (601.2g), the total cost of the candidate, before the modes and targets that may change it are chosen (601.2f):
// they can't choose to pay an optional cost they can't pay (608.2d).
func (c *Casting) payableNow(g payableChecking, cc *castCtx, cand candidate) bool {
	total, spell, _ := c.costToCast(g, cc, cand)
	return c.canAffordCast(g, cc, cand, total, spell, g.Affording(cc.p))
}

// costToCast returns the total cost of the candidate (stage 4, 601.2f), in this order: the mana cost, or the alternative cost (the one the permission gives,
// or the card's own), which the card's Cast changes (118.9d); plus the additional costs: the card's, the optional ones paid, the commander tax;
// plus and minus what the rules in force add and take (Thalia), in the order [pricing.Changes] says; floored at {0}; then what applies to the total cost (Trinisphere).
// It is the total cost of the spell, as it would be on the stack in the form chosen (601.3e): each step reads that spell, not the card where it sits.
// It returns that spell too, which [Casting.payable] takes and the next call overwrites (106.6),
// and the effects of resolutions whose cost effect applied, whether or not it changed the cost: it only reports them, and ends none, so that listing and costing what can be cast uses nothing up.
func (c *Casting) costToCast(g costDetermining, cc *castCtx, cand candidate) (model.Cost, *model.Object, appliedEffects) {
	id := cand.id
	casting := c.casting(g, cc, cand)
	cc.spell = casting.Spell
	def := g.Copiable(id, cand.Way.Form)
	_, base := c.ownCost(g, cc, cand, casting)
	base.Mana = base.Mana.Plus(def.AdditionalPaid(cand.AdditionalChoice).Mana)
	base.Mana = withOptionalCosts(base.Mana, def, c.repeatedCost(g, cc, cand.Way), cand)
	if tax := cand.permission.Mod.Tax; tax > 0 {
		base.Mana.Generic += tax * g.CommandZoneCasts(id) // 903.8
	}
	in := c.rules(g, cc)
	var effects pricing.Changes
	var fromResolutions appliedEffects
	for i := range in.costs {
		if r := &in.costs[i]; r.Mod.Spells(r.View, casting) {
			effects.Add(r.Mod.Change(r.View))
			if r.Ref.Origin == rules.OriginEffect {
				fromResolutions.add(r.Ref.Effect)
			}
		}
	}
	base.Mana = pricing.CountingX(base.Mana, cand.x)
	base.Mana = effects.Apply(base.Mana) // 601.2f: never below {0}
	base = totalCostEffects(in, casting, base)
	base.Mana = pricing.LeavingX(base.Mana, cand.x)
	return base, &cc.spell, fromResolutions
}

// readCosts reads the costs of the candidate, the spell it would be given, unless they were read, so that a cost an effect computes is computed once.
func (*Casting) readCosts(g copiableReading, cand *candidate, casting model.Casting) {
	if cand.costs.read {
		return
	}
	own := cand.alt.Cost(casting.Spell)
	paid, unpayable := own.Plus(g.Copiable(cand.id, cand.Way.Form).AdditionalPaid(cand.AdditionalChoice))
	paid.Mana = own.Mana
	cand.costs = candidateCosts{read: true, paid: paid, ownHasX: own.HasX(), unpayable: unpayable}
}

// Cast is the one sequence of 601.2 (601.2a-i), whether the player casts with priority or as an effect has them cast a spell as another resolves (608.2g),
// through the permission granted, which is nil with priority: it is the only thing that differs. The proposal and what is announced are those the player chose, or the Chooser chose for them.
// It returns the spell the card becomes.
func (c *Casting) Cast(g interface {
	castBeginning
	proposing
	costDetermining
	spellPlacing
	paymentChecking
}, p model.PlayerID, id model.ObjectID, granted *rules.Rule[model.CastPermission], proposal spellcast.Proposal, announced spellcast.Announced) (model.ObjectID, error) {
	if err := g.CheckInGame(p); err != nil {
		return 0, fmt.Errorf("casting %s: %w", g.Label(id), err)
	}
	if granted == nil && !g.HasPriority(p) {
		return 0, fmt.Errorf("casting %s: %w", g.Label(id), rules.ErrNoPriority) // 117.1; 608.2g needs none
	}
	if !g.Exists(id) {
		return 0, fmt.Errorf("casting %s: %w", g.Label(id), refused(spellcast.StagePermission, ErrNoPermission)) // it is nowhere a permission could name
	}
	cc := newCastCtxIn(p, id, granted)
	if granted != nil {
		proposal.Via = spellcast.Through(granted.Ref) // through it and no other (608.2g)
	}
	cand, announced, err := c.propose(g, cc, proposal, announced) // 601.3, 601.2b-e
	if err != nil {
		return 0, fmt.Errorf("casting %s: %w", g.Label(id), err)
	}
	total, spell, applied := c.costToCast(g, cc, cand)                  // 601.2f, with the modes and targets chosen
	cost := c.payable(g, cc, total, spell, cand).Naming(announced.Paid) // 609.4b, 601.2b
	if err = g.CheckAffordable(p, id, cost, announced.X); err != nil {
		return 0, fmt.Errorf("casting %s: %w", g.Label(id), payment.Refused(err))
	}
	cost, err = g.ReadyProposal(p, id, cost, announced.X) // 601.2b, 601.2g
	if err != nil {
		return 0, fmt.Errorf("casting %s: %w", g.Label(id), payment.Refused(err))
	}
	return c.putOnStack(g, cc, cand, announced, cost, applied), nil
}

// propose returns the spell the player proposes and what they announce for it, with the modes and targets as the spell keeps them, once checked,
// or why it can't be cast, in the order of 601.2: whether they may begin to cast it (601.3), with the value of X they announce legal for the cost
// they chose (107.3b, 601.2b); then the modes, targets and divisions (601.2b-d), of which cc keeps the modes and targets for the rest of the casting; then whether it can legally be cast,
// with them and X (601.2e). The candidates are matched on the way, the optional costs and the permission; without a permission named,
// it is the only one that allows the way they cast it.
func (c *Casting) propose(g proposing, cc *castCtx, proposal spellcast.Proposal, announced spellcast.Announced) (candidate, spellcast.Announced, error) {
	if announced.X < 0 {
		return candidate{}, spellcast.Announced{}, refused(spellcast.StageCost, rules.ErrIllegalX) // 107.1b, 107.3a
	}
	way := c.wayOf(g, cc, proposal)
	if c.castAs(g, cc, spellcast.Way{Form: way.Form}).Types.Has(model.CardTypeLand) {
		return candidate{}, spellcast.Announced{}, refused(spellcast.StageProhibition, ErrCantCastLand) // 305.9, of the form chosen (601.3e)
	}
	if e := checkTimes(c.repeatedCost(g, cc, way) != nil, announced.Times); e != nil {
		return candidate{}, spellcast.Announced{}, e
	}
	begun, furthest, err := c.matching(g, cc, proposal, announced.X)
	if len(begun) == 0 {
		return candidate{}, spellcast.Announced{}, err
	}
	modes, e := g.AnnounceSpell(cc.id, c.castState(g, cc.id, cc.p, way), g.TargetingIn(c.castAs(g, cc, way)), announced.X, announced.Modes, announced.Targets, announced.Division, cc.p)
	if e != nil {
		return candidate{}, spellcast.Announced{}, e
	}
	announced.Modes = modes
	cc.modes, cc.targets = modes, slices.Concat(announced.Targets...)
	var legal []candidate
	for _, cand := range begun {
		if _, e := c.checkChosen(g, cc, &cand); e != nil {
			if stage := stageOf(e); stage > furthest {
				furthest, err = stage, e
			}
			continue
		}
		cand.times = announced.Times
		legal = append(legal, cand)
	}
	switch len(legal) {
	case 0:
		return candidate{}, spellcast.Announced{}, orNoPermission(err)
	case 1:
		return legal[0], announced, nil
	default:
		return candidate{}, spellcast.Announced{}, refused(spellcast.StagePermission, ErrWhichPermission)
	}
}

// castCandidates returns the spells the player could propose by casting the card from the zone it is in, before any is checked and with X still 0:
// each way each permission in force that is theirs gives, with each additional cost the card has them choose among and each set of the optional costs.
func (c *Casting) castCandidates(g candidateListing, cc *castCtx) []candidate {
	p, id, in := cc.p, cc.id, c.rules(g, cc)
	zone := g.Zone(id)
	forms, transformed := c.spellForms(g, cc), c.transformedForms(g, cc)
	var candidates []candidate
	for i := range in.permissions {
		permission := &in.permissions[i]
		if permission.Mod.From != zone || permission.View.You() != p || !c.availableTo(g, id, p) {
			continue // "you may cast": a permission is for its "you", the would-be controller for the card's own (109.5)
		}
		faces := forms
		if permission.Mod.Transformed {
			faces = transformed // 712.8a
		}
		for _, form := range faces {
			if permission.Ref.OfOtherFace(form) {
				continue // 712.8c
			}
			for _, way := range c.waysThrough(g, id, form, permission.Mod) {
				def := g.Copiable(id, form)
				for additional := range max(1, len(def.AdditionalCostChoice)) {
					for _, opt := range subsets(onceCosts(def)) {
						candidates = append(candidates, candidate{Way: way.Way, Via: spellcast.Through(permission.Ref), Optional: opt, AdditionalChoice: additional, id: id, permission: permission, alt: way.alt})
					}
				}
			}
		}
	}
	return candidates
}

// checkBeginning returns why the player can't begin to cast the candidate (601.3), through stages 1 to 3, as a [spellcast.Error], or nil.
// X isn't chosen yet: xs is the values of X that the permission's mana values allow and no prohibition's forbids (601.3a), and the candidate may begin
// if there is one. With X 0 by the rules (107.3b), or a cost without X, it is checked as [Casting.checkChosen] does.
func (c *Casting) checkBeginning(g candidateChecking, cc *castCtx, cand *candidate) (pricing.XValues, error) {
	casting := c.casting(g, cc, *cand)
	c.readCosts(g, cand, casting)
	s := chosenX(*cand, casting)
	s.choosing = casting.Spell.ManaCost.X > 0 && !xIsZero(*cand, casting) // 601.3a: X isn't chosen yet
	k, err := c.checkStages(g, cc, *cand, casting, s)
	if err != nil || !s.choosing {
		return k.chosen(err)
	}
	allowed := func(fs []forbidding) pricing.XValues { return s.allowed(k.limit, manaValuesOf(fs)) }
	xs := allowed(k.forbids)
	if xs.None() {
		return xs, prohibited(leavingNoX(k.forbids, func(fs []forbidding) bool { return allowed(fs).None() }))
	}
	return xs, nil
}

// checkChosen returns why the player can't cast the candidate with the value of X they chose, through stages 1 to 3, as a [spellcast.Error], or nil (601.2e);
// xs is then that value, for a cost with X.
func (c *Casting) checkChosen(g candidateChecking, cc *castCtx, cand *candidate) (pricing.XValues, error) {
	casting := c.casting(g, cc, *cand)
	c.readCosts(g, cand, casting)
	k, err := c.checkStages(g, cc, *cand, casting, chosenX(*cand, casting))
	return k.chosen(err)
}

// checkStages checks the candidate, the spell with its X as s has it, through the stages 1 and 2 of 601.3: the permission ([Casting.permits]) with
// the mana values it allows, for the value of X chosen or, X still to be chosen, for some value; then the timing ([timing]).
// It returns the prohibitions that would forbid it, for stage 3.
func (c *Casting) checkStages(g candidateChecking, cc *castCtx, cand candidate, casting model.Casting, s spellX) (candidateCheck, error) {
	in := c.rules(g, cc)
	k := candidateCheck{s: s, limit: permissionLimit(cand.permission, casting), withX: casting.Spell.ManaCost.X > 0}
	switch {
	case !c.permits(cand.permission, casting) || !s.allows(k.limit):
		return k, refused(spellcast.StagePermission, ErrNoPermission)
	case cand.costs.unpayable != nil:
		if g.ChecksCards() { // no catalog could check the cost another effect computes
			g.Report(fmt.Errorf("casting %s: %w", g.Copiable(cand.id, cand.Way.Form).Name, cand.costs.unpayable))
		}
		return k, refused(spellcast.StageCost, cand.costs.unpayable) // 601.2h: what can't be paid
	case !cc.duringResolution() && !timing(casting, asThoughFlash(cc.p, cand, g.Copiable(cand.id, cand.Way.Form), casting, in.flash)):
		return k, refused(spellcast.StageTiming, ErrCantCastNow)
	case cand.x > 0 && xIsZero(cand, casting):
		return k, refused(spellcast.StageCost, rules.ErrIllegalX) // 107.3b
	}
	k.forbids = forbiddingRules(in.prohibitions, casting)
	return k, nil
}

// putOnStack moves the object player p casts to the top of the stack as their spell (601.2a), with the targets they chose (601.2c),
// and has them pay its total cost (601.2h), the cost determined before it moved (601.2f), after which it becomes cast (601.2i);
// they then receive priority (117.3c), but for a spell cast as another resolves, after which the turn gives none (turn.Turn.GivePriority, 608.2g).
// It records the spell as cast this turn, through the permission it is cast through, and a commander cast from the command zone against its tax (903.8).
// The effects its cost applied are used up once the cost is paid (611.2f): the spell is on the stack, where they bind to it, and its cost is determined (601.2f);
// no player gets priority until it is cast (601.2g allows only mana abilities in between), so doing it here can't be told from doing it as it moves.
// A cast that is refused returns before this, and uses nothing up.
func (c *Casting) putOnStack(g spellPlacing, cc *castCtx, cand candidate, announced spellcast.Announced, cost payment.Payment, applied appliedEffects) model.ObjectID {
	p, id := cc.p, cand.id
	if cand.Way.From == model.ZoneCommand {
		g.CountCommandZoneCast(id)
	}
	record := objects.CastRecord{
		From: cand.Way.From, Modes: announced.Modes, Targets: announced.Targets, Division: announced.Division, X: announced.X, AlternativeCost: cand.Way.AlternativeCost, Paid: announced.Paid, LifeSymbols: cost.LifeSymbols(),
		Replacements: replacement.ForSpell(cand.alt.Replaces(), cand.permission.Mod.ExileInstead, cand.permission.View.Source(), cand.permission.View.You()),
	}
	c.declare(g, cc, cand, &record)
	spell := g.Move(objects.ZoneChange{ID: id, Enters: c.castState(g, id, p, cand.Way), Cast: record}).Became // 601.2a-c, 601.3e, 702.103b: what it was evaluated as
	g.RecordTargeted(spell)                                                                                   // 601.2c
	g.PaySpellCost(p, spell, cost, announced.X)
	c.castThisTurn = append(c.castThisTurn, spellCast{player: p, spell: g.View(spell, p).Object(spell), via: cand.permission.Ref})
	g.SpellsCastChanged()
	for e := range applied.ids() {
		g.UseUp(e) // 611.2f
	}
	g.Record(model.SpellCast{Spell: spell}) // 601.2i
	g.RetainPriority()                      // 117.3c; as another spell or ability resolves, it gives none (608.2g)
	return spell
}

// canAffordCast reports whether the player of the context could pay the total cost of casting the candidate, with its value of X, as affords, what they can afford now (paying.Affording),
// says of the cost they would pay (609.4b): the one check of [Offer.Payable] and of what [Casting.Cost] reports.
func (c *Casting) canAffordCast(g ruleReading, cc *castCtx, cand candidate, total model.Cost, spell *model.Object, affords func(id model.ObjectID, pay payment.Payment, x int) bool) bool {
	return affords(cand.id, c.payable(g, cc, total, spell, cand), cand.x)
}

// optionListing is what listing what can be chosen for a card a player would cast asks.
type optionListing interface {
	Exists(id model.ObjectID) bool
	IsAbility(id model.ObjectID) bool
	spellReading
	TargetingIn(c layers.Characteristics) objects.OnStack
	SpellOptions(a model.Announcement, source model.ObjectID, as layers.ObjectState, you model.PlayerID, x int) choices.Options // the modes and their legal targets
	NameableToPay(p model.PlayerID, id model.ObjectID, pay payment.Payment, x int) []model.ObjectID                             // for the total cost of a spell (601.2b)
}

// xListing is what listing the values of X a player can pay for a spell asks (601.2f-h).
type xListing interface {
	beginning
	costDetermining
	AffordingUpTo(p model.PlayerID) (affords func(id model.ObjectID, pay payment.Payment, x int) bool, mana int)
	PayableLife(p model.PlayerID) int
}

// Options lists what can be chosen for the card a player would cast that way (601.2b-d).
func (c *Casting) Options(g interface {
	optionListing
	xListing
}, p model.PlayerID, id model.ObjectID, proposal spellcast.Proposal, announced spellcast.Announced,
) choices.Options {
	if !g.Exists(id) || g.IsAbility(id) {
		return choices.Options{}
	}
	cc := newCastCtx(p, id)
	ability := g.TargetingIn(c.castAs(g, cc, proposal.Way))
	o := g.SpellOptions(ability.Announcement(nil), id, c.castState(g, id, p, proposal.Way), p, announced.X)
	if cand, ok := c.proposed(g, cc, proposal, announced); ok {
		total, spell, _ := c.costToCast(g, cc, cand)
		o.Paid = g.NameableToPay(p, id, c.payable(g, cc, total, spell, cand), announced.X)
	}
	o.X = c.payableX(g, cc, proposal)
	return o
}

// proposed returns a candidate the proposal names, with the X and the times announced, whether or not the player may begin to cast it now;
// ok is false if there is none, or if its costs can't be paid together.
func (c *Casting) proposed(g beginning, cc *castCtx, proposal spellcast.Proposal, announced spellcast.Announced) (cand candidate, ok bool) {
	way := c.wayOf(g, cc, proposal)
	if checkTimes(c.repeatedCost(g, cc, way) != nil, announced.Times) != nil {
		return candidate{}, false
	}
	for _, cand := range c.castCandidates(g, cc) {
		if cand.matches(way, proposal) {
			cand.x, cand.times = announced.X, announced.Times
			c.readCosts(g, &cand, c.casting(g, cc, cand))
			return cand, cand.costs.unpayable == nil
		}
	}
	return candidate{}, false
}

// payableX returns the values of X, ascending, with which the player of the context may begin to cast the card in the way of the proposal (601.3a)
// and can pay its total cost as it stands before the modes and targets are chosen (601.2f-h).
func (c *Casting) payableX(g xListing, cc *castCtx, proposal spellcast.Proposal) []int {
	return c.valuesOfX(g, cc, proposal, true)
}

// announceableX returns the values of X, ascending, the player of the context may announce as they cast the card in the way of the proposal (601.2b):
// those they may begin to cast it with (601.3a) up to the most they could pay, payable before the modes and targets are chosen or not,
// as the total cost is determined after those, which may reduce it (601.2f).
func (c *Casting) announceableX(g xListing, cc *castCtx, proposal spellcast.Proposal) []int {
	return c.valuesOfX(g, cc, proposal, false)
}

// valuesOfX returns, ascending, the values of X allowed for the candidates of the proposal up to their ceiling ([pricing.XCeiling]), only those whose total cost can be paid if payable.
func (c *Casting) valuesOfX(g xListing, cc *castCtx, proposal spellcast.Proposal, payable bool) []int {
	begun, _, _ := c.matching(g, cc, proposal, 0) // matched with X 0: every value is tried, and a way whose X is 0 refuses another (107.3b)
	var values []int
	var affords func(id model.ObjectID, pay payment.Payment, x int) bool
	var mana int
	for _, cand := range begun {
		total, _, _ := c.costToCast(g, cc, cand)
		if g.Copiable(cand.id, cand.Way.Form).ManaCost.X == 0 && !total.HasX() { // 107.3b: an {X} not paid is still the spell's, and 0
			continue
		}
		if affords == nil {
			affords, mana = g.AffordingUpTo(cc.p)
		}
		ceiling := pricing.XCeiling(total, mana, c.reductions(g, cc, cand), g.PayableLife(cc.p))
		values = append(values, pricing.PayableValues(cand.xs, ceiling, func(x int) bool {
			if !payable {
				return true
			}
			cand.x = x
			total, spell, _ := c.costToCast(g, cc, cand)
			return c.canAffordCast(g, cc, cand, total, spell, affords)
		})...)
	}
	slices.Sort(values)
	return slices.Compact(values)
}

// matching returns the candidates the player may begin to cast (601.3) whose way, additional cost, optional costs and, if one is named, permission are those of the proposal,
// with x as their value of X, and the values of X each may be cast with. If there is none, err is why, from the stage furthest along, furthest.
func (c *Casting) matching(g beginning, cc *castCtx, proposal spellcast.Proposal, x int) (begun []candidate, furthest spellcast.Stage, err error) {
	way := c.wayOf(g, cc, proposal)
	matched := false
	candidates := c.castCandidates(g, cc)
	for _, cand := range candidates {
		if !cand.matches(way, proposal) {
			continue
		}
		matched = true
		cand.x = x
		xs, e := c.checkBeginning(g, cc, &cand)
		if e != nil {
			if stageOf(e) == spellcast.StageProhibition { // no value of X gets around it: the refusal names every rule that forbids the one chosen (601.2e)
				if _, chosen := c.checkChosen(g, cc, &cand); chosen != nil {
					e = chosen
				}
			}
			if stage := stageOf(e); stage > furthest {
				furthest, err = stage, e
			}
			continue
		}
		cand.xs = xs
		begun = append(begun, cand)
	}
	switch {
	case len(begun) > 0:
		return begun, furthest, err
	case !matched && len(candidates) > 0:
		return nil, furthest, refused(spellcast.StagePermission, ErrNoSuchWay) // a permission allows the card from here, but not that way
	}
	return nil, furthest, orNoPermission(err)
}

// wayOf returns the way the proposal names, with the zone the card is in if it names none.
func (*Casting) wayOf(g candidateListing, cc *castCtx, proposal spellcast.Proposal) spellcast.Way {
	way := proposal.Way
	if way.From == 0 {
		way.From = g.Zone(cc.id)
	}
	return way
}

// reductions returns the most generic mana the cost effects in force, whichever spells they cover, and the card's own Cast may take off the candidate's cost (601.2f).
// It takes the Cast to reduce the same whatever X is, as every card's does.
func (c *Casting) reductions(g costDetermining, cc *castCtx, cand candidate) int {
	n := 0
	for _, r := range c.rules(g, cc).costs {
		n += pricing.ReducedBy(r.Mod.Change(r.View))
	}
	printed, own := c.ownCost(g, cc, cand, c.casting(g, cc, cand))
	return n + printed.Mana.Generic - own.Mana.Generic
}

// Choose has the player choose, as the Chooser does for them, what 601.2b-d asks of them as they begin to cast the card, among what they may begin it as:
// the form, among those in which it has a mode with a legal choice of targets (601.2c), which additional cost, the optional costs paid, the value of X, the modes, targets and divisions, and what they name for the total cost.
// X is asked, for an additional or alternative cost that has it (107.3a), among the values they can pay, those [choices.Options].X lists ([Casting.payableX]); it is 0 for an {X} in a mana cost that isn't paid (107.3b).
// What they can pay doesn't count the damage a mana source deals them for its mana, so a value they then can't pay may be offered.
// ok is false if some choice can't be made: no mode with a legal choice of targets in any form. Without enough to name for the total cost, it names nothing, and the cast is refused (118.8).
func (c *Casting) Choose(g interface {
	payableChecking
	spellAnnouncing
	choiceAsking
	xListing
	ChooseX(p model.PlayerID, id model.ObjectID, values []int, least int) int
}, begun Begun, resolving model.ObjectID,
) (proposal spellcast.Proposal, announced spellcast.Announced, ok bool) {
	cc, begin := begun.cc, begun.candidates
	p := cc.p
	granted := cc.granted.Ref
	begin = slices.DeleteFunc(slices.Clone(begin), func(cand candidate) bool {
		_, options := c.announcing(g, cc, cand.Way, 0)
		return cand.permission.Ref != granted || !choosing.Announceable(options)
	})
	if len(begin) == 0 {
		return spellcast.Proposal{}, spellcast.Announced{}, false
	}
	proposal.Way = c.chooseForm(g, p, begin, resolving)
	begin = slices.DeleteFunc(begin, func(c candidate) bool { return c.Way != proposal.Way })
	proposal.AdditionalChoice = c.chooseAdditional(g, cc, begin, resolving)
	begin = slices.DeleteFunc(begin, func(c candidate) bool { return c.AdditionalChoice != proposal.AdditionalChoice })
	proposal.Optional = c.chooseOptional(g, cc, proposal.Way.Form, begin, resolving)
	cand := begin[slices.IndexFunc(begin, func(c candidate) bool { return slices.Equal(c.Optional, proposal.Optional) })]
	announced.Times = c.chooseTimes(g, cc, cand, resolving)
	through := proposal
	through.Via = spellcast.Through(granted) // the values of the permission granted alone (608.2g)
	announced.X = g.ChooseX(p, resolving, c.payableX(g, cc, through), cand.xs.Min())
	if !c.chooseAnnounced(g, cc, cand, &announced, resolving) {
		return spellcast.Proposal{}, spellcast.Announced{}, false
	}
	return proposal, announced, true
}

// chooseAdditional has the player choose which additional cost they pay (601.2b) among those of the candidates they can pay (608.2d), and returns its index:
// asked only when there are several, and 0 when they can pay none, which the cast then refuses (118.8).
func (c *Casting) chooseAdditional(g interface {
	payableChecking
	choiceAsking
}, cc *castCtx, begin []candidate, resolving model.ObjectID,
) int {
	var options []choices.Option
	for _, cand := range begin {
		if len(cand.Optional) == 0 && c.payableNow(g, cc, cand) {
			options = append(options, choices.Option{Kind: choices.OptionKindDo, Number: cand.AdditionalChoice})
		}
	}
	switch len(options) {
	case 0:
		return 0
	case 1:
		return options[0].Number
	}
	chosen := g.Choose(choices.Choice{Player: cc.p, Object: resolving, Purpose: model.Purpose{Action: model.ActionCast}, Options: options, Least: 1, Most: 1})
	return chosen[0].Number
}

// spellAnnouncing is what having the player choose the modes, the targets, the divisions and what the total cost names of a spell asks (601.2b-d).
type spellAnnouncing interface {
	spellReading
	TargetingIn(c layers.Characteristics) objects.OnStack
	SpellOptions(a model.Announcement, source model.ObjectID, as layers.ObjectState, you model.PlayerID, x int) choices.Options
	ChooseAnnounced(id model.ObjectID, o choices.Options, p model.PlayerID) (modes []int, targets [][]model.Target, division [][]int, ok bool)
	AnnounceNamedToPay(p model.PlayerID, id model.ObjectID, pay payment.Payment, x int, about model.ObjectID) []model.ObjectID
}

// chooseAnnounced has the player choose the modes, targets and divisions of the spell they cast as the candidate, with the X and the times announced, then what they name for its total cost (601.2b-d, 601.2f), into announced,
// asked about the object: the spell or ability resolving that has them cast it (608.2g), or else the card. ok is false if no mode is chosen, or none can be.
func (c *Casting) chooseAnnounced(g interface {
	spellAnnouncing
	costDetermining
}, cc *castCtx, cand candidate, announced *spellcast.Announced, object model.ObjectID) (ok bool) {
	p, id := cc.p, cc.id
	announcement, options := c.announcing(g, cc, cand.Way, announced.X)
	modes, targets, division, ok := g.ChooseAnnounced(id, options, p)
	if !ok {
		return false
	}
	if announcement.Modal {
		announced.Modes = modes
	}
	announced.Targets, announced.Division = targets, division
	cc.modes, cc.targets = modes, slices.Concat(targets...) // the total cost may depend on them (601.2f)
	cand.x, cand.times = announced.X, announced.Times
	total, spell, _ := c.costToCast(g, cc, cand)
	announced.Paid = g.AnnounceNamedToPay(p, id, c.payable(g, cc, total, spell, cand), announced.X, object)
	return true
}

// announcing returns what the card announces as the spell cast that way, with that X, and what can be chosen for it (601.2b-c).
func (c *Casting) announcing(g spellAnnouncing, cc *castCtx, way spellcast.Way, x int) (model.Announcement, choices.Options) {
	announcement := g.TargetingIn(c.castAs(g, cc, way)).Announcement(nil)
	return announcement, g.SpellOptions(announcement, cc.id, c.castState(g, cc.id, cc.p, way), cc.p, x)
}

// ownCost returns the cost of the candidate but for the mana of its additional cost ([candidateCosts]), its mana that of its mana cost or alternative cost (118.9),
// and that cost as the card's own Cast changes it (118.9d).
func (*Casting) ownCost(g costDetermining, cc *castCtx, cand candidate, casting model.Casting) (printed, changed model.Cost) {
	printed = cand.costs.paid
	changed = printed
	if def := g.Copiable(cand.id, cand.Way.Form); def.Cast != nil {
		changed = def.Cast(g.View(cand.id, cc.p), casting, printed)
	}
	return printed, changed
}

// casting returns the candidate as the rules about casting see it: the card as it would be on the stack, with its X (601.3a-b),
// and the modes and targets chosen, once they are (601.2b-c).
// Its keywords are the card's where it is, as the layers make them: Teferi, Mage of Zhalfir's flash is the card's in the hand (613.1f, 702.8a), and so is the flash a spell would have only if a condition holds, if it holds as the player begins to cast it (601.3d).
func (c *Casting) casting(g castingReading, cc *castCtx, cand candidate) model.Casting {
	p := cc.p
	as := c.castAs(g, cc, cand.Way)
	spell := g.ObjectIn(cand.id, &as, c.castState(g, cand.id, p, cand.Way))
	spell.X = cand.x
	return model.Casting{
		Player: p, Spell: spell, From: cand.Way.From, AlternativeCost: cand.Way.AlternativeCost, Modes: cc.modes, Targets: cc.targets,
		Active: g.Active(), Turn: g.Number(), Step: g.Step(), SorceryTiming: g.CanActAtSorcerySpeed(p),
	}
}

// payable returns the cost as the player who casts the spell pays it (601.2h): with the mana the permission it is cast through lets them spend to cast it, Hostage Taker's,
// and the mana the rules in force about them let them spend, Chromatic Orrery's (609.4b); each applies (609.4a), so the broader says how they may spend it.
// Listing what can be cast and casting it both read it, so a spell listed as payable is one the player can pay.
// The cost is that of the spell ([Casting.costToCast]), which restrictions on spending mana read (106.6).
func (c *Casting) payable(g ruleReading, cc *castCtx, cost model.Cost, spell *model.Object, cand candidate) payment.Payment {
	return payment.Of(cost, cand.permission.Mod.Spend.Or(rules.Spending(c.rules(g, cc).spends, cc.p))).For(model.ManaUse{Spell: spell})
}
