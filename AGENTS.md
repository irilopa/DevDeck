# Repository Guidelines

## Project Structure & Module Organization

DevDeck is a Wails v2 desktop app for Docker management and system monitoring. `main.go` wires the desktop runtime to the bridge in `internal/api/`. Go packages under `internal/` own feature logic, including `dockerx/`, `sysmon/`, `netmon/`, and `systemd/`. Svelte 5 components live in `frontend/src/components/`. Shared TypeScript, browser mocks, and frontend tests live in `frontend/src/lib/`. App icons live in `assets/`, Wails build resources in `build/`, and Debian packaging in `packaging/`. See `DESIGN.md` for UI conventions.

## Build, Test, and Development Commands

Use the Go version in `go.mod`, Bun, Just, and Wails v2.17.1. On Ubuntu 24.04+, install `gcc`, `pkg-config`, `libgtk-3-dev`, and `libwebkit2gtk-4.1-dev`.

- `just dev` starts Wails with hot reload. `just run` builds and launches the production app.
- `just build` writes `build/bin/devdeck`. `just build-windows` cross-builds `build/bin/devdeck.exe`.
- `just test` runs Go tests with the race detector, then Bun tests.
- `just lint` lists Go formatting issues and runs `go vet` and `svelte-check`. `just lint-full` also runs `golangci-lint`.

## Coding Style & Naming Conventions

Format Go with `gofmt` and keep Wails imports out of `internal/`. Use two-space indentation in Svelte and TypeScript, PascalCase component filenames such as `ContainerRow.svelte`, and camelCase for TypeScript functions and variables. Add Spanish UI strings to `frontend/src/lib/i18n.ts`. When changing the Go bridge, update the frontend contract and mocks alongside it.

## Testing Guidelines

Place Go `TestXxx` functions in colocated `*_test.go` files and Bun tests in colocated `*.test.ts` files. On a clean checkout, run `cd frontend && bun install --frozen-lockfile && bun run build` before Go tests so Wails can embed the frontend. With a local Docker daemon, opt in to integration tests using `DEVDECK_DOCKER_TESTS=1 go test -race ./internal/dockerx -run TestIntegration`.

## Commit & Pull Request Guidelines

Follow the history's short Spanish subjects that name the affected features, such as `Fase 6: servicios systemd, entorno, ajustes, alertas y bandeja`. In pull requests, summarize the behavior change and checks run, link the related issue when available, and attach screenshots for visible changes.
