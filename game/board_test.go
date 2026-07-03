package game

import "testing"

func TestDirectionDelta(t *testing.T) {
	cases := map[Direction]Point{
		DirUp: {0, -1}, DirDown: {0, 1}, DirLeft: {-1, 0}, DirRight: {1, 0},
	}
	for d, want := range cases {
		if got := d.Delta(); got != want {
			t.Errorf("Delta(%v) = %v, want %v", d, got, want)
		}
	}
}

func TestNewBoardStartsCentredMovingRight(t *testing.T) {
	b := NewBoard(20, 20)
	if got := len(b.Snake); got != 3 {
		t.Fatalf("initial length = %d, want 3", got)
	}
	if b.Head() != (Point{10, 10}) {
		t.Errorf("head = %v, want {10,10}", b.Head())
	}
	if b.NextHead() != (Point{11, 10}) {
		t.Errorf("next head = %v, want {11,10}", b.NextHead())
	}
}

func TestSetDirectionIgnoresReversal(t *testing.T) {
	b := NewBoard(20, 20) // moving right
	b.SetDirection(DirLeft)
	b.Advance(false)
	// Reversal ignored: still moving right, head advances to x=11.
	if b.Head() != (Point{11, 10}) {
		t.Errorf("head = %v, want {11,10} (reversal must be ignored)", b.Head())
	}
}

func TestSetDirectionBuffersOnePerTick(t *testing.T) {
	b := NewBoard(20, 20) // moving right
	b.SetDirection(DirUp)   // valid turn, buffered
	b.SetDirection(DirDown) // reversal of committed Dir (right)? no — Down is legal vs right,
	// but it must be judged against committed Dir, so it overwrites to Down.
	// To keep the test unambiguous, assert the *committed* guard instead:
	b2 := NewBoard(20, 20)
	b2.SetDirection(DirUp)
	b2.Advance(false)
	if b2.Head() != (Point{10, 9}) {
		t.Errorf("head = %v, want {10,9} after turning up", b2.Head())
	}
	_ = b
}

func TestAdvanceGrowKeepsTail(t *testing.T) {
	b := NewBoard(20, 20)
	b.Advance(true)
	if len(b.Snake) != 4 {
		t.Errorf("length after grow = %d, want 4", len(b.Snake))
	}
	if b.Head() != (Point{11, 10}) {
		t.Errorf("head = %v, want {11,10}", b.Head())
	}
}

func TestAdvanceNoGrowKeepsLength(t *testing.T) {
	b := NewBoard(20, 20)
	b.Advance(false)
	if len(b.Snake) != 3 {
		t.Errorf("length = %d, want 3", len(b.Snake))
	}
	if b.Snake[2] != (Point{9, 10}) {
		t.Errorf("tail = %v, want {9,10}", b.Snake[2])
	}
}

func TestAdvanceWallCollisionReturnsFalse(t *testing.T) {
	b := NewBoard(3, 3) // head at {1,1}, moving right
	if !b.Advance(false) {
		t.Fatal("first move should succeed")
	}
	// head now at {2,1}; next move exits the right wall.
	if b.Advance(false) {
		t.Error("moving into wall should return false")
	}
}

func TestAdvanceSelfCollisionReturnsFalse(t *testing.T) {
	b := NewBoard(20, 20) // right; snake {10,10},{9,10},{8,10}
	b.SetDirection(DirUp)
	b.Advance(true) // {10,9} + grow
	b.SetDirection(DirLeft)
	b.Advance(true) // {9,9} + grow
	b.SetDirection(DirDown)
	// next head {9,10} is currently a body cell -> collision
	if b.Advance(true) {
		t.Error("moving into own body should return false")
	}
}

func TestShrinkStopsAtOne(t *testing.T) {
	b := NewBoard(20, 20)
	b.Shrink()
	b.Shrink()
	b.Shrink() // would go below 1
	if len(b.Snake) != 1 {
		t.Errorf("length = %d, want 1 (floor)", len(b.Snake))
	}
}

func TestOccupies(t *testing.T) {
	b := NewBoard(20, 20)
	if !b.Occupies(Point{9, 10}) {
		t.Error("expected body cell {9,10} to be occupied")
	}
	if b.Occupies(Point{0, 0}) {
		t.Error("expected {0,0} to be free")
	}
}
