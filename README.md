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
