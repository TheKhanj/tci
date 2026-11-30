VERSION = $(shell git describe --tags --exact-match 2>/dev/null || echo -n dev)
LD_FLAGS = -X 'main.VERSION=$(VERSION)'

ifeq ($(VERSION),dev)
else
LD_FLAGS += -s -w
endif

GOOSES = linux windows darwin
GOARCHES = amd64 arm64

.PHONY: all generate clean check test test-integration build-all

all: tci check

internal/config/config: internal/config/schema.json
	cat $< > $@

internal/config/config.gen.go: internal/config/config
	cd internal/config && go generate .

generate: internal/config/config.gen.go

tci: generate
	go build -ldflags "$(LD_FLAGS)" -o $@ ./cmd/tci

check:
	go test -run='^$$' ./...

test:
	go test ./...

test-integration:
	go test -tags=integration ./...

build-all: generate
	mkdir -p dist
	@set -e; \
	for os in $(GOOSES); do \
		for arch in $(GOARCHES); do \
			ext=; \
			if [ "$$os" = windows ]; then ext=.exe; fi; \
			echo "Building $$os/$$arch..."; \
			GOOS=$$os GOARCH=$$arch \
				go build -ldflags "$(LD_FLAGS)" \
				-o "dist/tci-$$os-$$arch$$ext" \
				./cmd/tci; \
		done; \
	done

clean:
	rm -f tci \
		internal/config/config \
		internal/config/config.gen.go
	rm -rf dist
