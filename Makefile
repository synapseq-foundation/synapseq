# Makefile for building SynapSeq

# Binary information
BIN_NAME 	    := synapseq
BIN_DIR 	    := bin

# Go build metadata
VERSION 	    := $(shell cat VERSION)
COMMIT  	    := $(shell git rev-parse --short HEAD 2>/dev/null || echo $(shell echo ${GITHUB_SHA} | cut -c1-7))
DATE    	    := $(shell date -u +'%Y-%m-%dT%H:%M:%SZ')

# Windows configuration
MAJOR_VERSION 			 := $(shell echo $(VERSION) | cut -d. -f1)
MINOR_VERSION 			 := $(shell echo $(VERSION) | cut -d. -f2)
PATCH_VERSION 			 := $(shell echo $(VERSION) | cut -d. -f3 | sed -E 's/[^0-9].*//')
GO_VERSION_INFO_CMD 	 := github.com/josephspurrier/goversioninfo/cmd/goversioninfo@v1.5.0
GO_VERSION_INFO_CMD_ARGS := -company="SynapSeq Foundation <synapseq.org>" \
							-description="Text-Driven Audio Sequencer for Brainwave Entrainment" \
					  		-copyright="GPL v3 or later" \
					  		-original-name="$(BIN_NAME).exe" \
							-product-name="SynapSeq" \
							-product-version="$(VERSION).0" \
					  		-comment="Main SynapSeq executable" \
							-icon="assets/synapseq.ico" \
							-ver-major=$(MAJOR_VERSION) -product-ver-major=$(MAJOR_VERSION) \
							-ver-minor=$(MINOR_VERSION) -product-ver-minor=$(MINOR_VERSION) \
							-ver-patch=$(PATCH_VERSION) -product-ver-patch=$(PATCH_VERSION) \
							-ver-build=0 -product-ver-build=0
# Go configuration
GO_METADATA     := -X github.com/synapseq-foundation/synapseq/v4/internal/info.VERSION=$(VERSION) \
				  -X github.com/synapseq-foundation/synapseq/v4/internal/info.BUILD_DATE=$(DATE) \
				  -X github.com/synapseq-foundation/synapseq/v4/internal/info.GIT_COMMIT=$(COMMIT)
GO_BUILD_FLAGS  := -ldflags="-s -w $(GO_METADATA)"
MAIN 		    := ./cmd/synapseq

# Native real-time playback (Oto). Set PLAYABLE=false to build the legacy ffplay-only binary.
PLAYABLE        ?= true
comma           := ,
PLAYABLE_TAG    := $(if $(filter true,$(PLAYABLE)),playable)
GO_TAGS         := $(if $(PLAYABLE_TAG),-tags=$(PLAYABLE_TAG))
GO_WINDOWS_TAGS := -tags=windows$(if $(PLAYABLE_TAG),$(comma)$(PLAYABLE_TAG))

.PHONY: all build clean test build-windows-amd64 build-windows-arm64 \
		build-linux-amd64 build-linux-arm64 \
		build-macos install

all: build

prepare:
	mkdir -p $(BIN_DIR)

# Windows resource file generation
windows-res-amd64:
	go run $(GO_VERSION_INFO_CMD) $(GO_VERSION_INFO_CMD_ARGS) -64 -o cmd/synapseq/synapseq_windows_amd64.syso

windows-res-arm64:
	go run $(GO_VERSION_INFO_CMD) $(GO_VERSION_INFO_CMD_ARGS) -arm -o cmd/synapseq/synapseq_windows_arm64.syso

test:
	go test $(GO_TAGS) -v ./...

build: prepare
	go build $(GO_TAGS) $(GO_BUILD_FLAGS) -o $(BIN_DIR)/$(BIN_NAME) $(MAIN)

# Windows builds
build-windows-amd64: prepare windows-res-amd64
	GOOS=windows GOARCH=amd64 go build $(GO_WINDOWS_TAGS) $(GO_BUILD_FLAGS) -o $(BIN_DIR)/$(BIN_NAME)-windows-amd64.exe $(MAIN)

build-windows-arm64: prepare windows-res-arm64
	GOOS=windows GOARCH=arm64 go build $(GO_WINDOWS_TAGS) $(GO_BUILD_FLAGS) -o $(BIN_DIR)/$(BIN_NAME)-windows-arm64.exe $(MAIN)

# Linux builds
build-linux-amd64: prepare
	GOOS=linux GOARCH=amd64 go build $(GO_TAGS) $(GO_BUILD_FLAGS) -o $(BIN_DIR)/$(BIN_NAME)-linux-amd64 $(MAIN)

build-linux-arm64: prepare
	GOOS=linux GOARCH=arm64 go build $(GO_TAGS) $(GO_BUILD_FLAGS) -o $(BIN_DIR)/$(BIN_NAME)-linux-arm64 $(MAIN)

# macOS builds
build-macos: prepare
	GOOS=darwin GOARCH=arm64 go build $(GO_TAGS) $(GO_BUILD_FLAGS) -o $(BIN_DIR)/$(BIN_NAME)-macos-arm64 $(MAIN)

# POSIX installation
install:
	cp $(BIN_DIR)/$(BIN_NAME) /usr/local/bin/$(BIN_NAME)

# Clean build artifacts
clean:
	rm -rf $(BIN_DIR)
	rm -rf cmd/synapseq/*.syso
