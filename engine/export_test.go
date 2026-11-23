package engine

import "slices"

// Scenario setup for the black-box tests: these put a game in a given state without playing up to it.

// PutOnTopOfLibrary puts the cards on the player's library one at a time, so the last one given ends up on top.
func PutOnTopOfLibrary(g *Game, p PlayerID, cards ...string) {
	g.players[p].library = append(g.players[p].library, cards...)
}

// PutInHand puts the cards into the player's hand.
func PutInHand(g *Game, p PlayerID, cards ...string) {
	g.players[p].hand = append(g.players[p].hand, cards...)
}

// PutOntoBattlefield puts the named card onto the battlefield under the player's control, untapped, and returns the permanent it becomes.
func PutOntoBattlefield(g *Game, p PlayerID, name string) ObjectID {
	return PutOntoBattlefieldOwnedBy(g, p, p, name)
}

// PutOntoBattlefieldOwnedBy puts the owner's named card onto the battlefield, untapped, under the controller's control, and returns the permanent it becomes.
// It is as if the controller had cast the owner's card before the game began, so that no control-changing effect gives it to them (110.2)
// and they have controlled it continuously since their most recent turn began (302.6).
func PutOntoBattlefieldOwnedBy(g *Game, owner, controller PlayerID, name string) ObjectID {
	id := g.putOntoBattlefield(owner, controller, name)
	g.players[controller].permanent(id).enteredTurn = 0
	return id
}

// PutCommanderOntoBattlefield moves the owner's commander from their command zone onto the battlefield, untapped, under the controller's control,
// and returns the permanent it becomes; see [PutOntoBattlefieldOwnedBy].
func PutCommanderOntoBattlefield(g *Game, owner, controller PlayerID) ObjectID {
	commander := g.players[owner].commander
	removeCard(&g.players[owner].commandZone, commander)
	return PutOntoBattlefieldOwnedBy(g, owner, controller, commander)
}

// AddMana puts one mana of the color in the player's mana pool, as if they had activated a mana ability earlier in the step.
func AddMana(g *Game, p PlayerID, c Color) {
	g.players[p].pool[c]++
}

// SetLife sets the player's life total, as if they had gained or lost life earlier in the game.
func SetLife(g *Game, p PlayerID, life int) {
	g.players[p].life = life
}

// Tap taps the permanent, as if it had been tapped earlier in the turn.
func Tap(g *Game, id ObjectID) {
	for p := range g.players {
		if perm := g.players[p].permanent(id); perm != nil {
			perm.Tapped = true
		}
	}
}

// GivePoisonCounters gives the player n poison counters, as if a source with infect or toxic had dealt them damage earlier in the game.
func GivePoisonCounters(g *Game, p PlayerID, n int) {
	g.players[p].poison += n
}

// DealCommanderDamage records n combat damage dealt to player p by the commander the owner owns, as if it had dealt it earlier in the game.
// It changes no life total: only the count toward 21 (903.10a).
func DealCommanderDamage(g *Game, p, owner PlayerID, n int) {
	g.players[p].commanderDamage[owner] += n
}

// ExilePermanent exiles the permanent, as if a spell or ability had exiled it.
func ExilePermanent(g *Game, id ObjectID) {
	for p := range g.players {
		pl := &g.players[p]
		if perm := pl.permanent(id); perm != nil {
			g.exile = append(g.exile, exiledCard{name: perm.Name, owner: perm.owner})
			pl.battlefield = slices.DeleteFunc(pl.battlefield, func(perm Permanent) bool { return perm.ID == id })
		}
	}
}
