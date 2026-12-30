BINARY_NAME := youtube-playlist-updater

build:
	GOOS=darwin GOARCH=amd64 go build -o $(BINARY_NAME) main.go

clean:
	rm -f $(BINARY_NAME) 

test:
	go test -v ./test/...

run:
	$(MAKE) build
	./$(BINARY_NAME)

.PHONY: build test clean 
