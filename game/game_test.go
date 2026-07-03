package game

import "testing"

func TestStartEntersPlayingWithFood(t *testing.T) {
	g := NewGame(20, 20, 1)
	if g.State != StateMenu {
		t.Fatalf("initial state = %v, want Menu", g.State)
	}
	g.Start()
	if g.State != StatePlaying {
		t.Errorf("state after Start = %v, want Playing", g.State)
	}
	if len(g.Foods) != targetFoods {
		t.Errorf("food count = %d, want %d", len(g.Foods), targetFoods)
	}
	if g.Score != 0 || g.Tick != 0 {
		t.Errorf("score/tick = %d/%d, want 0/0", g.Score, g.Tick)
	}
}

// place a single application directly in the snake's path and assert the eat.
func TestEatApplicationGrowsAndScores(t *testing.T) {
	g := NewGame(20, 20, 1)
	g.Start()
	g.Foods = []Food{{Type: FoodApplication, Pos: g.Board.NextHead(), Company: "Globex"}}
	before := len(g.Board.Snake)
	evs := g.Update()
	if len(g.Board.Snake) != before+1 {
		t.Errorf("length = %d, want %d", len(g.Board.Snake), before+1)
	}
	if g.Score != 10 {
		t.Errorf("score = %d, want 10", g.Score)
	}
	if !hasEvent(evs, "toast") || !hasEvent(evs, "score") {
		t.Errorf("expected toast+score events, got %+v", evs)
	}
	if len(g.Foods) != targetFoods {
		t.Errorf("food refilled to %d, want %d", len(g.Foods), targetFoods)
	}
}

func TestEatSpamShrinksAndClampsScore(t *testing.T) {
	g := NewGame(20, 20, 1)
	g.Start()
	g.Foods = []Food{{Type: FoodSpam, Pos: g.Board.NextHead(), Company: "Hooli"}}
	before := len(g.Board.Snake)
	g.Update()
	if len(g.Board.Snake) != before-1 {
		t.Errorf("length = %d, want %d (spam shrinks)", len(g.Board.Snake), before-1)
	}
	if g.Score != 0 {
		t.Errorf("score = %d, want 0 (clamped, no negative)", g.Score)
	}
}

func TestWallCollisionEndsGame(t *testing.T) {
	g := NewGame(3, 3, 1) // head {1,1} moving right
	g.Start()
	g.Foods = nil
	g.Update()        // -> {2,1}
	evs := g.Update() // into wall
	if g.State != StateGameOver {
		t.Errorf("state = %v, want GameOver", g.State)
	}
	if !hasEvent(evs, "gameover") {
		t.Errorf("expected gameover event, got %+v", evs)
	}
}

func TestUpdateIsNoOpWhenNotPlaying(t *testing.T) {
	// Menu state: Update does nothing.
	g := NewGame(20, 20, 1)
	if evs := g.Update(); evs != nil || g.Tick != 0 {
		t.Errorf("Update in Menu: events=%v tick=%d, want nil/0", evs, g.Tick)
	}
	// GameOver state: Update does nothing.
	g2 := NewGame(3, 3, 1)
	g2.Start()
	g2.Foods = nil
	g2.Update() // -> {2,1}
	g2.Update() // into wall -> GameOver
	tickAtOver := g2.Tick
	if g2.State != StateGameOver {
		t.Fatalf("state = %v, want GameOver", g2.State)
	}
	if evs := g2.Update(); evs != nil || g2.Tick != tickAtOver {
		t.Errorf("Update after GameOver: events=%v tick=%d, want nil/%d", evs, g2.Tick, tickAtOver)
	}
}

func TestGhostExpires(t *testing.T) {
	g := NewGame(20, 20, 1)
	g.Start()
	g.Foods = []Food{{Type: FoodGhost, Pos: Point{0, 0}, ExpiresAtTick: g.Tick + 1}}
	g.Update() // tick advances past expiry; ghost far from snake so not eaten
	for _, f := range g.Foods {
		if f.Type == FoodGhost {
			t.Error("ghost should have expired and been removed")
		}
	}
}

func TestTickIntervalReflectsSpeedEffect(t *testing.T) {
	g := NewGame(20, 20, 1)
	g.Start()
	base := 130.0
	if got := g.TickInterval(base); got != base {
		t.Errorf("baseline interval = %v, want %v", got, base)
	}
	g.Foods = []Food{{Type: FoodRejection, Pos: g.Board.NextHead(), Company: "Initech"}}
	g.Update() // rejection speeds you up (SpeedMult 0.7)
	if got := g.TickInterval(base); got >= base {
		t.Errorf("interval after rejection = %v, want < %v", got, base)
	}
}

func hasEvent(evs []Event, typ string) bool {
	for _, e := range evs {
		if e.Type == typ {
			return true
		}
	}
	return false
}
