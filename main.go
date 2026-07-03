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
	g         *game.Game
	ctx       js.Value
	lastTime  float64
	acc       float64
	frameFunc js.Func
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
	// Cap catch-up ticks per frame so a degenerate interval can never spin
	// forever (WASM runs synchronously on the JS thread).
	for steps := 0; acc >= interval && steps < 10; steps++ {
		acc -= interval
		events := g.Update()
		handleEvents(events)
		interval = g.TickInterval(baseTick)
	}

	render()
	js.Global().Call("requestAnimationFrame", frameFunc)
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

	frameFunc = js.FuncOf(frame)
	js.Global().Call("requestAnimationFrame", frameFunc)
	select {}
}
