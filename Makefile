export GOCACHE := $(CURDIR)/.cache/build
export GOMODCACHE := $(CURDIR)/.cache/modules
export npm_config_cache := $(CURDIR)/.cache/npm
.PHONY: run build
run: build
	go run -tags=nomsgpack .
build:
	GOOS=js GOARCH=wasm go build -o web/public/client.wasm ./client
	cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" web/public/
	npm --prefix web ci --no-audit --no-fund
	npm --prefix web run build

export GOPATH := $(CURDIR)/.cache/go
