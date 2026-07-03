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
