package game

// State is the top-level game mode.
type State int

const (
	StateMenu State = iota
	StatePlaying
	StateGameOver
)

// targetFoods is how many items the board is kept topped up to.
const targetFoods = 3

// Event is a message for the presentation layer, drained each Update.
type Event struct {
	Type    string   // "toast", "score", or "gameover"
	Food    FoodType // set for "toast"
	Company string   // set for "toast"
	Score   int      // set for "score" and "gameover"
}

// Game is the full game state machine.
type Game struct {
	Board   *Board
	State   State
	Score   int
	Tick    int
	Foods   []Food

	spawner    *Spawner
	w, h       int
	speedMult  float64
	speedUntil int
}

// NewGame returns a game in the Menu state.
func NewGame(w, h int, seed int64) *Game {
	return &Game{
		Board:     NewBoard(w, h),
		State:     StateMenu,
		w:         w,
		h:         h,
		spawner:   NewSpawner(seed),
		speedMult: 1,
	}
}

// Start (re)initialises the board and enters Playing.
func (g *Game) Start() {
	g.Board = NewBoard(g.w, g.h)
	g.State = StatePlaying
	g.Score = 0
	g.Tick = 0
	g.speedMult = 1
	g.speedUntil = 0
	g.Foods = nil
	g.refill()
}

// SetDirection forwards a turn request to the board.
func (g *Game) SetDirection(d Direction) { g.Board.SetDirection(d) }

// TickInterval returns the current milliseconds between ticks, applying any
// active speed effect to the base interval.
func (g *Game) TickInterval(baseMs float64) float64 { return baseMs * g.speedMult }

// occupied returns all cells taken by the snake and current food.
func (g *Game) occupied() []Point {
	pts := make([]Point, 0, len(g.Board.Snake)+len(g.Foods))
	pts = append(pts, g.Board.Snake...)
	for _, f := range g.Foods {
		pts = append(pts, f.Pos)
	}
	return pts
}

// refill tops the board up to targetFoods items.
func (g *Game) refill() {
	for len(g.Foods) < targetFoods {
		f, ok := g.spawner.SpawnFood(g.occupied(), g.w, g.h, g.Tick)
		if !ok {
			return
		}
		g.Foods = append(g.Foods, f)
	}
}

// Update advances the game by one tick and returns the events it produced.
// It is a no-op unless the game is Playing.
func (g *Game) Update() []Event {
	if g.State != StatePlaying {
		return nil
	}
	g.Tick++

	// Expire timed (ghost) food.
	kept := g.Foods[:0]
	for _, f := range g.Foods {
		if f.ExpiresAtTick > 0 && g.Tick >= f.ExpiresAtTick {
			continue
		}
		kept = append(kept, f)
	}
	g.Foods = kept

	// Figure out what (if anything) the head lands on this tick.
	next := g.Board.NextHead()
	eatIdx := -1
	for i, f := range g.Foods {
		if f.Pos == next {
			eatIdx = i
			break
		}
	}

	var events []Event
	grow := false
	if eatIdx >= 0 {
		grow = SpecFor(g.Foods[eatIdx].Type).Grow > 0
	}

	if !g.Board.Advance(grow) {
		g.State = StateGameOver
		return append(events, Event{Type: "gameover", Score: g.Score})
	}

	if eatIdx >= 0 {
		food := g.Foods[eatIdx]
		spec := SpecFor(food.Type)
		g.Score += spec.Score
		if g.Score < 0 {
			g.Score = 0
		}
		if spec.ShrinkOnEat {
			g.Board.Shrink()
		}
		if spec.SpeedTicks > 0 {
			g.speedMult = spec.SpeedMult
			g.speedUntil = g.Tick + spec.SpeedTicks
		}
		g.Foods = append(g.Foods[:eatIdx], g.Foods[eatIdx+1:]...)
		g.refill()
		events = append(events,
			Event{Type: "toast", Food: food.Type, Company: food.Company},
			Event{Type: "score", Score: g.Score},
		)
	}

	// Expire an active speed effect.
	if g.speedUntil > 0 && g.Tick >= g.speedUntil {
		g.speedMult = 1
		g.speedUntil = 0
	}

	return events
}
