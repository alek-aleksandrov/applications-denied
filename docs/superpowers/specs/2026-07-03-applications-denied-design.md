# Design: "Application Denied" — a Snake game in Go/WASM

**Date:** 2026-07-03
**Status:** Approved (pending final spec review)

## Concept & tone

You are 🧑‍💻, a job-seeker rendered as a snake, navigating a grid *inside a fake
desktop*. The window looks like a job-board / email client. You slither around
eating job-related items; a toast notification slides in from the corner for
each one ("New application submitted!", "Rejection from Initech", "You've been
ghosted 👻"). Getting longer = your job hunt spiraling out of control. You lose
by hitting a wall or yourself.

This is a portfolio / joke piece: **the comedy is the star.** Playability
matters, but every mechanic should serve the bit.

## Target platforms

Desktop **and** mobile. Keyboard on desktop, touch swipes on mobile, responsive
layout so a shared link works on a phone.

## Architecture (two clean layers)

The core principle: **the game logic knows nothing about the browser.** This
keeps `game/` unit-testable on the command line and confines all WASM/DOM
plumbing to a single file.

```
applications-denied/
├── main.go              # Go/WASM: game loop, state, canvas drawing, JS interop
├── game/                # pure game logic (no browser calls) — unit-testable
│   ├── board.go         # grid, snake, movement, collision
│   ├── food.go          # food/hazard types + spawn logic
│   └── game.go          # state machine: menu / playing / gameover
├── web/
│   ├── index.html       # fake-desktop chrome (HTML/CSS)
│   ├── style.css        # window, sidebar, toasts, responsive layout
│   ├── toast.js         # renders notifications fired from Go
│   ├── input.js         # keyboard + touch → forwards to Go
│   └── wasm_exec.js     # Go's WASM glue (copied from toolchain)
├── Makefile             # build wasm + serve
└── README.md
```

**Key boundary:** `game/` is pure Go with zero `syscall/js`, so it runs and
unit-tests without a browser. `main.go` is the only file that touches the
browser: it draws the canvas, exposes functions to JS, and calls JS for toasts.

**Rendering approach:** Pure `syscall/js` + Canvas 2D (chosen over Ebiten and
over a JS-renders-everything split). Go owns game logic and draws the grid
directly to a `<canvas>`. The fake-desktop chrome and toasts live in
HTML/CSS/JS. Rationale: smallest dependency-free binary, full control over the
DOM handoff needed for the fake-desktop concept, and the clearest WASM
portfolio story. Ebiten was rejected because it wants to own the canvas and
game loop, fighting the "game embedded in a fake desktop" framing, and produces
a multi-MB binary.

## The comedy economy (food & hazards)

Items spawn on the grid, weighted so good stuff is common. Only one special
item plus a few normal applications are on the board at a time, so the board
stays readable.

| Item                | Emoji | Effect                                             | Toast flavor                                         |
|---------------------|-------|----------------------------------------------------|------------------------------------------------------|
| Job application     | 📄    | +1 length, +10 pts                                 | "Application submitted to {company}!"                 |
| Rejection email     | 📧    | +1 length, +5 pts, but speeds you up               | "{company}: we're moving forward with other candidates." |
| Ghosting            | 👻    | vanishes after ~4s if not eaten; +25 pts           | "You never heard back from {company}."               |
| Take-home assignment| 📚    | slows you down ~3s (comedic relief)                | "Please complete this 8-hour take-home."             |
| Recruiter spam      | 📨    | −1 length (can't go below 1), −5 pts               | "Exciting opportunity! (it's not)"                   |

Company names come from a hardcoded list of parody names (Initech, Globex,
Hooli, etc.).

## WASM ↔ JS interface (the contract)

- **Go → JS:**
  - `onGameEvent(type, payload)` → `toast.js` turns it into a notification.
  - `onScoreChange(score)` → chrome updates the score display.
  - `onGameOver(score)` → chrome shows the game-over screen.
- **JS → Go** (functions Go exports via `js.Global().Set`):
  - `goInput(direction)` — from keyboard/touch.
  - `goStart()` / `goRestart()`.
- **Rendering:** Go grabs the canvas 2D context once and redraws each frame via
  `requestAnimationFrame`.

## Controls

- **Desktop:** Arrow keys + WASD for direction. Space/Enter to start/restart.
- **Mobile:** Swipe on the canvas for direction; tap to start. Responsive CSS
  shrinks the fake window to fit a phone.

## Game feel & flow

State machine: **Menu → Playing → Game Over → (restart)**.

The snake moves at a fixed tick rate (N cells/sec) independent of render
framerate, so speed stays consistent across devices. Speed-up / slow-down
effects adjust the tick interval temporarily.

Game-over screen is styled as a rejection letter: *"Dear candidate, after
careful consideration… Final score: 420."* with an "Apply Again" button.

## Testing

- `game/` package gets real unit tests: movement, collision, growth, food
  effects, spawn weighting. Fast, no browser.
- The WASM/DOM integration (canvas drawing, toasts, input forwarding) is
  verified with a manual browser smoke-test, since the canvas is impractical to
  unit-test.

## Build & run

`Makefile`:
- `make build` — `GOOS=js GOARCH=wasm go build -o web/main.wasm`, copies
  `wasm_exec.js` from the toolchain.
- `make serve` — runs a tiny static file server over `web/`.

README documents both, plus the WASM MIME-type gotcha (the server must serve
`.wasm` as `application/wasm`).

## Out of scope (YAGNI)

- Sound / music (Approach A has no audio engine; can revisit later).
- Persistent high scores / backend.
- Multiple levels or difficulty settings beyond the built-in speed ramp.
