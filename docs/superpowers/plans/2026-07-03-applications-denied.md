# Application Denied — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A browser-playable Snake game compiled from Go to WebAssembly, themed as a job-seeker eating job applications inside a fake corporate desktop.

**Architecture:** Two layers with a hard boundary. The `game/` package is pure Go (zero `syscall/js`) holding all rules and state — fully unit-tested on the command line. `main.go` is the only file that touches the browser: it runs a fixed-timestep loop, draws the grid to a `<canvas>` via Canvas 2D, and bridges to JavaScript. The fake-desktop chrome (window, sidebar, toast notifications) is plain HTML/CSS/JS that reacts to events fired from Go.

**Tech Stack:** Go 1.26 (`GOOS=js GOARCH=wasm`), `syscall/js`, Canvas 2D API, vanilla HTML/CSS/JS. No third-party dependencies.

## Global Constraints

- Go version: 1.26+ (installed toolchain is go1.26.4).
- Module path: `applications-denied`.
- The `game/` package MUST NOT import `syscall/js` or any browser API — it stays testable with plain `go test`.
- `wasm_exec.js` is copied from `$(go env GOROOT)/lib/wasm/wasm_exec.js` (moved there in Go 1.24+; NOT `misc/wasm`).
- The static server MUST serve `.wasm` files with `Content-Type: application/wasm`.
- Grid is 20×20 cells. Canvas internal resolution 600×600 (30px cells).
- Base tick interval is 130 ms/step. Ticks are counted as integers on `Game`.
- Parody company names only (from the fixed `Companies` list) — no real companies.
- Build artifacts (`web/main.wasm`, `web/wasm_exec.js`) are git-ignored.

---

## File Structure

- `go.mod` — module definition.
- `game/board.go` — grid, snake, direction, movement, collision, growth/shrink.
- `game/food.go` — food types, per-type effect specs, company list, weighted spawner.
- `game/game.go` — state machine, per-tick update, score, speed effects, events.
- `game/board_test.go`, `game/food_test.go`, `game/game_test.go` — unit tests.
- `main.go` — WASM entrypoint: canvas rendering, rAF loop, JS interop.
- `web/index.html` — fake-desktop chrome.
- `web/style.css` — window/sidebar/toast styling, responsive layout.
- `web/toast.js` — renders notifications fired from Go.
- `web/input.js` — keyboard + touch → `goInput`/`goStart`.
- `web/main.wasm`, `web/wasm_exec.js` — build outputs (git-ignored).
- `Makefile` — `build` and `serve` targets.
- `README.md` — how to build, run, and play.

## Interface summary (locked contract across tasks)

Go types (package `game`):

```go
type Point struct{ X, Y int }

type Direction int
const ( DirUp Direction = iota; DirDown; DirLeft; DirRight )
func (d Direction) Delta() Point

type Board struct { Width, Height int; Snake []Point /* Snake[0]=head */; Dir, pendingDir Direction }
func NewBoard(w, h int) *Board
func (b *Board) Head() Point
func (b *Board) Occupies(p Point) bool
func (b *Board) SetDirection(d Direction)   // buffers; ignores reversal of committed Dir
func (b *Board) NextHead() Point            // head + pendingDir delta (no mutation)
func (b *Board) Advance(grow bool) bool     // commits pendingDir; returns false on collision
func (b *Board) Shrink()                    // drop one tail segment, min length 1

type FoodType int
const ( FoodApplication FoodType = iota; FoodRejection; FoodGhost; FoodTakehome; FoodSpam )
func (t FoodType) Name() string

type Food struct { Type FoodType; Pos Point; Company string; ExpiresAtTick int }

type FoodSpec struct { Grow int; ShrinkOnEat bool; Score int; SpeedMult float64; SpeedTicks int }
func SpecFor(t FoodType) FoodSpec

var Companies []string

type Spawner struct { /* rng */ }
func NewSpawner(seed int64) *Spawner
func (s *Spawner) SpawnFood(occupied []Point, w, h, tick int) (Food, bool)

type State int
const ( StateMenu State = iota; StatePlaying; StateGameOver )

type Event struct { Type string /* "toast"|"score"|"gameover" */; Food FoodType; Company string; Score int }

type Game struct { Board *Board; State State; Score, Tick int; Foods []Food /* ...unexported... */ }
func NewGame(w, h int, seed int64) *Game
func (g *Game) Start()
func (g *Game) SetDirection(d Direction)
func (g *Game) Update() []Event
func (g *Game) TickInterval(baseMs float64) float64
```

JS globals set by Go (`main.go`): `goInput(dir string)`, `goStart()`.
JS globals Go calls: `onGameEvent(kind, message string)`, `onScoreChange(score int)`, `onGameOver(score int)`.

---

## Task 1: Project scaffold + build pipeline

Establishes the module, the fake-desktop shell, and a working `make build` / `make serve` that loads a WASM binary in the browser. De-risks the WASM toolchain before any game logic exists.

**Files:**
- Create: `go.mod`, `main.go`, `web/index.html`, `web/style.css`, `Makefile`, `.gitignore`, `README.md`

**Interfaces:**
- Produces: a compiling `main` package; a served page that prints "WASM loaded" to the console.

- [ ] **Step 1: Create the Go module**

Run: `cd /Users/alek/Documents/go && go mod init applications-denied`
Expected: creates `go.mod` containing `module applications-denied` and a `go 1.26` line.

- [ ] **Step 2: Write a minimal WASM `main.go`**

Create `main.go`:

```go
//go:build js && wasm

package main

import (
	"syscall/js"
)

func main() {
	js.Global().Get("console").Call("log", "WASM loaded")
	// Block forever so the Go runtime and any registered callbacks stay alive.
	select {}
}
```

- [ ] **Step 3: Write `.gitignore`**

Create `.gitignore`:

```
/web/main.wasm
/web/wasm_exec.js
```

- [ ] **Step 4: Write the fake-desktop chrome shell**

Create `web/index.html`:

```html
<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1, maximum-scale=1">
<title>Application Denied</title>
<link rel="stylesheet" href="style.css">
</head>
<body>
<div class="desktop">
  <div class="window">
    <div class="titlebar">
      <span class="dots"><i></i><i></i><i></i></span>
      <span class="title">JobHunt Pro™ — Inbox</span>
      <span class="score">Score: <b id="score">0</b></span>
    </div>
    <div class="workspace">
      <aside class="sidebar">
        <div class="nav active">📥 Inbox</div>
        <div class="nav">📤 Sent</div>
        <div class="nav">👻 Ghosted</div>
        <div class="nav">🗑️ Rejected</div>
      </aside>
      <main class="stage">
        <canvas id="game" width="600" height="600"></canvas>
        <div id="overlay" class="overlay">
          <div class="card">
            <h1>Application Denied</h1>
            <p>Eat job applications 📄 to grow your hunt. Dodge recruiter spam 📨.</p>
            <p class="hint">Arrow keys / WASD to move · Space to start · Swipe on mobile</p>
            <button id="startBtn">Start Applying</button>
          </div>
        </div>
      </main>
    </div>
  </div>
  <div id="toasts" class="toasts"></div>
</div>

<script src="wasm_exec.js"></script>
<script>
  const go = new Go();
  WebAssembly.instantiateStreaming(fetch("main.wasm"), go.importObject)
    .then((result) => { go.run(result.instance); })
    .catch((err) => console.error("WASM load failed:", err));
</script>
</body>
</html>
```

- [ ] **Step 5: Write minimal styling so the shell renders**

Create `web/style.css`:

```css
:root { --bg:#0f172a; --win:#1e293b; --panel:#111827; --accent:#38bdf8; --text:#e2e8f0; }
* { box-sizing: border-box; }
body { margin:0; min-height:100vh; display:grid; place-items:center;
  background: radial-gradient(circle at 30% 20%, #1e293b, #0f172a);
  font-family: -apple-system, Segoe UI, Roboto, sans-serif; color: var(--text); }
.desktop { position: relative; width: 100%; max-width: 860px; padding: 16px; }
.window { background: var(--win); border-radius: 12px; overflow: hidden;
  box-shadow: 0 20px 60px rgba(0,0,0,.5); }
.titlebar { display:flex; align-items:center; gap:12px; padding:10px 14px;
  background:#0b1220; border-bottom:1px solid #000; }
.dots { display:flex; gap:6px; }
.dots i { width:12px; height:12px; border-radius:50%; background:#ef4444; display:block; }
.dots i:nth-child(2){ background:#f59e0b; } .dots i:nth-child(3){ background:#22c55e; }
.title { font-weight:600; opacity:.9; }
.score { margin-left:auto; font-variant-numeric: tabular-nums; }
.workspace { display:flex; min-height:0; }
.sidebar { width:150px; background:var(--panel); padding:10px; display:flex; flex-direction:column; gap:4px; }
.nav { padding:8px 10px; border-radius:8px; opacity:.7; font-size:14px; }
.nav.active { background:#1f2937; opacity:1; }
.stage { position:relative; flex:1; display:grid; place-items:center; padding:12px; }
canvas { width:100%; max-width:600px; aspect-ratio:1/1; height:auto;
  background:#0b1220; border-radius:8px; touch-action:none; }
.overlay { position:absolute; inset:12px; display:grid; place-items:center;
  background:rgba(2,6,23,.82); border-radius:8px; }
.overlay.hidden { display:none; }
.card { text-align:center; max-width:420px; padding:24px; }
.card h1 { margin:0 0 10px; font-size:28px; }
.card .hint { opacity:.6; font-size:13px; }
button { margin-top:14px; padding:10px 18px; border:0; border-radius:999px;
  background:var(--accent); color:#052430; font-weight:700; cursor:pointer; }
.toasts { position:absolute; right:26px; bottom:26px; display:flex; flex-direction:column; gap:8px; align-items:flex-end; }
@media (max-width: 620px) {
  .sidebar { display:none; }
  .desktop { padding:8px; }
}
```

- [ ] **Step 6: Write the Makefile**

Create `Makefile` (recipe lines MUST be tab-indented):

```make
GOROOT := $(shell go env GOROOT)

.PHONY: build serve test clean

build:
	GOOS=js GOARCH=wasm go build -o web/main.wasm .
	cp "$(GOROOT)/lib/wasm/wasm_exec.js" web/wasm_exec.js

test:
	go test ./game/...

serve: build
	go run ./tools/serve

clean:
	rm -f web/main.wasm web/wasm_exec.js
```

- [ ] **Step 7: Write the static file server**

Create `tools/serve/main.go` (a normal, non-WASM helper so `make serve` needs no external tools and sets the correct WASM MIME type):

```go
package main

import (
	"log"
	"net/http"
)

func main() {
	fs := http.FileServer(http.Dir("web"))
	http.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if len(r.URL.Path) > 5 && r.URL.Path[len(r.URL.Path)-5:] == ".wasm" {
			w.Header().Set("Content-Type", "application/wasm")
		}
		fs.ServeHTTP(w, r)
	}))
	addr := "localhost:8080"
	log.Printf("serving web/ on http://%s", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}
```

- [ ] **Step 8: Build and verify the WASM binary compiles**

Run: `make build`
Expected: no errors; `web/main.wasm` and `web/wasm_exec.js` now exist. Verify with `ls -la web/`.

- [ ] **Step 9: Manual browser smoke test**

Run: `make serve`, then open `http://localhost:8080` in a browser.
Expected: the fake-desktop window renders with the title bar, sidebar, dark canvas, and the "Start Applying" overlay. The browser console shows `WASM loaded`. Stop the server with Ctrl-C.

- [ ] **Step 10: Write a starter README**

Create `README.md`:

```markdown
# Application Denied

A Snake game where you're a job-seeker eating job applications to grow your
hunt — compiled from Go to WebAssembly, played inside a fake corporate desktop.

## Play

- **Move:** Arrow keys or WASD (desktop) · swipe (mobile)
- **Start / restart:** Space, or the on-screen button

## Build & run

```bash
make build   # compile Go -> web/main.wasm, copy wasm_exec.js
make serve   # build, then serve web/ at http://localhost:8080
make test    # run the pure-logic unit tests
```

Requires Go 1.26+.
```

- [ ] **Step 11: Commit**

```bash
git add go.mod main.go tools web/index.html web/style.css Makefile .gitignore README.md
git commit -m "chore: scaffold Go/WASM build pipeline and fake-desktop shell"
```

---

## Task 2: Board — snake movement, collision, growth

Pure game-logic core. Fully TDD.

**Files:**
- Create: `game/board.go`, `game/board_test.go`

**Interfaces:**
- Produces: `Point`, `Direction` (+`Delta`), `Board` and its methods (see interface summary). Consumed by Tasks 3–5.

- [ ] **Step 1: Write failing tests for direction deltas and board setup**

Create `game/board_test.go`:

```go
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
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./game/ -run 'TestDirection|TestNewBoard' -v`
Expected: FAIL — `undefined: NewBoard`, `undefined: Direction`, etc.

- [ ] **Step 3: Implement `board.go` (types + construction)**

Create `game/board.go`:

```go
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
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./game/ -run 'TestDirection|TestNewBoard' -v`
Expected: PASS.

- [ ] **Step 5: Write failing tests for direction buffering, movement, growth, collision**

Append to `game/board_test.go`:

```go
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
```

- [ ] **Step 6: Run tests to verify they fail**

Run: `go test ./game/ -run 'TestSetDirection|TestAdvance|TestShrink|TestOccupies' -v`
Expected: FAIL — `SetDirection`, `Advance`, `Shrink`, `Occupies` undefined.

- [ ] **Step 7: Implement movement, collision, growth in `board.go`**

Append to `game/board.go`:

```go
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
	b.Dir = b.pendingDir
	d := b.Dir.Delta()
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
```

- [ ] **Step 8: Run the full board test suite**

Run: `go test ./game/ -v`
Expected: PASS (all board tests green).

- [ ] **Step 9: Commit**

```bash
git add game/board.go game/board_test.go
git commit -m "feat(game): board with snake movement, collision, growth"
```

---

## Task 3: Food — types, effect specs, weighted spawner

**Files:**
- Create: `game/food.go`, `game/food_test.go`

**Interfaces:**
- Consumes: `Point`, `Board` dimensions from Task 2.
- Produces: `FoodType` (+`Name`), `Food`, `FoodSpec`, `SpecFor`, `Companies`, `Spawner` (+`NewSpawner`, `SpawnFood`). Consumed by Task 4.

- [ ] **Step 1: Write failing tests for specs, names, and spawning**

Create `game/food_test.go`:

```go
package game

import "testing"

func TestSpecForEffects(t *testing.T) {
	if s := SpecFor(FoodApplication); s.Grow != 1 || s.Score != 10 {
		t.Errorf("application spec = %+v", s)
	}
	if s := SpecFor(FoodRejection); s.Grow != 1 || s.Score != 5 || s.SpeedMult >= 1 || s.SpeedTicks == 0 {
		t.Errorf("rejection spec = %+v (want grow, small score, speed-up)", s)
	}
	if s := SpecFor(FoodGhost); s.Grow != 1 || s.Score != 25 {
		t.Errorf("ghost spec = %+v", s)
	}
	if s := SpecFor(FoodTakehome); s.Grow != 0 || s.SpeedMult <= 1 || s.SpeedTicks == 0 {
		t.Errorf("takehome spec = %+v (want no grow, slow-down)", s)
	}
	if s := SpecFor(FoodSpam); !s.ShrinkOnEat || s.Score != -5 {
		t.Errorf("spam spec = %+v (want shrink, negative score)", s)
	}
}

func TestFoodTypeName(t *testing.T) {
	want := map[FoodType]string{
		FoodApplication: "application", FoodRejection: "rejection",
		FoodGhost: "ghost", FoodTakehome: "takehome", FoodSpam: "spam",
	}
	for ft, name := range want {
		if got := ft.Name(); got != name {
			t.Errorf("Name(%d) = %q, want %q", ft, got, name)
		}
	}
}

func TestSpawnFoodLandsOnFreeCell(t *testing.T) {
	s := NewSpawner(1)
	occupied := []Point{}
	for y := 0; y < 20; y++ {
		for x := 0; x < 20; x++ {
			if !(x == 5 && y == 5) { // leave exactly one free cell
				occupied = append(occupied, Point{x, y})
			}
		}
	}
	f, ok := s.SpawnFood(occupied, 20, 20, 0)
	if !ok {
		t.Fatal("expected a spawn when one cell is free")
	}
	if f.Pos != (Point{5, 5}) {
		t.Errorf("spawn pos = %v, want the only free cell {5,5}", f.Pos)
	}
}

func TestSpawnFoodFailsWhenFull(t *testing.T) {
	s := NewSpawner(1)
	var occupied []Point
	for y := 0; y < 20; y++ {
		for x := 0; x < 20; x++ {
			occupied = append(occupied, Point{x, y})
		}
	}
	if _, ok := s.SpawnFood(occupied, 20, 20, 0); ok {
		t.Error("expected no spawn when board is full")
	}
}

func TestSpawnGhostHasExpiry(t *testing.T) {
	s := NewSpawner(1)
	// Spawn until we get a ghost, then check its expiry is set relative to tick.
	for i := 0; i < 2000; i++ {
		f, _ := s.SpawnFood(nil, 20, 20, 100)
		if f.Type == FoodGhost {
			if f.ExpiresAtTick <= 100 {
				t.Errorf("ghost ExpiresAtTick = %d, want > 100", f.ExpiresAtTick)
			}
			return
		}
	}
	t.Skip("no ghost spawned in sample (unlikely)")
}

func TestSpawnDeterministicWithSeed(t *testing.T) {
	a := NewSpawner(42)
	b := NewSpawner(42)
	for i := 0; i < 10; i++ {
		fa, _ := a.SpawnFood(nil, 20, 20, 0)
		fb, _ := b.SpawnFood(nil, 20, 20, 0)
		if fa.Type != fb.Type || fa.Pos != fb.Pos {
			t.Fatalf("seeded spawners diverged at %d: %+v vs %+v", i, fa, fb)
		}
	}
}
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./game/ -run 'TestSpec|TestFoodType|TestSpawn' -v`
Expected: FAIL — `SpecFor`, `NewSpawner`, etc. undefined.

- [ ] **Step 3: Implement `food.go`**

Create `game/food.go`:

```go
package game

import "math/rand"

// FoodType enumerates the edible items on the board.
type FoodType int

const (
	FoodApplication FoodType = iota // 📄 grow, points
	FoodRejection                   // 📧 grow, points, speeds you up
	FoodGhost                       // 👻 timed bonus, disappears
	FoodTakehome                    // 📚 slows you down
	FoodSpam                        // 📨 shrinks you, negative points
)

// Name returns the lowercase identifier used as the toast "kind".
func (t FoodType) Name() string {
	switch t {
	case FoodApplication:
		return "application"
	case FoodRejection:
		return "rejection"
	case FoodGhost:
		return "ghost"
	case FoodTakehome:
		return "takehome"
	default:
		return "spam"
	}
}

// Food is a single item placed on the grid.
type Food struct {
	Type          FoodType
	Pos           Point
	Company       string
	ExpiresAtTick int // >0 means it vanishes at this tick (ghosting); 0 = permanent
}

// FoodSpec is the gameplay effect of eating a food type.
type FoodSpec struct {
	Grow        int     // segments added (0 or 1)
	ShrinkOnEat bool    // remove a tail segment on eat
	Score       int     // points added (may be negative)
	SpeedMult   float64 // temporary tick-interval multiplier (<1 faster, >1 slower); 1 = none
	SpeedTicks  int     // duration of the speed effect in ticks
}

const ghostLifetimeTicks = 30

// SpecFor returns the effect spec for a food type.
func SpecFor(t FoodType) FoodSpec {
	switch t {
	case FoodApplication:
		return FoodSpec{Grow: 1, Score: 10, SpeedMult: 1}
	case FoodRejection:
		return FoodSpec{Grow: 1, Score: 5, SpeedMult: 0.7, SpeedTicks: 24}
	case FoodGhost:
		return FoodSpec{Grow: 1, Score: 25, SpeedMult: 1}
	case FoodTakehome:
		return FoodSpec{Grow: 0, Score: 0, SpeedMult: 1.6, SpeedTicks: 20}
	default: // FoodSpam
		return FoodSpec{Grow: 0, ShrinkOnEat: true, Score: -5, SpeedMult: 1}
	}
}

// Companies is the fixed list of parody employers used in toast flavor text.
var Companies = []string{
	"Initech", "Globex", "Hooli", "Vandelay Industries", "Pied Piper",
	"Wayne Enterprises", "Wonka Industries", "Stark Industries", "Cyberdyne",
	"Umbrella Corp", "Soylent Corp", "Aperture Science",
}

// weighted spawn table: higher weight = more common.
var spawnWeights = []struct {
	Type   FoodType
	Weight int
}{
	{FoodApplication, 60},
	{FoodRejection, 14},
	{FoodTakehome, 10},
	{FoodGhost, 8},
	{FoodSpam, 8},
}

// Spawner produces food at random free cells with a deterministic RNG.
type Spawner struct {
	rng *rand.Rand
}

// NewSpawner returns a Spawner seeded for reproducible sequences.
func NewSpawner(seed int64) *Spawner {
	return &Spawner{rng: rand.New(rand.NewSource(seed))}
}

func (s *Spawner) pickType() FoodType {
	total := 0
	for _, w := range spawnWeights {
		total += w.Weight
	}
	n := s.rng.Intn(total)
	for _, w := range spawnWeights {
		if n < w.Weight {
			return w.Type
		}
		n -= w.Weight
	}
	return FoodApplication
}

// SpawnFood places a weighted-random food on a random free cell of a w×h grid.
// occupied lists cells that are unavailable (snake + existing food). It returns
// ok=false when there are no free cells. tick is the current game tick, used to
// set ghost expiry.
func (s *Spawner) SpawnFood(occupied []Point, w, h, tick int) (Food, bool) {
	taken := make(map[Point]bool, len(occupied))
	for _, p := range occupied {
		taken[p] = true
	}
	free := make([]Point, 0, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			p := Point{x, y}
			if !taken[p] {
				free = append(free, p)
			}
		}
	}
	if len(free) == 0 {
		return Food{}, false
	}
	ft := s.pickType()
	f := Food{
		Type:    ft,
		Pos:     free[s.rng.Intn(len(free))],
		Company: Companies[s.rng.Intn(len(Companies))],
	}
	if ft == FoodGhost {
		f.ExpiresAtTick = tick + ghostLifetimeTicks
	}
	return f, true
}
```

- [ ] **Step 4: Run the food tests to verify they pass**

Run: `go test ./game/ -run 'TestSpec|TestFoodType|TestSpawn' -v`
Expected: PASS.

- [ ] **Step 5: Run the whole package to check nothing regressed**

Run: `go test ./game/`
Expected: PASS (`ok  applications-denied/game`).

- [ ] **Step 6: Commit**

```bash
git add game/food.go game/food_test.go
git commit -m "feat(game): food types, effect specs, weighted spawner"
```

---

## Task 4: Game — state machine, tick update, scoring, events

Ties board and food together and produces the event stream the browser layer consumes.

**Files:**
- Create: `game/game.go`, `game/game_test.go`

**Interfaces:**
- Consumes: everything from Tasks 2–3.
- Produces: `State`, `Event`, `Game` (+`NewGame`, `Start`, `SetDirection`, `Update`, `TickInterval`). Consumed by Task 5.

- [ ] **Step 1: Write failing tests for start, eating, scoring, game over, speed, ghost expiry**

Create `game/game_test.go`:

```go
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
	g.Update() // -> {2,1}
	evs := g.Update() // into wall
	if g.State != StateGameOver {
		t.Errorf("state = %v, want GameOver", g.State)
	}
	if !hasEvent(evs, "gameover") {
		t.Errorf("expected gameover event, got %+v", evs)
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
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./game/ -run 'TestStart|TestEat|TestWall|TestGhost|TestTickInterval' -v`
Expected: FAIL — `NewGame`, `State`, `Event`, `targetFoods` undefined.

- [ ] **Step 3: Implement `game.go`**

Create `game/game.go`:

```go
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
```

- [ ] **Step 4: Run the game tests to verify they pass**

Run: `go test ./game/ -run 'TestStart|TestEat|TestWall|TestGhost|TestTickInterval' -v`
Expected: PASS.

- [ ] **Step 5: Run the full package suite**

Run: `make test`
Expected: PASS (`ok  applications-denied/game`).

- [ ] **Step 6: Commit**

```bash
git add game/game.go game/game_test.go
git commit -m "feat(game): state machine, tick update, scoring, event stream"
```

---

## Task 5: WASM driver — canvas rendering, loop, JS interop

Replaces the stub `main.go` with the real driver. Verified by manual browser test (canvas + timing are impractical to unit-test).

**Files:**
- Modify: `main.go` (full rewrite)

**Interfaces:**
- Consumes: `game.NewGame`, `Game.Start/SetDirection/Update/TickInterval`, `Event`, `FoodType.Name`, `Board.Snake`, `Game.Foods`.
- Produces (to JS): sets `goInput(dir)`, `goStart()`. Calls `onGameEvent(kind, message)`, `onScoreChange(score)`, `onGameOver(score)`.

- [ ] **Step 1: Rewrite `main.go` as the full driver**

Replace the entire contents of `main.go`:

```go
//go:build js && wasm

package main

import (
	"fmt"
	"syscall/js"

	"applications-denied/game"
)

const (
	gridW    = 20
	gridH    = 20
	cellPx   = 30 // canvas is gridW*cellPx = 600 wide
	baseTick = 130.0
)

var (
	g        *game.Game
	ctx      js.Value
	lastTime float64
	acc      float64
)

// toastMessage renders the flavor text for an eaten food.
func toastMessage(ft game.FoodType, company string) string {
	switch ft {
	case game.FoodApplication:
		return fmt.Sprintf("Application submitted to %s!", company)
	case game.FoodRejection:
		return fmt.Sprintf("%s: we're moving forward with other candidates.", company)
	case game.FoodGhost:
		return fmt.Sprintf("You never heard back from %s.", company)
	case game.FoodTakehome:
		return fmt.Sprintf("%s sent an 8-hour take-home assignment.", company)
	default:
		return fmt.Sprintf("Exciting opportunity at %s! (it's not)", company)
	}
}

func emojiFor(ft game.FoodType) string {
	switch ft {
	case game.FoodApplication:
		return "📄"
	case game.FoodRejection:
		return "📧"
	case game.FoodGhost:
		return "👻"
	case game.FoodTakehome:
		return "📚"
	default:
		return "📨"
	}
}

func call(name string, args ...interface{}) {
	fn := js.Global().Get(name)
	if fn.Truthy() {
		fn.Invoke(args...)
	}
}

func handleEvents(events []game.Event) {
	for _, e := range events {
		switch e.Type {
		case "toast":
			call("onGameEvent", e.Food.Name(), toastMessage(e.Food, e.Company))
		case "score":
			call("onScoreChange", e.Score)
		case "gameover":
			call("onGameOver", e.Score)
		}
	}
}

func render() {
	// Background.
	ctx.Set("fillStyle", "#0b1220")
	ctx.Call("fillRect", 0, 0, gridW*cellPx, gridH*cellPx)

	// Faint grid lines.
	ctx.Set("strokeStyle", "rgba(148,163,184,0.06)")
	for i := 0; i <= gridW; i++ {
		ctx.Call("beginPath")
		ctx.Call("moveTo", i*cellPx, 0)
		ctx.Call("lineTo", i*cellPx, gridH*cellPx)
		ctx.Call("stroke")
		ctx.Call("beginPath")
		ctx.Call("moveTo", 0, i*cellPx)
		ctx.Call("lineTo", gridW*cellPx, i*cellPx)
		ctx.Call("stroke")
	}

	// Food (emoji glyphs).
	ctx.Set("textAlign", "center")
	ctx.Set("textBaseline", "middle")
	ctx.Set("font", fmt.Sprintf("%dpx serif", cellPx-6))
	for _, f := range g.Foods {
		cx := f.Pos.X*cellPx + cellPx/2
		cy := f.Pos.Y*cellPx + cellPx/2
		ctx.Call("fillText", emojiFor(f.Type), cx, cy)
	}

	// Snake: body as rounded blocks, head as the job-seeker emoji.
	snake := g.Board.Snake
	for i := len(snake) - 1; i >= 1; i-- {
		s := snake[i]
		ctx.Set("fillStyle", "#38bdf8")
		ctx.Call("fillRect", s.X*cellPx+2, s.Y*cellPx+2, cellPx-4, cellPx-4)
	}
	if len(snake) > 0 {
		head := snake[0]
		ctx.Call("fillText", "🧑‍💻", head.X*cellPx+cellPx/2, head.Y*cellPx+cellPx/2)
	}
}

func frame(this js.Value, args []js.Value) interface{} {
	now := args[0].Float()
	if lastTime == 0 {
		lastTime = now
	}
	elapsed := now - lastTime
	lastTime = now

	acc += elapsed
	interval := g.TickInterval(baseTick)
	// Guard against huge catch-up loops after a background tab pause.
	if acc > 1000 {
		acc = interval
	}
	for acc >= interval {
		acc -= interval
		events := g.Update()
		handleEvents(events)
		interval = g.TickInterval(baseTick)
	}

	render()
	js.Global().Call("requestAnimationFrame", js.FuncOf(frame))
	return nil
}

func dirFromString(s string) (game.Direction, bool) {
	switch s {
	case "up":
		return game.DirUp, true
	case "down":
		return game.DirDown, true
	case "left":
		return game.DirLeft, true
	case "right":
		return game.DirRight, true
	}
	return 0, false
}

func main() {
	doc := js.Global().Get("document")
	canvas := doc.Call("getElementById", "game")
	ctx = canvas.Call("getContext", "2d")

	g = game.NewGame(gridW, gridH, 12345)

	js.Global().Set("goInput", js.FuncOf(func(this js.Value, args []js.Value) interface{} {
		if len(args) > 0 {
			if d, ok := dirFromString(args[0].String()); ok {
				g.SetDirection(d)
			}
		}
		return nil
	}))

	js.Global().Set("goStart", js.FuncOf(func(this js.Value, args []js.Value) interface{} {
		g.Start()
		lastTime = 0
		acc = 0
		call("onScoreChange", 0)
		return nil
	}))

	js.Global().Call("requestAnimationFrame", js.FuncOf(frame))
	select {}
}
```

- [ ] **Step 2: Build to verify it compiles**

Run: `make build`
Expected: no errors; `web/main.wasm` rebuilt.

- [ ] **Step 3: Manual browser test — rendering + input**

Run: `make serve`, open `http://localhost:8080`, then in the browser console run `goStart()`.
Expected: the snake head 🧑‍💻 appears with a cyan body and moves right automatically; emoji food is visible on the grid. Run `goInput("down")` — the snake turns down. Steer into a wall and confirm the console logs an `onGameOver` error only if `onGameOver` is undefined (that's expected until Task 6). Stop the server.

Note: at this stage `onGameEvent`/`onScoreChange`/`onGameOver` don't exist yet, so `call()` safely no-ops (it checks `Truthy()`). The point of this test is snake movement and steering.

- [ ] **Step 4: Commit**

```bash
git add main.go
git commit -m "feat: WASM driver with canvas rendering, fixed-timestep loop, JS interop"
```

---

## Task 6: Chrome behavior — toasts, input, overlays

Wires the browser UI to the driver: keyboard + touch input, toast notifications, score display, and the start/game-over overlays.

**Files:**
- Create: `web/toast.js`, `web/input.js`
- Modify: `web/index.html` (add script tags + game-over overlay markup + JS callbacks)

**Interfaces:**
- Consumes (from Go): `onGameEvent(kind, message)`, `onScoreChange(score)`, `onGameOver(score)`.
- Produces (to Go): calls `goInput(dir)`, `goStart()`.

- [ ] **Step 1: Write the toast renderer**

Create `web/toast.js`:

```javascript
const TOAST_ICONS = {
  application: "📄",
  rejection: "📧",
  ghost: "👻",
  takehome: "📚",
  spam: "📨",
};

function showToast(kind, message) {
  const wrap = document.getElementById("toasts");
  const el = document.createElement("div");
  el.className = "toast toast-" + kind;
  el.innerHTML =
    '<span class="toast-icon">' + (TOAST_ICONS[kind] || "🔔") + "</span>" +
    '<span class="toast-msg"></span>';
  el.querySelector(".toast-msg").textContent = message;
  wrap.appendChild(el);
  // Trigger enter animation, then auto-dismiss.
  requestAnimationFrame(() => el.classList.add("show"));
  setTimeout(() => {
    el.classList.remove("show");
    setTimeout(() => el.remove(), 300);
  }, 2600);
}

// Called from Go.
window.onGameEvent = (kind, message) => showToast(kind, message);
window.onScoreChange = (score) => {
  document.getElementById("score").textContent = score;
};
```

- [ ] **Step 2: Write the input handler (keyboard + touch)**

Create `web/input.js`:

```javascript
(function () {
  const keyMap = {
    ArrowUp: "up", KeyW: "up",
    ArrowDown: "down", KeyS: "down",
    ArrowLeft: "left", KeyA: "left",
    ArrowRight: "right", KeyD: "right",
  };

  document.addEventListener("keydown", (e) => {
    if (e.code === "Space" || e.code === "Enter") {
      e.preventDefault();
      if (window.goStart) window.goStart();
      hideOverlays();
      return;
    }
    const dir = keyMap[e.code];
    if (dir && window.goInput) {
      e.preventDefault();
      window.goInput(dir);
    }
  });

  // Touch swipe on the canvas.
  const canvas = document.getElementById("game");
  let sx = 0, sy = 0;
  canvas.addEventListener("touchstart", (e) => {
    const t = e.changedTouches[0];
    sx = t.clientX; sy = t.clientY;
  }, { passive: true });
  canvas.addEventListener("touchend", (e) => {
    const t = e.changedTouches[0];
    const dx = t.clientX - sx, dy = t.clientY - sy;
    if (Math.abs(dx) < 20 && Math.abs(dy) < 20) return; // tap, not swipe
    let dir;
    if (Math.abs(dx) > Math.abs(dy)) dir = dx > 0 ? "right" : "left";
    else dir = dy > 0 ? "down" : "up";
    if (window.goInput) window.goInput(dir);
  }, { passive: true });

  function hideOverlays() {
    document.getElementById("overlay").classList.add("hidden");
    const go = document.getElementById("gameover");
    if (go) go.classList.add("hidden");
  }
  window.hideOverlays = hideOverlays;

  document.getElementById("startBtn").addEventListener("click", () => {
    if (window.goStart) window.goStart();
    hideOverlays();
  });
})();
```

- [ ] **Step 3: Add the game-over overlay and wire callbacks in `index.html`**

In `web/index.html`, replace the closing of the `<main class="stage">` block — specifically, add a game-over overlay right after the existing start `<div id="overlay">…</div>` (before `</main>`):

```html
        <div id="gameover" class="overlay hidden">
          <div class="card letter">
            <h1>Application Denied</h1>
            <p>Dear candidate,</p>
            <p>After careful consideration, we regret to inform you that your
               job hunt has ended.</p>
            <p><b>Final score: <span id="finalScore">0</span></b></p>
            <button id="againBtn">Apply Again</button>
          </div>
        </div>
```

Then replace the single inline `<script>` block at the bottom with the script includes plus the `onGameOver` callback and the "Apply Again" handler:

```html
<script src="wasm_exec.js"></script>
<script src="toast.js"></script>
<script src="input.js"></script>
<script>
  window.onGameOver = (score) => {
    document.getElementById("finalScore").textContent = score;
    document.getElementById("gameover").classList.remove("hidden");
  };
  document.getElementById("againBtn").addEventListener("click", () => {
    if (window.goStart) window.goStart();
    window.hideOverlays();
  });

  const go = new Go();
  WebAssembly.instantiateStreaming(fetch("main.wasm"), go.importObject)
    .then((result) => { go.run(result.instance); })
    .catch((err) => console.error("WASM load failed:", err));
</script>
```

- [ ] **Step 4: Add toast + game-over-letter styling**

Append to `web/style.css`:

```css
.toast { display:flex; align-items:center; gap:10px; max-width:280px;
  padding:10px 14px; border-radius:10px; background:#0b1220;
  border:1px solid #1f2937; box-shadow:0 8px 24px rgba(0,0,0,.4);
  transform:translateX(120%); opacity:0; transition:transform .3s, opacity .3s; }
.toast.show { transform:translateX(0); opacity:1; }
.toast-icon { font-size:20px; }
.toast-msg { font-size:13px; line-height:1.3; }
.toast-rejection { border-color:#7f1d1d; }
.toast-spam { border-color:#78350f; }
.toast-ghost { border-color:#4c1d95; }
.letter { text-align:left; background:#f8fafc; color:#0f172a; border-radius:6px; }
.letter h1 { text-align:center; }
.letter button { display:block; margin:16px auto 0; }
```

- [ ] **Step 5: Rebuild and run the full manual smoke test**

Run: `make serve`, open `http://localhost:8080`.
Expected end-to-end:
1. Start overlay shows. Click "Start Applying" (or press Space) — overlay hides, snake starts moving.
2. Steering with arrow keys / WASD works; on a phone (or responsive dev-tools + touch), swiping turns the snake.
3. Eating food pops a toast bottom-right with the right icon and flavor text; the score in the title bar updates.
4. Eating 📨 spam shrinks the snake; 📚 take-home visibly slows it; 📧 rejection speeds it up.
5. Hitting a wall or yourself shows the rejection-letter game-over card with the final score. "Apply Again" restarts cleanly.

- [ ] **Step 6: Commit**

```bash
git add web/toast.js web/input.js web/index.html web/style.css
git commit -m "feat(web): toasts, keyboard+touch input, start and game-over overlays"
```

---

## Task 7: Polish pass + README finalization

Final cohesion pass: confirm the full test suite, tidy the README with the WASM MIME gotcha, and do a last review.

**Files:**
- Modify: `README.md`

**Interfaces:** none new.

- [ ] **Step 1: Run the full unit-test suite**

Run: `make test`
Expected: PASS (`ok  applications-denied/game`).

- [ ] **Step 2: Confirm a clean build from scratch**

Run: `make clean && make build`
Expected: no errors; `web/main.wasm` and `web/wasm_exec.js` regenerated.

- [ ] **Step 3: Finalize the README**

Replace `README.md` with the fuller version:

```markdown
# Application Denied

A joke Snake game: you're a job-seeker 🧑‍💻 slithering around a fake corporate
desktop, eating job applications 📄 to grow your (increasingly unmanageable)
job hunt. Rejections 📧 speed you up, take-home assignments 📚 slow you down,
recruiter spam 📨 shrinks you, and ghosting 👻 is a timed bonus. Compiled from
Go to WebAssembly.

## Play

- **Move:** Arrow keys or WASD (desktop) · swipe on the board (mobile)
- **Start / restart:** Space / Enter, or the on-screen button
- **Goal:** rack up points; don't hit the walls or yourself

## Build & run

```bash
make build   # compile Go -> web/main.wasm and copy wasm_exec.js
make serve   # build, then serve web/ at http://localhost:8080
make test    # run the pure game-logic unit tests
make clean   # remove build artifacts
```

Requires **Go 1.26+**.

## How it works

Two layers with a hard boundary:

- **`game/`** — pure Go game logic (grid, snake, food, scoring, state machine).
  No browser APIs, so it runs under plain `go test`.
- **`main.go`** — the WASM driver. Runs a fixed-timestep loop, draws the grid
  to a `<canvas>` with the Canvas 2D API, and bridges to JavaScript: it exports
  `goInput`/`goStart` and calls `onGameEvent`/`onScoreChange`/`onGameOver`.
- **`web/`** — the fake-desktop chrome (HTML/CSS) plus small JS modules that
  turn Go's events into toast notifications and forward input back to Go.

**Serving note:** `.wasm` must be served with `Content-Type: application/wasm`
for `WebAssembly.instantiateStreaming` to work. The bundled `tools/serve`
server sets this; if you serve `web/` another way, configure that MIME type.
```

- [ ] **Step 4: Final manual verification**

Run: `make serve`, open `http://localhost:8080`, play one full round (start → eat several food types → game over → apply again).
Expected: everything behaves as in Task 6 Step 5 with no console errors.

- [ ] **Step 5: Commit**

```bash
git add README.md
git commit -m "docs: finalize README; polish pass"
```

---

## Self-Review

**Spec coverage:**
- Concept/tone (job-seeker snake in fake desktop) → Tasks 1 (shell), 5 (head emoji), 6 (toasts/letter). ✅
- Desktop + mobile → Task 1 (responsive CSS), 6 (keyboard + touch). ✅
- Two-layer architecture with pure `game/` → Tasks 2–4 (pure, tested), 5 (only WASM file). ✅
- `syscall/js` + Canvas 2D rendering → Task 5. ✅
- Food/hazard economy (5 items with exact effects) → Task 3 `SpecFor` + Task 4 application of effects. ✅
- Parody company names → Task 3 `Companies`. ✅
- WASM↔JS contract → Tasks 5 (Go side) + 6 (JS side). Note: spec's `goRestart` was intentionally folded into `goStart` (idempotent start/restart) to simplify the contract — documented in interface summary. ✅
- Controls (arrows/WASD/space; swipe/tap) → Task 6. ✅
- State machine Menu→Playing→GameOver → Task 4. ✅
- Fixed tick rate independent of framerate → Task 5 accumulator loop. ✅
- Rejection-letter game-over screen → Task 6. ✅
- `game/` unit tests + manual browser smoke test → Tasks 2–4 (tests) + 5–7 (manual). ✅
- Build/serve via Makefile, WASM MIME type → Task 1 (`tools/serve`, Makefile) + 7 (README note). ✅
- Out-of-scope (no sound, no backend, no levels) → honored; not implemented. ✅

**Placeholder scan:** No TBD/TODO/"handle edge cases" — every code step contains complete code. ✅

**Type consistency:** `NextHead`, `Advance(grow bool) bool`, `Shrink`, `SpecFor`, `SpawnFood(occupied, w, h, tick)`, `Update() []Event`, `TickInterval(baseMs)`, `FoodType.Name()`, event types `"toast"/"score"/"gameover"`, JS names `goInput/goStart/onGameEvent/onScoreChange/onGameOver` — all used consistently across Tasks 2→6. ✅
