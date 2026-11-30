PLATFORM=$(shell uname -s | tr '[:upper:]' '[:lower:]')
PWD := $(shell pwd)

ifndef VERSION
	ifndef RELEASE
	# If we're not publishing a release, set the dev commit hash
		ifndef DEV_TAG_SHA
			COMMIT_HASH :=$(shell git rev-parse --short=7 HEAD)
		else
			COMMIT_HASH :=$(shell echo ${DEV_TAG_SHA} | cut -c 1-7)
		endif
		VERSION := dev-${COMMIT_HASH}
	else
		VERSION := $(shell git describe --tags --abbrev=0)
	endif
endif

ifdef RELEASE
	APP_VERSION := $(shell echo ${VERSION} | tr -d 'v')
else
	APP_VERSION := 0.0.0
endif

# If arch is define create a new env variable with the path slash for docker.
ifdef ARCH
	ARCH_SUFFIX := .${ARCH}
	ARCH_PATH := ${ARCH}/
endif

# GitHub release binaries use libpostal (same as Docker). Override: make dist DIST_GOTAGS=
# Windows releases stay usaddress: libpostal/CGO is not installed on that runner.
# Keep these assignments unindented. A tab here would attach them to the previous
# target's recipe (make clean then tries to exec DIST_GOTAGS).
ifeq ($(OS),Windows_NT)
DIST_GOTAGS ?=
else
DIST_GOTAGS ?= -tags libpostal
endif

JOBS := $(shell nproc 2>/dev/null || sysctl -n hw.ncpu 2>/dev/null || echo 4)

.PHONY: all run build docker check test

all: build

run:
	go run github.com/moov-io/watchman/cmd/server

# Detect OS
ifeq ($(OS),Windows_NT)
    detected_OS := Windows
else
    detected_OS := $(shell uname -s)
endif

# Detect architecture for macOS
ifeq ($(detected_OS),Darwin)
    ARCH := $(shell uname -m)
    ifeq ($(ARCH),arm64)
        CONFIGURE_FLAGS := --disable-sse2
    endif
else
    CONFIGURE_FLAGS :=
endif

# Use sudo when it exists. `sudo -n` is false on GitHub Actions ubuntu, and
# libpostal's `make` downloads data into prefix (default /usr/local/share).
SUDO := $(shell command -v sudo >/dev/null 2>&1 && echo sudo)

# Installation target
install:
ifeq ($(detected_OS),Windows)
	@$(MAKE) install-windows
else ifeq ($(detected_OS),Linux)
	@$(MAKE) install-linux
else ifeq ($(detected_OS),Darwin)
	@$(MAKE) install-macos
else
	@echo "Unsupported operating system: $(detected_OS)"
	@exit 1
endif

install-linux:
	@$(MAKE) install-libpostal

install-macos:
	brew install curl autoconf automake libtool pkg-config
ifeq ($(ARCH),arm64)
	@echo "ARM architecture detected (M1/M2). SSE2 will be disabled."
else
	@echo "Intel architecture detected. SSE2 optimizations will be enabled."
endif
	@$(MAKE) install-libpostal

install-windows:
	pacman -Syu
	pacman -S autoconf automake curl git make libtool gcc mingw-w64-x86_64-gcc
	@$(MAKE) install-libpostal

install-libpostal:
	@echo "Cloning libpostal repository..."
	git clone https://github.com/openvenues/libpostal || true
	cd libpostal && \
	./bootstrap.sh && \
	./configure $(CONFIGURE_FLAGS) && \
	if [ "$(detected_OS)" = "Windows" ]; then \
		make -j$(JOBS) && make install; \
	else \
		$(SUDO) make -j$(JOBS) && $(SUDO) make install; \
	fi

.PHONY: install install-linux install-macos install-windows install-libpostal

.PHONY: setup-webui
setup-webui:
	go install fyne.io/tools/cmd/fyne@latest

.PHONY: build build-server postal-server build-webui
build: build-server postal-server build-webui

build-server:
	go build ${GOTAGS} -ldflags "-X github.com/moov-io/watchman.Version=${VERSION}" -o ./bin/server github.com/moov-io/watchman/cmd/server

postal-server:
	go build ${GOTAGS} -ldflags "-X github.com/moov-io/watchman.Version=${VERSION}" -o ./bin/postal-server github.com/moov-io/watchman/cmd/postal-server

build-webui:
	cd ./cmd/ui/ && fyne package --release --icon ./assets/icon.jpeg -os web --app-version "${APP_VERSION}" && cd -
	cp cmd/ui/assets/splash-light.css cmd/ui/wasm/light.css
	cp cmd/ui/assets/splash-dark.css cmd/ui/wasm/dark.css
	python3 scripts/patch-webui-splash.py cmd/ui/wasm/index.html

.PHONY: setup
setup:
	docker compose up -d --force-recreate --remove-orphans

# Optional GRAAL-Research/deepparse sidecar for address parsing (issue #589).
.PHONY: setup-deepparse
setup-deepparse:
	docker compose --profile deepparse up -d deepparse

# Slim Watchman without libpostal (usaddress). Optional remote deepparse
# is make setup-deepparse plus Watchman.Deepparse.Enabled in config.
.PHONY: setup-slim
setup-slim:
	docker compose --profile slim up -d --force-recreate --remove-orphans

.PHONY: teardown
teardown:
	-docker compose down --remove-orphans
	-docker compose rm -f -v

.PHONY: check
check:
ifeq ($(OS),Windows_NT)
	go test ./... -short
else
	@wget -O lint-project.sh https://raw.githubusercontent.com/moov-io/infra/master/go/lint-project.sh
	@chmod +x ./lint-project.sh
	COVER_THRESHOLD=50.0 DISABLE_GITLEAKS=true ./lint-project.sh
endif

.PHONY: clean
clean:
ifeq ($(OS),Windows_NT)
	@echo "Skipping cleanup on Windows, currently unsupported."
else
	@rm -rf ./bin/ cover.out coverage.txt lint-project.sh misspell* staticcheck* openapi-generator-cli-*.jar
endif

dist:
ifeq ($(OS),Windows_NT)
	go build ${DIST_GOTAGS} -ldflags "-X github.com/moov-io/watchman.Version=${VERSION}" -o bin/watchman.exe github.com/moov-io/watchman/cmd/server
else
	PKG_CONFIG_PATH="$(PKG_CONFIG_PATH):/usr/local/lib/pkgconfig:/usr/local/lib64/pkgconfig" \
	CGO_ENABLED=1 GOOS=${PLATFORM} go build ${DIST_GOTAGS} -ldflags "-X github.com/moov-io/watchman.Version=${VERSION}" -o bin/watchman-${PLATFORM}-${ARCH} github.com/moov-io/watchman/cmd/server
endif

docker: clean docker-hub docker-openshift

# Buildx on GitHub-hosted runners attaches provenance attestations by default.
# That makes ${VERSION}.amd64 a manifest list, and `docker manifest create`
# fails with "is a manifest list". Keep each arch tag as a single image, and
# combine them with imagetools so ${VERSION} is linux/amd64 + linux/arm64.
DOCKER_BUILD_FLAGS ?= --provenance=false --sbom=false

docker-hub:
	docker build --pull ${DOCKER_BUILD_FLAGS} --build-arg VERSION=${VERSION} -t moov/watchman:${VERSION}.${ARCH} -f ./build/Dockerfile .

docker-hub-push:
	docker push moov/watchman:${VERSION}.${ARCH}

docker-hub-manifest:
	@if docker manifest inspect moov/watchman:${VERSION} >/dev/null 2>&1; then \
		echo "error: docker tag already exists: moov/watchman:${VERSION}" >&2; \
		exit 1; \
	fi
	docker buildx imagetools create -t moov/watchman:${VERSION} moov/watchman:${VERSION}.arm64 moov/watchman:${VERSION}.amd64

docker-openshift:
	docker build --pull ${DOCKER_BUILD_FLAGS} --build-arg VERSION=${VERSION} -t quay.io/moov/watchman:${VERSION}.${ARCH} -f ./build/Dockerfile.openshift .

docker-openshift-push:
	docker push quay.io/moov/watchman:${VERSION}.${ARCH}

docker-openshift-manifest:
	@if docker manifest inspect quay.io/moov/watchman:${VERSION} >/dev/null 2>&1; then \
		echo "error: docker tag already exists: quay.io/moov/watchman:${VERSION}" >&2; \
		exit 1; \
	fi
	docker buildx imagetools create -t quay.io/moov/watchman:${VERSION} quay.io/moov/watchman:${VERSION}.arm64 quay.io/moov/watchman:${VERSION}.amd64

docker-static:
	docker build --pull ${DOCKER_BUILD_FLAGS} --build-arg VERSION=${VERSION} --build-arg ARCH=${ARCH} -t moov/watchman:v2-static.${ARCH} -f ./build/Dockerfile.static .

docker-static-push:
	docker push moov/watchman:v2-static.${ARCH}

# Slim image: no libpostal / postal-server / ~3GB models. Address parsing
# uses usaddress unless a remote deepparse sidecar is enabled. Set ARCH (amd64 or arm64).
.PHONY: docker-slim docker-slim-push docker-slim-smoke docker-slim-manifest
docker-slim:
	docker build --pull ${DOCKER_BUILD_FLAGS} --build-arg VERSION=${VERSION} -t moov/watchman:${VERSION}-slim.${ARCH} -f ./build/Dockerfile.slim .

docker-slim-push:
	docker push moov/watchman:${VERSION}-slim.${ARCH}

docker-slim-smoke:
	docker run --rm --entrypoint sh moov/watchman:${VERSION}-slim.${ARCH} -c 'test ! -d /usr/local/share/libpostal && test ! -e /bin/postal-server && test -f /configs/config.slim.yml && test -x /bin/server'

docker-slim-manifest:
	@if docker manifest inspect moov/watchman:${VERSION}-slim >/dev/null 2>&1; then \
		echo "error: docker tag already exists: moov/watchman:${VERSION}-slim" >&2; \
		exit 1; \
	fi
	docker buildx imagetools create -t moov/watchman:${VERSION}-slim moov/watchman:${VERSION}-slim.arm64 moov/watchman:${VERSION}-slim.amd64
	docker buildx imagetools create -t moov/watchman:slim moov/watchman:${VERSION}-slim.arm64 moov/watchman:${VERSION}-slim.amd64
