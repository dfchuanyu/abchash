.PHONY: build run clean docker

build:
	go build -o bin/volcminer-agent .

run: build
	./bin/volcminer-agent -config config/config.yaml

clean:
	rm -rf bin/

docker:
	docker build -t volcminer-agent:latest .

tidy:
	go mod tidy
