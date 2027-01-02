// Package targeting has the modes and targets of a spell or ability, and the divisions among those, chosen as it is put on the stack (601.2b-d, 602.2b, 603.3c-d), among those that are legal (115.1),
// and tells which are (115, 702.11, 702.16b, 702.18). It keeps nothing: the choices are those of the object on the stack.
// It reads and writes the state the mechanics share, and asks for what is another's through [Asks].
package targeting

import (
	"cmp"
	"errors"
	"math/rand/v2"
	"slices"

	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/choosing"
	"mtg-engine/engine/internal/eventbatch"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/world"
	"mtg-engine/model"
)

// ErrWrongNumberOfTargets is returned when a player casts a spell or activates an ability choosing more or fewer targets than an instance of the word "target" in its text allows,
// or targets for more or fewer instances than there are in the modes chosen (601.2c).
var ErrWrongNumberOfTargets = errors.New("wrong number of targets")

// ErrIllegalTarget is returned when a player casts a spell or activates an ability choosing a target that doesn't fit what it can target (115.1, 601.2c),
// the same target twice for an instance of the word "target" (115.3), or two targets of one opponent for an instance with a target for each.
var ErrIllegalTarget = errors.New("illegal target")

// ErrIllegalDivision is returned when a player casts a spell or activates an ability announcing a division that can't be: of an amount other than the one divided,
// one that gives a target less than 1, or of a number of shares other than that of its targets (601.2d).
var ErrIllegalDivision = errors.New("illegal division")

// ErrIllegalModes is returned when a player casts a spell or activates an ability choosing modes that can't be chosen: too few or too many (700.2), one that isn't a mode,
// one twice (700.2d), or any for a spell or ability that isn't modal.
var ErrIllegalModes = errors.New("illegal choice of modes")

// Sight is the game as a source and its controller see it, as targeting asks it.
type Sight interface {
	Cards() model.View // the same, as the abilities and filters of cards are given it
	Matches(f *model.ObjectFilter, id model.ObjectID) bool
}

// Asks is what targeting asks of the others.
type Asks interface {
	eventbatch.Closing
	// Sight is the game as the source sees it for the player, with the value of X, the source read in the state as, the spell it is cast as (601.2a, 601.3e),
	// or as it is for the zero state.
	Sight(source model.ObjectID, as layers.ObjectState, you model.PlayerID, x int) Sight
	SightOf(id model.ObjectID) Sight                      // as the source and controller of a spell or ability on the stack see it
	TargetingIn(c layers.Characteristics) objects.OnStack // what a spell with the characteristics targets as it is cast
	Choose(c choices.Choice) []choices.Option             // the driver
	Random() *rand.Rand                                   // the game's only random source
}

// Announce returns the modes of the spell the player casts or the ability they activate, as it keeps them, or why they, the targets chosen or the division aren't legal (601.2b-d),
// with x the value announced for X. They are the modes given, or the only one of what isn't modal, for which none is given.
// The source is the card cast, read in the state it is cast in, as, or the source of the ability, and the ability is cardtext.NoAbility for a spell whose card has no spell ability.
func Announce(w *world.State, g Asks, source model.ObjectID, as layers.ObjectState, ability objects.OnStack, x int, modes []int, targets [][]model.Target, division [][]int, p model.PlayerID) ([]int, error) {
	v := g.Sight(source, as, p, x)
	announcement := ability.Announcement(nil)
	if !announcement.Modal && len(modes) == 0 {
		modes = []int{0}
	} else if !announcement.Modal || !legalModes(announcement, modes, v.Cards()) {
		return nil, ErrIllegalModes
	}
	instances := announcement.TargetInstances(modes)
	if err := checkTargets(w, instances, targets, v, 0); err != nil {
		return nil, err
	}
	if err := checkDivision(instances, targets, division, v.Cards()); err != nil {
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
func checkTargets(w *world.State, instances []model.TargetInstance, targets [][]model.Target, v Sight, spell model.ObjectID) error {
	if len(targets) != len(instances) {
		return ErrWrongNumberOfTargets
	}
	for i, instance := range instances {
		if least, most := number(instance, v.Cards()); len(targets[i]) < least || len(targets[i]) > most {
			return ErrWrongNumberOfTargets
		}
		for j, t := range targets[i] {
			if !IsLegalTarget(w, instance, t, v, spell) || slices.Contains(targets[i][:j], t) || // 115.3
				instance.ForEachOpponent && ofOneOpponentAs(v.Cards(), instance, t, targets[i][:j]) {
				return ErrIllegalTarget
			}
		}
		chosen := choices.TargetOptions{Other: instance.Other(), Candidates: targets[i]}
		if len(chosen.Open(targets[:i])) < len(targets[i]) { // "other" than those of the instances before (601.2c)
			return ErrIllegalTarget
		}
	}
	return nil
}

// number returns at least and at most how many targets are chosen for the instance of the word "target" (601.2c): each target of one that divides an amount
// receiving at least 1 of it, no more of them than the amount (601.2d).
func number(instance model.TargetInstance, v model.View) (least, most int) {
	least, most = instance.Number(v)
	if amount, divided := instance.Divided(v); divided {
		most = min(most, amount)
	}
	return least, most
}

// checkDivision returns why the division announced among the targets, legal ones, isn't legal (601.2d), if it isn't, as the source and controller see it:
// for each instance of the word "target", what each of its targets receives of the amount it divides, at least 1, all of it if it has targets;
// nothing for an instance that divides nothing. A nil division divides nothing.
func checkDivision(instances []model.TargetInstance, targets [][]model.Target, division [][]int, v model.View) error {
	if division != nil && len(division) != len(targets) {
		return ErrIllegalDivision
	}
	for i, instance := range instances {
		var shares []int
		if division != nil {
			shares = division[i]
		}
		amount, divided := instance.Divided(v)
		if !divided || len(targets[i]) == 0 {
			amount = 0
		}
		if amount > 0 && len(shares) != len(targets[i]) {
			return ErrIllegalDivision
		}
		for _, share := range shares {
			if share < 1 || share > amount {
				return ErrIllegalDivision
			}
			amount -= share
		}
		if amount != 0 {
			return ErrIllegalDivision
		}
	}
	return nil
}

// IsLegalTarget reports whether the target fits the instance of the word "target" of a spell or ability (115.1), as its source and controller see it,
// and isn't that spell or ability itself (115.5). Of an instance with a target for each opponent, it is that of an opponent.
func IsLegalTarget(w *world.State, instance model.TargetInstance, t model.Target, v Sight, spell model.ObjectID) bool {
	if t.Object != 0 && t.Object == spell {
		return false
	}
	for i := range instance.AnyOf {
		if fits(w, &instance.AnyOf[i], t, v) {
			return !instance.ForEachOpponent || ofAnOpponent(v.Cards(), instance, t)
		}
	}
	return false
}

// fits reports whether the target fits the spec of a spell or ability (115.1), as its source and controller see it,
// and isn't a permanent or a player that can't be its target: one with shroud (702.18a) or protection from the source (702.16b), or with hexproof, a permanent when an opponent of its controller controls the spell or ability (702.11b),
// or a player when an opponent of theirs does (702.11c).
func fits(w *world.State, spec *model.TargetSpec, t model.Target, v Sight) bool {
	switch spec.Kind {
	case model.TargetKindPermanent:
		return w.IsPermanent(t.Object) && v.Matches(&spec.Filter, t.Object) && canBeTargetedBy(w, t.Object, v)
	case model.TargetKindPlayer:
		return t.Object == 0 && w.InGame(t.Player) && spec.Player.Matches(v.Cards(), t.Player) && playerCanBeTargetedBy(w, t.Player, v.Cards().Source(), v.Cards().You())
	case model.TargetKindSpell:
		return isOnStack(w, t.Object) && !w.Objects.IsAbility(t.Object) && v.Matches(&spec.Filter, t.Object)
	case model.TargetKindAbility:
		return isOnStack(w, t.Object) && w.Objects.IsAbility(t.Object) && v.Matches(&spec.Filter, t.Object)
	case model.TargetKindTriggeredAbility:
		return isOnStack(w, t.Object) && w.Objects.IsAbility(t.Object) && w.Objects.Object(t.Object).Triggering() != nil && v.Matches(&spec.Filter, t.Object)
	case model.TargetKindCard:
		return w.Exists(t.Object) && w.Zone(t.Object) == spec.Zone && v.Matches(&spec.Filter, t.Object)
	default:
		return false
	}
}

// announcementOf returns what is chosen of the spell or ability on the stack, whose characteristics are c.
func announcementOf(w *world.State, g Asks, id model.ObjectID, c layers.Characteristics) model.Announcement {
	ability := w.Objects.Object(id).Ability()
	if ability == nil {
		ability = g.TargetingIn(c)
	}
	return ability.Announcement(w.Objects.Object(id).Triggering())
}

// isOnStack reports whether the object is a spell or ability on the stack.
func isOnStack(w *world.State, id model.ObjectID) bool {
	return w.Objects.InZone(id, model.ZoneStack, 0)
}

// canBeTargetedBy reports whether the permanent can be the target of the spell or ability whose source and controller see the game:
// not if it has shroud (702.18a) or protection from the source (702.16b), nor if an opponent of the controller controls it and it has hexproof (702.11b),
// or hexproof from a color the spell or source is (702.11d).
func canBeTargetedBy(w *world.State, id model.ObjectID, v Sight) bool {
	c := w.Characteristics(id)
	source, you := v.Cards().Source(), v.Cards().You()
	switch {
	case c.Keywords.Has(model.KeywordShroud) || c.ProtectedFrom(source, v):
		return false
	case w.Controller(id) == you:
		return true
	}
	return !c.Keywords.Has(model.KeywordHexproof) && !c.HexproofFrom(v.Cards().Object(source).Colors) // 105.2
}

// playerCanBeTargetedBy reports whether the player can be the target of a spell or ability that player you controls: not if they have shroud (702.18a),
// nor if they have hexproof and you is an opponent of theirs (702.11c), nor if they have protection from the source (702.16b).
func playerCanBeTargetedBy(w *world.State, p model.PlayerID, source model.ObjectID, you model.PlayerID) bool {
	if w.Effects.ProtectedFrom(w, p, source) {
		return false
	}
	k := w.Effects.PlayerKeywords(w, p)
	return !k.Has(model.KeywordShroud) && (p == you || !k.Has(model.KeywordHexproof))
}

// AnnounceAsPut has player p choose, as they put the ability on the stack, its modes, their targets and the divisions among them (603.3c-d, 601.2c-d), and gives it those.
// The game chooses instead, with its seeded source, the targets the announcement says are chosen at random and its one mode if that is ([model.Announcement.ModesAtRandom]).
// It returns false if no mode is chosen, or there is no legal choice, for which the ability is removed from the stack. Of an ability that chooses a mode not chosen before,
// in the turn or at all, those its ability already had chosen can't be, and those chosen now are noted, whether or not it goes on to resolve (700.2b).
func AnnounceAsPut(w *world.State, g Asks, id model.ObjectID, a model.Announcement, p model.PlayerID) bool {
	v := g.SightOf(id)
	o := optionsFor(w, a, v, id)
	if a.Limit != model.ModeLimitNone {
		ability, turn := w.Objects.SourceAbility(id), w.Turn.Number()
		o.Modes = slices.DeleteFunc(o.Modes, func(m choices.ModeOption) bool { return w.Objects.ModeChosen(ability, m.Mode, a.Limit, turn) })
	}
	modes, targets, division, ok := chooseAnnounced(g, id, o, p, a, a.ModesAtRandom(v.Cards()))
	if !ok || len(modes) == 0 {
		return false // 700.2b: of a spell or an activated ability no mode may be chosen, of a triggered one it removes it
	}
	if a.Limit != model.ModeLimitNone {
		for _, m := range modes {
			w.Objects.MarkModeChosen(w.Objects.SourceAbility(id), m, a.Limit, w.Turn.Number())
		}
	}
	SetChoices(w, g, id, modes, targets, division)
	return true
}

// Options returns what can be chosen for a spell or ability that isn't on the stack yet, as its source, read in the state as ([Announce]), and you, its controller,
// see it with the value of X (601.2b-c, 602.2b).
func Options(w *world.State, g Asks, a model.Announcement, source model.ObjectID, as layers.ObjectState, you model.PlayerID, x int) choices.Options {
	return optionsFor(w, a, g.Sight(source, as, you, x), 0)
}

// optionsFor returns what can be chosen for a spell or ability, as its source and controller see it: the modes that can be, with the legal targets for each.
// The spell or ability is the one on the stack, or 0 if it isn't there yet.
func optionsFor(w *world.State, a model.Announcement, v Sight, spell model.ObjectID) choices.Options {
	least, most := a.Number(v.Cards())
	o := choices.Options{Least: least, Most: most, MoreThanOnce: a.MoreThanOnce}
modes:
	for i, m := range a.Modes {
		option := choices.ModeOption{Mode: i, Text: m.Text}
		for _, instance := range m.Targets {
			candidates := legalTargets(w, instance, v, spell)
			least, most := number(instance, v.Cards())
			if len(candidates) < least {
				continue modes // 700.2a-b
			}
			divide, _ := instance.Divided(v.Cards())
			t := choices.TargetOptions{Least: least, Most: most, Candidates: candidates, Divide: divide, Other: instance.Other()}
			if instance.ForEachOpponent {
				t = oneForEachOpponent(v.Cards(), instance, t)
			}
			option.Targets = append(option.Targets, t)
		}
		o.Modes = append(o.Modes, option)
	}
	return o
}

// legalTargets returns the legal targets for the instance of the word "target" of a spell or ability (115.1), as its source and controller see it: players in turn order,
// permanents in the order they entered the battlefield, spells and abilities from the bottom of the stack up, then cards.
func legalTargets(w *world.State, instance model.TargetInstance, v Sight, spell model.ObjectID) []model.Target {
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
		for p := range w.Count() {
			all = append(all, model.TargetPlayer(p))
		}
	}
	if has(model.TargetKindPermanent) {
		add(w.Battlefield())
	}
	if has(model.TargetKindSpell, model.TargetKindAbility, model.TargetKindTriggeredAbility) {
		add(w.Objects.Stack())
	}
	if has(model.TargetKindCard) {
		for p := range w.Count() {
			add(w.Graveyard(p))
		}
		add(w.Objects.Exiled())
	}
	if instance.ForEachOpponent && ofPermanents(instance) {
		for i := range all {
			all[i].Player = v.Cards().Object(all[i].Object).Controller
		}
	}
	return slices.DeleteFunc(all, func(t model.Target) bool { return !IsLegalTarget(w, instance, t, v, spell) })
}

// ChooseAnnounced has the player choose, among the options, the modes and targets of the spell or ability they put on the stack, then announce the divisions
// among the targets (601.2b-d, 603.3c-d), the division being nil if nothing is divided; ok is false if fewer modes can be chosen than required.
func ChooseAnnounced(g Asks, id model.ObjectID, o choices.Options, p model.PlayerID) (modes []int, targets [][]model.Target, division [][]int, ok bool) {
	return chooseAnnounced(g, id, o, p, model.Announcement{}, false)
}

// chooseAnnounced is [ChooseAnnounced] for a triggered ability of the announcement, some of whose choices the game may make at random:
// the targets the announcement says, and the one mode if oneModeAtRandom.
func chooseAnnounced(g Asks, id model.ObjectID, o choices.Options, p model.PlayerID, a model.Announcement, oneModeAtRandom bool) (modes []int, targets [][]model.Target, division [][]int, ok bool) {
	if !choosing.Announceable(o) {
		return nil, nil, nil, false
	}
	most := o.Most
	if !o.MoreThanOnce {
		most = min(most, len(o.Modes))
	}
	chosen := []choices.Option{{}}
	switch {
	case len(o.Modes) == 0:
		chosen = nil // none can be chosen, and none is required
	case oneModeAtRandom:
		chosen = []choices.Option{{Number: g.Random().IntN(len(o.Modes))}}
	case len(o.Modes) > 1 || o.Least != 1 || most != 1:
		c := choices.Choice{Player: p, Object: id, Purpose: model.Purpose{Action: model.ActionChooseMode}, Least: o.Least, Most: most, MoreThanOnce: o.MoreThanOnce}
		for i, m := range o.Modes {
			c.Options = append(c.Options, choices.Option{Kind: choices.OptionKindText, Number: i, Text: m.Text})
		}
		chosen = g.Choose(c)
	}
	slices.SortFunc(chosen, func(a, b choices.Option) int { return cmp.Compare(a.Number, b.Number) }) // the order printed
	var instances []choices.TargetOptions
	var texts []string // of the mode of each instance
	for _, m := range chosen {
		mode := o.Modes[m.Number]
		modes = append(modes, mode.Mode)
		for i, t := range mode.Targets {
			t.Candidates = t.Open(targets)
			if mode.Mode < len(a.Modes) && a.Modes[mode.Mode].Targets[i].AtRandom() {
				targets = append(targets, []model.Target{t.Candidates[g.Random().IntN(len(t.Candidates))]})
			} else {
				targets = append(targets, chooseTargets(g, id, t, mode.Text, p))
			}
			instances, texts = append(instances, t), append(texts, mode.Text)
		}
	}
	// 601.2d: once every target is chosen (601.2c).
	for i, t := range instances {
		if t.Divide == 0 || len(targets[i]) == 0 {
			continue
		}
		if division == nil {
			division = make([][]int, len(targets))
		}
		division[i] = chooseDivision(g, id, t.Divide, targets[i], texts[i], p)
	}
	return modes, targets, division, true
}

// chooseDivision has the player announce how the amount is divided among the targets of an instance of the word "target", each receiving at least 1 (601.2d),
// in the mode with the text: each time a target is chosen gives it 1. They are asked only if it can be divided in more than one way.
func chooseDivision(g Asks, id model.ObjectID, amount int, targets []model.Target, text string, p model.PlayerID) []int {
	if len(targets) == amount {
		return slices.Repeat([]int{1}, amount)
	}
	c := choices.Choice{Player: p, Object: id, Purpose: model.Purpose{Action: model.ActionDivide}, Text: text, Least: amount, Most: amount, MoreThanOnce: true}
	for _, t := range targets {
		c.Options = append(c.Options, choosing.TargetOption(t))
	}
	shares := make([]int, len(targets))
	for _, o := range g.Choose(c) {
		shares[targetOfOption(targets, o)]++
	}
	return shares
}

// LegalDivision reports whether the options of the indexes, the targets an amount is divided among, give each at least 1 (601.2d).
func LegalDivision(c *choices.Choice, chosen []int) bool {
	for i := range c.Options {
		if !slices.Contains(chosen, i) {
			return false
		}
	}
	return true
}

// chooseTargets has the player choose the targets for an instance of the word "target" of the spell or ability they put on the stack, in the mode with the text.
func chooseTargets(g Asks, id model.ObjectID, t choices.TargetOptions, text string, p model.PlayerID) []model.Target {
	c := choices.Choice{Player: p, Object: id, Purpose: model.Purpose{Action: model.ActionTarget}, Text: text, Least: t.Least, Most: min(t.Most, len(t.Candidates)), Opponents: t.Opponents}
	for _, candidate := range t.Candidates {
		c.Options = append(c.Options, choosing.TargetOption(candidate))
	}
	var targets []model.Target
	for _, o := range g.Choose(c) {
		targets = append(targets, t.Candidates[targetOfOption(t.Candidates, o)])
	}
	return targets
}

// targetOfOption returns the index, among the targets, of the one of the object or player the option is: the option of an object doesn't hold the player of its
// target ([model.Target.Player]), so the option can't be turned back into the target.
func targetOfOption(targets []model.Target, o choices.Option) int {
	return slices.IndexFunc(targets, func(t model.Target) bool { return choosing.TargetOption(t) == o })
}

// SetChoices gives the spell or ability on the stack the modes chosen (601.2b, 603.3c), the division announced (601.2d) and makes the objects and players chosen its targets (601.2c, 603.3d),
// recording each object becoming a target as an event, once for an object chosen for several instances of the word "target".
func SetChoices(w *world.State, g eventbatch.Closing, id model.ObjectID, modes []int, targets [][]model.Target, division [][]int) {
	w.Objects.SetChoices(id, modes, targets, division)
	RecordTargeted(w, g, id)
}

// RecordTargeted records each object the spell or ability on the stack targets becoming its target as an event (601.2c, 603.3d),
// once for an object chosen for several instances of the word "target". A copy may keep a target that no longer exists (707.10), which nothing becomes (400.7).
func RecordTargeted(w *world.State, g eventbatch.Closing, id model.ObjectID) {
	all := slices.Concat(chosenTargets(w, id)...)
	w.Begin()
	for i, t := range all {
		if w.Exists(t.Object) && !slices.ContainsFunc(all[:i], func(o model.Target) bool { return o.Object == t.Object }) {
			w.Record(model.BecameTarget{Object: t.Object, Of: id}, g)
		}
	}
	w.End(g)
}

// chosenTargets returns the targets of the spell or ability on the stack, by instance of the word "target".
func chosenTargets(w *world.State, id model.ObjectID) [][]model.Target {
	return w.Objects.Object(id).Cast().Targets
}

// chosenModes returns the modes chosen for the spell or ability on the stack.
func chosenModes(w *world.State, id model.ObjectID) []int {
	return w.Objects.Object(id).Cast().Modes
}

// Targets returns the targets of the spell or ability on the stack, in the order of the instances of the word "target" in its text; nil for an object that isn't on the stack or has no target.
func Targets(w *world.State, id model.ObjectID) []model.Target {
	if !isOnStack(w, id) {
		return nil
	}
	return slices.Concat(chosenTargets(w, id)...)
}

// Modes returns the modes chosen for the modal spell or ability on the stack (700.2), by index and in the order printed; nil for an object that isn't on the stack or isn't modal.
// c is the characteristics of the object, which tell what a spell's modes are.
func Modes(w *world.State, g Asks, id model.ObjectID, c layers.Characteristics) []int {
	if !isOnStack(w, id) {
		return nil
	}
	if !announcementOf(w, g, id, c).Modal {
		return nil
	}
	return slices.Clone(chosenModes(w, id))
}
