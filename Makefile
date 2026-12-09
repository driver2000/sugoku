BIN     := target/sugoku
IMAGE   := sugoku
ARGS    ?=
SAVES   := $(HOME)/.config/sugoku
GOFLAGS := -trimpath -buildvcs=false -ldflags="-s -w"

.PHONY: all build run test vet fmt clean docker-build docker-image run-docker help

all: vet test build ## vet, test and build

build: ## build the binary into target/
	CGO_ENABLED=0 go build $(GOFLAGS) -o $(BIN) ./cmd/sugoku

run: ## run locally, e.g. make run ARGS="--modern"
	go run ./cmd/sugoku $(ARGS)

test: ## run tests
	go test ./...

vet: ## run go vet
	go vet ./...

fmt: ## format code
	gofmt -w .

clean: ## remove build output
	rm -rf target

docker-build: ## build the binary in docker into target/
	docker build --target export --output type=local,dest=target .

docker-image: ## build the runtime docker image
	docker build -t $(IMAGE) .

# Saves are shared with the local binary; exports land in the project directory.
run-docker: docker-image ## run in docker, e.g. make run-docker ARGS="--modern"
	mkdir -p $(SAVES)
	docker run --rm -it --user $$(id -u):$$(id -g) -e XDG_CONFIG_HOME=/config \
		-v $(SAVES):/config/sugoku -v $(CURDIR):/work -w /work \
		$(IMAGE) $(ARGS)

help: ## list targets
	@awk -F ':.*## ' '/^[a-z-]+:.*## / {printf "  %-14s %s\n", $$1, $$2}' $(MAKEFILE_LIST)
