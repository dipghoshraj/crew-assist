.PHONY: up down run-session run-chat

up:
	docker compose up -d

down:
	docker compose down

run-session:
	cd components/session && go run .

run-chat:
	cd components/chat && go run .
