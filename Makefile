.PHONY: up down run-session

up:
	docker compose up -d

down:
	docker compose down

run-session:
	cd components/session && go run .
