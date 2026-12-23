// Package targeting has the modes and targets of a spell or ability chosen as it is put on the stack (601.2b-c, 602.2b, 603.3c-d), among those that are legal (115.1),
// and tells which are (115, 702.11, 702.16b, 702.18). It keeps nothing: the choices are those of the object on the stack.
// It asks the game for each thing that is another's, through the interfaces it declares.
package targeting

import (
	"cmp"
	"errors"
	"slices"

	"mtg-engine/engine/internal/choosing"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/model"
)

// ErrWrongNumberOfTargets is returned when a player casts a spell or activates an ability choosing more or fewer targets than an instance of the word "target" in its text allows,
// or targets for more or fewer instances than there are in the modes chosen (601.2c).
var ErrWrongNumberOfTargets = errors.New("wrong number of targets")

// ErrIllegalTarget is returned when a player casts a spell or activates an ability choosing a target that doesn't fit what it can target (115.1, 601.2c),
// or the same target twice for an instance of the word "target" (115.3).
var ErrIllegalTarget = errors.New("illegal target")

// ErrIllegalModes is returned when a player casts a spell or activates an ability choosing modes that can't be chosen: too few or too many (700.2), one that isn't a mode,
// one twice (700.2d), or any for a spell or ability that isn't modal.
var ErrIllegalModes = errors.New("illegal choice of modes")

// Sight is the game as a source and its controller see it, as targeting asks it.
type Sight interface {
	Cards() model.View // the same, as the abilities and filters of cards are given it
	Matches(f *model.ObjectFilter, id model.ObjectID) bool
}

// sighting is what having a source and its controller see the game asks, with the value of X.
type sighting interface {
	// Sight reads the source in the state as, the spell it is cast as (601.2a, 601.3e), or as it is for the zero state.
	Sight(source model.ObjectID, as layers.ObjectState, you model.PlayerID, x int) Sight
}

// permanentShielding is what telling whether a permanent can be the target of a spell or ability asks (702.11b, 702.11d, 702.16b, 702.18a).
type permanentShielding interface {
	Characteristics(id model.ObjectID) layers.Characteristics
	Controller(id model.ObjectID) model.PlayerID
}

// playerShielding is what telling whether a player can be the target of a spell or ability asks (702.11c, 702.18a).
type playerShielding interface {
	PlayerKeywords(p model.PlayerID) model.KeywordSet // those the rules in force give them (613.10)
}

// places is what telling whether something is where a spec of a target looks for it asks (115.1).
type places interface {
	Exists(id model.ObjectID) bool
	IsPermanent(id model.ObjectID) bool // on the battlefield
	IsOnStack(id model.ObjectID) bool
	IsAbility(id model.ObjectID) bool
	Zone(id model.ObjectID) model.Zone
	InGame(p model.PlayerID) bool
}

// fitting is what telling whether a target is legal asks (115.1).
type fitting interface {
	places
	permanentShielding
	playerShielding
}

// listing is what listing what may be a target asks.
type listing interface {
	Count() model.PlayerID
	Battlefield() []model.ObjectID
	Stack() []model.ObjectID
	Graveyard(p model.PlayerID) []model.ObjectID
	Exiled() []model.ObjectID
}

// finding is what finding the legal targets asks.
type finding interface {
	fitting
	listing
}

// offering is what listing what can be chosen for a spell or ability not on the stack yet asks.
type offering interface {
	sighting
	finding
}

// puttingSighting is what having the source and controller of a spell or ability on the stack see the game asks.
type puttingSighting interface {
	SightOf(id model.ObjectID) Sight
}

// announcingAsPut is what having the player choose the modes and targets of what they put on the stack, and giving it those, asks (603.3c-d).
type announcingAsPut interface {
	puttingSighting
	finding
	choiceAsking
	choicesSetting
}

// announcing is what checking the choices a player makes for the spell they cast or the ability they activate asks (601.2b-c).
type announcing interface {
	sighting
	fitting
}

// choiceAsking is what having a player choose modes and targets asks.
type choiceAsking interface {
	Choose(c choosing.Choice) []choosing.Option
}

// targetsReading is what reading the targets of what is on the stack asks.
type targetsReading interface {
	IsOnStack(id model.ObjectID) bool
	ChosenTargets(id model.ObjectID) [][]model.Target
}

// modesReading is what reading the modes of what is on the stack asks.
type modesReading interface {
	IsOnStack(id model.ObjectID) bool
	Ability(id model.ObjectID) objects.OnStack // nil for a spell
	Characteristics(id model.ObjectID) layers.Characteristics
	TargetingIn(c layers.Characteristics) objects.OnStack // what a spell with the characteristics targets as it is cast
	Triggering(id model.ObjectID) *model.Triggering
	ChosenModes(id model.ObjectID) []int
}

// targetedRecording is what recording each object becoming the target of a spell or ability asks (601.2c, 603.3d).
type targetedRecording interface {
	ChosenTargets(id model.ObjectID) [][]model.Target
	BeginSimultaneous()
	Record(e model.Event)
	EndSimultaneous()
}

// choicesSetting is what giving a spell or ability on the stack the modes and targets chosen asks (601.2b-c, 603.3c-d).
type choicesSetting interface {
	targetedRecording
	SetChosen(id model.ObjectID, modes []int, targets [][]model.Target)
}

// Announce returns the modes of the spell the player casts or the ability they activate, as it keeps them, or why they or the targets chosen aren't legal (601.2b-c),
// with x the value announced for X. They are the modes given, or the only one of what isn't modal, for which none is given.
// The source is the card cast, read in the state it is cast in, as, or the source of the ability, and the ability is cardtext.NoAbility for a spell whose card has no spell ability.
func Announce(g announcing, source model.ObjectID, as layers.ObjectState, ability objects.OnStack, x int, modes []int, targets [][]model.Target, p model.PlayerID) ([]int, error) {
	v := g.Sight(source, as, p, x)
	announcement := ability.Announcement(nil)
	if !announcement.Modal && len(modes) == 0 {
		modes = []int{0}
	} else if !announcement.Modal || !legalModes(announcement, modes, v.Cards()) {
		return nil, ErrIllegalModes
	}
	if err := checkTargets(g, announcement.TargetInstances(modes), targets, v, 0); err != nil {
		return nil, err
	}
	return modes, nil
}

// legalModes reports whether the modes are some that can be chosen together (700.2, 700.2d), in the order printed, as the source and controller see it.
func legalModes(a model.Announcement, modes []int, v model.View) bool {
	if least, most := a.Number(v); len(modes) < least || len(modes) > most {
		return false
	}
	for i, m := range modes {
		if m < 0 || m >= len(a.Modes) || (i > 0 && (m < modes[i-1] || (m == modes[i-1] && !a.MoreThanOnce))) {
			return false
		}
	}
	return true
}

// checkTargets returns why the targets chosen for the instances of the word "target" aren't legal (601.2c), if they aren't, as the source and controller see them.
// The spell or ability is the one on the stack, or 0 if it isn't there yet.
func checkTargets(g fitting, instances []model.TargetInstance, targets [][]model.Target, v Sight, spell model.ObjectID) error {
	if len(targets) != len(instances) {
		return ErrWrongNumberOfTargets
	}
	for i, instance := range instances {
		if least, most := instance.Number(v.Cards()); len(targets[i]) < least || len(targets[i]) > most {
			return ErrWrongNumberOfTargets
		}
		for j, t := range targets[i] {
			if !IsLegalTarget(g, instance, t, v, spell) || slices.Contains(targets[i][:j], t) { // 115.3
				return ErrIllegalTarget
			}
		}
	}
	return nil
}

// IsLegalTarget reports whether the target fits the instance of the word "target" of a spell or ability (115.1), as its source and controller see it,
// and isn't that spell or ability itself (115.5).
func IsLegalTarget(g fitting, instance model.TargetInstance, t model.Target, v Sight, spell model.ObjectID) bool {
	if t.Object != 0 && t.Object == spell {
		return false
	}
	for i := range instance.AnyOf {
		if fits(g, &instance.AnyOf[i], t, v) {
			return true
		}
	}
	return false
}

// fits reports whether the target fits the spec of a spell or ability (115.1), as its source and controller see it,
// and isn't a permanent or a player that can't be its target: one with shroud (702.18a) or protection from the source (702.16b), or with hexproof, a permanent when an opponent of its controller controls the spell or ability (702.11b),
// or a player when an opponent of theirs does (702.11c).
func fits(g fitting, spec *model.TargetSpec, t model.Target, v Sight) bool {
	switch spec.Kind {
	case model.TargetKindPermanent:
		return g.IsPermanent(t.Object) && v.Matches(&spec.Filter, t.Object) && canBeTargetedBy(g, t.Object, v)
	case model.TargetKindPlayer:
		return t.Object == 0 && g.InGame(t.Player) && spec.Player.Matches(v.Cards(), t.Player) && playerCanBeTargetedBy(g, t.Player, v.Cards().You())
	case model.TargetKindSpell:
		return g.IsOnStack(t.Object) && !g.IsAbility(t.Object) && v.Matches(&spec.Filter, t.Object)
	case model.TargetKindAbility:
		return g.IsOnStack(t.Object) && g.IsAbility(t.Object) && v.Matches(&spec.Filter, t.Object)
	case model.TargetKindCard:
		return g.Exists(t.Object) && g.Zone(t.Object) == spec.Zone && v.Matches(&spec.Filter, t.Object)
	default:
		return false
	}
}

// canBeTargetedBy reports whether the permanent can be the target of the spell or ability whose source and controller see the game:
// not if it has shroud (702.18a) or protection from the source (702.16b), nor if an opponent of the controller controls it and it has hexproof (702.11b),
// or hexproof from a color the spell or source is (702.11d).
func canBeTargetedBy(g permanentShielding, id model.ObjectID, v Sight) bool {
	c := g.Characteristics(id)
	source, you := v.Cards().Source(), v.Cards().You()
	switch {
	case c.Keywords.Has(model.KeywordShroud) || c.ProtectedFrom(source, v):
		return false
	case g.Controller(id) == you:
		return true
	}
	return !c.Keywords.Has(model.KeywordHexproof) && !c.HexproofFrom(v.Cards().Object(source).Colors()) // 105.2
}

// playerCanBeTargetedBy reports whether the player can be the target of a spell or ability that player you controls: not if they have shroud (702.18a),
// nor if they have hexproof and you is an opponent of theirs (702.11c).
func playerCanBeTargetedBy(g playerShielding, p, you model.PlayerID) bool {
	k := g.PlayerKeywords(p)
	return !k.Has(model.KeywordShroud) && (p == you || !k.Has(model.KeywordHexproof))
}

// AnnounceAsPut has player p choose, as they put the ability on the stack, its modes then their targets (603.3c-d, 601.2c-d), and gives it those;
// false if no mode is chosen, or there is no legal choice, for which the ability is removed from the stack.
func AnnounceAsPut(g announcingAsPut, id model.ObjectID, a model.Announcement, p model.PlayerID) bool {
	modes, targets, ok := ChooseAnnounced(g, id, optionsFor(g, a, g.SightOf(id), id), p)
	if ok {
		SetChoices(g, id, modes, targets)
	}
	return ok
}

// Options returns what can be chosen for a spell or ability that isn't on the stack yet, as its source, read in the state as ([Announce]), and you, its controller,
// see it with the value of X (601.2b-c, 602.2b).
func Options(g offering, a model.Announcement, source model.ObjectID, as layers.ObjectState, you model.PlayerID, x int) choosing.Options {
	return optionsFor(g, a, g.Sight(source, as, you, x), 0)
}

// optionsFor returns what can be chosen for a spell or ability, as its source and controller see it: the modes that can be, with the legal targets for each.
// The spell or ability is the one on the stack, or 0 if it isn't there yet.
func optionsFor(g finding, a model.Announcement, v Sight, spell model.ObjectID) choosing.Options {
	least, most := a.Number(v.Cards())
	o := choosing.Options{Least: least, Most: most, MoreThanOnce: a.MoreThanOnce}
modes:
	for i, m := range a.Modes {
		option := choosing.ModeOption{Mode: i, Text: m.Text}
		for _, instance := range m.Targets {
			candidates := legalTargets(g, instance, v, spell)
			least, most := instance.Number(v.Cards())
			if len(candidates) < least {
				continue modes // 700.2a-b
			}
			option.Targets = append(option.Targets, choosing.TargetOptions{Least: least, Most: most, Candidates: candidates})
		}
		o.Modes = append(o.Modes, option)
	}
	return o
}

// legalTargets returns the legal targets for the instance of the word "target" of a spell or ability (115.1), as its source and controller see it: players in turn order,
// permanents in the order they entered the battlefield, spells and abilities from the bottom of the stack up, then cards.
func legalTargets(g finding, instance model.TargetInstance, v Sight, spell model.ObjectID) []model.Target {
	var all []model.Target
	add := func(ids []model.ObjectID) {
		for _, id := range ids {
			all = append(all, model.TargetObject(id))
		}
	}
	has := func(kinds ...model.TargetKind) bool {
		return slices.ContainsFunc(instance.AnyOf, func(s model.TargetSpec) bool { return slices.Contains(kinds, s.Kind) })
	}
	if has(model.TargetKindPlayer) {
		for p := range g.Count() {
			all = append(all, model.TargetPlayer(p))
		}
	}
	if has(model.TargetKindPermanent) {
		add(g.Battlefield())
	}
	if has(model.TargetKindSpell, model.TargetKindAbility) {
		add(g.Stack())
	}
	if has(model.TargetKindCard) {
		for p := range g.Count() {
			add(g.Graveyard(p))
		}
		add(g.Exiled())
	}
	return slices.DeleteFunc(all, func(t model.Target) bool { return !IsLegalTarget(g, instance, t, v, spell) })
}

// ChooseAnnounced has the player choose, among the options, the modes and targets of the spell or ability they put on the stack (601.2b-c, 603.3c-d);
// ok is false if no mode is chosen, or none can be.
func ChooseAnnounced(g choiceAsking, id model.ObjectID, o choosing.Options, p model.PlayerID) (modes []int, targets [][]model.Target, ok bool) {
	if len(o.Modes) == 0 || (!o.MoreThanOnce && len(o.Modes) < o.Least) {
		return nil, nil, false
	}
	most := o.Most
	if !o.MoreThanOnce {
		most = min(most, len(o.Modes))
	}
	chosen := []choosing.Option{{}}
	if len(o.Modes) > 1 || o.Least != 1 || most != 1 {
		c := choosing.Choice{Player: p, Object: id, Purpose: model.Purpose{Action: model.ActionChooseMode}, Least: o.Least, Most: most, MoreThanOnce: o.MoreThanOnce}
		for i, m := range o.Modes {
			c.Options = append(c.Options, choosing.Option{Kind: choosing.OptionKindText, Number: i, Text: m.Text})
		}
		chosen = g.Choose(c)
	}
	slices.SortFunc(chosen, func(a, b choosing.Option) int { return cmp.Compare(a.Number, b.Number) }) // the order printed
	for _, m := range chosen {
		mode := o.Modes[m.Number]
		modes = append(modes, mode.Mode)
		for _, t := range mode.Targets {
			targets = append(targets, chooseTargets(g, id, t, mode.Text, p))
		}
	}
	return modes, targets, len(modes) > 0
}

// chooseTargets has the player choose the targets for an instance of the word "target" of the spell or ability they put on the stack, in the mode with the text.
func chooseTargets(g choiceAsking, id model.ObjectID, t choosing.TargetOptions, text string, p model.PlayerID) []model.Target {
	c := choosing.Choice{Player: p, Object: id, Purpose: model.Purpose{Action: model.ActionTarget}, Text: text, Least: t.Least, Most: min(t.Most, len(t.Candidates))}
	for _, candidate := range t.Candidates {
		c.Options = append(c.Options, choosing.TargetOption(candidate))
	}
	var targets []model.Target
	for _, o := range g.Choose(c) {
		targets = append(targets, choosing.TargetOf(o))
	}
	return targets
}

// SetChoices gives the spell or ability on the stack the modes chosen (601.2b, 603.3c) and makes the objects and players chosen its targets (601.2c, 603.3d),
// recording each object becoming a target as an event, once for an object chosen for several instances of the word "target".
func SetChoices(g choicesSetting, id model.ObjectID, modes []int, targets [][]model.Target) {
	g.SetChosen(id, modes, targets)
	RecordTargeted(g, id)
}

// RecordTargeted records each object the spell or ability on the stack targets becoming its target as an event (601.2c, 603.3d),
// once for an object chosen for several instances of the word "target".
func RecordTargeted(g targetedRecording, id model.ObjectID) {
	all := slices.Concat(g.ChosenTargets(id)...)
	g.BeginSimultaneous()
	for i, t := range all {
		if t.Object != 0 && !slices.ContainsFunc(all[:i], func(o model.Target) bool { return o.Object == t.Object }) {
			g.Record(model.BecameTarget{Object: t.Object, Of: id})
		}
	}
	g.EndSimultaneous()
}

// Targets returns the targets of the spell or ability on the stack, in the order of the instances of the word "target" in its text; nil for an object that isn't on the stack or has no target.
func Targets(g targetsReading, id model.ObjectID) []model.Target {
	if !g.IsOnStack(id) {
		return nil
	}
	return slices.Concat(g.ChosenTargets(id)...)
}

// Modes returns the modes chosen for the modal spell or ability on the stack (700.2), by index and in the order printed; nil for an object that isn't on the stack or isn't modal.
func Modes(g modesReading, id model.ObjectID) []int {
	if !g.IsOnStack(id) {
		return nil
	}
	ability := g.Ability(id)
	if ability == nil {
		ability = g.TargetingIn(g.Characteristics(id))
	}
	if !ability.Announcement(g.Triggering(id)).Modal {
		return nil
	}
	return slices.Clone(g.ChosenModes(id))
}
