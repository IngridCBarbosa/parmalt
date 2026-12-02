BINARY := parmalt-api

.PHONY: run build test tidy clean

run:
	go run .

build:
	go build -o bin/$(BINARY) .

test:
	go test ./...

tidy:
	go mod tidy

clean:
	rm -rf bin
