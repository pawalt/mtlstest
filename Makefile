.PHONY: all build clean server client certs test

all: certs build

certs:
	@echo "Generating certificates..."
	@./gen-certs.sh
	@cp -r certs server/
	@cp -r certs client/

build: server client

server:
	@echo "Building server..."
	@cd server && go build -o ../bin/server .
	@echo "Server built: bin/server"

client:
	@echo "Building client..."
	@cd client && go build -o ../bin/client .
	@echo "Client built: bin/client"

clean:
	@echo "Cleaning up..."
	@rm -rf bin certs server/certs client/certs
	@echo "Clean complete"

test: all
	@echo "Starting server in background..."
	@./bin/server &
	@sleep 2
	@echo "Running client..."
	@./bin/client
	@pkill server || true
