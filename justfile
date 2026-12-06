default:
    @just --list

build:
    go build -trimpath ./cmd/block-cli

desktop-setup:
    cd cmd/block && mise install

desktop-frontend:
    cd cmd/block && GOTOOLCHAIN=go1.26.10 mise exec -- wails3 generate bindings -ts -i -f '-tags=desktop' -d ../../frontend/bindings .
    cd cmd/block && mise exec -- pnpm --dir ../../frontend install --frozen-lockfile
    cd cmd/block && mise exec -- pnpm --dir ../../frontend build

desktop: desktop-frontend
    go build -tags desktop,production -o dist/desktop-local/ ./cmd/block
    ./dist/desktop-local/block{{ if os() == "windows" { ".exe" } else { "" } }}

desktop-dev:
    cd cmd/block && GOTOOLCHAIN=go1.26.10 mise exec -- wails3 dev -config wails-dev.yml -port 9245

test:
    go test -race ./...
    go vet ./...

lint:
    golangci-lint config verify
    golangci-lint run
    actionlint
