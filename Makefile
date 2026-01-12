unit:
	go test -v -tags unit ./...

integration:
	go test -v -tags integration ./...

tests:
	go test -v -tags integration,unit ./...

rundb:
	docker-compose up -d

down:
	docker-compose down

tidy:
	go mod tidy

build:
	go build -o bin/ips_processor ./...

run: build
	./bin/ips_processor

sync:
	go run .

async:
	go run . --mode=async

cleanup:
	rm -rf bin && rm -rf data