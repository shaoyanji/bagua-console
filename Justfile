# Justfile for BAGUA-BLACK (Project Xun)
# Cross-compilation and operations control plane

set shell := ["powershell", "-NoProfile", "-Command"]

default: test build

# Run unit tests across all packages
test:
    go test -v ./pkg/... ./cmd/...

# Build native binary for local host
build:
    go build -v -ldflags="-s -w" -o bin/baguaterm.exe ./cmd/baguaterm

# Cross-compile for all supported architectures
build-all: build-windows build-linux build-aarch64 build-rpi3

# Windows builds (x86_64 and arm64)
build-windows:
    $env:CGO_ENABLED="0"; $env:GOOS="windows"; $env:GOARCH="amd64"; go build -ldflags="-s -w" -o bin/baguaterm-windows-amd64.exe ./cmd/baguaterm
    $env:CGO_ENABLED="0"; $env:GOOS="windows"; $env:GOARCH="arm64"; go build -ldflags="-s -w" -o bin/baguaterm-windows-arm64.exe ./cmd/baguaterm

# Linux x86_64 server build
build-linux:
    $env:CGO_ENABLED="0"; $env:GOOS="linux"; $env:GOARCH="amd64"; go build -ldflags="-s -w" -o bin/baguaterm-linux-amd64 ./cmd/baguaterm

# Linux ARM64 / aarch64 (modern servers, Apple Silicon Linux, RPi4/5, AWS Graviton)
build-aarch64:
    $env:CGO_ENABLED="0"; $env:GOOS="linux"; $env:GOARCH="arm64"; go build -ldflags="-s -w" -o bin/baguaterm-linux-arm64 ./cmd/baguaterm

# Raspberry Pi 3 builds (both 32-bit armv7 and 64-bit arm64)
build-rpi3:
    $env:CGO_ENABLED="0"; $env:GOOS="linux"; $env:GOARCH="arm"; $env:GOARM="7"; go build -ldflags="-s -w" -o bin/baguaterm-rpi3-armv7 ./cmd/baguaterm
    $env:CGO_ENABLED="0"; $env:GOOS="linux"; $env:GOARCH="arm64"; go build -ldflags="-s -w" -o bin/baguaterm-rpi3-arm64 ./cmd/baguaterm

# Run terminal scan report
scan:
    go run ./cmd/baguaterm scan --dir dossiers

# Run interactive TUI
tui:
    go run ./cmd/baguaterm tui --dir dossiers

# Launch Cyberpunk Web Console on port 8080
serve:
    go run ./cmd/baguaterm serve --port 8080 --dir dossiers

# Clean compiled binaries
clean:
    Remove-Item -Recurse -Force -ErrorAction SilentlyContinue bin
