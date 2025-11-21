APP=mt5-bridge

build:
	go build -o bin/$(APP) ./cmd

run:
	go run ./cmd

modules:
	go mod tidy

docker:
	docker build -t $(APP):latest .

clean:
	rm -rf bin
