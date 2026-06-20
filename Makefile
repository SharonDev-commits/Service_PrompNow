.PHONY: up down logs build fmt

up:
	docker compose up --build

down:
	docker compose down

logs:
	docker compose logs -f app

fmt:
	gofmt -l .
