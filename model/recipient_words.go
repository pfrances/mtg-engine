package model

// Recipient is what receives damage (120.1) or is attacked (508.1b): a player or a permanent. Its zero value is neither, so that no player is one by accident.
type Recipient struct {
	object   ObjectID
	player   PlayerID
	isPlayer bool
}

// RecipientPlayer returns the recipient that is the player.
func RecipientPlayer(p PlayerID) Recipient { return Recipient{player: p, isPlayer: true} }

// RecipientObject returns the recipient that is the permanent: a creature, planeswalker or battle.
func RecipientObject(id ObjectID) Recipient { return Recipient{object: id} }

// RecipientObjects returns the recipients that are the permanents.
func RecipientObjects(ids ...ObjectID) []Recipient {
	r := make([]Recipient, len(ids))
	for i, id := range ids {
		r[i] = RecipientObject(id)
	}
	return r
}

// RecipientPlayers returns the recipients that are the players.
func RecipientPlayers(players ...PlayerID) []Recipient {
	r := make([]Recipient, len(players))
	for i, p := range players {
		r[i] = RecipientPlayer(p)
	}
	return r
}

// Player returns the player it is; ok is false if it isn't one.
func (r Recipient) Player() (p PlayerID, ok bool) { return r.player, r.isPlayer }

// Object returns the permanent it is; ok is false if it isn't one.
func (r Recipient) Object() (id ObjectID, ok bool) { return r.object, r.object != 0 }

// Is reports whether it is the player.
func (r Recipient) Is(p PlayerID) bool { return r == RecipientPlayer(p) }
