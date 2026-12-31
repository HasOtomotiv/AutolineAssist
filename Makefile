# Autoline Assist build. Works with cmd.exe and with sh.
#
#   make            frontend + Windows exe
#   make help       list the targets

WEB := webui
EXE := bin/AutolineAssist.exe

# The Autoline ODBC driver is 32-bit, so the program is built for windows/386.
backend run: export CGO_ENABLED := 0
backend run: export GOOS := windows
backend run: export GOARCH := 386

.DEFAULT_GOAL := build
.PHONY: build frontend backend run dev test clean help

## Everything: frontend and exe
build: frontend
	$(MAKE) backend

## npm packages, only when package-lock.json changed
$(WEB)/node_modules/.package-lock.json: $(WEB)/package-lock.json
	npm --prefix $(WEB) ci

## Vue app -> webui/dist
frontend: $(WEB)/node_modules/.package-lock.json
	npm --prefix $(WEB) run build

## Exe only; go:embed takes the files that are in webui/dist now
backend:
	go build -ldflags="-w -s" -o $(EXE) ./cmd

## Run the server from source (reads autolineassist.toml here)
run:
	go run ./cmd

## Vite dev server, forwards /api to http://localhost:8080
dev: $(WEB)/node_modules/.package-lock.json
	npm --prefix $(WEB) run dev

test: frontend
	go test ./cmd ./internal/...
	npm --prefix $(WEB) run type-check

clean:
	node -e "for (const p of ['$(WEB)/dist', '$(EXE)']) fs.rmSync(p, { recursive: true, force: true })"

help:
	$(info make           build everything: frontend and exe)
	$(info make frontend  build the Vue app into $(WEB)/dist)
	$(info make backend   build only $(EXE))
	$(info make run       run the server from source)
	$(info make dev       start the Vite dev server)
	$(info make test      Go tests and frontend type check)
	$(info make clean     delete $(WEB)/dist and the exe)
	@go version
