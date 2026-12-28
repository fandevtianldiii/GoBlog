include .envrc

MG_NAME ?= init
MG_DIR = database/migrations

.PHONY:
migration:
	migrate create -seq -ext sql -dir $(MG_DIR) $(MG_NAME)

.PHONY:
migrate-up:
	migrate -path $(MG_DIR) -database $(DB_URL) -verbose up

.PHONY:
migrate-down:
	migrate -path $(MG_DIR) -database $(DB_URL) -verbose down

.PHONY:
docker-createdb:
	docker exec -it dev-postgres createdb --username=admin --owner=admin $(DB_NAME)

.PHONY:
docker-dropdb:
	docker exec -it dev-postgres dropdb --username=admin $(DB_NAME)