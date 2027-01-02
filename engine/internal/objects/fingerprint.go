package objects

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/replacement"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// valueWriter is what the table writes its values in, for the game's fingerprint.
type valueWriter interface {
	// LineOf begins the line of the part's element of the index.
	LineOf(part string, index int)
	Num(n int)
	Bits(s uint64)
	Flag(v bool)
	Text(s string)
	Ints(ns []int)
	ObjectIDs(ids []model.ObjectID)
	// Open and Close bracket a list.
	Open()
	Close()
}

// definitionWriter is what the table writes, for the game's fingerprint, what its cards and objects hold of the cards' data and of what was chosen with it.
type definitionWriter interface {
	// SeenBy has the numbers the parts written next have be worked out as the source sees them, for the player.
	SeenBy(source model.ObjectID, you model.PlayerID)
	Face(f *cardtext.Face)
	Parts(p *cardtext.Parts)
	Targets(targets []model.Target)
	ZoneChangeReplacements(rs []replacement.Of[model.ProposedZoneChange])
	Triggering(t *model.Triggering)
	Counters(c model.Counters)
	Characteristics(c *layers.Characteristics)
}

// fingerprintWriter is what the table writes its cards and objects in.
type fingerprintWriter interface {
	valueWriter
	definitionWriter
}

// FingerprintTriggerKinds writes the kinds of events a card's ability can trigger on, by zone.
func (t *Table) FingerprintTriggerKinds(w valueWriter) {
	for _, kinds := range t.triggerKinds {
		w.Bits(uint64(kinds))
	}
}

// FingerprintOwned writes the lists of the zones the game keeps for player p.
func (t *Table) FingerprintOwned(w valueWriter, p model.PlayerID) {
	own := &t.byOwner[p]
	w.ObjectIDs(own.library)
	w.ObjectIDs(own.hand)
	w.ObjectIDs(own.graveyard)
	w.ObjectIDs(own.commandZone)
}

// Fingerprint writes a line for each card and each object the game has had.
func (t *Table) Fingerprint(w fingerprintWriter) {
	for c := range t.cards {
		w.LineOf("cards", c)
		t.cards[c].fingerprint(w)
	}
	for id := range t.byID {
		w.LineOf("objects", id)
		t.byID[id].fingerprint(w, model.ObjectID(id))
	}
	for i, s := range t.stacked { // none for a game no ability that remembers what it did earlier has been on the stack of
		w.LineOf("remembering ability on the stack", i)
		w.Num(int(s.id))
		w.Num(int(s.ability.source))
		fingerprintAbilityKey(w, s.ability.key)
	}
}

// FingerprintZones writes the lists of the zones the players share.
func (t *Table) FingerprintZones(w valueWriter) {
	w.ObjectIDs(t.battlefield)
	w.ObjectIDs(t.phasedOut)
	w.ObjectIDs(t.stack)
	w.ObjectIDs(t.exile)
	w.ObjectIDs(t.emblems)
}

// fingerprint writes the card's definition as its name, which tells the catalog's apart, and a token's or an emblem's as its face: the card's code makes it
// as it creates the token (111.3) or the emblem (114.2).
func (c *Card) fingerprint(w fingerprintWriter) {
	switch {
	case c.entry == nil:
		w.Face(nil)
	case c.token, c.emblem:
		w.SeenBy(0, c.owner)
		w.Face(&c.entry.Face)
	default:
		w.Text(c.entry.Name)
	}
	w.Num(int(c.owner))
	w.Flag(c.commander)
	w.Flag(c.token)
	w.Flag(c.copy)
	w.Flag(c.emblem)
	w.Bits(uint64(c.triggerZones))
	w.Bits(uint64(c.triggerKinds))
	w.Num(c.commandZoneCasts)
}

// fingerprintOptionalPaid writes the optional costs paid, nothing when none was.
func fingerprintOptionalPaid(w valueWriter, p model.OptionalPaid) {
	if p != (model.OptionalPaid{}) {
		w.Text("optional")
		w.Num(p.Kicked)
		w.Num(p.Squad)
		w.Num(int(p.Gift))
		w.Num(int(p.GiftTo))
	}
}

func fingerprintAbilityKey(w fingerprintWriter, k cardtext.AbilityKey) {
	w.Face(k.Face)
	w.Num(int(k.Grantor))
	w.Num(int(k.Effect))
	w.Num(k.Part)
	w.Num(k.Mod)
}

// fingerprint writes what the abilities of the object remember, nothing for an object none of whose abilities has used anything.
func (u abilityUses) fingerprint(w fingerprintWriter) {
	if u.turn != 0 || len(u.keys) != 0 {
		w.Text("used")
		w.Num(u.turn)
		fingerprintUses(w, u.keys)
	}
	if len(u.ever) != 0 {
		w.Text("chosen for good")
		fingerprintUses(w, u.ever)
	}
}

func fingerprintUses(w fingerprintWriter, uses []abilityUse) {
	w.Open()
	for _, use := range uses {
		fingerprintAbilityKey(w, use.key)
		w.Num(int(use.what))
		w.Num(use.n)
	}
	w.Close()
}

// fingerprint writes what the game remembers of the turn about the object, nothing for one it remembers nothing about.
func (m turnMemory) fingerprint(w fingerprintWriter) {
	if m.tapped != 0 {
		w.Text("tapped this turn")
		w.Num(m.tapped)
	}
	if len(m.damagedBy) != 0 {
		w.Text("damaged this turn by")
		w.Open()
		for _, id := range m.damagedBy {
			w.Num(int(id))
		}
		w.Close()
	}
}

// fingerprintChosen writes what the permanent chose, nothing for one that chose nothing.
func fingerprintChosen(w valueWriter, c model.Chosen) {
	if c != (model.Chosen{}) {
		w.Text("chosen")
		w.Text(c.CreatureType)
		w.Num(int(c.Color))
		w.Text(c.Word)
		w.Num(int(c.CardType))
	}
}

// fingerprint writes the object, but not the ability it is on the stack, which its source's abilities, or its triggering, tell.
func (o *Object) fingerprint(w fingerprintWriter, id model.ObjectID) {
	w.SeenBy(id, o.Controller)
	w.Num(int(o.Zone))
	w.Num(int(o.Form))
	w.Num(int(o.Controller))
	w.Parts(o.Becomes)
	w.Face(o.CopiedFace)
	fingerprintChosen(w, o.Chosen)
	w.Flag(o.Facing != layers.FaceUp)
	if o.Facing != layers.FaceUp {
		w.Num(int(o.Facing)) // what turned it face down, which a face-up object has nothing to say of
	}
	o.cast.fingerprint(w)
	w.Num(int(o.card))
	w.Num(int(o.Source))
	w.Num(int(o.linkedTo))
	w.Num(int(o.until.Source))
	w.Num(int(o.until.From))
	w.Num(int(o.until.Since))
	w.Num(int(o.until.Opponents))
	w.Triggering(o.triggering)
	w.Num(int(o.triggeredAt))
	w.Flag(o.warped)
	w.Num(o.discardedTurn)
	w.Flag(o.CeasedToExist)
	w.Flag(o.tapped)
	w.Num(o.loyaltyActivatedTurn)
	o.uses.fingerprint(w)
	o.memory.fingerprint(w)
	w.Num(o.exertedTurn)
	w.Flag(o.monstrous)
	w.Num(o.damage)
	w.Flag(o.deathtouched)
	w.Counters(o.Counters)
	w.Open()
	for _, s := range o.KeywordStamps {
		w.Num(int(s.Kind))
		w.Num(int(s.At))
	}
	w.Close()
	w.Flag(o.stayedOutOfCommandZone)
	w.Num(o.controlledSinceTurn)
	w.Num(o.enteredTurn)
	w.Flag(o.died)
	w.Num(int(o.became))
	w.Num(int(o.Timestamp))
	w.Characteristics(o.LastKnown)
	w.Num(int(o.LastKnownController))
	if o.LastKnownGoaded { // left out otherwise: the number that follows can't be read as it
		w.Flag(true)
	}
	w.Num(int(o.AttachedTo))
	player, isPlayer := o.AttachedPlayer.Player()
	object, _ := o.AttachedPlayer.Object()
	w.Flag(isPlayer)
	w.Num(int(player))
	w.Num(int(object))
	w.Num(o.turnedOver)
	w.Num(o.sourceTurnedOver)
	w.Num(int(o.phased.Under))
	w.Num(int(o.phased.InUntapStepOf))
	w.Flag(o.phased.Indirectly)
}

func (r *CastRecord) fingerprint(w fingerprintWriter) {
	w.Num(int(r.From))
	w.Ints(r.Modes)
	w.Open()
	for _, targets := range r.Targets {
		w.Targets(targets)
	}
	w.Close()
	if r.Division != nil { // only where something is divided, its "[" telling it from the X that follows
		w.Open()
		for _, shares := range r.Division {
			w.Ints(shares)
		}
		w.Close()
	}
	w.Num(r.X)
	w.Num(int(r.AlternativeCost))
	fingerprintOptionalPaid(w, r.OptionalPaid)
	if len(r.Replicates) > 0 { // only for a spell whose replicate cost was paid
		w.Text("replicate")
		for _, p := range r.Replicates {
			fingerprintAbilityKey(w, p.Instance)
			w.Num(p.Times)
		}
	}
	w.ObjectIDs(r.Paid)
	w.Num(r.LifeSymbols)
	if r.CastBy != 0 { // only for what was cast
		w.Text("castBy")
		w.Num(int(r.CastBy))
	}
	if r.ColorsSpent != 0 { // only for a spell mana was spent on
		w.Text("spent")
		w.Num(int(r.ColorsSpent))
	}
	if len(r.Convoked) != 0 { // only for a spell creatures convoked
		w.Text("convoked")
		w.ObjectIDs(r.Convoked)
	}
	w.ZoneChangeReplacements(r.Replacements)
}
