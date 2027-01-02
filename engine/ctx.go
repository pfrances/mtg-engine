package engine

import (
	"fmt"
	"slices"

	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/attaching"
	"mtg-engine/engine/internal/choosing"
	"mtg-engine/engine/internal/counters"
	"mtg-engine/engine/internal/damage"
	"mtg-engine/engine/internal/discarding"
	"mtg-engine/engine/internal/doublefaced"
	"mtg-engine/engine/internal/ending"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/libraries"
	"mtg-engine/engine/internal/lifechange"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/paying"
	"mtg-engine/engine/internal/permanents"
	"mtg-engine/engine/internal/priority"
	"mtg-engine/engine/internal/replacement"
	"mtg-engine/engine/internal/zonechange"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// view is the game as an ability of the source sees it, for its controller.
type view struct {
	g      *Game
	source model.ObjectID
	// sourceBecame is what [view.SourceBecame] returns.
	sourceBecame model.ObjectID
	you          model.PlayerID
	x            int // the value of X (107.3)
	paid         []model.ObjectID
	convoked     []model.ObjectID
	// table is, while the layers apply, the objects as they have made them so far, which the view reads rather than compute them again.
	table []layers.Row
	// asIf is an object as it would exist, which the view reads it as: a permanent that would enter the battlefield, while the replacement effects apply to an event
	// about it, or an attachment as the attaching reads it (614.12); nil otherwise.
	// It is also the card a player casts as the spell it would be, as its targets are chosen (601.3e).
	// Its characteristics, if nil, are those of its state, computed as they are first read.
	asIf *layers.Row
	// over is, for the view of a resolution, whether it is over ([resolution.End]): the view then sees nothing of the game.
	over bool
	// tracking is whether a "for as long as" condition reads the view, which loses track of a permanent as it phases out (702.26f, 611.2b).
	tracking bool
}

var _ model.View = (*view)(nil)

func (g *Game) view(source model.ObjectID, you model.PlayerID) *view {
	v := g.viewValue(source, you)
	return &v
}

// viewValue is [Game.view] as a value, for what holds the view within itself or in a local, so that it needn't go to the heap.
func (g *Game) viewValue(source model.ObjectID, you model.PlayerID) view {
	return view{g: g, source: source, you: you}
}

// viewAs returns the game as the source sees it for the player with the value of X, reading the source in the state st.
// For the zero state, it reads the source as it is.
func (g *Game) viewAs(source model.ObjectID, st layers.ObjectState, you model.PlayerID, x int) *view {
	if st.Zone == 0 { // the source is read as it is
		v := g.view(source, you)
		v.x = x
		return v
	}
	v := &struct {
		view

		row layers.Row // within the view's own allocation
	}{view: g.viewValue(source, you)}
	v.x = x
	v.row = layers.Row{ID: source, State: st}
	v.asIf = &v.row
	return &v.view
}

// viewOfTable returns the game as the source sees it for the player while the layers apply to the table ([view.table]), in the view given, one this returned before,
// or in a new one for nil.
func (g *Game) viewOfTable(into model.View, source model.ObjectID, you model.PlayerID, table []layers.Row) model.View {
	v, ok := into.(*view)
	if !ok {
		v = &view{}
	}
	*v = g.viewValue(source, you)
	v.table = table
	return v
}

// viewOf returns the game as the spell or ability on the stack sees it.
func (g *Game) viewOf(id model.ObjectID) *view {
	cast := g.world.Objects.Object(id).Cast()
	v := &view{g: g, source: g.source(id), you: g.controller(id), x: cast.X, paid: cast.Paid, convoked: cast.Convoked}
	if t := g.world.Objects.Object(id).Triggering(); t != nil && t.SourceLeftItsZone(v.source) {
		v.sourceBecame, _ = g.foundAs(v.source) // 400.7e
	}
	return v
}

// foundAs returns the object id became as it left its zone, if it went to a public zone, where it can be found (400.7e, 400.7j).
func (g *Game) foundAs(id model.ObjectID) (model.ObjectID, bool) {
	became := g.world.Objects.Became(id)
	if became == 0 || g.world.Objects.Object(became).Zone.IsHidden() {
		return 0, false
	}
	return became, true
}

// depends has the layers note that what they compute depends on the fact, where the view is theirs ([view.table]):
// what is read outside them is read as it is, and kept nowhere.
func (v *view) depends(f layers.Fact) {
	if v.table != nil {
		v.g.world.Layers.Read(f)
	}
}

func (v *view) You() model.PlayerID          { return v.you }
func (v *view) Source() model.ObjectID       { return v.source }
func (v *view) SourceBecame() model.ObjectID { return v.sourceBecame }
func (v *view) X() int                       { return v.x }

// Became returns the object id became as it left its zone, if in a public zone (400.7j).
func (v *view) Became(id model.ObjectID) (model.ObjectID, bool) {
	if v.over {
		return 0, false
	}
	if v.table != nil && !v.tracking { // the layers aren't told as an object leaves a zone they don't read: what they compute can't read it
		if v.g.checks.Cards {
			v.g.checks.Report(fmt.Errorf("object %d reads what an object became as the layers apply, where the game can't tell", v.source))
		}
		return 0, false
	}
	return v.g.foundAs(id)
}
func (v *view) SpellsCast(spells model.ObjectFilter) int {
	if v.over {
		return 0
	}
	v.depends(layers.SpellsCast)
	return v.g.casting.SpellsCast(v, spells)
}

func (v *view) PermanentsEntered(permanents model.ObjectFilter) int {
	if v.over {
		return 0
	}
	v.depends(layers.PermanentsEntered)
	return v.g.permanents.Entered(v, permanents)
}

func (v *view) PermanentsLeft(permanents model.ObjectFilter) int {
	if v.over {
		return 0
	}
	v.depends(layers.PermanentsLeft)
	return v.g.permanents.Left(v, permanents)
}

func (v *view) PlayersAttackedThisTurn(p model.PlayerID) int {
	if v.over {
		return 0
	}
	return v.g.combat.PlayersAttackedThisTurn(p)
}

func (v *view) PlayersAttackedThisCombat(p model.PlayerID) int {
	if v.over {
		return 0
	}
	return v.g.combat.PlayersAttackedThisCombat(p)
}

func (v *view) AttackersThisCombat(p model.PlayerID) []model.Object {
	if v.over {
		return nil
	}
	if v.table != nil { // the layers aren't told as attackers are declared: what they compute can't read them
		if v.g.checks.Cards {
			v.g.checks.Report(fmt.Errorf("object %d reads the attackers of the combat as the layers apply, where the game can't tell", v.source))
		}
		return nil
	}
	return v.g.combat.AttackersThisCombat(p)
}

func (v *view) CombatDamagedBy(p model.PlayerID, source model.ObjectID) bool {
	if v.over {
		return false
	}
	if v.table != nil { // the layers aren't told as damage is dealt: what they compute can't read it
		if v.g.checks.Cards {
			v.g.checks.Report(fmt.Errorf("object %d reads who was dealt combat damage as the layers apply, where the game can't tell", v.source))
		}
		return false
	}
	return v.g.combat.Damaged(p, source)
}

func (v *view) AttackedDuringLastTurn(attacker, attacked model.PlayerID) bool {
	if v.over {
		return false
	}
	if v.table != nil { // the layers aren't told as a turn ends: what they compute can't read it
		if v.g.checks.Cards {
			v.g.checks.Report(fmt.Errorf("object %d reads who was attacked during a last turn as the layers apply, where the game can't tell", v.source))
		}
		return false
	}
	return v.g.combat.AttackedDuringLastTurn(attacker, attacked)
}

func (v *view) DealtDamageThisTurn(source, permanent model.ObjectID) bool {
	if v.over {
		return false
	}
	if v.table != nil { // the layers aren't told as damage is dealt: what they compute can't read it
		if v.g.checks.Cards {
			v.g.checks.Report(fmt.Errorf("object %d reads who dealt damage to a permanent as the layers apply, where the game can't tell", v.source))
		}
		return false
	}
	return v.g.world.Objects.DamagedBy(permanent, source)
}

func (v *view) AttackedThisTurn(creature model.ObjectID) bool {
	return !v.over && v.g.combat.AttackedThisTurn(creature)
}

func (v *view) EnteredThisTurn(id model.ObjectID) bool {
	return !v.over && v.g.world.Objects.EnteredIn(id, v.g.world.Turn.Number())
}

func (v *view) DiedThisTurn(card model.ObjectID) bool {
	return !v.over && v.g.world.Objects.DiedIn(card, v.g.world.Turn.Number())
}

func (v *view) Step() model.Step {
	if v.over {
		return 0
	}
	v.depends(layers.Steps)
	return v.g.world.Turn.Step()
}

func (v *view) DeclareAttackersStepBegan() bool {
	if v.over {
		return false
	}
	v.depends(layers.Steps)
	return v.g.world.Turn.DeclareAttackersStepBegan()
}

func (v *view) ActivePlayer() model.PlayerID {
	if v.over {
		return 0
	}
	return v.g.world.Turn.Active()
}

func (v *view) TurnsTaken(p model.PlayerID) int {
	if v.over {
		return 0
	}
	v.depends(layers.Steps) // a turn begins with its first step
	return v.g.world.Players.TurnsTaken(p)
}

func (v *view) Attacking(creature model.ObjectID) bool {
	return !v.over && v.g.combat.Attacking(creature)
}

func (v *view) PlayerAttackedBy(creature model.ObjectID) (model.PlayerID, bool) {
	if v.over {
		return 0, false
	}
	return v.g.combat.PlayerAttackedBy(creature)
}

func (v *view) DefendingPlayer(creature model.ObjectID) (model.PlayerID, bool) {
	if v.over {
		return 0, false
	}
	return v.g.combat.DefendingPlayer(creature)
}

func (v *view) Attacked(creature model.ObjectID) (model.Recipient, bool) {
	if v.over {
		return model.Recipient{}, false
	}
	return v.g.combat.Attacked(creature)
}

func (v *view) Goaded(creature model.ObjectID) bool {
	if v.over {
		return false
	}
	// Which creatures are goaded is read from the rules in force, which are read after the layers (613.11): read as they apply, or as a goading says which creatures it goads,
	// it would be read without end.
	if v.table != nil || v.g.tellingGoaded {
		if v.g.checks.Cards {
			v.g.checks.Report(fmt.Errorf("object %d reads whether a creature is goaded as the layers apply or as a goading says which creatures it goads, where the game can't tell", v.source))
		}
		return false
	}
	if w := &v.g.world; w.Objects.Known(creature) && w.Objects.Object(creature).CeasedToExist {
		return w.Objects.Object(creature).LastKnownGoaded // 608.2h
	}
	return v.g.IsGoaded(creature)
}

func (v *view) Paid() []model.ObjectID { return slices.Clone(v.paid) }

func (v *view) Convoked() []model.ObjectID { return slices.Clone(v.convoked) }

func (v *view) Life(p model.PlayerID) int {
	if v.over || !v.g.world.Players.IsPlayer(p) {
		return 0
	}
	v.depends(layers.LifeTotals)
	return v.g.world.Players.Life(p)
}

func (v *view) UnspentMana(p model.PlayerID) (n int) {
	if v.over || !v.g.world.Players.IsPlayer(p) {
		return 0
	}
	v.depends(layers.ManaPools)
	for _, of := range v.g.world.Players.Pool(p) {
		n += of
	}
	return n
}

func (v *view) LifeGained(p model.PlayerID) int {
	if v.over || !v.g.world.Players.IsPlayer(p) {
		return 0
	}
	v.depends(layers.LifeTotals)
	return v.g.world.Players.LifeGained(p)
}

func (v *view) LifeLost(p model.PlayerID) int {
	if v.over || !v.g.world.Players.IsPlayer(p) {
		return 0
	}
	v.depends(layers.LifeTotals)
	return v.g.world.Players.LifeLost(p)
}

func (v *view) CardsDiscarded(p model.PlayerID) int {
	if v.over || !v.g.world.Players.IsPlayer(p) {
		return 0
	}
	v.depends(layers.Discards)
	return v.g.world.Players.Discarded(p)
}

func (v *view) DamageDealtTo(p model.PlayerID) int {
	if v.over || !v.g.world.Players.IsPlayer(p) {
		return 0
	}
	v.depends(layers.DamageToPlayers)
	return v.g.world.Players.DamageDealtTo(p)
}

func (v *view) StartingLife() int {
	if v.over {
		return 0
	}
	return v.g.format.StartingLife(v.g.PlayerCount()) // 103.4
}

func (v *view) PoisonCounters(p model.PlayerID) int {
	if v.over {
		return 0
	}
	return counters.Poison(&v.g.world, p)
}

func (v *view) Permanents(f model.ObjectFilter) []model.ObjectID {
	return v.matching(v.g.world.Objects.Battlefield(), &f)
}

// CanBeAttached reads the table while the layers apply (see [view.table]): the attachment and the permanent as the layers have made them so far, "you" in the enchant ability being
// the controller the table gives the attachment, or its owner's state if it is no permanent. What isn't a row of the table isn't on the battlefield, and can't be enchanted.
func (v *view) CanBeAttached(attachment, to model.ObjectID) bool {
	if v.over || !v.g.world.Objects.Known(attachment) {
		return false
	}
	if v.table == nil {
		return attaching.CanBeAttached(&v.g.world, (*asks)(v.g), attachment, to)
	}
	rows := func(id model.ObjectID) *layers.Row {
		if i := slices.IndexFunc(v.table, func(r layers.Row) bool { return r.ID == id }); i >= 0 {
			return &v.table[i]
		}
		return nil
	}
	a, on := rows(attachment), rows(to)
	if on == nil || attachment == to {
		return false
	}
	if a == nil {
		c := v.g.characteristicsIn(attachment, v.g.world.Layers.OwnState(&v.g.world, attachment))
		a = &layers.Row{ID: attachment, State: v.g.world.Layers.OwnState(&v.g.world, attachment), Characteristics: &c}
	}
	as := &view{g: v.g, source: attachment, you: a.State.Controller, table: v.table, asIf: a}
	return attaching.CanBeAttachedAs((*attachingView)(as), attachment, a.Characteristics, on.Characteristics, to)
}

func (v *view) Commanders(p model.PlayerID) []model.ObjectID {
	if v.over || !v.g.world.Players.IsPlayer(p) {
		return nil
	}
	v.depends(layers.Commanders)
	return v.g.world.Objects.CommanderObjects(p)
}

func (v *view) Graveyard(p model.PlayerID, f model.ObjectFilter) []model.ObjectID {
	if !v.g.world.Players.IsPlayer(p) {
		return nil
	}
	return v.matching(v.g.Graveyard(p), &f)
}

func (v *view) Hand(p model.PlayerID, f model.ObjectFilter) []model.ObjectID {
	v.depends(layers.Hands)
	return v.matching(v.g.Hand(p), &f)
}

// matching returns the objects that match the filter, in a slice of its own.
func (v *view) matching(ids []model.ObjectID, f *model.ObjectFilter) []model.ObjectID {
	var matching []model.ObjectID
	for _, id := range ids {
		if v.matches(f, id) {
			matching = append(matching, id)
		}
	}
	return matching
}

func (v *view) Object(id model.ObjectID) model.Object {
	if v.over || !v.g.world.Objects.Known(id) || v.tracking && v.g.world.Objects.IsPhasedOut(id) {
		return model.Object{}
	}
	if v.asIf != nil && v.asIf.ID == id {
		if v.asIf.Characteristics == nil {
			c := v.g.characteristicsIn(id, v.asIf.State)
			v.asIf.Characteristics = &c
		}
		if v.x > 0 { // only the view of a spell being cast reads its source with an X announced
			return v.spellBeingCast()
		}
		return v.g.world.Objects.ObjectIn(id, v.asIf.Characteristics, v.asIf.State)
	}
	if i := slices.IndexFunc(v.table, func(r layers.Row) bool { return r.ID == id }); i >= 0 {
		return v.g.world.Objects.ObjectIn(id, v.table[i].Characteristics, v.table[i].State) // the row in the state it is computed in
	}
	return v.g.objectOf(id)
}

// spellBeingCast returns the card a player casts as the spell it would be, with the value of X they announced for it (601.2b), which its mana value counts (202.3e).
func (v *view) spellBeingCast() model.Object {
	o := v.g.world.Objects.ObjectIn(v.asIf.ID, v.asIf.Characteristics, v.asIf.State)
	o.X = v.x
	return o
}

// objectOf returns the object as a card sees it, with the characteristics it has.
func (g *Game) objectOf(id model.ObjectID) model.Object {
	return g.world.Object(id)
}

func (v *view) Opponents() []model.PlayerID {
	return slices.DeleteFunc(v.Players(), func(p model.PlayerID) bool { return p == v.you })
}

func (v *view) OpponentsIncludingLeft() []model.PlayerID {
	if v.over {
		return nil
	}
	var opponents []model.PlayerID
	for p := range v.g.world.Players.Count() {
		if p != v.you {
			opponents = append(opponents, p)
		}
	}
	return opponents
}

func (v *view) Players() []model.PlayerID {
	if v.over {
		return nil
	}
	return v.g.world.Players.InAPNAPOrder(v.g.world.Turn.Active())
}

func (v *view) InGame(p model.PlayerID) bool { return !v.over && v.g.world.Players.InGame(p) }

// resolution is a spell or ability of a card of a [Catalog] resolving: every action goes through the engine's own path for it.
// Once it is over, a card that kept it acts on nothing and sees nothing of the game: each method says so for itself, or through the one it does everything by
// ([resolution.choose], [resolution.move], [resolution.together], [resolution.each]) or reads the game by ([view.Object]).
type resolution struct {
	view

	object model.ObjectID // the spell or ability resolving
}

var _ model.Ctx = (*resolution)(nil)

// End ends the resolution: it is over from then on, and what it revealed is revealed no longer (701.20a).
func (r *resolution) End() {
	r.over = true
	r.g.knowledge.StopRevealing()
}

func (r *resolution) Blockers(attacker model.ObjectID) []model.ObjectID {
	if r.over {
		return nil
	}
	return r.g.combat.Blockers(&r.g.world, attacker)
}

// ParameterizedKeywords returns the instances the object has (702.1); none once the resolution is over.
func (r *resolution) ParameterizedKeywords(id model.ObjectID) []model.ParameterizedKeyword {
	if r.over || !r.g.world.Objects.Known(id) {
		return nil
	}
	c := r.g.characteristics(id)
	return c.ParameterizedKeywords()
}

func (r *resolution) Choose(p model.PlayerID, purpose model.Purpose, among []model.ObjectID) (chosen model.ObjectID, ok bool) {
	return choosing.First(r.ChooseSome(p, purpose, 1, 1, among))
}

func (r *resolution) MayChoose(p model.PlayerID, purpose model.Purpose, among []model.ObjectID) (chosen model.ObjectID, ok bool) {
	return choosing.First(r.ChooseSome(p, purpose, 0, 1, among))
}

func (r *resolution) ChooseSome(p model.PlayerID, purpose model.Purpose, least, most int, among []model.ObjectID) []model.ObjectID {
	var objects []model.ObjectID
	for _, o := range r.choose(p, choices.Choice{Purpose: purpose, Options: choosing.ObjectOptions(among), Least: least, Most: most}) {
		objects = append(objects, o.Object)
	}
	return objects
}

func (r *resolution) ChoosePlayer(p model.PlayerID, purpose model.Purpose, among []model.PlayerID) (chosen model.PlayerID, ok bool) {
	return choosing.First(r.ChooseSomePlayers(p, purpose, 1, 1, among))
}

func (r *resolution) ChooseSomePlayers(p model.PlayerID, purpose model.Purpose, least, most int, among []model.PlayerID) []model.PlayerID {
	var options []choices.Option
	for _, q := range among {
		options = append(options, choices.Option{Kind: choices.OptionKindPlayer, Player: q})
	}
	var players []model.PlayerID
	for _, o := range r.choose(p, choices.Choice{Purpose: purpose, Options: options, Least: least, Most: most}) {
		players = append(players, o.Player)
	}
	return players
}

func (r *resolution) ChooseNumber(p model.PlayerID, purpose model.Purpose, least, most int) int {
	var options []choices.Option
	for n := least; n <= most; n++ {
		options = append(options, choices.Option{Kind: choices.OptionKindNumber, Number: n})
	}
	o, ok := choosing.First(r.choose(p, choices.Choice{Purpose: purpose, Options: options, Least: 1, Most: 1}))
	if !ok {
		return least
	}
	return o.Number
}

func (r *resolution) ChooseColor(p model.PlayerID, purpose model.Purpose) model.Color {
	o, _ := choosing.First(r.choose(p, choices.Choice{Purpose: purpose, Options: colorOptions(), Least: 1, Most: 1}))
	return o.Color
}

// colorOptions returns the options of choosing one of the five colors (105.4).
func colorOptions() []choices.Option {
	var options []choices.Option
	for _, c := range [...]model.Color{model.ColorWhite, model.ColorBlue, model.ColorBlack, model.ColorRed, model.ColorGreen} {
		options = append(options, choices.Option{Kind: choices.OptionKindColor, Color: c})
	}
	return options
}

func (r *resolution) ChooseOption(p model.PlayerID, purpose model.Purpose, options ...string) int {
	o, _ := choosing.First(r.choose(p, choices.Choice{Purpose: purpose, Options: choosing.TextOptions(options), Least: 1, Most: 1}))
	return o.Number
}

func (r *resolution) Order(p model.PlayerID, purpose model.Purpose, ids []model.ObjectID) []model.ObjectID {
	var objects []model.ObjectID
	for _, o := range r.choose(p, choices.Choice{Purpose: purpose, Options: choosing.ObjectOptions(ids), Least: len(ids), Most: len(ids), Ordered: true}) {
		objects = append(objects, o.Object)
	}
	return objects
}

func (r *resolution) May(p model.PlayerID, purpose model.Purpose) bool {
	return len(r.choose(p, choices.Choice{Purpose: purpose, Options: []choices.Option{{Kind: choices.OptionKindDo}}, Most: 1})) > 0
}

func (r *resolution) MayPay(p model.PlayerID, purpose model.Purpose) bool {
	return r.g.world.Players.InGame(p) && r.May(p, purpose)
}

// choose returns the options the player chooses, or for one who has left the game the player the controller chooses (800.4g); none if the ID is no player's.
func (r *resolution) choose(p model.PlayerID, c choices.Choice) []choices.Option {
	if r.over || !r.g.world.Players.IsPlayer(p) {
		return nil
	}
	c.Player, c.Object = p, r.object
	c.Most = min(c.Most, len(c.Options))
	c.Least = max(min(c.Least, c.Most), 0)
	if !r.g.world.Players.InGame(p) && !choosing.Forced(&c) { // a choice with only one outcome is required of nobody
		// The player who left was an opponent, the game having no teams, so the controller, in the game as what resolves is theirs (800.4a), chooses another one,
		// and there is one, as the game goes on (104.2a).
		c.Player, _ = r.ChoosePlayer(r.you, model.Purpose{Action: model.ActionChoosePlayer}, r.Opponents())
	}
	return r.g.choose(c)
}

func (r *resolution) Counter(ids ...model.ObjectID) []model.LeftZone {
	if r.over {
		return nil
	}
	return r.g.stackResolving.Counter(&r.g.world, (*asks)(r.g), ids)
}

func (r *resolution) CreateTokens(token model.Token, n int) []model.ObjectID {
	return r.CreateTokensFor(r.you, token, n)
}

func (r *resolution) CreateTokensFor(p model.PlayerID, token model.Token, n int) []model.ObjectID {
	return r.CreateTokensAs(model.Entering{Under: model.ControlOf(p)}, token, n)
}

func (r *resolution) CreateTokensForEach(token model.Token, n int, players ...model.PlayerID) []model.ObjectID {
	if r.over {
		return nil
	}
	def, ok := r.tokenDefinition(zonechange.CompileToken(token))
	if !ok {
		return nil
	}
	sets := make([]zonechange.Tokens, len(players))
	for i, p := range players {
		sets[i] = zonechange.NewTokens(def, p, n, model.Entering{})
	}
	return r.createTokens(model.Entering{}, sets...)
}

func (r *resolution) CreateTokensAs(how model.Entering, token model.Token, n int) []model.ObjectID {
	if r.over {
		return nil
	}
	def, ok := r.tokenDefinition(zonechange.CompileToken(token))
	if !ok {
		return nil
	}
	return r.createTokensAs(how, def, n)
}

func (r *resolution) CreateTokensByName(card *model.OracleCard, n int) []model.ObjectID {
	if r.over {
		return nil
	}
	def, ok := r.tokenDefinition(zonechange.CompileByName(card))
	if !ok {
		return nil
	}
	return r.createTokensAs(model.Entering{Under: model.ControlOf(r.you)}, def, n)
}

// tokenDefinition returns the definition of a token as it was compiled, ok unless none can be created of it, which the game keeps as its fault.
func (r *resolution) tokenDefinition(def *cardtext.Entry, err error) (_ *cardtext.Entry, ok bool) {
	if err != nil {
		r.g.driver.keepFault(fmt.Errorf("creating a token of %s: %v", r.g.name(r.source), err))
		return nil, false
	}
	return def, true
}

// createTokensAs creates n tokens of the definition as how says they are, under your control unless it names another player's.
func (r *resolution) createTokensAs(how model.Entering, def *cardtext.Entry, n int) []model.ObjectID {
	p := r.you
	if control, ok := how.Under.(model.ControlOf); ok {
		p = model.PlayerID(control)
	}
	return r.createTokens(how, zonechange.NewTokens(def, p, n, how))
}

// createTokens creates the tokens of the sets at once, has them be what how says they are, and returns them all.
func (r *resolution) createTokens(how model.Entering, sets ...zonechange.Tokens) []model.ObjectID {
	self := r.selfReplacement(how)
	for i := range sets {
		sets[i].Move.SelfReplacement = self
	}
	r.g.world.Batch.Begin()
	created := slices.Concat(zonechange.CreateTokens(&r.g.world, (*asks)(r.g), sets)...)
	r.thatAre(created, how.ThatIs)
	r.putAttacking(how, created)
	r.g.world.End((*asks)(r.g))
	return created
}

func (r *resolution) ReselectAttack(creatures ...model.ObjectID) {
	if r.over {
		return
	}
	// All at once (608.2f), in a batch of their own though nothing is recorded: the state triggers see whom they attack once all are reselected, before the
	// resolution goes on (603.8).
	r.g.world.Batch.Begin()
	for _, id := range creatures {
		r.g.combat.Reselect(&r.g.world, (*asks)(r.g), r.you, id)
	}
	r.g.world.End((*asks)(r.g))
}

func (r *resolution) GetEmblem(p model.PlayerID, emblem model.Emblem) {
	if r.over || !r.g.world.Players.InGame(p) {
		return
	}
	if err := emblem.Check(); err != nil {
		err = fmt.Errorf("creating an emblem of %s: %w", r.g.name(r.source), err)
		r.g.driver.keepFault(err)
		if r.g.checks.Cards {
			r.g.checks.Report(err)
		}
		return
	}
	zonechange.CreateEmblem(&r.g.world, (*asks)(r.g), cardtext.CompileEmblem(emblem), p)
}

func (r *resolution) Damage(source model.ObjectID, n int, to ...model.Recipient) {
	shares := make([]model.Share[model.Recipient], len(to))
	for i, t := range to {
		shares[i] = model.Share[model.Recipient]{To: t, Amount: n}
	}
	r.DealDivided(source, shares...)
}

func (r *resolution) DealDivided(source model.ObjectID, shares ...model.Share[model.Recipient]) {
	if r.over {
		return
	}
	var dealt []model.ProposedDamage
	for _, s := range shares {
		p, toPlayer := s.To.Player()
		id, toPermanent := s.To.Object()
		if toPlayer && r.g.world.Players.InGame(p) || toPermanent && r.g.world.Objects.Permanent(id) != nil {
			dealt = append(dealt, model.ProposedDamage{Source: source, Amount: s.Amount, To: s.To})
		}
	}
	damage.Deal(&r.g.world, (*asks)(r.g), dealt)
}

func (r *resolution) Tap(ids ...model.ObjectID) { r.tapOrUntap(ids, true) } // 701.26a

func (r *resolution) Untap(ids ...model.ObjectID) { r.tapOrUntap(ids, false) } // 701.26b

// tapOrUntap taps or untaps the permanents among the objects, all at once (608.2f): only an untapped permanent can be tapped, and only a tapped one untapped (701.26a-b),
// so one that is already as wanted is left as it is, with no change to start a generation. A stun counter replaces the untapping (122.1d).
func (r *resolution) tapOrUntap(ids []model.ObjectID, tapped bool) {
	if r.over {
		return
	}
	r.g.world.Batch.Begin()
	defer r.g.world.End((*asks)(r.g))
	for _, id := range ids {
		switch p := r.g.world.Objects.Permanent(id); {
		case p == nil || p.Tapped() == tapped:
		case tapped:
			permanents.SetTapped(&r.g.world, (*asks)(r.g), id, true)
		default:
			r.g.permanents.BecomeUntapped(&r.g.world, (*asks)(r.g), id)
		}
	}
}

func (r *resolution) Create(until model.Duration, c model.Continuous) {
	if r.over {
		return
	}
	r.g.world.Effects.Create(&r.g.world, (*asks)(r.g), r.source, r.you, until, c)
}

func (r *resolution) Destroy(ids ...model.ObjectID) []model.LeftZone {
	if r.over {
		return nil
	}
	return r.g.permanents.Destroy(&r.g.world, (*asks)(r.g), ids...)
}

func (r *resolution) Discard(how model.Discarding, players ...model.PlayerID) []model.LeftZone {
	if r.over {
		return nil
	}
	return discarding.Instructed(&r.g.world, (*asks)(r.g), r, r.g.world.Players.APNAP(r.g.world.Turn.Active(), players), how, r.object)
}

func (r *resolution) Draw(n int, players ...model.PlayerID) []model.LeftZone {
	if r.over {
		return nil
	}
	var drawn []model.LeftZone
	for _, p := range r.g.world.Players.APNAP(r.g.world.Turn.Active(), players) {
		for _, q := range players {
			if q != p {
				continue
			}
			for range n {
				drawn = libraries.Draw(&r.g.world, (*asks)(r.g), p, drawn)
			}
		}
	}
	return drawn
}

func (r *resolution) Exile(ids ...model.ObjectID) []model.LeftZone {
	return r.move(ids, model.ZoneExile, r.isNotAbility)
}

func (r *resolution) ExileTop(n int, players ...model.PlayerID) []model.LeftZone {
	ids := r.topCards(n, players)
	return r.Exile(ids...)
}

// topCards returns the top n cards of each player's library, the topmost first (the library is stored bottom first).
func (r *resolution) topCards(n int, players []model.PlayerID) []model.ObjectID {
	var ids []model.ObjectID
	r.each(players, func(p model.PlayerID) {
		ids = append(ids, r.g.world.Objects.TopOf(p, n)...)
	})
	return ids
}

func (r *resolution) Mill(n int, players ...model.PlayerID) []model.LeftZone {
	ids := r.topCards(n, players)
	return r.move(ids, model.ZoneGraveyard, r.isNotAbility)
}

func (r *resolution) GainLife(n int, players ...model.PlayerID) int {
	gained := 0
	r.each(players, func(p model.PlayerID) { gained += lifechange.Gain(&r.g.world, (*asks)(r.g), p, n) })
	return gained
}

func (r *resolution) AddMana(p model.PlayerID, m model.Mana, terms model.ManaTerms) {
	r.each([]model.PlayerID{p}, func(p model.PlayerID) {
		r.g.world.Players.AddMana(p, m, terms, r.source)
		r.g.world.Layers.ChangedIfRead(layers.ManaPools)
	})
}

func (r *resolution) GetCounters(kind model.CounterKind, n int, players ...model.PlayerID) {
	if r.over {
		return
	}
	if !counters.IsKind(kind) {
		return
	}
	var proposed []model.ProposedCounters
	for _, p := range players {
		if r.g.world.Players.InGame(p) {
			proposed = append(proposed, model.ProposedCounters{Putter: r.you, Player: p, Counters: model.CountersOf(kind, n)})
		}
	}
	counters.PutAll(&r.g.world, (*asks)(r.g), proposed)
}

func (r *resolution) Goad(ids ...model.ObjectID) {
	var creatures model.TheseObjects
	for _, id := range ids {
		if r.g.world.Objects.Permanent(id) != nil && r.g.characteristics(id).Types.Has(model.CardTypeCreature) {
			creatures = append(creatures, id)
		}
	}
	r.Create(model.UntilYourNextTurn, model.Continuous{Rules: []model.ScopedRulesMod{{Scope: creatures, Mod: model.Goaded{}}}}) // 701.15a
}

func (r *resolution) Attach(attachment, to model.ObjectID) bool {
	moved := false
	r.together([]model.ObjectID{attachment}, func(id model.ObjectID) { moved = attaching.Attach(&r.g.world, (*asks)(r.g), id, to) })
	return moved
}

func (r *resolution) AttachToPlayer(attachment model.ObjectID, p model.PlayerID) bool {
	moved := false
	r.together([]model.ObjectID{attachment}, func(id model.ObjectID) { moved = attaching.AttachToPlayer(&r.g.world, (*asks)(r.g), id, p) })
	return moved
}

// Transform has the permanents that transform at once receive their new timestamps in APNAP order of their controllers, each controller's in the order they choose (613.7m, 613.7g).
func (r *resolution) Transform(ids ...model.ObjectID) []model.ObjectID {
	cannot := func(id model.ObjectID) bool {
		if r.g.world.Objects.Permanent(id) == nil {
			return true
		}
		_, ok := doublefaced.OtherFace(&r.g.world, id)
		return !ok
	}
	if slices.ContainsFunc(ids, cannot) {
		ids = slices.DeleteFunc(slices.Clone(ids), cannot) // the caller's slice is left as it is
	}
	var done []model.ObjectID
	r.together(r.inPlayersOrder(ids, r.g.controller, model.ActionOrderTimestamps), func(id model.ObjectID) {
		if o := r.g.world.Objects.Object(r.object); o.Ability() != nil && o.Source == id && o.SourceTurnedOver() != r.g.world.Objects.Object(id).TurnedOver() {
			return // 701.27g: it has transformed since the ability was put on the stack, or since a delayed or reflexive one was created
		}
		if doublefaced.Transform(&r.g.world, (*asks)(r.g), id) {
			done = append(done, id)
		}
	})
	return done
}

func (r *resolution) LoseLife(n int, players ...model.PlayerID) int {
	lost := 0
	r.each(players, func(p model.PlayerID) { lost += lifechange.Lose(&r.g.world, (*asks)(r.g), p, n) })
	return lost
}

func (r *resolution) MayPayLife(p model.PlayerID, n int) bool {
	if r.over {
		return false
	}
	return paying.MayPayLife(&r.g.world, (*asks)(r.g), p, n, r.object)
}

func (r *resolution) MayPayMana(p model.PlayerID, cost model.ManaCost) bool {
	if r.over {
		return false
	}
	return paying.MayPayMana(&r.g.world, (*asks)(r.g), p, cost, r.object)
}

func (r *resolution) MayPayAnyAmount(p model.PlayerID, color model.Color) (n int, paid bool) {
	if r.over {
		return 0, false
	}
	return paying.MayPayAnyAmount(&r.g.world, (*asks)(r.g), p, color, r.object)
}

func (r *resolution) Proliferate() {
	if r.over {
		return
	}
	counters.Proliferate(&r.g.world, (*asks)(r.g), r.you, r.object)
}

func (r *resolution) PutCounters(kind model.CounterKind, n int, ids ...model.ObjectID) {
	r.putCounters(putBy(r.you), kind, n, ids...)
}

func (r *resolution) ControllersPutCounters(kind model.CounterKind, n int, ids ...model.ObjectID) {
	r.putCounters(r.g.controller, kind, n, ids...)
}

// putBy returns the putter of each object, when one player puts the counters on all of them.
func putBy(p model.PlayerID) func(model.ObjectID) model.PlayerID {
	return func(model.ObjectID) model.PlayerID { return p }
}

// putCounters puts n counters of the kind on those of the objects that are permanents, all at once, each put by the player putter returns for it (122.6, 122.6a),
// and on those that are cards in exile, which no effect about counters put on a permanent is about (122.1).
func (r *resolution) putCounters(putter func(model.ObjectID) model.PlayerID, kind model.CounterKind, n int, ids ...model.ObjectID) {
	if r.over {
		return
	}
	if !counters.IsKind(kind) {
		return
	}
	for _, id := range ids {
		if r.g.world.Objects.InZone(id, model.ZoneExile, 0) {
			counters.Add(&r.g.world, (*asks)(r.g), id, kind, n)
		}
	}
	counters.PutAll(&r.g.world, (*asks)(r.g), counters.OnPermanents(&r.g.world, putter, kind, n, ids))
}

// PutOntoBattlefield puts the cards onto the battlefield, under the control, tapped, with the counters and attached to what how says, then creates the effect of [model.Entering.ThatIs], if it says anything.
// The effect is created in the batch of the permanents entering, once they have, before it closes: what triggers on their entering is looked for as it closes
// (eventbatch.Batch.close), and sees them with it (611.3c), and the effect is stamped after them (613.7n).
// The replacement effects that modify how they enter are applied before the effect exists, where 614.12 has them see it (see #216 in [replacement.ForZoneChange]):
// those that read a permanent as it would exist, as Master Biomancer's reads whether it would be a creature, don't see what an effect of a type, Liliana, Death's Majesty's,
// makes it; all she puts onto the battlefield are creature cards already.
func (r *resolution) PutOntoBattlefield(how model.Entering, ids ...model.ObjectID) []model.LeftZone {
	if r.over {
		return nil
	}
	under := func(model.ObjectID) model.PlayerID { return r.you }
	switch control := how.Under.(type) {
	case model.ControlOf:
		under = func(model.ObjectID) model.PlayerID { return model.PlayerID(control) }
	case model.OwnersControl:
		under = r.g.world.Objects.Owner
	}
	r.g.world.Batch.Begin()
	defer r.g.world.End((*asks)(r.g))
	put := r.putOntoBattlefieldUnderEach(ids, under, how)
	r.thatAre(model.Became(put), how.ThatIs)
	r.putAttacking(how, model.Became(put))
	return put
}

// putOntoBattlefieldUnderEach puts the cards that can be onto the battlefield at once (608.2f), each under the control of the player under gives for it,
// tapped, with the counters and attached to what how says.
// They receive their timestamps as they enter in APNAP order of their controllers, each controller's in the order they choose (613.7m).
// One that would be under the control of a player who has left stays where it is (800.4b), APNAP order having no place for it.
// They enter in that order, in one event: each controller makes all the choices of how theirs enter, the counters they enter with included (614.1c, 122.6, 616.2),
// before the next controller makes any (101.4), and all of them before any has entered, so that none changes how another does (614.12, [zonechange.MoveInTurn]).
func (r *resolution) putOntoBattlefieldUnderEach(ids []model.ObjectID, under func(model.ObjectID) model.PlayerID, how model.Entering) []model.LeftZone {
	cannot := func(id model.ObjectID) bool {
		return !r.g.world.Objects.Exists(id) || r.g.world.Objects.Object(id).Zone == model.ZoneBattlefield || !r.g.characteristics(id).Types.IsPermanent()
	}
	if slices.ContainsFunc(ids, cannot) {
		ids = slices.DeleteFunc(slices.Clone(ids), cannot) // the caller's slice is left as it is
	}
	ordered := r.inPlayersOrder(ids, under, model.ActionOrderTimestamps)
	ms := make([]objects.ZoneChange, len(ordered))
	attachTo, said := how.Attached.To()
	self := r.selfReplacement(how)
	for i, id := range ordered {
		ms[i] = objects.ZoneChange{ID: id, Enters: layers.ObjectState{Zone: model.ZoneBattlefield, Controller: under(id)}, Tapped: how.Tapped, Counters: how.Counters, AttachTo: model.RecipientObject(attachTo), AttachSaid: said, SelfReplacement: self}
	}
	return zonechange.MoveInTurn(&r.g.world, (*asks)(r.g), ms)
}

// selfReplacement returns the self-replacement effect how what is put says it enters has (614.15); nil for none.
func (r *resolution) selfReplacement(how model.Entering) *replacement.Of[model.ProposedZoneChange] {
	if how.AlsoIf.Counters.IsZero() {
		return nil
	}
	return &replacement.Of[model.ProposedZoneChange]{Replacement: how.AlsoIf.SelfReplacement(), Source: r.source, You: r.you}
}

// thatAre creates the effect of [model.Entering.ThatIs] on the objects that entered; those that went elsewhere aren't permanents, which create leaves out (611.2e).
func (r *resolution) thatAre(entered []model.ObjectID, mods []model.Mod) {
	r.g.world.Effects.Create(&r.g.world, (*asks)(r.g), r.source, r.you, model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects(entered), Mods: mods})
}

// putAttacking has the permanents that entered be attacking, if how they enter says so (508.4): in the batch of their entering, so that what triggers on it sees them attacking.
func (r *resolution) putAttacking(how model.Entering, entered []model.ObjectID) {
	if how.Attacking {
		r.g.combat.PutAttacking(&r.g.world, (*asks)(r.g), entered)
	}
}

func (r *resolution) Search(p model.PlayerID, n int, f model.ObjectFilter) []model.ObjectID {
	if r.over {
		return nil
	}
	if !r.g.world.Players.InGame(p) {
		return nil // their library left the game with them (800.4a)
	}
	return libraries.Search(&r.g.world, (*asks)(r.g), p, n, f, r.object)
}

func (r *resolution) Shuffle(players ...model.PlayerID) {
	r.each(players, func(p model.PlayerID) { libraries.Shuffle(&r.g.world, (*asks)(r.g), p) })
}

func (r *resolution) RemoveUpTo(n int, id model.ObjectID) int {
	if r.g.world.Objects.Permanent(id) == nil {
		return 0
	}
	c := choices.Choice{Purpose: model.Purpose{Action: model.ActionRemoveCounters}, Most: max(n, 0)}
	c.Options = counters.Options(&r.g.world, id)
	removed := r.choose(r.you, c)
	counters.RemoveChosen(&r.g.world, (*asks)(r.g), removed)
	return len(removed)
}

func (r *resolution) RemoveCounters(kind model.CounterKind, n int, id model.ObjectID) {
	if r.over || (r.g.world.Objects.Permanent(id) == nil && !r.g.world.Objects.InZone(id, model.ZoneExile, 0)) {
		return
	}
	counters.Remove(&r.g.world, (*asks)(r.g), id, kind, max(n, 0)) // 107.1b
}

func (r *resolution) WinGame(p model.PlayerID) {
	if r.over {
		return
	}
	ending.Win(&r.g.world, (*asks)(r.g), p)
}

func (r *resolution) LoseGame(players ...model.PlayerID) {
	if r.over {
		return
	}
	ending.Lose(&r.g.world, (*asks)(r.g), players...)
}

func (r *resolution) DrawGame() {
	if r.over {
		return
	}
	ending.Draw(&r.g.world, (*asks)(r.g))
}

func (r *resolution) TakeExtraTurn(p model.PlayerID) {
	if r.over {
		return
	}
	r.g.world.Turn.AddExtraTurn(p)
}

func (r *resolution) AddPhases(phases ...model.Phase) {
	if r.over {
		return
	}
	r.g.world.Turn.AddPhases(phases...)
}

func (r *resolution) AddPhasesAfterMain(n int, phases ...model.Phase) model.AddedPhase {
	if r.over {
		return 0
	}
	return r.g.world.Turn.AddPhasesAfterMain(n, phases...)
}

func (r *resolution) AddStep(p model.PlayerID, s model.Step) {
	if r.over {
		return
	}
	r.g.world.Turn.AddStep(p, s)
}

func (r *resolution) EndCombatPhase() {
	if r.over {
		return
	}
	priority.EndCombatPhase(&r.g.world, (*asks)(r.g))
}

func (r *resolution) ReturnToHand(ids ...model.ObjectID) []model.LeftZone {
	return r.move(ids, model.ZoneHand, r.isNotAbility)
}

func (r *resolution) Sacrificeable(f model.ObjectFilter) []model.ObjectID {
	if r.over {
		return nil
	}
	return permanents.Sacrificeable(&r.g.world, r.you, func(id model.ObjectID) bool { return r.matches(&f, id) })
}

func (r *resolution) SacrificeChosen(n int, f model.ObjectFilter, players ...model.PlayerID) []model.LeftZone {
	return r.g.permanents.SacrificeEach(&r.g.world, (*asks)(r.g), players, func(_ model.PlayerID, id model.ObjectID) bool { return r.matches(&f, id) }, max(n, 0), r.object)
}

func (r *resolution) Trigger(reflexive model.ReflexiveTriggering) {
	if r.over {
		return
	}
	r.g.triggers.TriggerReflexive(&r.g.world, (*asks)(r.g), r.source, r.you, reflexive)
}

func (r *resolution) RandomOpponent() (model.PlayerID, bool) {
	opponents := r.Opponents() // none once the resolution is over
	if len(opponents) == 0 {
		return 0, false
	}
	return opponents[r.g.rng.IntN(len(opponents))], true
}

func (r *resolution) CreateDelayedTrigger(a model.TriggeredAbility) {
	if r.over {
		return
	}
	r.g.triggers.CreateDelayed(&r.g.world, (*asks)(r.g), r.source, r.you, a) // 603.7d-e
}

func (r *resolution) CreateDelayedTriggerThisTurn(a model.TriggeredAbility) {
	if r.over {
		return
	}
	r.g.triggers.CreateDelayedThisTurn(&r.g.world, (*asks)(r.g), r.source, r.you, a) // 603.7d-e
}

func (r *resolution) CreateDelayedTriggerThisCombat(a model.TriggeredAbility) {
	if r.over {
		return
	}
	r.g.triggers.CreateDelayedThisCombat(&r.g.world, (*asks)(r.g), r.source, r.you, a) // 603.7d-e
}

func (r *resolution) CreateDelayedTriggerUntilYourNextTurn(a model.TriggeredAbility) {
	if r.over {
		return
	}
	r.g.triggers.CreateDelayedUntilNextTurn(&r.g.world, (*asks)(r.g), r.source, r.you, a) // 603.7d-e
}

func (r *resolution) isNotAbility(id model.ObjectID) bool { return !r.g.world.Objects.IsAbility(id) }

// move moves those of the objects that can lets it to the zone of their owners, an ability ceasing to exist instead ([zonechange.MoveOrCease]).
func (r *resolution) move(ids []model.ObjectID, to model.Zone, can func(model.ObjectID) bool) []model.LeftZone {
	if r.over {
		return nil
	}
	return zonechange.MoveOrCease(&r.g.world, (*asks)(r.g), ids, to, can)
}

// together does the action to all the objects at once (608.2f), as one event, leaving out those that don't exist anymore:
// as many times as it is given an object, which can be a target twice (115.3).
func (r *resolution) together(ids []model.ObjectID, act func(model.ObjectID)) {
	if r.over {
		return
	}
	r.g.world.Batch.Begin()
	for _, id := range ids {
		if r.g.world.Objects.Exists(id) {
			act(id)
		}
	}
	r.g.world.End((*asks)(r.g))
}

// inPlayersOrder returns the objects in the order the players make a choice they would make at the same time (101.4): grouped by the player playerOf gives for each,
// the players in APNAP order, and each player's objects in the order that player chooses for the action. It is the order of 401.4's "in any order" across libraries,
// and the order in which objects that receive a timestamp at the same time receive it (613.7m). It leaves out the objects of a player who has left the game.
func (r *resolution) inPlayersOrder(ids []model.ObjectID, playerOf func(model.ObjectID) model.PlayerID, action model.Action) []model.ObjectID {
	if len(ids) == 1 && r.g.world.Players.InGame(playerOf(ids[0])) {
		return ids // nothing to order, as most instructions have: no allocation
	}
	players := make([]model.PlayerID, len(ids))
	for i, id := range ids {
		players[i] = playerOf(id)
	}
	ordered := make([]model.ObjectID, 0, len(ids))
	for _, p := range r.g.world.Players.APNAP(r.g.world.Turn.Active(), players) {
		theirs := make([]model.ObjectID, 0, len(ids))
		for i, id := range ids {
			if players[i] == p {
				theirs = append(theirs, id)
			}
		}
		ordered = append(ordered, r.Order(p, model.Purpose{Action: action}, theirs)...)
	}
	return ordered
}

// each does the action to all the players still in the game at once (608.2f), as one event, as many times as it is given a player.
func (r *resolution) each(players []model.PlayerID, act func(model.PlayerID)) {
	if r.over {
		return
	}
	r.g.world.Batch.Begin()
	for _, p := range players {
		if r.g.world.Players.InGame(p) {
			act(p)
		}
	}
	r.g.world.End((*asks)(r.g))
}
