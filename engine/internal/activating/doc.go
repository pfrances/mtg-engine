// Package activating activates non-mana activated abilities, of permanents and of cards and emblems in other zones (602, 606.3, 113.6).
//
// It keeps nothing: what it changes is the objects', the turn's and the zone changes'.
// It reads and writes the state the mechanics share ([world.State]), and asks for what is another's through [Asks].
package activating
