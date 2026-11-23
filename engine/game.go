// Package engine implements the rules of Magic: The Gathering to simulate multiplayer Commander games.
package engine

// Step is a step of the turn, or a phase that has no steps (rule 500).
type Step int

const (
	Untap Step = iota
	Upkeep
	Draw
	PrecombatMain
	BeginningOfCombat
	DeclareAttackers
	DeclareBlockers
	CombatDamage
	EndOfCombat
	PostcombatMain
	End
	Cleanup
)

func (s Step) String() string {
	switch s {
	case Untap:
		return "Untap"
	case Upkeep:
		return "Upkeep"
	case Draw:
		return "Draw"
	case PrecombatMain:
		return "PrecombatMain"
	case BeginningOfCombat:
		return "BeginningOfCombat"
	case DeclareAttackers:
		return "DeclareAttackers"
	case DeclareBlockers:
		return "DeclareBlockers"
	case CombatDamage:
		return "CombatDamage"
	case EndOfCombat:
		return "EndOfCombat"
	case PostcombatMain:
		return "PostcombatMain"
	case End:
		return "End"
	case Cleanup:
		return "Cleanup"
	}
	return "Step(?)"
}

type Game struct {
	players  int
	active   int
	priority int
	passes   int // consecutive passes since the last action
	step     Step
	turn     int
	zones    []playerZones
}

type playerZones struct {
	library []string // the top of the library is the last element
	hand    []string
}

// NewGame starts a game for n players; player 0 takes the first turn.
func NewGame(n int) *Game {
	g := &Game{players: n, turn: 1, zones: make([]playerZones, n)}
	g.beginStep(Untap)
	return g
}

func (g *Game) PlayerCount() int    { return g.players }
func (g *Game) ActivePlayer() int   { return g.active }
func (g *Game) PriorityPlayer() int { return g.priority }
func (g *Game) Step() Step          { return g.step }
func (g *Game) Turn() int           { return g.turn }

// PutOnTopOfLibrary puts the cards on the player's library one at a time, so the last one given ends up on top.
func (g *Game) PutOnTopOfLibrary(p int, cards ...string) {
	g.zones[p].library = append(g.zones[p].library, cards...)
}

func (g *Game) LibrarySize(p int) int { return len(g.zones[p].library) }

// Hand returns a copy of the player's hand.
func (g *Game) Hand(p int) []string { return append([]string(nil), g.zones[p].hand...) }

// PassPriority passes priority to the next player in turn order (117.3d).
// Once every player has passed in succession with an empty stack, the step ends (500.2).
func (g *Game) PassPriority() {
	g.passes++
	if g.passes < g.players {
		g.priority = (g.priority + 1) % g.players
		return
	}
	g.beginStep(g.step + 1)
}

// draw moves the top card of the player's library to their hand (121.1).
func (g *Game) draw(p int) {
	z := &g.zones[p]
	if len(z.library) == 0 {
		return
	}
	top := z.library[len(z.library)-1]
	z.library = z.library[:len(z.library)-1]
	z.hand = append(z.hand, top)
}

func (g *Game) beginStep(s Step) {
	if s > Cleanup {
		g.active = (g.active + 1) % g.players
		g.turn++
		s = Untap
	}
	g.step = s
	g.passes = 0
	g.priority = g.active
	if s == Draw {
		// 504.1; 103.8c: in a multiplayer game nobody skips the draw of their first turn.
		g.draw(g.active)
	}
	// 502.4, 514.3: no player receives priority during the untap and cleanup steps.
	if s == Untap || s == Cleanup {
		g.beginStep(s + 1)
	}
}
