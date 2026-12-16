package engine

import (
	"cmp"
	"fmt"
	"slices"

	"mtg-engine/engine/internal/choosing"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// The modes and targets of a spell or ability are chosen as it is put on the stack (601.2b-c, 602.2b, 603.3c-d) among those that are legal (115.1).
// The mechanic keeps nothing: the choices are those of the object on the stack. It asks the game for each thing that is another's, through the interfaces below.

// targetSight is the game as a source and its controller see it, as targeting asks it.
type targetSight interface {
	Cards() model.View // the same, as the abilities and filters of cards are given it
	Matches(f *ObjectFilter, id ObjectID) bool
}

// targetSighting is what having a source and its controller see the game asks, with the value of X.
type targetSighting interface {
	Sight(source ObjectID, you PlayerID, x int) targetSight
}

// permanentShielding is what telling whether a permanent can be the target of a spell or ability asks (702.11b, 702.11d, 702.18a).
type permanentShielding interface {
	Characteristics(id ObjectID) layers.Characteristics
	Controller(id ObjectID) PlayerID
	Object(id ObjectID) model.Object // the spell, or the source of the ability, as cards see it
}

// playerShielding is what telling whether a player can be the target of a spell or ability asks (702.11c, 702.18a).
type playerShielding interface {
	PlayerKeywords(p PlayerID) model.KeywordSet // those the rules in force give them (613.10)
}

// targetPlaces is what telling whether something is where a spec of a target looks for it asks (115.1).
type targetPlaces interface {
	Exists(id ObjectID) bool
	IsPermanent(id ObjectID) bool // on the battlefield
	IsOnStack(id ObjectID) bool
	IsAbility(id ObjectID) bool
	Zone(id ObjectID) model.Zone
	InGame(p PlayerID) bool
}

// targetFitting is what telling whether a target is legal asks (115.1).
type targetFitting interface {
	targetPlaces
	permanentShielding
	playerShielding
}

// targetListing is what listing what may be a target asks.
type targetListing interface {
	Count() PlayerID
	Battlefield() []ObjectID
	Stack() []ObjectID
	Graveyard(p PlayerID) []ObjectID
	Exiled() []ObjectID
}

// targetFinding is what finding the legal targets asks.
type targetFinding interface {
	targetFitting
	targetListing
}

// announcing is what checking the choices a player makes for the spell they cast or the ability they activate asks (601.2b-c).
type announcing interface {
	targetSighting
	targetFitting
}

// choiceAsking is what having a player choose modes and targets asks.
type choiceAsking interface { //nolint:iface // each mechanic declares what it asks, for the package it moves to
	Choose(c Choice) []Option
}

// objectNaming is what naming an object in an error asks.
type objectNaming interface {
	Exists(id ObjectID) bool
	Name(id ObjectID) string
}

// targetsReading is what reading the targets of what is on the stack asks.
type targetsReading interface {
	IsOnStack(id ObjectID) bool
	ChosenTargets(id ObjectID) [][]Target
}

// modesReading is what reading the modes of what is on the stack asks.
type modesReading interface {
	IsOnStack(id ObjectID) bool
	Ability(id ObjectID) objects.OnStack // nil for a spell
	Characteristics(id ObjectID) layers.Characteristics
	Triggering(id ObjectID) *model.Triggering
	ChosenModes(id ObjectID) []int
}

// targetedRecording is what recording each object becoming the target of a spell or ability asks (601.2c, 603.3d).
type targetedRecording interface {
	ChosenTargets(id ObjectID) [][]Target
	BeginSimultaneous()
	Record(e model.Event)
	EndSimultaneous()
}

// choicesSetting is what giving a spell or ability on the stack the modes and targets chosen asks (601.2b-c, 603.3c-d).
type choicesSetting interface {
	targetedRecording
	SetChosen(id ObjectID, modes []int, targets [][]Target)
}

// castListing is what listing what can be chosen for a card a player would cast asks.
type castListing interface {
	targetSighting
	targetFinding
	CastAs(p PlayerID, id ObjectID, way CastWay) layers.Characteristics // the spell the card would be, cast that way (601.3e)
	PaidCandidates(p PlayerID, id ObjectID, form model.Form) []ObjectID // for its additional cost (118.8)
}

// activationListing is what listing what can be chosen for an ability a player would activate asks.
type activationListing interface {
	targetSighting
	targetFinding
	TapCandidates(p PlayerID, source ObjectID, a *cardtext.ActivatedDef) []ObjectID       // for its cost (118.3)
	SacrificeCandidates(p PlayerID, source ObjectID, a *cardtext.ActivatedDef) []ObjectID // for its cost (701.21a)
}

// targeting is what chooses the modes and targets of the spells and abilities put on the stack.
type targeting struct{}

// announce returns the choices the player makes for the spell they cast or the ability they activate, as it keeps them, or why they aren't legal (601.2b-c).
// Nothing changes them, as the act they are of holds them too.
// The source is the card cast, or the source of the ability, and the ability is [cardtext.NoAbility] for a spell whose card has no spell ability.
func (tg targeting) announce(g announcing, source ObjectID, ability objects.OnStack, choices CastChoices, p PlayerID) (CastChoices, error) {
	v := g.Sight(source, p, choices.X)
	announcement := ability.Announcement(nil)
	if !announcement.Modal && len(choices.Modes) == 0 {
		choices.Modes = []int{0}
	} else if !announcement.Modal || !legalModes(announcement, choices.Modes, v.Cards()) {
		return CastChoices{}, ErrIllegalModes
	}
	if err := tg.checkTargets(g, targetInstances(announcement, choices.Modes), choices.Targets, v, 0); err != nil {
		return CastChoices{}, err
	}
	return choices, nil
}

// checkTargets returns why the targets chosen for the instances of the word "target" aren't legal (601.2c), if they aren't, as the source and controller see them.
// The spell or ability is the one on the stack, or 0 if it isn't there yet.
func (tg targeting) checkTargets(g targetFitting, instances []model.TargetInstance, targets [][]Target, v targetSight, spell ObjectID) error {
	if len(targets) != len(instances) {
		return ErrWrongNumberOfTargets
	}
	for i, instance := range instances {
		if least, most := instance.Number(v.Cards()); len(targets[i]) < least || len(targets[i]) > most {
			return ErrWrongNumberOfTargets
		}
		for j, t := range targets[i] {
			if !tg.isLegalTarget(g, instance, t, v, spell) || slices.Contains(targets[i][:j], t) { // 115.3
				return ErrIllegalTarget
			}
		}
	}
	return nil
}

// isLegalTarget reports whether the target fits the instance of the word "target" of a spell or ability (115.1), as its source and controller see it,
// and isn't that spell or ability itself (115.5).
func (tg targeting) isLegalTarget(g targetFitting, instance model.TargetInstance, t Target, v targetSight, spell ObjectID) bool {
	if t.Object != 0 && t.Object == spell {
		return false
	}
	for i := range instance.AnyOf {
		if tg.fits(g, &instance.AnyOf[i], t, v) {
			return true
		}
	}
	return false
}

// fits reports whether the target fits the spec of a spell or ability (115.1), as its source and controller see it,
// and isn't a permanent or a player that can't be its target: one with shroud (702.18a), or with hexproof, a permanent when an opponent of its controller controls the spell or ability (702.11b),
// or a player when an opponent of theirs does (702.11c).
func (tg targeting) fits(g targetFitting, spec *TargetSpec, t Target, v targetSight) bool {
	switch spec.Kind {
	case TargetKindPermanent:
		return g.IsPermanent(t.Object) && v.Matches(&spec.Filter, t.Object) && tg.canBeTargetedBy(g, t.Object, v.Cards().Source(), v.Cards().You())
	case TargetKindPlayer:
		return t.Object == 0 && g.InGame(t.Player) && spec.Player.Matches(v.Cards(), t.Player) && tg.playerCanBeTargetedBy(g, t.Player, v.Cards().You())
	case TargetKindSpell:
		return g.IsOnStack(t.Object) && !g.IsAbility(t.Object) && v.Matches(&spec.Filter, t.Object)
	case model.TargetKindAbility:
		return g.IsOnStack(t.Object) && g.IsAbility(t.Object) && v.Matches(&spec.Filter, t.Object)
	case model.TargetKindCard:
		return g.Exists(t.Object) && g.Zone(t.Object) == spec.Zone && v.Matches(&spec.Filter, t.Object)
	default:
		return false
	}
}

// canBeTargetedBy reports whether the permanent can be the target of the spell, or the ability of the source, that player you controls:
// not if it has shroud (702.18a), nor if an opponent of you controls it and it has hexproof (702.11b), or hexproof from a color the spell or source is (702.11d).
func (targeting) canBeTargetedBy(g permanentShielding, id, source ObjectID, you PlayerID) bool {
	c := g.Characteristics(id)
	switch {
	case c.Keywords.Has(KeywordShroud):
		return false
	case g.Controller(id) == you:
		return true
	}
	return !c.Keywords.Has(KeywordHexproof) && !c.HexproofFrom(g.Object(source).Colors()) // 105.2
}

// playerCanBeTargetedBy reports whether the player can be the target of a spell or ability that player you controls: not if they have shroud (702.18a),
// nor if they have hexproof and you is an opponent of theirs (702.11c).
func (targeting) playerCanBeTargetedBy(g playerShielding, p, you PlayerID) bool {
	k := g.PlayerKeywords(p)
	return !k.Has(KeywordShroud) && (p == you || !k.Has(KeywordHexproof))
}

// options returns what can be chosen for a spell or ability, as its source and controller see it: the modes that can be, with the legal targets for each.
// The spell or ability is the one on the stack, or 0 if it isn't there yet.
func (tg targeting) options(g targetFinding, a model.Announcement, v targetSight, spell ObjectID) Options {
	least, most := a.Number(v.Cards())
	o := Options{Least: least, Most: most, MoreThanOnce: a.MoreThanOnce}
modes:
	for i, m := range a.Modes {
		option := ModeOption{Mode: i, Text: m.Text}
		for _, instance := range m.Targets {
			candidates := tg.candidates(g, instance, v, spell)
			least, most := instance.Number(v.Cards())
			if len(candidates) < least {
				continue modes // 700.2a-b
			}
			option.Targets = append(option.Targets, TargetOptions{least, most, candidates})
		}
		o.Modes = append(o.Modes, option)
	}
	return o
}

// candidates returns the legal targets for the instance of the word "target" of a spell or ability (115.1), as its source and controller see it: players in turn order,
// permanents in the order they entered the battlefield, spells and abilities from the bottom of the stack up, then cards.
func (tg targeting) candidates(g targetFinding, instance model.TargetInstance, v targetSight, spell ObjectID) []Target {
	var all []Target
	add := func(ids []ObjectID) {
		for _, id := range ids {
			all = append(all, TargetObject(id))
		}
	}
	has := func(kinds ...TargetKind) bool {
		return slices.ContainsFunc(instance.AnyOf, func(s TargetSpec) bool { return slices.Contains(kinds, s.Kind) })
	}
	if has(TargetKindPlayer) {
		for p := range g.Count() {
			all = append(all, TargetPlayer(p))
		}
	}
	if has(TargetKindPermanent) {
		add(g.Battlefield())
	}
	if has(TargetKindSpell, model.TargetKindAbility) {
		add(g.Stack())
	}
	if has(model.TargetKindCard) {
		for p := range g.Count() {
			add(g.Graveyard(p))
		}
		add(g.Exiled())
	}
	return slices.DeleteFunc(all, func(t Target) bool { return !tg.isLegalTarget(g, instance, t, v, spell) })
}

// chooseAnnounced has the player choose, among the options, the modes and targets of the spell or ability they put on the stack (601.2b-c, 603.3c-d);
// ok is false if no mode is chosen, or none can be.
func (tg targeting) chooseAnnounced(g choiceAsking, id ObjectID, o Options, p PlayerID) (modes []int, targets [][]Target, ok bool) {
	if len(o.Modes) == 0 || (!o.MoreThanOnce && len(o.Modes) < o.Least) {
		return nil, nil, false
	}
	most := o.Most
	if !o.MoreThanOnce {
		most = min(most, len(o.Modes))
	}
	chosen := []Option{{}}
	if len(o.Modes) > 1 || o.Least != 1 || most != 1 {
		c := Choice{Player: p, Object: id, Purpose: model.Purpose{Action: model.ActionChooseMode}, Least: o.Least, Most: most, MoreThanOnce: o.MoreThanOnce}
		for i, m := range o.Modes {
			c.Options = append(c.Options, Option{Kind: OptionKindText, Number: i, Text: m.Text})
		}
		chosen = g.Choose(c)
	}
	slices.SortFunc(chosen, func(a, b Option) int { return cmp.Compare(a.Number, b.Number) }) // the order printed
	for _, m := range chosen {
		mode := o.Modes[m.Number]
		modes = append(modes, mode.Mode)
		for _, t := range mode.Targets {
			targets = append(targets, tg.chooseTargets(g, id, t, mode.Text, p))
		}
	}
	return modes, targets, len(modes) > 0
}

// chooseTargets has the player choose the targets for an instance of the word "target" of the spell or ability they put on the stack, in the mode with the text.
func (targeting) chooseTargets(g choiceAsking, id ObjectID, t TargetOptions, text string, p PlayerID) []Target {
	c := Choice{Player: p, Object: id, Purpose: model.Purpose{Action: model.ActionTarget}, Text: text, Least: t.Least, Most: min(t.Most, len(t.Candidates))}
	for _, candidate := range t.Candidates {
		c.Options = append(c.Options, choosing.TargetOption(candidate))
	}
	var targets []Target
	for _, o := range g.Choose(c) {
		targets = append(targets, choosing.TargetOf(o))
	}
	return targets
}

// setChoices gives the spell or ability on the stack the modes chosen (601.2b, 603.3c) and makes the objects and players chosen its targets (601.2c, 603.3d),
// recording each object becoming a target as an event, once for an object chosen for several instances of the word "target".
func (tg targeting) setChoices(g choicesSetting, id ObjectID, modes []int, targets [][]Target) {
	g.SetChosen(id, modes, targets)
	tg.recordTargeted(g, id)
}

// recordTargeted records each object the spell or ability on the stack targets becoming its target as an event (601.2c, 603.3d),
// once for an object chosen for several instances of the word "target".
func (targeting) recordTargeted(g targetedRecording, id ObjectID) {
	all := slices.Concat(g.ChosenTargets(id)...)
	g.BeginSimultaneous()
	for i, t := range all {
		if t.Object != 0 && !slices.ContainsFunc(all[:i], func(o Target) bool { return o.Object == t.Object }) {
			g.Record(model.BecameTarget{Object: t.Object, Of: id})
		}
	}
	g.EndSimultaneous()
}

// label returns the object's name for an error message, or its ID if no object has it.
func (targeting) label(g objectNaming, id ObjectID) string {
	if !g.Exists(id) {
		return fmt.Sprintf("object %d", id)
	}
	return g.Name(id)
}

// castOptions is [Game.CastOptions].
func (tg targeting) castOptions(g castListing, p PlayerID, id ObjectID, choices CastChoices) Options {
	if !g.Exists(id) || g.IsAbility(id) {
		return Options{}
	}
	ability := targetingIn(g.CastAs(p, id, choices.Way))
	o := tg.options(g, ability.Announcement(nil), g.Sight(id, p, choices.X), 0)
	o.Paid = g.PaidCandidates(p, id, choices.Way.Form)
	return o
}

// activationOptions is [Game.ActivationOptions].
func (tg targeting) activationOptions(g activationListing, p PlayerID, id ObjectID, ability int, choices CastChoices) Options {
	if !g.IsPermanent(id) {
		return Options{}
	}
	a := activatedAt(g.Characteristics(id), ability)
	if a == nil {
		return Options{}
	}
	o := tg.options(g, a.Announcement(nil), g.Sight(id, p, choices.X), 0)
	o.Paid = slices.Concat(g.TapCandidates(p, id, a), g.SacrificeCandidates(p, id, a))
	return o
}

// targetsOf is [Game.Targets].
func (targeting) targetsOf(g targetsReading, id ObjectID) []Target {
	if !g.IsOnStack(id) {
		return nil
	}
	return slices.Concat(g.ChosenTargets(id)...)
}

// modesOf is [Game.Modes].
func (targeting) modesOf(g modesReading, id ObjectID) []int {
	if !g.IsOnStack(id) {
		return nil
	}
	ability := g.Ability(id)
	if ability == nil {
		ability = targetingIn(g.Characteristics(id))
	}
	if !ability.Announcement(g.Triggering(id)).Modal {
		return nil
	}
	return slices.Clone(g.ChosenModes(id))
}
