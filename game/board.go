package game

// Point is an (x, y) cell coordinate on the grid.
type Point struct{ X, Y int }

// Direction is one of four cardinal movement directions.
type Direction int

const (
	DirUp Direction = iota
	DirDown
	DirLeft
	DirRight
)

// Delta returns the per-tick coordinate change for the direction.
func (d Direction) Delta() Point {
	switch d {
	case DirUp:
		return Point{0, -1}
	case DirDown:
		return Point{0, 1}
	case DirLeft:
		return Point{-1, 0}
	default: // DirRight
		return Point{1, 0}
	}
}

func (d Direction) opposite() Direction {
	switch d {
	case DirUp:
		return DirDown
	case DirDown:
		return DirUp
	case DirLeft:
		return DirRight
	default:
		return DirLeft
	}
}

// Board holds the grid dimensions and the snake. Snake[0] is the head.
type Board struct {
	Width, Height int
	Snake         []Point
	Dir           Direction
	pendingDir    Direction
}

// NewBoard returns a board with a length-3 snake centred and moving right.
func NewBoard(w, h int) *Board {
	cx, cy := w/2, h/2
	return &Board{
		Width:      w,
		Height:     h,
		Snake:      []Point{{cx, cy}, {cx - 1, cy}, {cx - 2, cy}},
		Dir:        DirRight,
		pendingDir: DirRight,
	}
}

// Head returns the snake's head cell.
func (b *Board) Head() Point { return b.Snake[0] }

// NextHead returns the cell the head will move into on the next Advance,
// without mutating the board.
func (b *Board) NextHead() Point {
	d := b.pendingDir.Delta()
	h := b.Snake[0]
	return Point{h.X + d.X, h.Y + d.Y}
}

// SetDirection buffers a turn for the next Advance. A reversal of the
// currently committed direction is ignored, which prevents the snake from
// doubling back on itself.
func (b *Board) SetDirection(d Direction) {
	if d == b.Dir.opposite() {
		return
	}
	b.pendingDir = d
}

// Occupies reports whether any snake segment currently sits on p.
func (b *Board) Occupies(p Point) bool {
	for _, s := range b.Snake {
		if s == p {
			return true
		}
	}
	return false
}

// Advance commits the buffered direction and moves the snake one cell.
// When grow is true the tail is kept (snake lengthens by one); otherwise the
// tail cell is dropped. It returns false if the move hits a wall or the
// snake's own body, signalling game over. On a false return the board is left
// unmutated.
func (b *Board) Advance(grow bool) bool {
	d := b.pendingDir.Delta()
	head := b.Snake[0]
	next := Point{head.X + d.X, head.Y + d.Y}

	if next.X < 0 || next.X >= b.Width || next.Y < 0 || next.Y >= b.Height {
		return false
	}
	// When not growing, the tail moves out of the way this tick, so the tail
	// cell does not count as a collision.
	limit := len(b.Snake)
	if !grow {
		limit--
	}
	for i := 0; i < limit; i++ {
		if b.Snake[i] == next {
			return false
		}
	}

	// Commit the buffered direction only once the move is known to succeed,
	// so a collision leaves the board unmutated.
	b.Dir = b.pendingDir
	b.Snake = append([]Point{next}, b.Snake...)
	if !grow {
		b.Snake = b.Snake[:len(b.Snake)-1]
	}
	return true
}

// Shrink removes one tail segment, never going below length 1.
func (b *Board) Shrink() {
	if len(b.Snake) > 1 {
		b.Snake = b.Snake[:len(b.Snake)-1]
	}
}
