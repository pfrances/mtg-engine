package sim

// Report is what a [Series] tells of its games.
type Report struct {
	Games int          // the games played, the faulty ones included
	Decks []DeckReport // in the order of [Series.Decks]

	// Faulty are the games that stopped on a fault of the game, an error of the play or a panic, which count for no deck: the decks then played each seat unequally.
	Faulty []FaultyGame
}

// FaultyGame is a game of a series that couldn't be played out.
type FaultyGame struct {
	Seed uint64 // of the game and of the agent
	Err  error
}

// DeckReport is what a deck did in the games of a series.
type DeckReport struct {
	Wins       []Turn // the winning turn of each game it won
	Losses     int
	Draws      int
	Unfinished int // the games left as they were with the deck's player in them ([PlayOptions])

	// Cards are the cards of the deck, its commanders included, by name.
	Cards []CardReport
}

// Games returns how many games count for the deck: those it won, lost, drew and left unfinished, of which a win rate is a part.
func (d *DeckReport) Games() int { return len(d.Wins) + d.Losses + d.Draws + d.Unfinished }

// CardReport is what was done with the cards of one name of a deck, in all the games that count, as [CardTally] counts it in one.
type CardReport struct {
	Name   string
	Copies int // how many the deck holds

	Drawn        int
	Cast         int // a land's is 0, as it is played (305.1)
	CastByOthers int
	InHand       int
	FirstCasts   []Turn // the turn of the first cast, of each game it was cast in by the deck's player
}
