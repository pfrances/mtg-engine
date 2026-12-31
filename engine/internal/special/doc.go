// Package special takes the special actions of playing a land (116.2a, 305.1), turning a face-down permanent face up (116.2b, 701.40b, 702.37e) and suspending a card (116.2f, 702.62a),
// and plays the lands an instruction has a player play (305, 608.2g).
//
// It keeps nothing: what it changes is the objects', the players', the turn's, the counters' and the zone changes'.
// It reads and writes the state the mechanics share ([world.State]), and asks for what is another's through [Asks].
package special
