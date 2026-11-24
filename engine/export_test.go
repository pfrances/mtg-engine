package engine

import (
	"slices"

	"mtg-engine/model"
)

// Scenario setup for the black-box tests: these put a game in a given state without playing up to it.

// mustLookupCard returns the definition of the named card, which a test names by a constant.
func mustLookupCard(g *Game, name string) *CardDef {
	def, ok := g.catalog.lookup(name)
	if !ok {
		panic("test names a card the catalog doesn't hold: " + name) //nolint:forbidigo // a static-arg Must helper of the test bridges: a misspelt card name is a bug in the test
	}
	return def
}

// Library returns the objects in the player's library, from the bottom up: the last one is on top.
func Library(g *Game, p PlayerID) []ObjectID { return slices.Clone(g.players[p].library) }

// PutOnTopOfLibrary puts new cards the player owns on their library one at a time, so the last one given ends up on top.
func PutOnTopOfLibrary(g *Game, p PlayerID, cards ...string) {
	for _, name := range cards {
		g.putCard(g.newCard(mustLookupCard(g, name), p, false), zoneLibrary, p)
	}
}

// PutCardInHand puts a new card of the definition, which the catalog needn't hold, into the player's hand, and returns the object it becomes:
// a test gives it the abilities the rule it checks needs, which no card of the catalog may have.
func PutCardInHand(g *Game, p PlayerID, def *CardDef) ObjectID {
	return g.putCard(g.newCard(def, p, false), zoneHand, p)
}

// PutCommanderInCommandZone puts a new card of the definition, which the catalog needn't hold, into the player's command zone as a commander they own (903.6),
// and returns the object it becomes; see [PutCardInHand].
func PutCommanderInCommandZone(g *Game, p PlayerID, def *CardDef) ObjectID {
	return g.putCard(g.newCard(def, p, true), zoneCommand, p)
}

// PutInHand puts new cards the player owns into their hand and returns the objects they become.
func PutInHand(g *Game, p PlayerID, cards ...string) []ObjectID {
	ids := make([]ObjectID, 0, len(cards))
	for _, name := range cards {
		ids = append(ids, g.putCard(g.newCard(mustLookupCard(g, name), p, false), zoneHand, p))
	}
	return ids
}

// PutOntoBattlefield puts a new card the player owns onto the battlefield under their control, untapped, and returns the permanent it becomes.
func PutOntoBattlefield(g *Game, p PlayerID, name string) ObjectID {
	return PutOntoBattlefieldOwnedBy(g, p, p, name)
}

// PutOntoBattlefieldOwnedBy puts a new card the owner owns onto the battlefield, untapped, under the controller's control, and returns the permanent it becomes.
// It is as if the controller had cast the owner's card before the game began, so that no control-changing effect gives it to them (110.2)
// and they have controlled it continuously since their most recent turn began (302.6).
func PutOntoBattlefieldOwnedBy(g *Game, owner, controller PlayerID, name string) ObjectID {
	id := g.putCard(g.newCard(mustLookupCard(g, name), owner, false), zoneBattlefield, controller)
	g.objects[id].enteredTurn = 0
	return id
}

// PutTokenOntoBattlefield puts a token that is as the named card onto the battlefield under the player's control, as an effect would create it (111.1), and returns the permanent it is.
func PutTokenOntoBattlefield(g *Game, p PlayerID, name string) ObjectID {
	c := g.newCard(mustLookupCard(g, name), p, false)
	g.cards[c].token = true
	id := g.putCard(c, zoneBattlefield, p)
	g.record(model.EnteredZone{Object: id, To: zoneBattlefield})
	return id
}

// PutCommanderOntoBattlefield moves the owner's commander from their command zone onto the battlefield, untapped, under the controller's control,
// and returns the permanent it becomes; see [PutOntoBattlefieldOwnedBy].
func PutCommanderOntoBattlefield(g *Game, owner, controller PlayerID) ObjectID {
	commander := g.players[owner].commandZone[0]
	id := g.moveObject(commander, zoneBattlefield, controller)
	g.objects[id].enteredTurn = 0
	return id
}

// AddMana puts one mana of the color in the player's mana pool, as if they had activated a mana ability earlier in the step.
func AddMana(g *Game, p PlayerID, c Color) {
	g.players[p].pool[c]++
}

// SetLife sets the player's life total, as if they had gained or lost life earlier in the game.
func SetLife(g *Game, p PlayerID, life int) {
	if delta := life - g.players[p].life; delta >= 0 {
		g.gainLife(p, delta)
	} else {
		g.loseLife(p, -delta)
	}
}

// Tap taps the permanent, as if it had been tapped earlier in the turn.
func Tap(g *Game, id ObjectID) {
	g.setTapped(id, true)
}

// GivePoisonCounters gives the player n poison counters, as if a source with infect or toxic had dealt them damage earlier in the game.
func GivePoisonCounters(g *Game, p PlayerID, n int) {
	g.addPlayerCounters(p, CounterKindPoison, n)
}

// DealCommanderDamage records n combat damage dealt to player p by the commander, as if it had dealt it earlier in the game.
// It changes no life total: only the count toward 21 (903.10a).
func DealCommanderDamage(g *Game, p PlayerID, commander CardID, n int) {
	g.players[p].addCommanderDamage(commander, n)
}

// PutCounters puts n counters of the kind on the object, as if a spell or ability had put them there.
func PutCounters(g *Game, id ObjectID, kind CounterKind, n int) {
	g.addCounters(id, kind, n)
}

// ExilePermanent exiles the permanent, as if a spell or ability had exiled it.
func ExilePermanent(g *Game, id ObjectID) {
	g.moveObject(id, zoneExile, g.owner(id))
}

// CheckDefinition returns why the card definition is malformed, if it is, as the catalog checks each of its definitions as it is built.
var CheckDefinition = checkDefinition //nolint:gochecknoglobals // a test bridge to an internal leaf, the stdlib's export_test.go shape

// PerformStateBasedActions checks state-based actions once and performs those that apply (704.3), as the game does before a player would receive priority.
func PerformStateBasedActions(g *Game) { g.performStateBasedActions() }

// ReturnFromExile returns the card from exile to the battlefield under its owner's control, as if a spell or ability had returned it, and returns the permanent it becomes.
func ReturnFromExile(g *Game, id ObjectID) ObjectID {
	return g.moveObject(id, zoneBattlefield, g.owner(id))
}

// PutInGraveyard puts a new card the player owns into their graveyard, as if it had been put there earlier in the game.
func PutInGraveyard(g *Game, p PlayerID, name string) {
	g.putCard(g.newCard(mustLookupCard(g, name), p, false), zoneGraveyard, p)
}

// BeginUpkeep has the abilities that trigger at the beginning of player 0's upkeep trigger, forgetting those that triggered before.
func BeginUpkeep(g *Game) {
	g.pending = g.pending[:0]
	g.record(model.StepBegan{Step: StepUpkeep, Active: 0})
}

// PutIntoGraveyard moves the permanent to its owner's graveyard and returns what has the abilities that trigger on that trigger again, forgetting those that triggered before.
func PutIntoGraveyard(g *Game, id ObjectID) (again func()) {
	became := g.moveObject(id, zoneGraveyard, g.owner(id))
	return func() {
		g.pending = g.pending[:0]
		g.beginSimultaneous()
		g.record(model.LeftZone{Object: id, Became: became, From: zoneBattlefield, To: zoneGraveyard})
		g.record(model.EnteredZone{Object: became, Was: id, From: zoneBattlefield, To: zoneGraveyard})
		g.endSimultaneous()
	}
}

// Simultaneously has what the function does happen at once, as one event.
func Simultaneously(g *Game, do func()) {
	g.beginSimultaneous()
	do()
	g.endSimultaneous()
}

// Draw has the player draw a card.
func Draw(g *Game, p PlayerID) { g.draw(p) }

// ReturnToHand returns the object to its owner's hand, as if a spell or ability had returned it.
func ReturnToHand(g *Game, id ObjectID) { g.moveObject(id, zoneHand, g.owner(id)) }

// HasKeyword reports whether the object has the keyword ability.
func HasKeyword(g *Game, id ObjectID, k Keyword) bool { return g.hasKeyword(id, k) }

// CanBlock reports whether the permanent is able to block (509.1a-b).
func CanBlock(g *Game, id ObjectID) bool { return g.canBlock(id) }

// Changed has the characteristics of permanents computed again when they are next read.
func Changed(g *Game) { g.changed() }

// ComputeCharacteristics computes the characteristics of every permanent, whether something changed or not.
func ComputeCharacteristics(g *Game) { g.computeTable() }

// AllAttacks returns the attacks on the defender with each creature of the player that can attack.
func AllAttacks(g *Game, p, defender PlayerID) []Attack {
	var attacks []Attack
	for _, id := range g.permanentsControlledBy(p) {
		if g.isCreature(id) && !g.objects[id].tapped && !g.isSummoningSick(id) {
			attacks = append(attacks, Attack{Attacker: id, Defender: defender})
		}
	}
	return attacks
}

// Leave has the player leave the game.
func Leave(g *Game, p PlayerID) { g.leave(p) }

// Affect has a continuous effect make the changes to the object, as a spell or ability resolving would.
func Affect(g *Game, id ObjectID, d model.Duration, changes ...model.Change) {
	g.affect(g.view(id, g.controller(id)), d, []ObjectID{id}, changes)
}

// EndOfTurn ends the effects that last until end of turn.
func EndOfTurn(g *Game) { g.endEffects(model.DurationEndOfTurn) }

// CountMatching returns the number of permanents that match, as the player sees them.
func CountMatching(g *Game, p PlayerID, f ObjectFilter) int { return len(g.view(0, p).Permanents(f)) }
