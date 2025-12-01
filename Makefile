BINARY_NAME=notes-app
BINARY_PATH=bin/$(BINARY_NAME)
ENTRYPOINT=./cmd/server

build:
	go build -o $(BINARY_PATH) $(ENTRYPOINT)

run: build
	./$(BINARY_PATH)

air:
	air

clean:
	rm -rf bin/*
