package engine

import (
	"fmt"

	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/priority"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

// PlayerView is the game as one of its players may see it, while the reads of [Game] are the referee's, which see all (400.2). Its reads have the names of the game's and answer as they do,
// but for what the player may not look at: a card in a library (401.2) or in another player's hand (402.3), of which they know only that it is there,
// unless it is a top card an effect shows them (401.5) or one they know, having looked at it (701.20e), been shown it (701.20a)
// or seen it in a public zone before it went there.
// It alone also tells what lies under a face-down object the player may look at ([PlayerView.LookAtFaceDown]).
// It reads the game as it is at each call, and holds nothing of its own: a player who acts, acts on the [Game].
//
// TODO(#616): go on showing the top card of a library once the effect that showed it has ended, or another card is put on top of it.
// TODO(#616): show the card exiled with hideaway to whoever controls the permanent that exiled it, once it is another player (702.75a).
type PlayerView struct {
	g      *Game
	player model.PlayerID
}

// ViewOf returns the game as the player sees it. An ID no player has gives the view of somebody who holds no card.
func (g *Game) ViewOf(p model.PlayerID) PlayerView { return PlayerView{g: g, player: p} }

// sees reports whether the player sees the card or other object of the ID where it is or, for one that has ceased to exist, where it last was (608.2h):
// anything but a card in a library (401.2) or in another player's hand (402.3), a top card an effect shows them (401.5) and one they know aside. It is false for an ID no object has had.
func (v PlayerView) sees(id model.ObjectID) bool {
	if !v.g.world.Objects.Known(id) {
		return false
	}
	switch v.g.world.Objects.Object(id).Zone { //nolint:exhaustive // the hidden zones (400.2)
	case model.ZoneLibrary:
		return v.seesInLibrary(id) || v.g.knowledge.Knows(v.player, id)
	case model.ZoneHand:
		return v.g.world.Objects.Owner(id) == v.player || v.g.knowledge.Knows(v.player, id)
	}
	return true
}

// seesInLibrary reports whether a rule in force shows the player the card, which is in a library (401.5): the top one alone, its owner's, whom the rules are about,
// and either they play with it revealed or the player is its owner and may look at it. One that got on top while a player casts a spell, activates an ability or takes a special action
// is shown once they are done, so not while the game waits for a choice they make to do it.
func (v PlayerView) seesInLibrary(id model.ObjectID) bool {
	if !v.g.world.Objects.OnTopOfLibrary(id) {
		return false
	}
	owner := v.g.world.Objects.Owner(id)
	return v.g.knowledge.PlaysRevealed(&v.g.world, owner, id) ||
		owner == v.player && !v.g.knowledge.NewOnTop(owner, id) && rules.AppliesTo[model.MayLookAtTopCard](&v.g.world, owner)
}

// duringAct does what has a player cast a spell, activate an ability or take a special action, no new top card of a library being shown until they are done (401.5): they are
// as [Game.retainPriority] is called, or as do returns if it is refused. An act unwound for a choice (see [driver.stop]) returns from neither, and stays being done for as long as the game waits.
func (g *Game) duringAct(do func() error) error {
	g.knowledge.BeginAct(func(yield func(model.ObjectID) bool) {
		for p := range g.world.Players.Count() {
			if !yield(g.world.Objects.TopCard(p)) {
				return
			}
		}
	})
	err := do()
	g.knowledge.EndAct()
	(*asks)(g).NoteRevealedTops() // 601.2i: the new top card is revealed from now on
	return err
}

// retainPriority gives priority back to the player who has it once they have cast a spell, activated an ability or taken a special action (117.3c), which they are then done with (401.5):
// what comes before priority, as putting triggered abilities on the stack (603.3), sees the new top card.
func (g *Game) retainPriority() {
	g.knowledge.EndAct()
	priority.Retain(&g.world, (*asks)(g))
}

// rememberShown has the players a rule in force shows the card, which is in a library (401.5), know it from now on, to follow it as it leaves.
func rememberShown(g *Game, id model.ObjectID) {
	for p := range g.world.Players.Count() {
		if g.ViewOf(p).seesInLibrary(id) {
			g.knowledge.Look(p, []model.ObjectID{id})
		}
	}
}

// mayLookUnder reports whether the player may look at the card of the face-down object: a card exiled face down they looked at, were shown or saw, which they go on looking at while it is in exile (406.3),
// or a face-down spell or permanent they control, even phased out (708.5). It is false for a face-up object and for an ID no object has had.
func (v PlayerView) mayLookUnder(id model.ObjectID) bool {
	if !v.g.world.Objects.Known(id) {
		return false
	}
	switch v.g.world.Objects.Object(id).Facing {
	case layers.FaceUp:
		return false
	case layers.ExiledFaceDown:
		return v.g.knowledge.Knows(v.player, id)
	case layers.Manifested, layers.CastWithMorph:
	}
	return v.g.controllerPhasedOutToo(id) == v.player
}

// LookAtFaceDown returns the face-down object with its card's characteristics, those it would have face up, if the player may look at it (406.3, 708.5); ok is false otherwise.
// It stays face down: [Object.FaceDown] is true.
func (v PlayerView) LookAtFaceDown(id model.ObjectID) (o Object, ok bool) {
	if !v.mayLookUnder(id) {
		return Object{}, false
	}
	st := v.g.world.Objects.Object(id).ObjectState
	st.Facing = layers.FaceUp
	return v.g.objectRead(id, v.g.characteristicsIn(id, st)), true
}

// seen returns the objects with 0 in the place of each one the player doesn't see. It writes in ids, which are the caller's own.
func (v PlayerView) seen(ids []model.ObjectID) []model.ObjectID {
	for i, id := range ids {
		if !v.sees(id) {
			ids[i] = 0
		}
	}
	return ids
}

// Library is [Game.Library] with 0 for each card the player doesn't see: nobody looks at one but the top card an effect shows them (401.2, 401.5) or one they know, and anybody may count them (401.3).
func (v PlayerView) Library(p model.PlayerID) []model.ObjectID { return v.seen(v.g.Library(p)) }

// Hand is [Game.Hand], with 0 for each card of another player's, which they may only count (402.3), but for one they know.
func (v PlayerView) Hand(p model.PlayerID) []model.ObjectID { return v.seen(v.g.Hand(p)) }

// Object is [Game.Object], with ok false for one the player doesn't see too, and the characteristics of its card for a card exiled face down that they may look at, which has none (406.3a).
// A face-down spell or permanent reads as what it is (708.2), whose card [PlayerView.LookAtFaceDown] tells.
// Of a face-down object they may not look at, it tells neither its card nor whether that is a commander, which would name it (903.3).
// Its Causes don't tell a card drawn that the player doesn't see (402.3).
func (v PlayerView) Object(id model.ObjectID) (o Object, ok bool) {
	if !v.sees(id) {
		return Object{}, false
	}
	if v.g.world.Objects.Object(id).Facing == layers.ExiledFaceDown && v.mayLookUnder(id) {
		return v.LookAtFaceDown(id)
	}
	o, ok = v.g.Object(id)
	if o.FaceDown && !v.mayLookUnder(id) {
		o.Commander, o.Card = false, 0
	}
	v.hideDrawn(o.Causes)
	return o, ok
}

// CastOptions is [Game.CastOptions] for the player, with none for a card they don't see.
func (v PlayerView) CastOptions(id model.ObjectID, chosen CastChoices) choices.Options {
	if !v.sees(id) {
		return choices.Options{}
	}
	return v.g.CastOptions(v.player, id, chosen)
}

// CastCost is [Game.CastCost] for the player, with an error for a card they don't see that doesn't tell which it is.
func (v PlayerView) CastCost(id model.ObjectID, chosen CastChoices) (TotalCost, error) {
	if !v.sees(id) {
		return TotalCost{}, fmt.Errorf("costing object %d: %w", id, &spellcast.Error{Stage: spellcast.StagePermission, Err: ErrNoPermission})
	}
	return v.g.CastCost(v.player, id, chosen)
}

// ActivationOptions is [Game.ActivationOptions] for the player, with none for a card they don't see.
func (v PlayerView) ActivationOptions(id model.ObjectID, ability model.AbilityID, chosen CastChoices) choices.Options {
	if !v.sees(id) {
		return choices.Options{}
	}
	return v.g.ActivationOptions(v.player, id, ability, chosen)
}

// Actions is [Game.Actions] for the player.
func (v PlayerView) Actions() []Action { return v.g.Actions(v.player) }

// AttackOptions is [Game.AttackOptions] for the player.
func (v PlayerView) AttackOptions() []model.Attack { return v.g.AttackOptions(v.player) }

// BlockOptions is [Game.BlockOptions] for the player.
func (v PlayerView) BlockOptions() []model.Block { return v.g.BlockOptions(v.player) }

// Question is [Game.Question], with the zero Choice for one another player is asked to make: its options may tell of cards the player doesn't see (400.2), if only how many there are.
func (v PlayerView) Question() (q Question, ok bool) {
	if q, ok = v.g.Question(); q.Player != v.player {
		q.Choice = choices.Choice{}
	}
	return q, ok
}

// The reads below are the game's own: what they read is public (400.2).

// Graveyard is [Game.Graveyard].
func (v PlayerView) Graveyard(p model.PlayerID) []model.ObjectID { return v.g.Graveyard(p) }

// Exile is [Game.Exile].
func (v PlayerView) Exile() []model.ObjectID { return v.g.Exile() }

// CommandZone is [Game.CommandZone].
func (v PlayerView) CommandZone(p model.PlayerID) []model.ObjectID { return v.g.CommandZone(p) }

// Stack is [Game.Stack].
func (v PlayerView) Stack() []model.ObjectID { return v.g.Stack() }

// Permanents is [Game.Permanents].
func (v PlayerView) Permanents(p model.PlayerID) []model.ObjectID { return v.g.Permanents(p) }

// Player is [Game.Player].
func (v PlayerView) Player(p model.PlayerID) (pl Player, ok bool) { return v.g.Player(p) }

// PlayerCount is [Game.PlayerCount].
func (v PlayerView) PlayerCount() int { return v.g.PlayerCount() }

// ActivePlayer is [Game.ActivePlayer].
func (v PlayerView) ActivePlayer() model.PlayerID { return v.g.ActivePlayer() }

// Turn is [Game.Turn].
func (v PlayerView) Turn() int { return v.g.Turn() }

// Step is [Game.Step].
func (v PlayerView) Step() model.Step { return v.g.Step() }

// Triggered is [Game.Triggered], whose Causes don't tell a card drawn that the player doesn't see (402.3).
func (v PlayerView) Triggered() []TriggeredAbility {
	triggered := v.g.Triggered()
	for _, t := range triggered {
		v.hideDrawn(t.Causes)
	}
	return triggered
}

// hideDrawn takes from each draw among the causes the card the player doesn't see. The causes are a read's own copy of them.
func (v PlayerView) hideDrawn(causes []model.Event) {
	for i, e := range causes {
		if d, ok := e.(model.Drawn); ok && !v.sees(d.Card) {
			d.Card = 0
			causes[i] = d
		}
	}
}

// Monarch is [Game.Monarch].
func (v PlayerView) Monarch() (p model.PlayerID, ok bool) { return v.g.Monarch() }

// Commanders is [Game.Commanders].
func (v PlayerView) Commanders(p model.PlayerID) []model.CardID { return v.g.Commanders(p) }

// CommanderDamage is [Game.CommanderDamage].
func (v PlayerView) CommanderDamage(p model.PlayerID, commander model.CardID) int {
	return v.g.CommanderDamage(p, commander)
}

// IsGoaded is [Game.IsGoaded].
func (v PlayerView) IsGoaded(id model.ObjectID) bool { return v.g.IsGoaded(id) }

// DamageStep is [Game.DamageStep].
func (v PlayerView) DamageStep() model.DamageStep { return v.g.DamageStep() }

// CanAttack is [Game.CanAttack].
func (v PlayerView) CanAttack(id model.ObjectID) bool { return v.g.CanAttack(id) }

// MustAttack is [Game.MustAttack].
func (v PlayerView) MustAttack(id model.ObjectID) bool { return v.g.MustAttack(id) }

// CanExert is [Game.CanExert].
func (v PlayerView) CanExert(id model.ObjectID) bool { return v.g.CanExert(id) }

// AttackCost is [Game.AttackCost].
func (v PlayerView) AttackCost(attacks []model.Attack) model.ManaCost { return v.g.AttackCost(attacks) }

// BlockCost is [Game.BlockCost] for the view's player.
func (v PlayerView) BlockCost(blocks []model.Block) model.ManaCost {
	return v.g.BlockCost(v.player, blocks)
}

// MinimumBlockers is [Game.MinimumBlockers].
func (v PlayerView) MinimumBlockers(attacker model.ObjectID) int {
	return v.g.MinimumBlockers(attacker)
}

// MaximumBlockers is [Game.MaximumBlockers].
func (v PlayerView) MaximumBlockers(attacker model.ObjectID) int {
	return v.g.MaximumBlockers(attacker)
}
