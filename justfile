default:
    @just --list

build:
    go build -trimpath ./cmd/block-cli

desktop-setup:
    mise --cd cmd/block install

desktop-frontend:
    mise --cd cmd/block exec -- wails3 generate bindings -ts -i -d ../../frontend/bindings .
    mise --cd cmd/block exec -- pnpm --dir ../../frontend install --frozen-lockfile
    mise --cd cmd/block exec -- pnpm --dir ../../frontend build

desktop: desktop-frontend
    mise exec -- go run ./cmd/build run

desktop-dev:
    mise --cd cmd/block exec -- wails3 dev -config wails-dev.yml -port 9245

test:
    go test -race ./...
    go vet ./...

lint:
    golangci-lint config verify
    golangci-lint run
    actionlint
