setup:
	go mod tidy
	docker-compose build

up:
	docker-compose up -d

down:
	docker-compose down

run:
	go run cmd/api/main.go