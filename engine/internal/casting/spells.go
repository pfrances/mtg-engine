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
	"mtg-engine/engine/internal/world"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

// Begun is what a player may begin to cast a card as through the permission an instruction gives (601.3, 608.2g), to choose among with [Casting.Choose].
type Begun struct {
	cc         *castCtx
	candidates []candidate
}

// CanBegin returns what player p may begin to cast the card as through the permission granted, as another resolves (608.2g); err is why not.
func (c *Casting) CanBegin(w *world.State, g Asks, p model.PlayerID, id model.ObjectID, granted *rules.Rule[model.CastPermission]) (Begun, error) {
	cc := newCastCtxIn(p, id, granted)
	candidates, err := c.canBegin(w, g, cc)
	return Begun{cc: cc, candidates: candidates}, err
}

// canBegin returns what the player may begin to cast the card as (601.3): every candidate that passes stages 1 to 3 for some value of X, with those values;
// err is why, from the stage furthest along, if none does.
func (c *Casting) canBegin(w *world.State, g Asks, cc *castCtx) (candidates []candidate, err error) {
	if HiddenFrom(w, g, cc.p, cc.id) {
		return nil, refused(spellcast.StagePermission, ErrNoPermission)
	}
	if len(c.spellForms(w, cc)) == 0 {
		return nil, refused(spellcast.StageProhibition, ErrCantCastLand) // 305.9: it is a land in every form it could be cast in
	}
	var furthest spellcast.Stage
	for _, cand := range c.castCandidates(w, cc) {
		xs, e := c.checkBeginning(w, g, cc, &cand)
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
func (c *Casting) Cost(w *world.State, g Asks, p model.PlayerID, id model.ObjectID, proposal spellcast.Proposal, announced spellcast.Announced) (total model.Cost, payable bool, err error) {
	if err := g.CheckInGame(p); err != nil {
		return model.Cost{}, false, fmt.Errorf("costing %s: %w", rules.Label(w, id), err)
	}
	if !w.Objects.Exists(id) {
		return model.Cost{}, false, fmt.Errorf("costing %s: %w", rules.Label(w, id), refused(spellcast.StagePermission, ErrNoPermission))
	}
	cc := newCastCtx(p, id)
	cand, _, err := c.propose(w, g, cc, proposal, announced) // 601.3, 601.2b-e
	if err != nil {
		return model.Cost{}, false, fmt.Errorf("costing %s: %w", rules.Label(w, id), err)
	}
	cost, spell, _ := c.costToCast(w, cc, cand) // 601.2f
	if !cost.LegalX(announced.X) {
		return model.Cost{}, false, fmt.Errorf("costing %s: %w", rules.Label(w, id), payment.Refused(rules.ErrIllegalX)) // X for a total cost without X (107.3, 118.9d)
	}
	return cost, c.canAffordCast(w, cc, cand, cost, spell, g.Affording(p)), nil
}

// Perform casts the card as proposed, with priority ([Casting.Cast]), having the player announce its choices ([Casting.ask])
// if they may begin to cast it so (601.3); one who may not is asked nothing, and the cast says why.
func (c *Casting) Perform(w *world.State, g Asks, p model.PlayerID, id model.ObjectID, proposal spellcast.Proposal) error {
	var announced spellcast.Announced
	if g.HasPriority(p) && w.Objects.Exists(id) && !HiddenFrom(w, g, p, id) {
		cc := newCastCtx(p, id)
		if begun, _, _ := c.matching(w, g, cc, proposal, 0); len(begun) > 0 {
			announced, _ = c.ask(w, g, announcement{cc: cc, cand: begun[0], proposal: proposal, about: id}) // with too few modes to choose from, the cast says why
		}
	}
	_, err := c.Cast(w, g, p, id, nil, proposal, announced)
	return err
}

// payableNow reports whether the player can pay, with their mana abilities too (601.2g), the total cost of the candidate, before the modes and targets that may change it are chosen (601.2f):
// they can't choose to pay an optional cost they can't pay (608.2d).
func (c *Casting) payableNow(w *world.State, g Asks, cc *castCtx, cand candidate) bool {
	total, spell, _ := c.costToCast(w, cc, cand)
	return c.canAffordCast(w, cc, cand, total, spell, g.Affording(cc.p))
}

// costToCast returns the total cost of the candidate (stage 4, 601.2f), in this order: the mana cost, or the alternative cost (the one the permission gives,
// or the card's own), which the card's Cast changes (118.9d); plus the additional costs: the card's, the permission's, the optional ones paid, the commander tax;
// plus the escalate cost of the modes chosen (702.120a);
// plus and minus what the rules in force add and take (Thalia), in the order [pricing.Changes] says; floored at {0}; then what applies to the total cost (Trinisphere).
// It is the total cost of the spell, as it would be on the stack in the form chosen (601.3e): each step reads that spell, not the card where it sits.
// It returns that spell too, which [Casting.payable] takes and the next call overwrites (106.6),
// and the effects of resolutions that apply to the casting, which for a cost effect is whether or not it changed the cost: it only reports them, and ends none, so that listing and costing what can be cast uses nothing up.
func (c *Casting) costToCast(w *world.State, cc *castCtx, cand candidate) (model.Cost, *model.Object, appliedEffects) {
	id := cand.id
	casting := c.casting(w, cc, cand)
	cc.spell = casting.Spell
	def := spellFace(w, id, cand.Way)
	base, _ := c.withItsEscalate(w, cc, cand, casting) // [Casting.checkStages] refuses what it returns an error for
	base.Mana = base.Mana.Plus(def.AdditionalPaid(cand.AdditionalChoice).Mana).Plus(cand.permission.Mod.Additional.Mana)
	base.Mana = withOptionalCosts(base.Mana, def, cand, c.repeatedCosts(w, cc, cand.Way), cc.times)
	if tax := cand.permission.Mod.Tax; tax > 0 {
		base.Mana.Generic += tax * w.Objects.CommandZoneCasts(id) // 903.8
	}
	in := c.rules(w, cc)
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
	for i := range in.flash {
		// The next spell that a resolution's permission covers is the one it is for, whether or not it needs flash (611.2f).
		if r := &in.flash[i]; r.Ref.Origin == rules.OriginEffect && coversAsThoughFlash(cc.p, casting.Casting, r) {
			fromResolutions.add(r.Ref.Effect)
		}
	}
	base.Mana = pricing.CountingX(base.Mana, cand.x)
	base.Mana = effects.Apply(base.Mana) // 601.2f: never below {0}
	base = totalCostEffects(in, casting, base)
	base.Mana = pricing.LeavingX(base.Mana, cand.x)
	return base, &cc.spell, fromResolutions
}

// readCosts reads the costs of the candidate, the spell it would be given, unless they were read, so that a cost an effect computes is computed once.
func (*Casting) readCosts(w *world.State, cand *candidate, casting model.AnnouncedCasting) {
	if cand.costs.read {
		return
	}
	own := cand.alt.Cost(casting.Spell)
	paid, unpayable := own.Plus(spellFace(w, cand.id, cand.Way).AdditionalPaid(cand.AdditionalChoice))
	if unpayable == nil {
		paid, unpayable = paid.Plus(cand.permission.Mod.Additional) // 118.8
	}
	paid.Mana = own.Mana
	cand.costs = candidateCosts{read: true, paid: paid, ownHasX: own.HasX(), unpayable: unpayable}
}

// Cast is the one sequence of 601.2 (601.2a-i), whether the player casts with priority or as an effect has them cast a spell as another resolves (608.2g),
// through the permission granted, which is nil with priority: it is the only thing that differs. The proposal and what is announced are those the player chose, or the Chooser chose for them.
// It returns the spell the card becomes.
func (c *Casting) Cast(w *world.State, g Asks, p model.PlayerID, id model.ObjectID, granted *rules.Rule[model.CastPermission], proposal spellcast.Proposal, announced spellcast.Announced) (model.ObjectID, error) {
	if err := g.CheckInGame(p); err != nil {
		return 0, fmt.Errorf("casting %s: %w", rules.Label(w, id), err)
	}
	if granted == nil && !g.HasPriority(p) {
		return 0, fmt.Errorf("casting %s: %w", rules.Label(w, id), rules.ErrNoPriority) // 117.1; 608.2g needs none
	}
	if !w.Objects.Exists(id) {
		return 0, fmt.Errorf("casting %s: %w", rules.Label(w, id), refused(spellcast.StagePermission, ErrNoPermission)) // it is nowhere a permission could name
	}
	cc := newCastCtxIn(p, id, granted)
	if granted != nil {
		proposal.Via = spellcast.Through(granted.Plain()) // through it and no other (608.2g)
	}
	cand, announced, err := c.propose(w, g, cc, proposal, announced) // 601.3, 601.2b-e
	if err != nil {
		return 0, fmt.Errorf("casting %s: %w", rules.Label(w, id), err)
	}
	total, spell, applied := c.costToCast(w, cc, cand)                  // 601.2f, with the modes and targets chosen
	cost := c.payable(w, cc, total, spell, cand).Naming(announced.Paid) // 609.4b, 601.2b
	if err = g.CheckAffordable(p, id, cost, announced.X); err != nil {
		return 0, fmt.Errorf("casting %s: %w", rules.Label(w, id), payment.Refused(err))
	}
	cost, err = g.ReadyProposal(p, id, cost, announced.X) // 601.2b, 601.2g
	if err != nil {
		return 0, fmt.Errorf("casting %s: %w", rules.Label(w, id), payment.Refused(err))
	}
	return c.putOnStack(w, g, cc, cand, announced, cost, applied), nil
}

// propose returns the spell the player proposes and what they announce for it, with the modes and targets as the spell keeps them, once checked,
// or why it can't be cast, in the order of 601.2: whether they may begin to cast it (601.3), with the value of X they announce legal for the cost
// they chose (107.3b, 601.2b); then the modes, targets and divisions (601.2b-d), of which cc keeps the modes and targets for the rest of the casting; then whether it can legally be cast,
// with them and X (601.2e). The candidates are matched on the way, the optional costs and the permission; without a permission named,
// it is the only one that allows the way they cast it.
func (c *Casting) propose(w *world.State, g Asks, cc *castCtx, proposal spellcast.Proposal, announced spellcast.Announced) (candidate, spellcast.Announced, error) {
	if announced.X < 0 {
		return candidate{}, spellcast.Announced{}, refused(spellcast.StageCost, rules.ErrIllegalX) // 107.1b, 107.3a
	}
	if HiddenFrom(w, g, cc.p, cc.id) {
		return candidate{}, spellcast.Announced{}, refused(spellcast.StagePermission, ErrNoPermission)
	}
	way := c.wayOf(w, cc, proposal)
	if c.castAs(w, cc, spellcast.Way{Form: way.Form}).Types.Has(model.CardTypeLand) {
		return candidate{}, spellcast.Announced{}, refused(spellcast.StageProhibition, ErrCantCastLand) // 305.9, of the form chosen (601.3e)
	}
	if e := checkTimes(len(c.repeatedCosts(w, cc, way)), announced.Times); e != nil {
		return candidate{}, spellcast.Announced{}, e
	}
	begun, furthest, err := c.matching(w, g, cc, proposal, announced.X)
	if len(begun) == 0 {
		return candidate{}, spellcast.Announced{}, err
	}
	if e := checkGift(w, cc, begun[0], announced); e != nil { // the candidates begun pay the same optional costs
		return candidate{}, spellcast.Announced{}, e
	}
	cc.giftTo = announced.GiftTo
	modes, e := g.AnnounceTargets(cc.id, c.castState(w, cc.id, cc.p, way), c.targetingAs(w, g, cc, way, proposal.Optional), announced.X, announced.Modes, announced.Targets, announced.Division, cc.p)
	if e != nil {
		return candidate{}, spellcast.Announced{}, e
	}
	announced.Modes = modes
	cc.modes, cc.targets, cc.times = modes, slices.Concat(announced.Targets...), announced.Times
	var legal []candidate
	for _, cand := range begun {
		if _, e := c.checkChosen(w, g, cc, &cand); e != nil {
			if stage := stageOf(e); stage > furthest {
				furthest, err = stage, e
			}
			continue
		}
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
func (c *Casting) castCandidates(w *world.State, cc *castCtx) []candidate {
	p, id, in := cc.p, cc.id, c.rules(w, cc)
	zone := w.Zone(id)
	forms, transformed := c.spellForms(w, cc), c.transformedForms(w, cc)
	var candidates []candidate
	for i := range in.permissions {
		permission := &in.permissions[i]
		if permission.Mod.From != zone || permission.View.You() != p {
			continue // "you may cast": a permission is for its "you", the would-be controller for the card's own (109.5)
		}
		if permission.Ref.Origin != rules.OriginInstruction && !c.availableTo(w, id, p) {
			continue // a permission "from" a zone means theirs; an instruction names the card, whoever owns it (608.2g)
		}
		faces := forms
		if permission.Mod.Transformed {
			faces = transformed // 712.8a
		}
		for _, form := range faces {
			if permission.Ref.OfOtherFace(form) {
				continue // 712.8c
			}
			for _, way := range c.waysThrough(w, id, form, permission.Mod) {
				def := spellFace(w, id, way.Way)
				for additional := range max(1, len(def.AdditionalCostChoice)) {
					for _, opt := range subsets(onceCosts(def)) {
						candidates = append(candidates, candidate{Way: way.Way, Via: spellcast.Through(permission.Plain()), Optional: opt, AdditionalChoice: additional, id: id, permission: permission, alt: way.alt})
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
func (c *Casting) checkBeginning(w *world.State, g Asks, cc *castCtx, cand *candidate) (pricing.XValues, error) {
	casting := c.casting(w, cc, *cand)
	c.readCosts(w, cand, casting)
	s := chosenX(*cand, casting)
	s.choosing = casting.Spell.ManaCost.X > 0 && !xIsZero(*cand, casting) // 601.3a: X isn't chosen yet
	k, err := c.checkStages(w, g, cc, *cand, casting, s)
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
func (c *Casting) checkChosen(w *world.State, g Asks, cc *castCtx, cand *candidate) (pricing.XValues, error) {
	casting := c.casting(w, cc, *cand)
	c.readCosts(w, cand, casting)
	k, err := c.checkStages(w, g, cc, *cand, casting, chosenX(*cand, casting))
	return k.chosen(err)
}

// checkStages checks the candidate, the spell with its X as s has it, through the stages 1 and 2 of 601.3: the permission ([Casting.permits]) with
// the mana values it allows, for the value of X chosen or, X still to be chosen, for some value; then the timing ([timing]).
// It returns the prohibitions that would forbid it, for stage 3.
func (c *Casting) checkStages(w *world.State, g Asks, cc *castCtx, cand candidate, casting model.AnnouncedCasting, s spellX) (candidateCheck, error) {
	in := c.rules(w, cc)
	k := candidateCheck{s: s, limit: permissionLimit(cand.permission, casting.Casting), withX: casting.Spell.ManaCost.X > 0}
	switch {
	case !c.permits(cand.permission, casting.Casting) || !s.allows(k.limit) || !cand.alt.Allowed(func() model.View { return w.View(cand.id, cc.p) }):
		return k, refused(spellcast.StagePermission, ErrNoPermission)
	case cand.costs.unpayable != nil:
		if g.ChecksCards() { // no catalog could check the cost another effect computes
			w.Checks.Report(fmt.Errorf("casting %s: %w", spellFace(w, cand.id, cand.Way).Name, cand.costs.unpayable))
		}
		return k, refused(spellcast.StageCost, cand.costs.unpayable) // 601.2h: what can't be paid
	case !cc.duringResolution() && !timing(casting.Casting, asThoughFlash(cc.p, cand, spellFace(w, cand.id, cand.Way), casting.Casting, in.flash)):
		return k, refused(spellcast.StageTiming, ErrCantCastNow)
	case cand.x > 0 && xIsZero(cand, casting):
		return k, refused(spellcast.StageCost, rules.ErrIllegalX) // 107.3b
	}
	if _, err := c.withItsEscalate(w, cc, cand, casting); err != nil {
		return k, refused(spellcast.StageCost, err) // 601.2h
	}
	k.forbids = forbiddingRules(in.prohibitions, casting.Casting)
	return k, nil
}

// putOnStack moves the object player p casts to the top of the stack as their spell (601.2a), with the targets they chose (601.2c),
// and has them pay its total cost (601.2h), the cost determined before it moved (601.2f), after which it becomes cast (601.2i);
// they then receive priority (117.3c), but for a spell cast as another resolves, after which no player receives it (priority.Give, 608.2g).
// It records the spell as cast this turn, through the permission it is cast through, and a commander cast from the command zone against its tax (903.8).
// The effects that applied to the casting are used up once the cost is paid (611.2f): the spell is on the stack, where they bind to it, and its cost is determined (601.2f);
// no player gets priority until it is cast (601.2g allows only mana abilities in between), so doing it here can't be told from doing it as it moves.
// A cast that is refused returns before this, and uses nothing up.
func (c *Casting) putOnStack(w *world.State, g Asks, cc *castCtx, cand candidate, announced spellcast.Announced, cost payment.Payment, applied appliedEffects) model.ObjectID {
	p, id := cc.p, cand.id
	if cand.Way.From == model.ZoneCommand {
		w.Objects.CountCommandZoneCast(id)
	}
	record := objects.CastRecord{
		From: cand.Way.From, CastBy: model.CasterOf(p), Modes: announced.Modes, Targets: announced.Targets, Division: announced.Division, X: announced.X, AlternativeCost: cand.Way.AlternativeCost, Paid: announced.Paid, LifeSymbols: cost.LifeSymbols(),
		Replacements: replacement.ForSpell(cand.alt.Replaces(), cand.permission.Mod.ExileInstead, cand.permission.View.Source(), cand.permission.View.You()),
	}
	c.declare(w, cc, cand, &record)
	spell := g.Move(objects.ZoneChange{ID: id, Enters: c.castState(w, id, p, cand.Way), Cast: record}).Became // 601.2a-c, 601.3e, 702.103b: what it was evaluated as
	g.RecordTargeted(spell)                                                                                   // 601.2c
	if gains := cand.permission.Mod.Gains; gains != 0 {
		g.CreateEffect(cand.permission.View.Source(), p, model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects{spell}, Mods: []model.Mod{model.AddKeywords{Keywords: gains}}})
	}
	g.PaySpellCost(p, spell, cost, announced.X)
	c.castThisTurn = append(c.castThisTurn, spellCast{spell: w.View(spell, p).Object(spell), via: cand.permission.Ref})
	w.Layers.ChangedIfRead(layers.SpellsCast)
	for e := range applied.ids() {
		g.UseUp(e) // 611.2f
	}
	w.Record(model.SpellCast{Spell: spell}, g) // 601.2i
	if !w.Objects.IsCopy(spell) {
		w.Record(model.CardPlayed{Player: p, Card: spell, From: cand.Way.From}, g) // 701.18b
	}
	g.RetainPriority() // 117.3c; as another spell or ability resolves, it gives none (608.2g)
	return spell
}

// canAffordCast reports whether the player of the context could pay the total cost of casting the candidate, with its value of X, as affords, what they can afford now (paying.Affording),
// says of the cost they would pay (609.4b): the one check of [Offer.Payable] and of what [Casting.Cost] reports.
func (c *Casting) canAffordCast(w *world.State, cc *castCtx, cand candidate, total model.Cost, spell *model.Object, affords func(id model.ObjectID, pay payment.Payment, x int) bool) bool {
	return affords(cand.id, c.payable(w, cc, total, spell, cand), cand.x)
}

// Options lists what can be chosen for the card a player would cast that way (601.2b-d).
func (c *Casting) Options(w *world.State, g Asks, p model.PlayerID, id model.ObjectID, proposal spellcast.Proposal, announced spellcast.Announced,
) choices.Options {
	if !w.Objects.Exists(id) || w.Objects.IsAbility(id) || HiddenFrom(w, g, p, id) {
		return choices.Options{}
	}
	cc := newCastCtx(p, id)
	ability := c.targetingAs(w, g, cc, proposal.Way, proposal.Optional)
	cc.modes = announced.Modes // what they add to the total cost (702.120a)
	o := g.TargetOptions(ability.Announcement(nil), id, c.castState(w, id, p, proposal.Way), p, announced.X)
	if cand, ok := c.proposed(w, cc, proposal, announced); ok {
		total, spell, _ := c.costToCast(w, cc, cand)
		o.Paid = g.NameableToPay(p, id, c.payable(w, cc, total, spell, cand), announced.X)
	}
	o.X = c.payableX(w, g, cc, proposal)
	return o
}

// proposed returns a candidate the proposal names, with the X and the times announced, whether or not the player may begin to cast it now;
// ok is false if there is none, or if its costs can't be paid together.
func (c *Casting) proposed(w *world.State, cc *castCtx, proposal spellcast.Proposal, announced spellcast.Announced) (cand candidate, ok bool) {
	way := c.wayOf(w, cc, proposal)
	if checkTimes(len(c.repeatedCosts(w, cc, way)), announced.Times) != nil {
		return candidate{}, false
	}
	cc.times = announced.Times
	for _, cand := range c.castCandidates(w, cc) {
		if cand.matches(way, proposal) {
			cand.x = announced.X
			c.readCosts(w, &cand, c.casting(w, cc, cand))
			return cand, cand.costs.unpayable == nil
		}
	}
	return candidate{}, false
}

// payableX returns the values of X, ascending, with which the player of the context may begin to cast the card in the way of the proposal (601.3a)
// and can pay its total cost as it stands before the modes and targets are chosen (601.2f-h).
func (c *Casting) payableX(w *world.State, g Asks, cc *castCtx, proposal spellcast.Proposal) []int {
	return c.valuesOfX(w, g, cc, proposal, true)
}

// announceableX returns the values of X, ascending, the player of the context may announce as they cast the card in the way of the proposal (601.2b):
// those they may begin to cast it with (601.3a) up to the most they could pay, payable before the modes and targets are chosen or not,
// as the total cost is determined after those, which may reduce it (601.2f).
func (c *Casting) announceableX(w *world.State, g Asks, cc *castCtx, proposal spellcast.Proposal) []int {
	return c.valuesOfX(w, g, cc, proposal, false)
}

// valuesOfX returns, ascending, the values of X allowed for the candidates of the proposal up to their ceiling ([pricing.XCeiling]), only those whose total cost can be paid if payable.
func (c *Casting) valuesOfX(w *world.State, g Asks, cc *castCtx, proposal spellcast.Proposal, payable bool) []int {
	begun, _, _ := c.matching(w, g, cc, proposal, 0) // matched with X 0: every value is tried, and a way whose X is 0 refuses another (107.3b)
	var values []int
	var affords func(id model.ObjectID, pay payment.Payment, x int) bool
	var mana int
	for _, cand := range begun {
		total, spell, _ := c.costToCast(w, cc, cand)
		def := spellFace(w, cand.id, cand.Way)
		if def.ManaCost.X == 0 && !total.HasX() { // 107.3b: an {X} not paid is still the spell's, and 0
			continue
		}
		if affords == nil {
			affords, mana = g.AffordingUpTo(cc.p)
		}
		most := mana
		if tapping := payment.TappingOf(spell.Keywords); tapping != (payment.Tapping{}) {
			most += len(g.Helpers(cc.p, tapping)) // 702.51a, 702.126a: each pays a generic mana too
		}
		ceiling := pricing.XCeiling(total, most, c.reductions(w, cc, cand), rules.PayableLife(w, w.Players, cc.p))
		values = append(values, pricing.PayableValues(cand.xs, ceiling, func(x int) bool {
			if !payable {
				return true
			}
			cand.x = x
			total, spell, _ := c.costToCast(w, cc, cand)
			return c.canAffordCast(w, cc, cand, total, spell, affords)
		})...)
	}
	slices.Sort(values)
	return slices.Compact(values)
}

// matching returns the candidates the player may begin to cast (601.3) whose way, additional cost, optional costs and, if one is named, permission are those of the proposal,
// with x as their value of X, and the values of X each may be cast with. If there is none, err is why, from the stage furthest along, furthest.
func (c *Casting) matching(w *world.State, g Asks, cc *castCtx, proposal spellcast.Proposal, x int) (begun []candidate, furthest spellcast.Stage, err error) {
	way := c.wayOf(w, cc, proposal)
	matched := false
	candidates := c.castCandidates(w, cc)
	for _, cand := range candidates {
		if !cand.matches(way, proposal) {
			continue
		}
		matched = true
		cand.x = x
		xs, e := c.checkBeginning(w, g, cc, &cand)
		if e != nil {
			if stageOf(e) == spellcast.StageProhibition { // no value of X gets around it: the refusal names every rule that forbids the one chosen (601.2e)
				if _, chosen := c.checkChosen(w, g, cc, &cand); chosen != nil {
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
func (*Casting) wayOf(w *world.State, cc *castCtx, proposal spellcast.Proposal) spellcast.Way {
	way := proposal.Way
	if way.From == 0 {
		way.From = w.Zone(cc.id)
	}
	return way
}

// reductions returns the most generic mana the cost effects in force, whichever spells they cover, and the card's own Cast may take off the candidate's cost (601.2f).
// It takes the Cast to reduce the same whatever X is, as every card's does.
func (c *Casting) reductions(w *world.State, cc *castCtx, cand candidate) int {
	n := 0
	for _, r := range c.rules(w, cc).costs {
		n += pricing.ReducedBy(r.Mod.Change(r.View))
	}
	printed, own := c.ownCost(w, cc, cand, c.casting(w, cc, cand))
	return n + printed.Mana.Generic - own.Mana.Generic
}

// Choose has the player choose, as the Chooser does for them, what 601.2b-d asks of them as they begin to cast the card, among what they may begin it as:
// the form, among those in which as many modes as it requires have a legal choice of targets (700.2a), which additional cost, the optional costs paid,
// then what they announce ([Casting.ask]), asked about the spell or ability resolving.
// X is asked, for an additional or alternative cost that has it (107.3a); it is 0 for an {X} in a mana cost that isn't paid (107.3b).
// What they can pay doesn't count the damage a mana source deals them for its mana, so a value they then can't pay may be offered.
// ok is false if some choice can't be made: in no form do enough modes have a legal choice of targets. Without enough to name for the total cost, it names nothing, and the cast is refused (118.8).
func (c *Casting) Choose(w *world.State, g Asks, begun Begun, resolving model.ObjectID) (proposal spellcast.Proposal, announced spellcast.Announced, ok bool) {
	cc, begin := begun.cc, begun.candidates
	p := cc.p
	granted := cc.granted.Ref
	begin = slices.DeleteFunc(slices.Clone(begin), func(cand candidate) bool {
		_, options := c.announcing(w, g, cc, cand, 0)
		return cand.permission.Ref != granted || !choosing.Announceable(options)
	})
	if len(begin) == 0 {
		return spellcast.Proposal{}, spellcast.Announced{}, false
	}
	proposal.Way = c.chooseForm(w, g, p, begin, resolving)
	begin = slices.DeleteFunc(begin, func(c candidate) bool { return c.Way != proposal.Way })
	proposal.AdditionalChoice = c.chooseAdditional(w, g, cc, begin, resolving)
	begin = slices.DeleteFunc(begin, func(c candidate) bool { return c.AdditionalChoice != proposal.AdditionalChoice })
	proposal.Optional = c.chooseOptional(w, g, cc, proposal.Way, begin, resolving)
	cand := begin[slices.IndexFunc(begin, func(c candidate) bool { return slices.Equal(c.Optional, proposal.Optional) })]
	announced, ok = c.ask(w, g, announcement{cc: cc, cand: cand, proposal: cand.Proposal, about: resolving}) // cand.Proposal names the permission granted (608.2g)
	if !ok {
		return spellcast.Proposal{}, spellcast.Announced{}, false
	}
	return proposal, announced, true
}

// chooseAdditional has the player choose which additional cost they pay (601.2b) among those of the candidates they can pay (608.2d), and returns its index:
// asked only when there are several, and 0 when they can pay none, which the cast then refuses (118.8).
func (c *Casting) chooseAdditional(w *world.State, g Asks, cc *castCtx, begin []candidate, resolving model.ObjectID,
) int {
	var options []choices.Option
	for _, cand := range begin {
		if len(cand.Optional) == 0 && c.payableNow(w, g, cc, cand) {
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

// ownCost returns the cost of the candidate but for the mana of its additional cost ([candidateCosts]), its mana that of its mana cost or alternative cost (118.9),
// and that cost as the card's own Cast changes it (118.9d).
func (*Casting) ownCost(w *world.State, cc *castCtx, cand candidate, casting model.AnnouncedCasting) (printed, changed model.Cost) {
	printed = cand.costs.paid
	changed = printed
	if def := spellFace(w, cand.id, cand.Way); def.Cast != nil {
		changed = def.Cast(w.View(cand.id, cc.p), casting, printed)
	}
	return printed, changed
}

// casting returns the candidate as the rules about casting see it: the card as it would be on the stack, with its X (601.3a-b), which only what reads the cost
// is given ([model.AnnouncedCasting]), and the modes and targets chosen, once they are (601.2b-c).
// Its keywords are the card's where it is, as the layers make them: Teferi, Mage of Zhalfir's flash is the card's in the hand (613.1f, 702.8a), and so is the flash a spell would have only if a condition holds, if it holds as the player begins to cast it (601.3d).
func (c *Casting) casting(w *world.State, cc *castCtx, cand candidate) model.AnnouncedCasting {
	p := cc.p
	as := c.castAs(w, cc, cand.Way)
	spell := w.ObjectIn(cand.id, &as, c.castState(w, cand.id, p, cand.Way))
	spell.X = cand.x
	return model.AnnouncedCasting{
		Casting: model.Casting{
			Player: p, Spell: spell.SpellQualities(), From: cand.Way.From, AlternativeCost: cand.Way.AlternativeCost, Modes: cc.modes, Targets: cc.targets,
			Active: w.Turn.Active(), Turn: w.Turn.Number(), Step: w.Turn.Step(), SorceryTiming: w.CanActAtSorcerySpeed(p),
		},
		Spell: spell,
	}
}

// payable returns the cost as the player who casts the spell pays it (601.2h): with the mana the permission it is cast through lets them spend to cast it, Hostage Taker's,
// and the mana the rules in force about them let them spend, Chromatic Orrery's (609.4b); each applies (609.4a), so the broader says how they may spend it.
// Listing what can be cast and casting it both read it, so a spell listed as payable is one the player can pay.
// The cost is that of the spell ([Casting.costToCast]), which restrictions on spending mana read (106.6).
func (c *Casting) payable(w *world.State, cc *castCtx, cost model.Cost, spell *model.Object, cand candidate) payment.Payment {
	pay := payment.Of(cost, cand.permission.Mod.Spend.Or(rules.Spending(c.rules(w, cc).spends, cc.p))).For(model.ManaUse{Spell: spell})
	if tapping := payment.TappingOf(spell.Keywords); tapping != (payment.Tapping{}) {
		return pay.Tapping(tapping) // 702.51a-b, 702.126a-b
	}
	return pay
}
