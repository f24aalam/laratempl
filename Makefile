.DEFAULT_GOAL := check
.DELETE_ON_ERROR:
.NOTPARALLEL: check

PLAYGROUND := examples/playground
VIEWS := $(PLAYGROUND)/resources/views
TEMPL_VERSION := v0.3.960
TEMPL := $(CURDIR)/.tools/templ-$(TEMPL_VERSION)/templ

.PHONY: setup download generate dev test test-unit test-integration fmt check-format vet build check

setup: download $(TEMPL) $(PLAYGROUND)/.env

download:
	go mod download
	cd $(PLAYGROUND) && go mod download

$(TEMPL):
	GOBIN="$(dir $(TEMPL))" go install github.com/a-h/templ/cmd/templ@$(TEMPL_VERSION)

$(PLAYGROUND)/.env:
	cp $(PLAYGROUND)/.env.example $@
	cd $(PLAYGROUND) && go run . key:generate

generate: $(TEMPL)
	cd $(PLAYGROUND) && "$(TEMPL)" generate

dev: $(TEMPL) $(PLAYGROUND)/.env
	cd $(PLAYGROUND) && "$(TEMPL)" generate -watch \
		-watch-pattern '[.](go|templ|html)$$|(^|/)(go[.](mod|sum)|[.]env)$$' \
		-cmd 'go run . serve'

test: test-unit test-integration

test-unit:
	go test ./...

test-integration:
	cd $(PLAYGROUND) && go test ./...

fmt: $(TEMPL)
	"$(TEMPL)" fmt $(VIEWS)
	gofmt -w *.go $(PLAYGROUND)

check-format: $(TEMPL)
	@files=$$(gofmt -l *.go $(PLAYGROUND)) && \
		if [ -n "$$files" ]; then printf 'Run gofmt on:\n%s\n' "$$files"; exit 1; fi
	@find $(VIEWS) -name '*.templ' -exec sh -ec 'for source do \
		"$(TEMPL)" fmt -log-level error -stdout "$$source" | diff -u "$$source" -; \
	done' sh {} +

vet:
	go vet ./...
	cd $(PLAYGROUND) && go vet ./...

build: generate
	mkdir -p .build
	cd $(PLAYGROUND) && go build -o ../../.build/playground .

check: generate check-format vet test build
