.PHONY: run build test vet benchmark fmt

run:
	go run ./cmd/game

build:
	mkdir -p bin
	go build -trimpath -o bin/hegemon ./cmd/game

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -s -w $$(find internal cmd -name '*.go')

benchmark:
	go run ./cmd/game --headless --years 100 --seed 424242
