wails := "go run github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0"

default:
    @just --list

build:
    go build -trimpath ./cmd/block-cli

desktop-setup:
    pnpm --dir frontend install --frozen-lockfile

desktop-frontend: desktop-setup
    {{ wails }} generate bindings -ts -i -d frontend/bindings ./cmd/block
    pnpm --dir frontend build

desktop: desktop-frontend
    go run ./cmd/build run

desktop-dev:
    {{ wails }} dev -config cmd/block/wails-dev.yml -port 9245

test:
    go test -race ./...
    go vet ./...

lint:
    golangci-lint config verify
    golangci-lint run
    actionlint
