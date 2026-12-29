// Package activating activates non-mana activated abilities, of permanents and of cards and emblems in other zones (602, 606.3, 113.6),
// and takes the special actions of playing a land (116.2a, 305.1), turning a face-down permanent face up (116.2b, 701.40b) and suspending a card (116.2f, 702.62a).
//
// It keeps nothing: what it changes is the objects', the players', the turn's, the counters' and the zone changes'.
// It asks the game for each thing that is another's, through the interfaces it declares.
package activating
