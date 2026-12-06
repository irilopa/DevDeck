# DevDeck: tareas habituales. Requiere go, bun y wails (go install github.com/wailsapp/wails/v2/cmd/wails@latest).
# Ubuntu 24.04+ solo trae webkit2gtk-4.1, de ahí la etiqueta.
tags := "webkit2_41"

# wails (go install), bun y el Go local viven fuera del PATH habitual de un shell nuevo.
export PATH := env_var('HOME') + "/go/bin:" + env_var('HOME') + "/sdk/go/bin:" + env_var('HOME') + "/.bun/bin:" + env_var('PATH')

default:
    @just --list

# Desarrollo con recarga en caliente
dev:
    wails dev -tags {{tags}}

# Binario de producción en build/bin/devdeck
build:
    wails build -tags {{tags}} -skipbindings

run: build
    ./build/bin/devdeck

test:
    go test -race ./...
    cd frontend && bun test

lint:
    gofmt -l .
    go vet -tags "desktop,production,{{tags}}" ./...
    cd frontend && bun run check
