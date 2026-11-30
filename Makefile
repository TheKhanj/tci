VERSION = $(shell git describe --tags --exact-match 2>/dev/null || echo -n dev)
LD_FLAGS = -X 'main.VERSION=$(VERSION)'

ifneq ($(VERSION),dev)
LD_FLAGS += -s -w
endif

.PHONY: all generate clean

all: tci check

internal/config/config: internal/config/schema.json
	cat $< > $@

internal/config/config.gen.go: internal/config/config
	cd internal/config && go generate .

generate: internal/config/config.gen.go

tci: generate
	go build \
		-ldflags "$(LD_FLAGS)" \
		-o $@ \
		./cmd/tci

check:
	go test -run='^$$' ./...

test:
	go test ./...

test-integration:
	go test -tags=integration ./...

clean:
	rm -f tci \
		internal/config/config \
		internal/config/config.gen.go
