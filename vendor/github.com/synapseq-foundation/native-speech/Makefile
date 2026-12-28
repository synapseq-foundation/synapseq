# Makefile for native-speech

BIN_DIR   := bin
DEMO      := ./cmd/speechdemo
TARGETS   := darwin/arm64 darwin/amd64 windows/amd64 windows/arm64 linux/amd64 linux/arm64

# demo-run parameters (override on the command line)
TEXT      ?= You are entering a deep state of relaxation.
VOICE     ?=
SPEED     ?= 1.0
PITCH     ?= 1.0
VOLUME    ?= 1.0
LEAD      ?= 0s
TRAIL     ?= 0s
OUT       ?= $(BIN_DIR)/speechdemo.wav

.PHONY: all test test-linux race vet cross demo demo-voices demo-run fmt tidy clean

all: vet test cross

# Unit tests everywhere; integration tests run on macOS, Windows and Linux with espeak-ng
test:
	go test -count=1 ./...

# Run the tests on Linux (native arch) with espeak-ng, with and without cgo
test-linux:
	docker run --rm -v "$(CURDIR)":/src -w /src golang:1.27-bookworm sh -c '\
		apt-get update -qq && apt-get install -y -qq --no-install-recommends libespeak-ng1 espeak-ng-data >/dev/null && \
		CGO_ENABLED=0 go test -count=1 ./... && CGO_ENABLED=1 go test -race -count=1 ./...'

race:
	go test -race -count=1 ./...

vet:
	go vet ./...

# Every target must vet and build without cgo
cross:
	@for t in $(TARGETS); do \
		echo "==> $$t"; \
		GOOS=$${t%/*} GOARCH=$${t#*/} CGO_ENABLED=0 go vet ./... || exit 1; \
	done

# Manual testing CLI (native platform)
demo:
	CGO_ENABLED=0 go build -o $(BIN_DIR)/speechdemo $(DEMO)

# List installed voices
demo-voices: demo
	$(BIN_DIR)/speechdemo -voices

# Synthesize TEXT into OUT, e.g.:
#   make demo-run VOICE=Samantha SPEED=0.9 PITCH=0.8 VOLUME=0.7 LEAD=500ms TEXT="Breathe deeply."
demo-run: demo
	$(BIN_DIR)/speechdemo -voice "$(VOICE)" -speed $(SPEED) -pitch $(PITCH) -volume $(VOLUME) \
		-lead $(LEAD) -trail $(TRAIL) -o "$(OUT)" "$(TEXT)"
	@echo "wrote $(OUT)"

fmt:
	gofmt -w .

tidy:
	go mod tidy

clean:
	rm -rf $(BIN_DIR)
