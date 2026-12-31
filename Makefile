BINARY      := edl
MODULE      := github.com/NitinRamesh25/edl
CMD_PKG     := ./cmd/edl
OUT_DIR     := bin

VERSION     ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT      ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "none")
BUILD_DATE  ?= $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")

LDFLAGS     := -s -w \
	-X $(MODULE)/internal/cli.Version=$(VERSION) \
	-X $(MODULE)/internal/cli.Commit=$(COMMIT) \
	-X $(MODULE)/internal/cli.BuildDate=$(BUILD_DATE)

.PHONY: test build install clean

test:
	go test -race ./...

build:
	@mkdir -p $(OUT_DIR)
	go build -ldflags "$(LDFLAGS)" -o $(OUT_DIR)/$(BINARY) $(CMD_PKG)

install:
	go install -ldflags "$(LDFLAGS)" $(CMD_PKG)

clean:
	rm -rf $(OUT_DIR)
