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
