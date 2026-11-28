VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
DATE    ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ 2>/dev/null || echo unknown)
LDFLAGS := -s -w \
	-X github.com/IServify/iserv-cli/internal/buildinfo.Version=$(VERSION) \
	-X github.com/IServify/iserv-cli/internal/buildinfo.Commit=$(COMMIT) \
	-X github.com/IServify/iserv-cli/internal/buildinfo.Date=$(DATE)

.PHONY: all fmt vet test test-race bench lint vuln build build-all clean

all: vet test build

fmt:
	gofmt -s -w .

vet:
	go vet ./...

test:
	go test -shuffle=on -count=1 -cover ./...

test-race:
	go test -race -shuffle=on -count=1 -coverprofile=coverage.out ./...

bench:
	go test -run='^NONE$$' -bench=. -benchmem -count=5 ./...

lint:
	golangci-lint run ./...

vuln:
	govulncheck ./...

build:
	CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o bin/iserv-cli ./cmd/iserv-cli

build-all:
	GOOS=linux   GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o dist/iserv-cli-linux-amd64 ./cmd/iserv-cli
	GOOS=linux   GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o dist/iserv-cli-linux-arm64 ./cmd/iserv-cli
	GOOS=darwin  GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o dist/iserv-cli-darwin-amd64 ./cmd/iserv-cli
	GOOS=darwin  GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o dist/iserv-cli-darwin-arm64 ./cmd/iserv-cli
	GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o dist/iserv-cli-windows-amd64.exe ./cmd/iserv-cli
	GOOS=windows GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o dist/iserv-cli-windows-arm64.exe ./cmd/iserv-cli

clean:
	rm -rf bin dist coverage.out coverage.html
