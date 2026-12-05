.PHONY: build test clean

build:
	go build -o hkr-html-entity .

test:
	go test ./...

clean:
	rm -f hkr-html-entity
